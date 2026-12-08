#import "frontboard_scene.h"
#import "application_support.h"
#import <objc/message.h>
#import <Security/Security.h>
#include <dlfcn.h>
#include <mach/message.h>
#include <signal.h>
#include <errno.h>

// These declarations describe the ABI. Classes are resolved after loading the
// frameworks because they are unavailable on some supported iOS versions.
@protocol AGProcessAudit <NSObject>
- (audit_token_t)auditToken;
- (void)registerProcessForAuditToken:(audit_token_t)token;
@end

static id AGCall(id object, NSString *name) {
    SEL selector=NSSelectorFromString(name);
    if (![object respondsToSelector:selector]) return nil;
    return ((id(*)(id,SEL))objc_msgSend)(object,selector);
}
static id AGCall1(id object, NSString *name, id value) {
    SEL selector=NSSelectorFromString(name);
    if (![object respondsToSelector:selector]) return nil;
    return ((id(*)(id,SEL,id))objc_msgSend)(object,selector,value);
}
static void AGVoid(id object, NSString *name) {
    SEL selector=NSSelectorFromString(name);
    if ([object respondsToSelector:selector]) ((void(*)(id,SEL))objc_msgSend)(object,selector);
}

static id AGDisplayConfiguration(CGSize size) {
    CGFloat scale=MAX(UIScreen.mainScreen.scale,1.0);
    CGSize points=CGSizeMake(size.width/scale,size.height/scale);
    id physical=AGCall(UIScreen.mainScreen,@"displayConfiguration");
    id builder=AGCall1([NSClassFromString(@"FBSDisplayConfigurationBuilder") alloc],@"initWithConfiguration:",physical);
    SEL geometry=NSSelectorFromString(@"setPixelSize:nativeBounds:bounds:");
    SEL build=NSSelectorFromString(@"buildConfigurationWithError:");
    if (!builder || ![builder respondsToSelector:geometry] || ![builder respondsToSelector:build])
        @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Display geometry builder unavailable" userInfo:nil];
    AGVoid(builder,@"setUIKitMainLike");
    ((void(*)(id,SEL,CGSize,CGRect,CGRect))objc_msgSend)(builder,geometry,size,
        (CGRect){CGPointZero,size},(CGRect){CGPointZero,points});
    NSError *error=nil;
    id configuration=((id(*)(id,SEL,NSError **))objc_msgSend)(builder,build,&error);
    if (!configuration) @throw [NSException exceptionWithName:@"DisplayUnavailable"
        reason:error.localizedDescription ?: @"Display configuration failed" userInfo:nil];
    return configuration;
}

@interface AGFrontBoardScene ()
+ (instancetype)connectRunningBundle:(NSString *)bundle size:(CGSize)size sceneID:(NSString *)sceneID
                      configuration:(id)configuration error:(NSError **)error;
- (void)connectPendingBundle:(NSString *)bundle size:(CGSize)size attempt:(NSUInteger)attempt;
@end

@implementation AGFrontBoardScene {
    id _scene;
    id _presenter;
    id _process;
    id _transaction;
    id _configuration;
    AGApplicationSupportServer *_initializationServer;
    AGFrontBoardScene *_hostedScene;
    NSString *_failure;
    BOOL _disconnected;
    NSString *_sceneID;
    NSString *_bundle;
    int _pid;
}
- (void)connectPendingBundle:(NSString *)bundle size:(CGSize)size attempt:(NSUInteger)attempt {
    if (_disconnected || _hostedScene || _failure.length) return;
    NSError *failure=nil;
    AGFrontBoardScene *content=[AGFrontBoardScene connectRunningBundle:bundle size:size sceneID:_sceneID
        configuration:_configuration error:&failure];
    if (!content) {
        // Process-launch completion can precede RunningBoard publishing the
        // process handle. Retry only that transient case, without relaunching
        // or killing the target application or hiding a permanent ABI error.
        if ([failure.userInfo[@"retryable"] boolValue] && attempt<4) {
            __weak AGFrontBoardScene *weakSelf=self;
            NSTimeInterval delay=0.25*(1u<<attempt);
            dispatch_after(dispatch_time(DISPATCH_TIME_NOW,(int64_t)(delay*NSEC_PER_SEC)),dispatch_get_main_queue(),^{
                [weakSelf connectPendingBundle:bundle size:size attempt:attempt+1];
            });
            return;
        }
        _failure=failure.localizedDescription ?: @"Scene connection failed";
        [_initializationServer invalidate];
        NSLog(@"[FrontBoard] transaction completed, scene failed: %@",_failure);
        return;
    }
    _hostedScene=content;
    [self addChildViewController:content];
    content.view.transform=CGAffineTransformIdentity;
    content.view.frame=self.view.bounds;
    content.view.autoresizingMask=UIViewAutoresizingFlexibleWidth|UIViewAutoresizingFlexibleHeight;
    [self.view addSubview:content.view];
    [content didMoveToParentViewController:self];
    [self.view setNeedsLayout];
    [self.view layoutIfNeeded];
    NSLog(@"[FrontBoard] process transaction completed, scene connected");
}
+ (instancetype)connectBundle:(NSString *)bundle size:(CGSize)size error:(NSError **)error {
    NSAssert(NSThread.isMainThread, @"Scene presentation requires the main thread");
    AGFrontBoardScene *pending=[self new];
    pending->_bundle=[bundle copy];
    CGFloat scale=MAX(UIScreen.mainScreen.scale,1.0);
    pending.view=[[UIView alloc] initWithFrame:(CGRect){CGPointZero,CGSizeMake(size.width/scale,size.height/scale)}];
    pending.view.backgroundColor=UIColor.blackColor;
    @try {
        for (NSString *name in @[@"FrontBoardServices",@"FrontBoard",@"RunningBoardServices"]) {
            NSString *path=[NSString stringWithFormat:@"/System/Library/PrivateFrameworks/%@.framework/%@",name,name];
            if (!dlopen(path.UTF8String,RTLD_LAZY|RTLD_GLOBAL))
                @throw [NSException exceptionWithName:@"FrameworkUnavailable" reason:name userInfo:nil];
        }
        id identity=AGCall1(NSClassFromString(@"RBSProcessIdentity"),@"identityForEmbeddedApplicationIdentifier:",bundle);
        // A live process must not go through another launch transaction. This
        // preserves its PID; connecting a new scene is still distinct from
        // transferring the scene currently owned by SpringBoard.
        id predicate=AGCall1(NSClassFromString(@"RBSProcessPredicate"),@"predicateMatchingIdentity:",identity);
        Class handleClass=NSClassFromString(@"RBSProcessHandle");
        SEL lookup=NSSelectorFromString(@"handleForPredicate:error:");
        NSError *lookupError=nil;
        id handle=[handleClass respondsToSelector:lookup] ?
            ((id(*)(id,SEL,id,NSError **))objc_msgSend)(handleClass,lookup,predicate,&lookupError) : nil;
        SEL pidSelector=NSSelectorFromString(@"pid");
        int runningPID=[handle respondsToSelector:pidSelector] ?
            ((int(*)(id,SEL))objc_msgSend)(handle,pidSelector) : 0;
        if (runningPID>1) {
            NSLog(@"[FrontBoard] connecting existing process pid=%d without relaunch",runningPID);
            // If attachment fails, return the error. Do not silently retry by
            // killing/relaunching the app and losing its current page.
            return [self connectRunningBundle:bundle size:size sceneID:nil configuration:nil error:error];
        }
        pending->_sceneID=[NSString stringWithFormat:@"dev.gomaton.display.%@.%@",bundle,NSUUID.UUID.UUIDString];
        pending->_configuration=AGDisplayConfiguration(size);
        NSError *initializationError=nil;
        pending->_initializationServer=[AGApplicationSupportServer startForBundle:bundle sceneID:pending->_sceneID
            configuration:pending->_configuration error:&initializationError];
        if (!pending->_initializationServer) @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable"
            reason:initializationError.localizedDescription ?: @"Target UIKit initialization failed" userInfo:nil];
        NSDictionary *environment=@{@"APPLICATION_SUPPORT_SERVICE_MACH_NAME":pending->_initializationServer.machName};
        id manager=AGCall(NSClassFromString(@"FBProcessManager"),@"sharedInstance");
        Class transactionClass=NSClassFromString(@"FBApplicationProcessLaunchTransaction");
        SEL initialize=NSSelectorFromString(@"initWithProcessIdentity:executionContextProvider:");
        if (!identity || ![transactionClass instancesRespondToSelector:initialize])
            @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Process launch transaction unavailable" userInfo:nil];
        id (^provider)(void)=^id {
            id context=[NSClassFromString(@"FBMutableProcessExecutionContext") new];
            [context setValue:identity forKey:@"identity"];
            [context setValue:environment forKey:@"environment"];
            [context setValue:@4 forKey:@"launchIntent"];
            return AGCall1(manager,@"launchProcessWithContext:",context);
        };
        pending->_transaction=((id(*)(id,SEL,id,id))objc_msgSend)([transactionClass alloc],initialize,identity,provider);
        __weak AGFrontBoardScene *weakPending=pending;
        void (^complete)(void)=^{
            dispatch_async(dispatch_get_main_queue(),^{
                AGFrontBoardScene *owner=weakPending;
                if (!owner || owner->_disconnected) return;
                [owner connectPendingBundle:bundle size:size attempt:0];
            });
        };
        SEL completion=NSSelectorFromString(@"setCompletionBlock:");
        if (![pending->_transaction respondsToSelector:completion] ||
            ![pending->_transaction respondsToSelector:NSSelectorFromString(@"begin")])
            @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Process transaction callbacks unavailable" userInfo:nil];
        ((void(*)(id,SEL,id))objc_msgSend)(pending->_transaction,completion,complete);
        AGVoid(pending->_transaction,@"begin");
        // Match the host's bounded launch transaction model. A transaction
        // that never calls completion must not remain "pending" forever.
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW,10*NSEC_PER_SEC),dispatch_get_main_queue(),^{
            AGFrontBoardScene *owner=weakPending;
            if (!owner || owner->_disconnected || owner->_hostedScene || owner->_failure.length) return;
            owner->_failure=@"Application process launch transaction timed out; target was not restarted";
            [owner->_initializationServer invalidate];
            @try { AGVoid(owner->_transaction,@"cancel"); }
            @catch (NSException *exception) { NSLog(@"[FrontBoard] launch cancellation failed: %@",exception.reason); }
            NSLog(@"[FrontBoard] %@",owner->_failure);
        });
        return pending;
    } @catch (NSException *exception) {
        [pending disconnect];
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.frontboard" code:2 userInfo:@{
            NSLocalizedDescriptionKey:exception.reason ?: exception.name}];
        return nil;
    }
}
+ (instancetype)connectRunningBundle:(NSString *)bundle size:(CGSize)size sceneID:(NSString *)sceneID
                      configuration:(id)configuration error:(NSError **)error {
    NSAssert(NSThread.isMainThread, @"Scene presentation requires the main thread");
    AGFrontBoardScene *controller=[self new];
    @try {
        for (NSString *name in @[@"FrontBoardServices",@"FrontBoard",@"RunningBoardServices"]) {
            NSString *path=[NSString stringWithFormat:@"/System/Library/PrivateFrameworks/%@.framework/%@",name,name];
            if (!dlopen(path.UTF8String,RTLD_LAZY|RTLD_GLOBAL))
                @throw [NSException exceptionWithName:@"FrameworkUnavailable" reason:name userInfo:nil];
        }
        id identity=AGCall1(NSClassFromString(@"RBSProcessIdentity"),@"identityForEmbeddedApplicationIdentifier:",bundle);
        id predicate=AGCall1(NSClassFromString(@"RBSProcessPredicate"),@"predicateMatchingIdentity:",identity);
        Class handleClass=NSClassFromString(@"RBSProcessHandle");
        SEL lookup=NSSelectorFromString(@"handleForPredicate:error:");
        NSError *lookupError=nil;
        id handle=[handleClass respondsToSelector:lookup] ?
            ((id(*)(id,SEL,id,NSError **))objc_msgSend)(handleClass,lookup,predicate,&lookupError) : nil;
        if (!handle) @throw [NSException exceptionWithName:@"ProcessUnavailable"
            reason:lookupError.localizedDescription ?: @"Target must already be running" userInfo:nil];
        controller->_bundle=[bundle copy];
        SEL pidSelector=NSSelectorFromString(@"pid");
        if ([handle respondsToSelector:pidSelector])
            controller->_pid=((int(*)(id,SEL))objc_msgSend)(handle,pidSelector);
        id manager=AGCall(NSClassFromString(@"FBProcessManager"),@"sharedInstance");
        if (![handle respondsToSelector:@selector(auditToken)] ||
            ![manager respondsToSelector:@selector(registerProcessForAuditToken:)])
            @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Process registration API unavailable" userInfo:nil];
        [(id<AGProcessAudit>)manager registerProcessForAuditToken:[(id<AGProcessAudit>)handle auditToken]];
        // Each host display needs its own scene and display geometry.
        controller->_sceneID=sceneID ?: [NSString stringWithFormat:@"dev.gomaton.display.%@.%@",bundle,NSUUID.UUID.UUIDString];
        CGFloat scale=MAX(UIScreen.mainScreen.scale,1.0);
        CGSize points=CGSizeMake(size.width/scale,size.height/scale);
        if (!configuration) configuration=AGDisplayConfiguration(size);
        id definition=AGCall(NSClassFromString(@"FBSMutableSceneDefinition"),@"definition");
        [definition setValue:AGCall1(NSClassFromString(@"FBSSceneIdentity"),@"identityForIdentifier:",controller->_sceneID) forKey:@"identity"];
        [definition setValue:AGCall1(NSClassFromString(@"FBSSceneClientIdentity"),@"identityForProcessIdentity:",AGCall(handle,@"identity")) forKey:@"clientIdentity"];
        id specification=AGCall(NSClassFromString(@"UIApplicationSceneSpecification"),@"specification");
        [definition setValue:specification forKey:@"specification"];
        id parameters=AGCall1(NSClassFromString(@"FBSMutableSceneParameters"),@"parametersForSpecification:",specification);
        id settings=[NSClassFromString(@"UIMutableApplicationSceneSettings") new];
        [settings setValue:@YES forKey:@"foreground"];
        [settings setValue:configuration forKey:@"displayConfiguration"];
        [settings setValue:[NSValue valueWithCGRect:(CGRect){CGPointZero,points}] forKey:@"frame"];
        [settings setValue:@(UIInterfaceOrientationPortrait) forKey:@"interfaceOrientation"];
        [settings setValue:@1 forKey:@"level"];
        if ([settings respondsToSelector:NSSelectorFromString(@"setCanShowAlerts:")])
            [settings setValue:@YES forKey:@"canShowAlerts"];
        if ([settings respondsToSelector:NSSelectorFromString(@"setStatusBarDisabled:")])
            [settings setValue:@YES forKey:@"statusBarDisabled"];
        [settings setValue:controller->_sceneID forKey:@"persistenceIdentifier"];
        [parameters setValue:settings forKey:@"settings"];
        id client=[NSClassFromString(@"UIMutableApplicationSceneClientSettings") new];
        [client setValue:@(UIInterfaceOrientationPortrait) forKey:@"interfaceOrientation"];
        id request=[NSClassFromString(@"FBSMutableDisplayConfigurationRequest") new];
        SEL nativePixels=NSSelectorFromString(@"setNativePixelSize:");
        if (!request || ![request respondsToSelector:nativePixels])
            @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Client pixel-size request unavailable" userInfo:nil];
        ((void(*)(id,SEL,CGSize))objc_msgSend)(request,nativePixels,size);
        [client setValue:request forKey:@"displayConfigurationRequest"];
        [parameters setValue:client forKey:@"clientSettings"];
        id scenes=AGCall(NSClassFromString(@"FBSceneManager"),@"sharedInstance");
        SEL create=NSSelectorFromString(@"createSceneWithDefinition:initialParameters:");
        if (!definition || !parameters || ![scenes respondsToSelector:create])
            @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Scene creation API unavailable" userInfo:nil];
        controller->_scene=AGCall1(scenes,@"sceneWithIdentifier:",controller->_sceneID);
        if (!controller->_scene)
            controller->_scene=((id(*)(id,SEL,id,id))objc_msgSend)(scenes,create,definition,parameters);
        if (!controller->_scene)
            @throw [NSException exceptionWithName:@"SceneUnavailable" reason:@"Scene creation returned no scene" userInfo:nil];
        // Geometry belongs in the initial transaction. Do not race the client's
        // scene-create reply with a second settings transaction.
        id presentation=AGCall(controller->_scene,@"uiPresentationManager");
        controller->_presenter=AGCall1(presentation,@"createPresenterWithIdentifier:",[NSString stringWithFormat:@"dev.gomaton.preview.%@",NSUUID.UUID.UUIDString]);
        // The native reference activates first, then obtains the remote view.
        AGVoid(controller->_presenter,@"activate");
        UIView *view=AGCall(controller->_presenter,@"presentationView");
        if (![view isKindOfClass:UIView.class])
            @throw [NSException exceptionWithName:@"PresentationUnavailable" reason:@"No external scene presentation view" userInfo:nil];
        controller.view=view;
        // Some system versions return an unlaid-out presentation view. It
        // needs source geometry before it is attached to the preview hierarchy.
        if (CGRectIsEmpty(view.bounds)) view.frame=(CGRect){CGPointZero,points};
        NSLog(@"[FrontBoard] presentation bounds=%@ layer=%@",NSStringFromCGRect(view.bounds),NSStringFromCGRect(view.layer.bounds));
        for (CALayer *child in view.layer.sublayers)
            NSLog(@"[FrontBoard] layer %@ bounds=%@ frame=%@",NSStringFromClass(child.class),NSStringFromCGRect(child.bounds),NSStringFromCGRect(child.frame));
        return controller;
    } @catch (NSException *exception) {
        [controller disconnect];
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.frontboard" code:1 userInfo:@{
            NSLocalizedDescriptionKey:exception.reason ?: exception.name,
            @"retryable":@([exception.name isEqualToString:@"ProcessUnavailable"])}];
        return nil;
    }
}
- (void)viewDidLayoutSubviews {
    [super viewDidLayoutSubviews];
    if (_hostedScene) {
        _hostedScene.view.frame=self.view.bounds;
        [_hostedScene.view setNeedsLayout];
    }
}
// A presentation object can exist before the remote process has supplied a
// render context. Expose that distinction instead of declaring a frame ready.
static uint32_t AGRemoteContext(CALayer *layer) {
    if ([layer isKindOfClass:NSClassFromString(@"CALayerHost")]) {
        SEL get=NSSelectorFromString(@"contextId");
        if ([layer respondsToSelector:get]) {
            uint32_t context=((uint32_t(*)(id,SEL))objc_msgSend)(layer,get);
            if (context) return context;
        }
    }
    for (CALayer *child in layer.sublayers) {
        uint32_t context=AGRemoteContext(child);
        if (context) return context;
    }
    return 0;
}
- (NSDictionary *)sourceInfo {
    if (_failure.length) return @{@"bundleId":_bundle ?: @"",@"contextSource":@"frontboard",
        @"contextId":@0,@"pending":@NO,@"error":_failure};
    if (_hostedScene) {
        NSMutableDictionary *source=[[_hostedScene sourceInfo] mutableCopy];
        if (_initializationServer) source[@"initialization"]=[_initializationServer diagnostics];
        return source;
    }
    if (_transaction) return @{@"bundleId":_bundle ?: @"", @"contextId":@0,
        @"contextAvailable":@NO, @"pending":_failure.length ? @NO : @YES,
        @"error":_failure ?: @"", @"contextSource":@"frontboard"};
    if (_pid>1 && kill(_pid,0)<0 && errno==ESRCH) {
        return @{@"sceneId":_sceneID ?: @"",@"bundleId":_bundle ?: @"",@"pid":@(_pid),
            @"contextSource":@"frontboard",@"contextId":@0,@"pending":@NO,
            @"error":@"Target process exited before a live scene was available"};
    }
    uint32_t context=_presenter ? AGRemoteContext(self.view.layer) : 0;
    return @{@"sceneId":_sceneID ?: @"", @"bundleId":_bundle ?: @"",
             @"pid":@(_pid), @"contextId":@(context), @"contextAvailable":context ? @YES : @NO,
             @"presentationWidth":@(self.view.bounds.size.width),
             @"presentationHeight":@(self.view.bounds.size.height),
             @"presentationAttached":self.view.window ? @YES : @NO,
             @"contextSource":@"frontboard"};
}
- (void)abortLaunch:(NSString *)reason {
    _failure=reason.length ? [reason copy] : @"External scene launch cancelled";
    [self disconnect];
}
- (void)disconnect {
    if (_disconnected) return;
    _disconnected=YES;
    [_initializationServer invalidate];
    _initializationServer=nil;
    [_hostedScene disconnect];
    [_hostedScene.view removeFromSuperview];
    [_hostedScene removeFromParentViewController];
    _hostedScene=nil;
    @try {
        AGVoid(_transaction,@"cancel");
        _transaction=nil;
        AGVoid(_presenter,@"deactivate");
        AGVoid(_presenter,@"invalidate");
    } @catch (NSException *exception) {
        NSLog(@"FrontBoard presenter cleanup: %@",exception.reason);
    }
    _presenter=nil;
    // Release only this host's scene. Keep the application's original scene
    // and process alive.
    if (_scene) {
        id manager=AGCall(NSClassFromString(@"FBSceneManager"),@"sharedInstance");
        SEL destroy=NSSelectorFromString(@"destroyScene:withTransitionContext:");
        @try {
            if ([manager respondsToSelector:destroy])
                ((void(*)(id,SEL,id,id))objc_msgSend)(manager,destroy,_sceneID,nil);
        } @catch (NSException *exception) {
            NSLog(@"FrontBoard owned-scene cleanup: %@",exception.reason);
        }
    }
    _scene=nil;
    _process=nil;
}
@end
