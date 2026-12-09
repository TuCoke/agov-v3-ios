#pragma once
#include <stdint.h>
int BridgeCopyLocalDisplay(int display,uint64_t generation,int width,int height,void *pixels);
int BridgeLocalDisplayBGRAAvailable(void);
int BridgeLocalDisplayROIAvailable(void);
int BridgeCopyLocalDisplayROI(int display,uint64_t generation,int width,int height,int x,int y,int rw,int rh,void *pixels);
int BridgeCopyLocalDisplayBGRA(int display,uint64_t generation,int width,int height,void *pixels);
char *BridgeVdisplayRequest(const char *operation, const char *json, char **error);
void BridgeVdisplaySetCallback(void);

#ifdef __OBJC__
#import <Foundation/Foundation.h>
@class UIView, AGDisplayPreview;
@protocol AGVirtualDisplayHost <NSObject>
- (NSDictionary *)request:(NSString *)operation parameters:(NSDictionary *)parameters error:(NSError **)error;
@optional
- (int)copyDisplay:(int)display generation:(uint64_t)generation width:(int)w height:(int)h into:(void *)pixels;
- (int)copyDisplayBGRA:(int)display generation:(uint64_t)generation width:(int)w height:(int)h into:(void *)pixels;
- (int)copyDisplayROI:(int)display generation:(uint64_t)generation width:(int)w height:(int)h x:(int)x y:(int)y regionWidth:(int)rw regionHeight:(int)rh into:(void *)pixels;
// Called on the main thread. The host owns one preview for each live display.
- (AGDisplayPreview *)previewForDisplay:(int)displayId container:(UIView **)container;
@end
// Install once at host startup. The runtime owns the registered provider until exit.
BOOL AGInstallVirtualDisplayHost(id<AGVirtualDisplayHost> host);
void AGDeliverPreviewTouch(int displayId, int action, int x, int y);
#endif

#include <stdint.h>
// The provider supplies its connection epoch on every event, including disconnect.
void AGDeliverVirtualFrame(const uint8_t *rgba, int width, int height, int stride,
                           int displayId, uint64_t epoch, uint64_t sequence, int kind);
