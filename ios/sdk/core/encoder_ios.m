
#import "encoder_ios.h"
#import <Foundation/Foundation.h>
#import "_cgo_export.h"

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
    VTCompressionSessionRef session=NULL;
    if(VTCompressionSessionCreate(NULL,w,h,kCMVideoCodecType_H264,NULL,NULL,NULL,output,NULL,&session)) return NULL;
    CFNumberRef rate=CFNumberCreate(NULL,kCFNumberIntType,&bitrate);
    OSStatus s=VTSessionSetProperty(session,kVTCompressionPropertyKey_AverageBitRate,rate);
    CFRelease(rate);
    if(!s) s=VTSessionSetProperty(session,kVTCompressionPropertyKey_RealTime,kCFBooleanTrue);
    if(!s) s=VTSessionSetProperty(session,kVTCompressionPropertyKey_AllowFrameReordering,kCFBooleanFalse);
    if(!s) s=VTCompressionSessionPrepareToEncodeFrames(session);
    if(s){VTCompressionSessionInvalidate(session);CFRelease(session);return NULL;}
    return session;
}
OSStatus agov_avc_frame(void *s,const uint8_t *pixels,size_t stride,int w,int h,int64_t us,int forceKeyFrame) {
    CVPixelBufferRef frame=NULL;
    CVReturn err=CVPixelBufferCreate(NULL,w,h,kCVPixelFormatType_32BGRA,NULL,&frame);
    if(err) return err;
    err=CVPixelBufferLockBaseAddress(frame,0);
    if(!err) {
        uint8_t *dst=CVPixelBufferGetBaseAddress(frame);
        size_t dstStride=CVPixelBufferGetBytesPerRow(frame);
        for(int y=0;y<h;y++) memcpy(dst+y*dstStride,pixels+y*stride,(size_t)w*4);
        CVPixelBufferUnlockBaseAddress(frame,0);
        CFDictionaryRef options = NULL;
        if (forceKeyFrame) {
            const void *keys[] = {kVTEncodeFrameOptionKey_ForceKeyFrame};
            const void *values[] = {kCFBooleanTrue};
            options = CFDictionaryCreate(NULL, keys, values, 1, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
            if (!options) { CVPixelBufferRelease(frame); return kVTAllocationFailedErr; }
        }
        err=VTCompressionSessionEncodeFrame(s,frame,CMTimeMake(us,1000000),kCMTimeInvalid,options,NULL,NULL);
        if (options) CFRelease(options);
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
