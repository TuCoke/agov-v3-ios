#import <UIKit/UIKit.h>
#import <objc/runtime.h>

// Fixture-only customization of our own host controller, never another App.
@interface AGPerfPatternView : UIView
@end
@implementation AGPerfPatternView {
    CALayer *_red,*_green,*_blue,*_top,*_bottom;
}
- (instancetype)initWithFrame:(CGRect)frame {
    if ((self=[super initWithFrame:frame])) {
        _red=[CALayer layer];_red.backgroundColor=UIColor.redColor.CGColor;[self.layer addSublayer:_red];
        _green=[CALayer layer];_green.backgroundColor=UIColor.greenColor.CGColor;[self.layer addSublayer:_green];
        _blue=[CALayer layer];_blue.backgroundColor=UIColor.blueColor.CGColor;[self.layer addSublayer:_blue];
        _top=[CALayer layer];_top.backgroundColor=UIColor.whiteColor.CGColor;[self.layer addSublayer:_top];
        _bottom=[CALayer layer];_bottom.backgroundColor=UIColor.blackColor.CGColor;[self.layer addSublayer:_bottom];
    }
    return self;
}
- (void)layoutSubviews {
    [super layoutSubviews];
    CGFloat w=self.bounds.size.width,h=self.bounds.size.height;
    [CATransaction begin];[CATransaction setDisableActions:YES];
    _red.frame=CGRectMake(0,0,w/3,h);_green.frame=CGRectMake(w/3,0,w/3,h);_blue.frame=CGRectMake(2*w/3,0,w-2*w/3,h);
    _top.frame=CGRectMake(0,0,w,8);_bottom.frame=CGRectMake(0,h-8,w,8);
    [CATransaction commit];
}
@end
static void loadPattern(id controller,SEL selector) {
    AGPerfPatternView *view=[[AGPerfPatternView alloc] initWithFrame:UIScreen.mainScreen.bounds];
    view.opaque=YES;view.userInteractionEnabled=NO;[controller setView:view];
#if !__has_feature(objc_arc)
    [view release];
#endif
}
int ag_perf_pattern_install(void) {
    // The independent overlay's default factory creates a plain controller.
    // This process is dedicated to this fixture and creates no other pages.
    Class cls=UIViewController.class;
    Method method=cls ? class_getInstanceMethod(cls,@selector(viewDidLoad)) : NULL;
    if(!method)return 0;
    method_setImplementation(method,(IMP)loadPattern);return 1;
}
int ag_perf_thermal_state(void){return (int)NSProcessInfo.processInfo.thermalState;}
