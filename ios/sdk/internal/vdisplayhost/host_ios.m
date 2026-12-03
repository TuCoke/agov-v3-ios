#import "host.h"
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
        NSDictionary *result = [host request:op parameters:parameters error:&error];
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
        return strdup(response.UTF8String);
    }
}


void AGDeliverVirtualFrame(const uint8_t *rgba, int width, int height, int stride,
                           int displayId, uint64_t epoch, uint64_t sequence, int kind) {
    goVirtualDisplayFrame((void *)rgba, width, height, stride, displayId, epoch, sequence, kind);
}
