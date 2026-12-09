#import <UIKit/UIKit.h>

// Owns the presentation of one external application scene.
// New external launches end the previous app process before initialization.
// Already-owned live scenes are reused by AGApplicationDisplayHost.
@interface AGFrontBoardScene : UIViewController
+ (instancetype)connectBundle:(NSString *)bundle size:(CGSize)size error:(NSError **)error;
- (NSDictionary *)sourceInfo;
- (void)abortLaunch:(NSString *)reason;
- (void)disconnect;
@end
