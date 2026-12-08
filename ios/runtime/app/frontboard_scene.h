#import <UIKit/UIKit.h>

// Owns the presentation of one external application scene.
@interface AGFrontBoardScene : UIViewController
+ (instancetype)connectBundle:(NSString *)bundle size:(CGSize)size error:(NSError **)error;
- (NSDictionary *)sourceInfo;
- (void)abortLaunch:(NSString *)reason;
- (void)disconnect;
@end
