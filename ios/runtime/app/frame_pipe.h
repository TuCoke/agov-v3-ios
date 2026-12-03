#import <Foundation/Foundation.h>
#import "frame_format.h"

@interface AGFramePipe : NSObject
@property(atomic,readonly) BOOL connected;
- (instancetype)initWithWriterFD:(int)fd;
+ (void)consumeFD:(int)fd epoch:(uint64_t)epoch mapDisplay:(int (^)(int))map onDisconnect:(void (^)(void))onDisconnect;
- (void)sendTouch:(int)display action:(int)action x:(int)x y:(int)y;
// The caller serializes frames in source order.
- (void)send:(AGFrameFields)header pixels:(NSData *)pixels;
@end
