
#import "encoder_ios.h"
#import "core.h"
#import "runtime.h"
#import <Foundation/Foundation.h>
#import "_cgo_export.h"
#include <stdlib.h>
#include <time.h>
#include "../internal/vdisplayhost/host.h"

// Deliver Annex B access units, including decoder configuration at keyframes.
static void output(void *context, void *source, OSStatus status, VTEncodeInfoFlags flags, CMSampleBufferRef sample) {
    if (status || !sample || !CMSampleBufferDataIsReady(sample)) return;
    @autoreleasepool {
        CMFormatDescriptionRef format = CMSampleBufferGetFormatDescription(sample);
        const uint8_t *parameter;
        size_t size, count;
        int prefix;
        if (CMVideoFormatDescriptionGetH264ParameterSetAtIndex(format,0,&parameter,&size,&count,&prefix) || prefix<1 || prefix>4) return;
        static const uint8_t start[] = {0,0,0,1};
        // The public callback uses the STKit wire format: video type 0, then Annex B.
        NSMutableData *au = [NSMutableData dataWithLength:1];
        CFArrayRef attrs = CMSampleBufferGetSampleAttachmentsArray(sample,false);
        BOOL sync = !attrs || !CFArrayGetCount(attrs) || !CFDictionaryContainsKey(CFArrayGetValueAtIndex(attrs,0),kCMSampleAttachmentKey_NotSync);
        if (sync) for (size_t i=0;i<count;i++) {
            if (CMVideoFormatDescriptionGetH264ParameterSetAtIndex(format,i,&parameter,&size,NULL,NULL)) return;
            [au appendBytes:start length:4];
            [au appendBytes:parameter length:size];
        }
        CMBlockBufferRef block = CMSampleBufferGetDataBuffer(sample);
        if (!block) return;
        size_t end = CMBlockBufferGetDataLength(block);
        for (size_t pos=0;pos<end;) {
            uint8_t length[4]={0};
            if (end-pos<(size_t)prefix || CMBlockBufferCopyDataBytes(block,pos,prefix,length)) return;
            uint32_t n=0;
            for(int i=0;i<prefix;i++) n=(n<<8)|length[i];
            pos+=prefix;
            if (!n || n>end-pos) return;
            [au appendBytes:start length:4];
            NSUInteger offset=au.length;
            [au increaseLengthBy:n];
            if (CMBlockBufferCopyDataBytes(block,pos,n,(uint8_t*)au.mutableBytes+offset)) return;
            pos+=n;
        }
        if (end && au.length > 1 && au.length<=INT32_MAX) agovIOSPacket((void*)au.bytes,(int)au.length);
    }
}
void *agov_avc_create(int w,int h,int bitrate) {
    if (w <= 0 || h <= 0 || bitrate <= 0) return NULL;
    VTCompressionSessionRef session=NULL;
    // Let VideoToolbox supply buffers suited to this session, retaining their
    // backing storage until asynchronous encoding has finished using it.
    NSDictionary *attributes = @{
        (id)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_32BGRA),
        (id)kCVPixelBufferWidthKey: @(w),
        (id)kCVPixelBufferHeightKey: @(h)
    };
    if(VTCompressionSessionCreate(NULL,w,h,kCMVideoCodecType_H264,NULL,(CFDictionaryRef)attributes,NULL,output,NULL,&session)) return NULL;
    CFNumberRef rate=CFNumberCreate(NULL,kCFNumberIntType,&bitrate);
    OSStatus s=VTSessionSetProperty(session,kVTCompressionPropertyKey_AverageBitRate,rate);
    CFRelease(rate);
    if(!s) s=VTSessionSetProperty(session,kVTCompressionPropertyKey_RealTime,kCFBooleanTrue);
    if(!s) s=VTSessionSetProperty(session,kVTCompressionPropertyKey_AllowFrameReordering,kCFBooleanFalse);
    if(!s) s=VTCompressionSessionPrepareToEncodeFrames(session);
    if(s){VTCompressionSessionInvalidate(session);CFRelease(session);return NULL;}
    return session;
}
static CVReturn acquireEncoderFrame(void *s,int w,int h,CVPixelBufferRef *result) {
    if (!s || w<=0 || h<=0 || !result) return kCVReturnInvalidArgument;
    CVPixelBufferRef frame=NULL;
    // The pool is borrowed from the session. Release our frame reference after
    // submission; VideoToolbox retains in-flight frames until they are safe to reuse.
    CVPixelBufferPoolRef pool=VTCompressionSessionGetPixelBufferPool(s);
    CVReturn err=pool ? CVPixelBufferPoolCreatePixelBuffer(NULL,pool,&frame)
                     : CVPixelBufferCreate(NULL,w,h,kCVPixelFormatType_32BGRA,NULL,&frame);
    if(err) return err;
    if (CVPixelBufferGetWidth(frame)!=(size_t)w || CVPixelBufferGetHeight(frame)!=(size_t)h ||
        CVPixelBufferGetPixelFormatType(frame)!=kCVPixelFormatType_32BGRA ||
        CVPixelBufferGetBytesPerRow(frame)<(size_t)w*4) {
        CVPixelBufferRelease(frame);
        return kCVReturnInvalidArgument;
    }
    *result=frame;
    return noErr;
}

static OSStatus submitEncoderFrame(void *s,CVPixelBufferRef frame,int64_t us,int forceKeyFrame) {
    CFDictionaryRef options=NULL;
    if(forceKeyFrame) {
        const void *keys[]={kVTEncodeFrameOptionKey_ForceKeyFrame};
        const void *values[]={kCFBooleanTrue};
        options=CFDictionaryCreate(NULL,keys,values,1,&kCFTypeDictionaryKeyCallBacks,&kCFTypeDictionaryValueCallBacks);
        if(!options)return kVTAllocationFailedErr;
    }
    OSStatus status=VTCompressionSessionEncodeFrame(s,frame,CMTimeMake(us,1000000),kCMTimeInvalid,options,NULL,NULL);
    if(options)CFRelease(options);
    return status;
}

OSStatus agov_avc_frame(void *s,const uint8_t *pixels,size_t stride,int w,int h,int64_t us,int forceKeyFrame) {
    if (!s || !pixels || w<=0 || h<=0 || stride<(size_t)w*4) return kCVReturnInvalidArgument;
    CVPixelBufferRef frame=NULL;
    CVReturn err=acquireEncoderFrame(s,w,h,&frame);
    if(err)return err;
    err=CVPixelBufferLockBaseAddress(frame,0);
    if(!err) {
        uint8_t *dst=CVPixelBufferGetBaseAddress(frame);
        size_t dstStride=CVPixelBufferGetBytesPerRow(frame);
        if(dst){for(int y=0;y<h;y++) memcpy(dst+y*dstStride,pixels+y*stride,(size_t)w*4);}
        else err=kCVReturnError;
        CVPixelBufferUnlockBaseAddress(frame,0);
        if(!err)err=submitEncoderFrame(s,frame,us,forceKeyFrame);
    }
    CVPixelBufferRelease(frame);
    return err;
}
OSStatus agov_avc_finish(void *s) {
    OSStatus status=VTCompressionSessionCompleteFrames(s,kCMTimeInvalid);
    VTCompressionSessionInvalidate(s);
    CFRelease(s);
    return status;
}

OSStatus agov_avc_prepare_secondary(void **session,int w,int h,int bitrate,int display,uint64_t generation,void **outFrame) {
    if(!session||!outFrame||w<=0||h<=0)return kCVReturnInvalidArgument;
    *outFrame=NULL;
    if(!*session)*session=agov_avc_create(w,h,bitrate);
    if(!*session)return kVTAllocationFailedErr;
    CVPixelBufferRef frame=NULL;
    OSStatus status=acquireEncoderFrame(*session,w,h,&frame);
    if(status)return status;
    status=CVPixelBufferLockBaseAddress(frame,0);
    if(!status){
        uint8_t *dst=CVPixelBufferGetBaseAddress(frame);
        size_t stride=CVPixelBufferGetBytesPerRow(frame);
        if(!dst)status=kCVReturnError;
        else if(stride==(size_t)w*4)status=BridgeCopyLocalDisplayBGRA(display,generation,w,h,dst);
        else {
            uint8_t *scratch=malloc((size_t)w*h*4);
            if(!scratch)status=kVTAllocationFailedErr;
            else {
                status=BridgeCopyLocalDisplayBGRA(display,generation,w,h,scratch);
                if(!status)for(int y=0;y<h;y++)memcpy(dst+(size_t)y*stride,scratch+(size_t)y*w*4,(size_t)w*4);
                free(scratch);
            }
        }
        CVPixelBufferUnlockBaseAddress(frame,0);
    }
    if(status){CVPixelBufferRelease(frame);return status;}
    *outFrame=frame;return 0;
}
OSStatus agov_avc_submit_prepared(void *session,void *frame,int64_t micros,int forceKeyFrame) {
    if(!session||!frame)return kCVReturnInvalidArgument;
    return submitEncoderFrame(session,frame,micros,forceKeyFrame);
}
void agov_avc_discard_prepared(void *frame){if(frame)CVPixelBufferRelease(frame);}
int agov_avc_pending(void *session){
    if(!session)return 0;
    CFTypeRef value=NULL;int result=-1;
    if(!VTSessionCopyProperty(session,kVTCompressionPropertyKey_NumberOfPendingFrames,NULL,&value) && value && CFGetTypeID(value)==CFNumberGetTypeID())CFNumberGetValue(value,kCFNumberIntType,&result);
    if(value)CFRelease(value);return result;
}
void agov_avc_abort(void *session){if(session){VTCompressionSessionInvalidate(session);CFRelease(session);}}

OSStatus agov_avc_capture_main(void **session,int *width,int *height,int bitrate,int64_t micros) {
    if (!session || !width || !height || bitrate <= 0) return kCVReturnInvalidArgument;
    @autoreleasepool {
        uint64_t started=clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
        int w=0,h=0,rotation=0;
        CGImageRef image=AGCopyMainScreenSource(&w,&h,&rotation);
        if (!image || w<=0 || h<=0) {
            if(image)CGImageRelease(image);
            return kCVReturnError;
        }
        int forceKeyFrame=!*session || *width!=w || *height!=h;
        if (forceKeyFrame) {
            if (*session) {
                OSStatus status=agov_avc_finish(*session);
                *session=NULL;*width=*height=0;
                if (status) {CGImageRelease(image);return status;}
            }
            *session=agov_avc_create(w,h,bitrate);
            if (!*session) {CGImageRelease(image);return kVTAllocationFailedErr;}
            *width=w;*height=h;
        }
        CVPixelBufferRef frame=NULL;
        CVReturn status=acquireEncoderFrame(*session,w,h,&frame);
        if(status){CGImageRelease(image);return status;}
        status=CVPixelBufferLockBaseAddress(frame,0);
        if(!status){
            CGColorSpaceRef rgb=CGColorSpaceCreateDeviceRGB();
            void *base=CVPixelBufferGetBaseAddress(frame);
            CGContextRef context=(rgb && base) ? CGBitmapContextCreate(base,w,h,8,CVPixelBufferGetBytesPerRow(frame),rgb,kCGBitmapByteOrder32Little|kCGImageAlphaPremultipliedFirst) : NULL;
            if(rgb)CGColorSpaceRelease(rgb);
            if(context){
                // Old raw buffers started at zero. Copy blending prevents
                // transparent source pixels from accumulating prior frames.
                CGContextSetBlendMode(context,kCGBlendModeCopy);
                AGDrawImage(context,image,w,h,rotation);
                CGContextRelease(context);
            }else status=kCVReturnError;
            CVPixelBufferUnlockBaseAddress(frame,0);
        }
        CGImageRelease(image);
        int64_t pts=micros+(int64_t)((clock_gettime_nsec_np(CLOCK_UPTIME_RAW)-started)/1000);
        if(!status)status=submitEncoderFrame(*session,frame,pts,forceKeyFrame);
        CVPixelBufferRelease(frame);
        return status;
    }
}
