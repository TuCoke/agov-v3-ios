#import <UIKit/UIKit.h>

@interface AGSystemOverlay : NSObject
@property(nonatomic,readonly) UIView *container;
- (BOOL)start:(NSError **)error;
- (void)stop;
@end
