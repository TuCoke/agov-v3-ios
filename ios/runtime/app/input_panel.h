#import <UIKit/UIKit.h>

#ifdef __cplusplus
extern "C" {
#endif

// Transparent hit-test input panel backed by CAFilter("colorMatrix") with
// zero output alpha so touches are routed without visible pixels.
@interface AGInputPanel : UIView
- (instancetype)initWithFrame:(CGRect)frame;
- (void)installTransparentColorMatrixFilter;
@end

// Global 10-finger touch state machine with UP-failure circuit breaker.
BOOL AGInputPanelTouchDown(NSInteger finger, CGFloat x, CGFloat y);
BOOL AGInputPanelTouchMove(NSInteger finger, CGFloat x, CGFloat y);
BOOL AGInputPanelTouchUp(NSInteger finger);
void AGInputPanelResetAllContacts(void);

#ifdef __cplusplus
}
#endif
