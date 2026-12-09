#import <CoreGraphics/CoreGraphics.h>
#import <VideoToolbox/VideoToolbox.h>
#include <stdlib.h>
#include <string.h>
extern void *agov_avc_create(int,int,int);
extern OSStatus agov_avc_finish(void *);
extern void AGDrawImage(CGContextRef,CGImageRef,int,int,int);

static int checkTurn(CGImageRef image,int turn) {
    int w=(turn&1)?96:64,h=(turn&1)?64:96,result=0;
    void *session=agov_avc_create(w,h,100000);
    if(!session)return 1;
    CVPixelBufferRef frame=NULL;
    CVPixelBufferPoolRef pool=VTCompressionSessionGetPixelBufferPool(session);
    if(!pool || CVPixelBufferPoolCreatePixelBuffer(NULL,pool,&frame)){agov_avc_finish(session);return 2;}
    if(CVPixelBufferLockBaseAddress(frame,0)){CVPixelBufferRelease(frame);agov_avc_finish(session);return 3;}
    size_t stride=CVPixelBufferGetBytesPerRow(frame);
    uint8_t *actual=CVPixelBufferGetBaseAddress(frame),*expected=calloc(h,(size_t)w*4);
    CGColorSpaceRef rgb=CGColorSpaceCreateDeviceRGB();
    CGContextRef old=(expected&&rgb)?CGBitmapContextCreate(expected,w,h,8,w*4,rgb,kCGImageAlphaPremultipliedFirst|kCGBitmapByteOrder32Little):NULL;
    CGContextRef next=(actual&&rgb)?CGBitmapContextCreate(actual,w,h,8,stride,rgb,kCGImageAlphaPremultipliedFirst|kCGBitmapByteOrder32Little):NULL;
    if(old&&next){
        memset(actual,0x55,stride*h);
        AGDrawImage(old,image,w,h,turn);
        CGContextSetBlendMode(next,kCGBlendModeCopy);
        AGDrawImage(next,image,w,h,turn);
        for(int y=0;y<h;y++)if(memcmp(expected+(size_t)y*w*4,actual+(size_t)y*stride,(size_t)w*4)){result=10+turn;break;}
    }else result=4;
    if(old)CGContextRelease(old);if(next)CGContextRelease(next);if(rgb)CGColorSpaceRelease(rgb);free(expected);
    CVPixelBufferUnlockBaseAddress(frame,0);CVPixelBufferRelease(frame);
    if(agov_avc_finish(session)&&!result)result=5;
    return result;
}
int ag_perf_render_check(void) {
    uint8_t pixels[64*96*4];
    for(int y=0;y<96;y++)for(int x=0;x<64;x++){
        size_t p=((size_t)y*64+x)*4;uint8_t a=(uint8_t[]){0,64,128,255}[(x+y)%4];
        pixels[p]=a ? (x*13+y)%(a+1) : 0;pixels[p+1]=a ? (x+y*9)%(a+1) : 0;pixels[p+2]=a ? (x*3+y*5)%(a+1) : 0;pixels[p+3]=a;
    }
    CGColorSpaceRef rgb=CGColorSpaceCreateDeviceRGB();
    CGDataProviderRef provider=CGDataProviderCreateWithData(NULL,pixels,sizeof(pixels),NULL);
    CGImageRef image=CGImageCreate(64,96,8,32,64*4,rgb,kCGImageAlphaPremultipliedLast|kCGBitmapByteOrder32Big,provider,NULL,false,kCGRenderingIntentDefault);
    if(!image){if(provider)CGDataProviderRelease(provider);if(rgb)CGColorSpaceRelease(rgb);return 6;}
    int result=0;for(int turn=0;turn<4&&!result;turn++)result=checkTurn(image,turn);
    CGImageRelease(image);CGDataProviderRelease(provider);CGColorSpaceRelease(rgb);
    return result;
}
