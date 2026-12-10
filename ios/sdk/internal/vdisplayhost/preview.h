#import <UIKit/UIKit.h>

// Main-thread object owned by the native host for the lifetime of one display.
// Source dimensions and touch events use pixels; UIKit lays out in points.
@interface AGDisplayPreview : UIView
@property(nonatomic,copy) void (^scriptCancelHandler)(void);
@property(nonatomic,copy) void (^touchHandler)(int display,int action,int x,int y);
@property(nonatomic,copy) void (^keyboardHandler)(int display);
- (instancetype)initWithDisplayId:(int)displayId sourcePixels:(CGSize)pixels;
- (BOOL)applyCommand:(int)command a:(int)a b:(int)b text:(NSString *)text inContainer:(UIView *)container;
// Supply frames from the source scene, in display orientation, on the main thread.
- (BOOL)normalizedScreenPoint:(CGPoint)source result:(CGPoint *)result;
- (void)setHostedView:(UIView *)view;
- (void)setApplicationName:(NSString *)name icon:(UIImage *)icon;
- (void)presentImage:(CGImageRef)frame;
- (void)presentThumbnail:(UIImage *)image;
- (void)hidePreview;
- (BOOL)wantsFrame;
@end
