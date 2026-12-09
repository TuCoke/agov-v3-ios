#import "host.h"
#import "preview.h"
#import "_cgo_export.h"
#include <string.h>

static id<AGVirtualDisplayHost> provider;
static BOOL observingTouches;

BOOL AGInstallVirtualDisplayHost(id<AGVirtualDisplayHost> host) {
    @synchronized ([NSProcessInfo class]) {
        if (!host || (provider && provider != host)) return NO;
#if __has_feature(objc_arc)
        provider = host;
#else
        if (!provider) provider = [host retain];
#endif
        return YES;
    }
}

void BridgeVdisplaySetCallback(void) {
    @synchronized ([NSProcessInfo class]) { observingTouches = YES; }
}

void AGDeliverPreviewTouch(int displayId, int action, int x, int y) {
    @synchronized ([NSProcessInfo class]) { if (!observingTouches) return; }
    if (displayId > 0 && action >= 0 && action <= 3)
        goVdisplayTouchCallback(displayId, action, x, y);
}

char *BridgeVdisplayRequest(const char *operation, const char *parametersJSON, char **outError) {
    @autoreleasepool {
        if (outError) *outError = NULL;
        NSString *op = operation ? [NSString stringWithUTF8String:operation] : nil;
        NSString *json = parametersJSON ? [NSString stringWithUTF8String:parametersJSON] : nil;
        NSError *error = nil;
        id parameters = json ? [NSJSONSerialization JSONObjectWithData:[json dataUsingEncoding:NSUTF8StringEncoding]
                                                               options:0 error:&error] : nil;
        if (!op.length || ![parameters isKindOfClass:[NSDictionary class]]) {
            if (outError) *outError = strdup("Invalid virtual display operation or parameter object");
            return NULL;
        }
        id<AGVirtualDisplayHost> host;
        @synchronized ([NSProcessInfo class]) { host = provider; }
        if (!host) {
            if (outError) *outError = strdup("No iOS virtual display host is registered");
            return NULL;
        }
        NSDictionary *result;
        if ([op isEqualToString:@"preview"] && [host respondsToSelector:@selector(previewForDisplay:container:)]) {
            __block BOOL applied = NO;
            void (^apply)(void) = ^{
                UIView *container = nil;
                AGDisplayPreview *preview = [host previewForDisplay:[parameters[@"displayId"] intValue] container:&container];
                applied = [preview applyCommand:[parameters[@"command"] intValue]
                                              a:[parameters[@"a"] intValue] b:[parameters[@"b"] intValue]
                                           text:parameters[@"text"] inContainer:container];
            };
            if (NSThread.isMainThread) apply();
            else dispatch_sync(dispatch_get_main_queue(), apply);
            if (!applied) {
                if (outError) *outError = strdup("Cannot apply command to the requested display preview");
                return NULL;
            }
            result = @{};
        } else {
            result = [host request:op parameters:parameters error:&error];
        }
        if (!result) {
            if (outError) *outError = strdup((error.localizedDescription ?: @"Virtual display request failed").UTF8String);
            return NULL;
        }
        NSData *encoded = [NSJSONSerialization dataWithJSONObject:result options:0 error:&error];
        NSString *response = encoded ? [[NSString alloc] initWithData:encoded encoding:NSUTF8StringEncoding] : nil;
        if (!response) {
            if (outError) *outError = strdup("Cannot encode virtual display result");
            return NULL;
        }
        char *copy = strdup(response.UTF8String);
#if !__has_feature(objc_arc)
        [response release];
#endif
        return copy;
    }
}


void AGDeliverVirtualFrame(const uint8_t *rgba, int width, int height, int stride,
                           int displayId, uint64_t epoch, uint64_t sequence, int kind) {
    goVirtualDisplayFrame((void *)rgba, width, height, stride, displayId, epoch, sequence, kind);
}

int BridgeCopyLocalDisplay(int display,uint64_t generation,int w,int h,void *pixels) {
    @autoreleasepool {
        id<AGVirtualDisplayHost> host;
        @synchronized(NSProcessInfo.class) { host=provider; }
        if (![host respondsToSelector:@selector(copyDisplay:generation:width:height:into:)]) return -1;
        __block int status=-1;
        void (^render)(void)=^{ status=[host copyDisplay:display generation:generation width:w height:h into:pixels]; };
        if (NSThread.isMainThread) render(); else dispatch_sync(dispatch_get_main_queue(),render);
        return status;
    }
}

int BridgeLocalDisplayBGRAAvailable(void) {
    @synchronized(NSProcessInfo.class) {
        return [provider respondsToSelector:@selector(copyDisplayBGRA:generation:width:height:into:)] ? 1 : 0;
    }
}
int BridgeCopyLocalDisplayBGRA(int display,uint64_t generation,int w,int h,void *pixels) {
    @autoreleasepool {
        id<AGVirtualDisplayHost> host;
        @synchronized(NSProcessInfo.class) {host=provider;}
        if(![host respondsToSelector:@selector(copyDisplayBGRA:generation:width:height:into:)])return -1;
        __block int status=-1;
        void (^render)(void)=^{status=[host copyDisplayBGRA:display generation:generation width:w height:h into:pixels];};
        if(NSThread.isMainThread)render();else dispatch_sync(dispatch_get_main_queue(),render);
        return status;
    }
}
int BridgeLocalDisplayROIAvailable(void){@synchronized(NSProcessInfo.class){return [provider respondsToSelector:@selector(copyDisplayROI:generation:width:height:x:y:regionWidth:regionHeight:into:)];}}
int BridgeCopyLocalDisplayROI(int display,uint64_t generation,int w,int h,int x,int y,int rw,int rh,void *pixels){
 @autoreleasepool{
  id<AGVirtualDisplayHost> host;@synchronized(NSProcessInfo.class){host=provider;}
  if(![host respondsToSelector:@selector(copyDisplayROI:generation:width:height:x:y:regionWidth:regionHeight:into:)])return -1;
  __block int status=-1;
  void (^render)(void)=^{status=[host copyDisplayROI:display generation:generation width:w height:h x:x y:y regionWidth:rw regionHeight:rh into:pixels];};
  if(NSThread.isMainThread)render();else dispatch_sync(dispatch_get_main_queue(),render);
  return status;
 }
}
