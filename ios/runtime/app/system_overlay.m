#import "system_overlay.h"
#import <objc/message.h>
#include <dlfcn.h>

// Window hosting design: TrollSpeed, Copyright (c) 2023 Lessica, MIT.
// See third_party/trollspeed/LICENSE. Never creates or rebinds a UIKit scene.
@interface AGSystemOverlayWindow : UIWindow
@property(nonatomic) BOOL registered;
@end
@implementation AGSystemOverlayWindow
+ (BOOL)_isSystemWindow { return YES; }
- (BOOL)_isWindowServerHostingManaged { return NO; }
- (BOOL)_usesWindowServerHitTesting { return YES; }
- (BOOL)agovPreviewInputReady { return self.registered && !self.hidden; }
- (UIView *)hitTest:(CGPoint)point withEvent:(UIEvent *)event {
    UIView *hit=[super hitTest:point withEvent:event];
    return hit==self || hit==self.rootViewController.view ? nil : hit;
}
@end

@interface AGSystemOverlay ()
@property(nonatomic,strong) UIViewController *controller;
@property(nonatomic,strong) id hostingController;
@property(nonatomic,strong) AGSystemOverlayWindow *window;
@end
@implementation AGSystemOverlay
- (instancetype)init {
    if ((self=[super init])) {
        _controller=[UIViewController new];
        _controller.view=[[UIView alloc] initWithFrame:UIScreen.mainScreen.bounds];
        _controller.view.backgroundColor=UIColor.clearColor;
        _controller.view.opaque=NO;
        _controller.view.autoresizingMask=UIViewAutoresizingFlexibleWidth|UIViewAutoresizingFlexibleHeight;
    }
    return self;
}
- (UIView *)container { return self.controller.view; }
- (BOOL)start:(NSError **)error {
    if (self.window.registered) return YES;
    @try {
        dlopen("/System/Library/PrivateFrameworks/SpringBoardServices.framework/SpringBoardServices",RTLD_NOW|RTLD_GLOBAL);
        Class cls=NSClassFromString(@"SBSAccessibilityWindowHostingController");
        SEL registerWindow=NSSelectorFromString(@"registerWindowWithContextID:atLevel:");
        id hosting=[cls new];
        if (![hosting respondsToSelector:registerWindow])
            @throw [NSException exceptionWithName:@"OverlayUnavailable" reason:@"Accessibility window hosting is unavailable" userInfo:nil];
        AGSystemOverlayWindow *window=[[AGSystemOverlayWindow alloc] initWithFrame:UIScreen.mainScreen.bounds];
        window.backgroundColor=UIColor.clearColor;
        window.opaque=NO;
        window.windowLevel=10000010;
        window.rootViewController=self.controller;
        window.hidden=NO;
        // A standalone UIKit plugin has no application scene/key window.
        // Make only its independent window key; never steal the app UI's key.
        if (getenv("AGOV_OVERLAY_HOST")) [window makeKeyAndVisible];
        SEL contextSelector=NSSelectorFromString(@"_contextId");
        uint32_t context=[window respondsToSelector:contextSelector] ?
            ((uint32_t(*)(id,SEL))objc_msgSend)(window,contextSelector) : 0;
        if (!context) {
            window.hidden=YES;
            @throw [NSException exceptionWithName:@"OverlayUnavailable" reason:@"Overlay render context is unavailable" userInfo:nil];
        }
        ((void(*)(id,SEL,uint32_t,double))objc_msgSend)(hosting,registerWindow,context,(double)window.windowLevel);
        window.registered=YES;
        self.hostingController=hosting;
        self.window=window;
        NSLog(@"[system-overlay] independent window registered context=%u; main scene unchanged",context);
        return YES;
    } @catch (NSException *exception) {
        [self stop];
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.overlay" code:1
            userInfo:@{NSLocalizedDescriptionKey:exception.reason ?: exception.name}];
        return NO;
    }
}
- (void)stop {
    self.window.registered=NO;
    self.window.hidden=YES;
    SEL unregister=NSSelectorFromString(@"unregisterWindowWithContextID:");
    SEL contextSelector=NSSelectorFromString(@"_contextId");
    if ([self.hostingController respondsToSelector:unregister] && [self.window respondsToSelector:contextSelector]) {
        uint32_t context=((uint32_t(*)(id,SEL))objc_msgSend)(self.window,contextSelector);
        ((void(*)(id,SEL,uint32_t))objc_msgSend)(self.hostingController,unregister,context);
    }
    self.window=nil;
    self.hostingController=nil;
}
- (void)dealloc { [self stop]; }
@end
