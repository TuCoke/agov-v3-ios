#import "frontboard_scene.h"
#import "application_support.h"
#import <objc/message.h>
#import <Security/Security.h>
#include <dlfcn.h>
#include <mach/message.h>
#include <signal.h>
#include <errno.h>
#include <unistd.h>
#include <string.h>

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

static uint32_t AGRemoteContext(CALayer *layer);

@interface AGFrontBoardScene ()
+ (id)findExistingSceneForBundle:(NSString *)bundle pid:(int)pid;
+ (instancetype)adoptExistingSceneForBundle:(NSString *)bundle handle:(id)handle pid:(int)pid size:(CGSize)size;
+ (instancetype)connectRunningBundle:(NSString *)bundle size:(CGSize)size sceneID:(NSString *)sceneID
                      configuration:(id)configuration error:(NSError **)error;
- (void)connectPendingBundle:(NSString *)bundle size:(CGSize)size attempt:(NSUInteger)attempt;
- (void)waitForPreviousProcess:(id)identity size:(CGSize)size;
- (void)beginColdLaunch:(id)identity size:(CGSize)size;
- (void)failLaunch:(NSString *)reason;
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
    int _previousPID;
    BOOL _targetRestarted;
    BOOL _adoptedExistingScene;
    id _savedOriginalSettings;
    NSString *_launchPhase;
    CFTimeInterval _exitDeadline;
    NSUInteger _providerCalls;
    int _providerPID;
}
- (void)failLaunch:(NSString *)reason {
    if (_disconnected || _failure.length) return;
    NSString *phase=_launchPhase ?: @"unknown";
    _failure=[NSString stringWithFormat:@"Cold launch failed during %@: %@",phase,reason];
    _launchPhase=@"failed";
    NSLog(@"[FrontBoard] %@ (bundle=%@ previousPID=%d restarted=%d)",_failure,_bundle,_previousPID,_targetRestarted);
    [self disconnect];
}
- (void)waitForPreviousProcess:(id)identity size:(CGSize)size {
    if (_disconnected || _failure.length) return;
    BOOL exited=_previousPID<=1;
    if (!exited) {
        int result=kill(_previousPID,0);
        int code=errno;
        exited=result<0 && code==ESRCH;
        if (result<0 && code!=ESRCH && code!=EPERM) {
            [self failLaunch:[NSString stringWithFormat:@"Cannot check old PID %d: %s",_previousPID,strerror(code)]];
            return;
        }
    }
    if (exited) { [self beginColdLaunch:identity size:size]; return; }
    if (CACurrentMediaTime()>=_exitDeadline) {
        [self failLaunch:[NSString stringWithFormat:@"Old PID %d did not exit within 3 seconds",_previousPID]];
        return;
    }
    __weak AGFrontBoardScene *weakSelf=self;
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW,50*NSEC_PER_MSEC),dispatch_get_main_queue(),^{
        [weakSelf waitForPreviousProcess:identity size:size];
    });
}
- (void)beginColdLaunch:(id)identity size:(CGSize)size {
    if (_disconnected || _failure.length) return;
    @try {
        _launchPhase=@"initializing";
        NSError *initializationError=nil;
        _initializationServer=[AGApplicationSupportServer startForBundle:_bundle sceneID:_sceneID
            configuration:_configuration error:&initializationError];
        if (!_initializationServer) @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable"
            reason:initializationError.localizedDescription ?: @"Target UIKit initialization failed" userInfo:nil];
        NSDictionary *environment=@{@"APPLICATION_SUPPORT_SERVICE_MACH_NAME":_initializationServer.machName};
        id manager=AGCall(NSClassFromString(@"FBProcessManager"),@"sharedInstance");
        __weak AGFrontBoardScene *weakSelf=self;
        id (^provider)(void)=^id {
            AGFrontBoardScene *owner=weakSelf;
            if (!owner || owner->_disconnected || owner->_failure.length) return nil;
            @try {
                @synchronized(owner) {owner->_providerCalls++;}
                id context=[NSClassFromString(@"FBMutableProcessExecutionContext") new];
                SEL setIdentity=NSSelectorFromString(@"setIdentity:");
                SEL setEnvironment=NSSelectorFromString(@"setEnvironment:");
                SEL setIntent=NSSelectorFromString(@"setLaunchIntent:");
                if (![context respondsToSelector:setIdentity] || ![context respondsToSelector:setEnvironment] ||
                    ![context respondsToSelector:setIntent])
                    @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Execution context launch setters unavailable" userInfo:nil];
                ((void(*)(id,SEL,id))objc_msgSend)(context,setIdentity,identity);
                ((void(*)(id,SEL,id))objc_msgSend)(context,setEnvironment,environment);
                ((void(*)(id,SEL,NSInteger))objc_msgSend)(context,setIntent,4);
                NSDictionary *received=[context valueForKey:@"environment"];
                if (![received isKindOfClass:NSDictionary.class] ||
                    ![received[@"APPLICATION_SUPPORT_SERVICE_MACH_NAME"] isEqual:owner->_initializationServer.machName])
                    @throw [NSException exceptionWithName:@"EnvironmentUnavailable" reason:@"Execution context did not retain the UIKit initialization endpoint" userInfo:nil];
                if (owner->_disconnected) return nil;
                id process=AGCall1(manager,@"launchProcessWithContext:",context);
                if (!process) @throw [NSException exceptionWithName:@"LaunchUnavailable" reason:@"Process manager returned no target process" userInfo:nil];
                SEL pid=NSSelectorFromString(@"pid");
                int launchedPID=[process respondsToSelector:pid] ? ((int(*)(id,SEL))objc_msgSend)(process,pid) : 0;
                @synchronized(owner) {owner->_providerPID=launchedPID;}
                NSLog(@"[FrontBoard] execution provider applied initialization environment bundle=%@ returnedPID=%d",owner->_bundle,launchedPID);
                return process;
            } @catch (NSException *exception) {
                NSString *reason=[NSString stringWithFormat:@"Process execution provider: %@",exception.reason ?: exception.name];
                dispatch_async(dispatch_get_main_queue(),^{[weakSelf failLaunch:reason];});
                return nil;
            }
        };
        SEL initialize=NSSelectorFromString(@"initWithProcessIdentity:executionContextProvider:");
        _transaction=((id(*)(id,SEL,id,id))objc_msgSend)([NSClassFromString(@"FBApplicationProcessLaunchTransaction") alloc],initialize,identity,provider);
        if (!_transaction) @throw [NSException exceptionWithName:@"LaunchUnavailable" reason:@"Process transaction allocation failed" userInfo:nil];
        void (^complete)(void)=^{
            dispatch_async(dispatch_get_main_queue(),^{
                AGFrontBoardScene *owner=weakSelf;
                if (!owner || owner->_disconnected || owner->_hostedScene || owner->_failure.length) return;
                owner->_launchPhase=@"connecting-scene";
                [owner connectPendingBundle:owner->_bundle size:size attempt:0];
            });
        };
        SEL completion=NSSelectorFromString(@"setCompletionBlock:");
        if (![_transaction respondsToSelector:completion] || ![_transaction respondsToSelector:NSSelectorFromString(@"begin")])
            @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Process transaction callbacks unavailable" userInfo:nil];
        ((void(*)(id,SEL,id))objc_msgSend)(_transaction,completion,complete);
        _launchPhase=@"launching-process";
        AGVoid(_transaction,@"begin");
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW,15*NSEC_PER_SEC),dispatch_get_main_queue(),^{
            AGFrontBoardScene *owner=weakSelf;
            if (!owner || owner->_disconnected || owner->_failure.length) return;
            NSDictionary *source=[owner->_hostedScene sourceInfo];
            if ([source[@"contextId"] unsignedIntValue]) {owner->_launchPhase=@"ready";return;}
            NSDictionary *initialization=[owner->_initializationServer diagnostics];
            NSUInteger calls=0;int providerPID=0;
            @synchronized(owner) {calls=owner->_providerCalls;providerPID=owner->_providerPID;}
            NSString *reason=[NSString stringWithFormat:@"No target render context within 15 seconds; providerCalls=%lu providerPID=%d initialization=%@",
                (unsigned long)calls,providerPID,initialization ?: @{}];
            [owner failLaunch:reason];
        });
        NSLog(@"[FrontBoard] cold launch transaction started bundle=%@ previousPID=%d",_bundle,_previousPID);
    } @catch (NSException *exception) {
        [self failLaunch:exception.reason ?: exception.name];
    }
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
        [self failLaunch:failure.localizedDescription ?: @"Scene connection failed"];
        return;
    }
    if ((_previousPID>1 && content->_pid==_previousPID) ||
        (_initializationServer.clientPID>1 && content->_pid!=_initializationServer.clientPID)) {
        [content disconnect];
        [self failLaunch:@"RunningBoard returned a process different from this cold launch initialization client"];
        return;
    }
    _hostedScene=content;
    _launchPhase=@"waiting-render-context";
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
        pending->_launchPhase=@"preflight";
        id identity=AGCall1(NSClassFromString(@"RBSProcessIdentity"),@"identityForEmbeddedApplicationIdentifier:",bundle);
        id manager=AGCall(NSClassFromString(@"FBProcessManager"),@"sharedInstance");
        Class transactionClass=NSClassFromString(@"FBApplicationProcessLaunchTransaction");
        SEL initialize=NSSelectorFromString(@"initWithProcessIdentity:executionContextProvider:");
        SEL completion=NSSelectorFromString(@"setCompletionBlock:");
        Class handleClass=NSClassFromString(@"RBSProcessHandle");
        SEL lookup=NSSelectorFromString(@"handleForPredicate:error:");
        // Check our launch ABI and display geometry before ending any target.
        if (!identity || ![handleClass respondsToSelector:lookup] ||
            ![transactionClass instancesRespondToSelector:initialize] ||
            ![transactionClass instancesRespondToSelector:completion] ||
            ![transactionClass instancesRespondToSelector:NSSelectorFromString(@"begin")] ||
            ![manager respondsToSelector:NSSelectorFromString(@"launchProcessWithContext:")])
            @throw [NSException exceptionWithName:@"ABIUnavailable" reason:@"Cold launch process APIs unavailable" userInfo:nil];
        pending->_sceneID=[NSString stringWithFormat:@"dev.gomaton.display.%@.%@",bundle,NSUUID.UUID.UUIDString];
        pending->_configuration=AGDisplayConfiguration(size);
        id predicate=AGCall1(NSClassFromString(@"RBSProcessPredicate"),@"predicateMatchingIdentity:",identity);
        if (!predicate) @throw [NSException exceptionWithName:@"IdentityUnavailable" reason:@"Target process predicate unavailable" userInfo:nil];
        NSError *lookupError=nil;
        id handle=((id(*)(id,SEL,id,NSError **))objc_msgSend)(handleClass,lookup,predicate,&lookupError);
        SEL pidSelector=NSSelectorFromString(@"pid");
        pending->_previousPID=[handle respondsToSelector:pidSelector] ?
            ((int(*)(id,SEL))objc_msgSend)(handle,pidSelector) : 0;
        if (pending->_previousPID==1 || pending->_previousPID==getpid())
            @throw [NSException exceptionWithName:@"InvalidTarget" reason:@"Refusing to restart PID 1 or this host" userInfo:nil];
        const char *adoptEnv=getenv("AGOV_IOS_ADOPT_SCENE");
        BOOL allowAdopt=(!adoptEnv || strcmp(adoptEnv,"0")!=0);
        if (allowAdopt && pending->_previousPID>1) {
            AGFrontBoardScene *adopted=[self adoptExistingSceneForBundle:bundle handle:handle pid:pending->_previousPID size:size];
            if (adopted) {
                NSLog(@"[FrontBoard] adopted existing live scene without restart bundle=%@ pid=%d scene=%@",bundle,pending->_previousPID,adopted->_sceneID);
                return adopted;
            }
        }
        pending->_launchPhase=@"waiting-process-exit";
        if (pending->_previousPID>1) {
            NSLog(@"[FrontBoard] cold launch: ending previous target bundle=%@ pid=%d",bundle,pending->_previousPID);
            int result=kill(pending->_previousPID,SIGKILL);
            int code=errno;
            if (result<0 && code!=ESRCH)
                @throw [NSException exceptionWithName:@"ProcessStopFailed"
                    reason:[NSString stringWithFormat:@"Cannot stop old PID %d: %s",pending->_previousPID,strerror(code)] userInfo:nil];
            pending->_targetRestarted=result==0;
        }
        pending->_exitDeadline=CACurrentMediaTime()+3.0;
        // No sleeping on UIKit's thread. Disconnect invalidates every weak callback.
        __weak AGFrontBoardScene *weakPending=pending;
        dispatch_async(dispatch_get_main_queue(),^{[weakPending waitForPreviousProcess:identity size:size];});
        return pending;
    } @catch (NSException *exception) {
        NSString *reason=[NSString stringWithFormat:@"Cold launch failed during %@: %@",
            pending->_launchPhase ?: @"preflight",exception.reason ?: exception.name];
        [pending disconnect];
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.frontboard" code:2 userInfo:@{
            NSLocalizedDescriptionKey:reason}];
        return nil;
    }
}
+ (id)findExistingSceneForBundle:(NSString *)bundle pid:(int)pid {
    id manager=AGCall(NSClassFromString(@"FBSceneManager"),@"sharedInstance");
    if (!manager) return nil;
    id scenes=AGCall(manager,@"scenes");
    if (![scenes isKindOfClass:NSSet.class] && ![scenes isKindOfClass:NSArray.class]) {
        scenes=AGCall(manager,@"allScenes");
    }
    if (![scenes isKindOfClass:NSSet.class] && ![scenes isKindOfClass:NSArray.class]) return nil;
    SEL pidSel=NSSelectorFromString(@"pid");
    SEL validSel=NSSelectorFromString(@"isValid");
    for (id scene in scenes) {
        if ([scene respondsToSelector:validSel] && !((BOOL(*)(id,SEL))objc_msgSend)(scene,validSel)) continue;
        NSString *sid=AGCall(scene,@"identifier");
        if (![sid isKindOfClass:NSString.class] || !sid.length) continue;
        // Skip scenes already created by our own virtual display host.
        if ([sid hasPrefix:@"dev.gomaton.display."]) continue;
        id clientProcess=AGCall(scene,@"clientProcess");
        int scenePID=(clientProcess && [clientProcess respondsToSelector:pidSel]) ?
            ((int(*)(id,SEL))objc_msgSend)(clientProcess,pidSel) : 0;
        BOOL matched=(scenePID==pid && pid>1);
        if (!matched && bundle.length) {
            NSString *procBundle=AGCall(clientProcess,@"bundleIdentifier");
            if ([procBundle isKindOfClass:NSString.class] && [procBundle isEqualToString:bundle]) matched=YES;
        }
        if (matched) return scene;
    }
    return nil;
}
+ (instancetype)adoptExistingSceneForBundle:(NSString *)bundle handle:(id)handle pid:(int)pid size:(CGSize)size {
    id existing=[self findExistingSceneForBundle:bundle pid:pid];
    if (!existing) return nil;
    AGFrontBoardScene *controller=[self new];
    @try {
        id manager=AGCall(NSClassFromString(@"FBProcessManager"),@"sharedInstance");
        if ([handle respondsToSelector:@selector(auditToken)] &&
            [manager respondsToSelector:@selector(registerProcessForAuditToken:)]) {
            [(id<AGProcessAudit>)manager registerProcessForAuditToken:[(id<AGProcessAudit>)handle auditToken]];
        }
        controller->_bundle=[bundle copy];
        controller->_pid=pid;
        controller->_previousPID=pid;
        controller->_targetRestarted=NO;
        controller->_adoptedExistingScene=YES;
        controller->_scene=existing;
        controller->_sceneID=[AGCall(existing,@"identifier") copy] ?: [NSString stringWithFormat:@"adopted.%@.%d",bundle,pid];
        id currentSettings=AGCall(existing,@"settings");
        if ([currentSettings respondsToSelector:@selector(copy)]) controller->_savedOriginalSettings=[currentSettings copy];
        id presentation=AGCall(existing,@"uiPresentationManager");
        if (!presentation) @throw [NSException exceptionWithName:@"AdoptUnavailable" reason:@"No presentation manager on existing scene" userInfo:nil];
        controller->_presenter=AGCall1(presentation,@"createPresenterWithIdentifier:",[NSString stringWithFormat:@"dev.gomaton.adopt.%@",NSUUID.UUID.UUIDString]);
        if (!controller->_presenter) @throw [NSException exceptionWithName:@"AdoptUnavailable" reason:@"Failed to create presenter on existing scene" userInfo:nil];
        AGVoid(controller->_presenter,@"activate");
        UIView *view=AGCall(controller->_presenter,@"presentationView");
        if (![view isKindOfClass:UIView.class])
            @throw [NSException exceptionWithName:@"AdoptUnavailable" reason:@"Adopted scene has no presentation view" userInfo:nil];
        CGFloat scale=MAX(UIScreen.mainScreen.scale,1.0);
        CGSize points=CGSizeMake(size.width/scale,size.height/scale);
        if (CGRectIsEmpty(view.bounds)) view.frame=(CGRect){CGPointZero,points};
        uint32_t context=AGRemoteContext(view.layer);
        if (!context) {
            @throw [NSException exceptionWithName:@"AdoptNoContext" reason:@"Existing scene has no live CALayerHost contextId" userInfo:nil];
        }
        controller.view=view;
        controller->_launchPhase=@"ready";
        return controller;
    } @catch (NSException *exception) {
        NSLog(@"[FrontBoard] scene adoption fallback to cold-start bundle=%@ pid=%d reason=%@",bundle,pid,exception.reason ?: exception.name);
        [controller disconnect];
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
        // AutoGo's native lookup uses KVC. Some runtime revisions expose the
        // value through KVC even when respondsToSelector(contextId) is false.
        @try {
            id value=[layer valueForKey:@"contextId"];
            if ([value respondsToSelector:@selector(unsignedIntValue)]) {
                uint32_t context=[value unsignedIntValue];
                if (context) return context;
            }
        } @catch (NSException *exception) {
            // A private property may be absent on another OS; retain the
            // typed getter and child traversal instead of accepting any layer.
        }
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
        @"contextId":@0,@"pending":@NO,@"error":_failure,@"launchPhase":@"failed",
        @"launchMode":@"cold-start",@"previousPID":@(_previousPID),@"targetRestarted":@(_targetRestarted)};
    if (_hostedScene) {
        NSMutableDictionary *source=[[_hostedScene sourceInfo] mutableCopy];
        BOOL ready=[source[@"contextId"] unsignedIntValue]!=0;
        if (ready) _launchPhase=@"ready";
        source[@"pending"]=@(!ready && ![source[@"error"] length]);
        source[@"launchPhase"]=_launchPhase ?: @"waiting-render-context";
        source[@"launchMode"]=@"cold-start";
        source[@"previousPID"]=@(_previousPID);
        source[@"targetRestarted"]=@(_targetRestarted);
        @synchronized(self) {source[@"providerCalls"]=@(_providerCalls);source[@"providerPID"]=@(_providerPID);}
        if (_initializationServer) source[@"initialization"]=[_initializationServer diagnostics];
        return source;
    }
    if (_adoptedExistingScene) {
        uint32_t context=_presenter ? AGRemoteContext(self.view.layer) : 0;
        return @{@"sceneId":_sceneID ?: @"", @"bundleId":_bundle ?: @"",
                 @"pid":@(_pid), @"previousPID":@(_previousPID),
                 @"targetRestarted":@NO, @"launchMode":@"adopted-scene",
                 @"launchPhase":context ? @"ready" : @"waiting-render-context",
                 @"pending":@NO,
                 @"contextId":@(context), @"contextAvailable":context ? @YES : @NO,
                 @"presentationWidth":@(self.view.bounds.size.width),
                 @"presentationHeight":@(self.view.bounds.size.height),
                 @"presentationAttached":self.view.window ? @YES : @NO,
                 @"contextSource":@"frontboard"};
    }
    if (_transaction || _launchPhase.length) return @{@"bundleId":_bundle ?: @"", @"contextId":@0,
        @"contextAvailable":@NO, @"pending":_failure.length ? @NO : @YES,
        @"error":_failure ?: @"", @"contextSource":@"frontboard",@"launchMode":@"cold-start",
        @"launchPhase":_launchPhase ?: @"initializing",@"previousPID":@(_previousPID),@"targetRestarted":@(_targetRestarted)};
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
    // Release only scenes created by this host. For adopted scenes, only
    // invalidate our presenter and restore original settings so ownership
    // returns cleanly to SpringBoard without disturbing the running App.
    if (_scene) {
        if (_adoptedExistingScene) {
            SEL updateSel=NSSelectorFromString(@"updateSettings:withTransitionContext:");
            @try {
                if (_savedOriginalSettings && [_scene respondsToSelector:updateSel])
                    ((void(*)(id,SEL,id,id))objc_msgSend)(_scene,updateSel,_savedOriginalSettings,nil);
            } @catch (NSException *exception) {
                NSLog(@"FrontBoard adopted-scene handback: %@",exception.reason);
            }
        } else {
            id manager=AGCall(NSClassFromString(@"FBSceneManager"),@"sharedInstance");
            SEL destroy=NSSelectorFromString(@"destroyScene:withTransitionContext:");
            @try {
                if ([manager respondsToSelector:destroy])
                    ((void(*)(id,SEL,id,id))objc_msgSend)(manager,destroy,_sceneID,nil);
            } @catch (NSException *exception) {
                NSLog(@"FrontBoard owned-scene cleanup: %@",exception.reason);
            }
        }
    }
    _savedOriginalSettings=nil;
    _scene=nil;
    _process=nil;
}
@end
