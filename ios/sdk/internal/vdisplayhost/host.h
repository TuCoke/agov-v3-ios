#pragma once
char *BridgeVdisplayRequest(const char *operation, const char *json, char **error);
void BridgeVdisplaySetCallback(void);

#ifdef __OBJC__
#import <Foundation/Foundation.h>
@protocol AGVirtualDisplayHost <NSObject>
- (NSDictionary *)request:(NSString *)operation parameters:(NSDictionary *)parameters error:(NSError **)error;
@end
// Install once at host startup. The runtime owns the registered provider until exit.
BOOL AGInstallVirtualDisplayHost(id<AGVirtualDisplayHost> host);
void AGDeliverPreviewTouch(int displayId, int action, int x, int y);
#endif

#include <stdint.h>
// The provider supplies its connection epoch on every event, including disconnect.
void AGDeliverVirtualFrame(const uint8_t *rgba, int width, int height, int stride,
                           int displayId, uint64_t epoch, uint64_t sequence, int kind);
