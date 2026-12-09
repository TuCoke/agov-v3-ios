#import "application_support.h"
#import <objc/message.h>
#import <objc/runtime.h>
#include <dlfcn.h>
#include <mach/mach.h>
#include <unistd.h>

@protocol AGSceneTokenFactory <NSObject>
- (id)newSceneIdentityTokenForIdentity:(id)identity;
@end

static kern_return_t ASRegister(NSString *name,mach_port_t port) {
    kern_return_t (*publish)(mach_port_t,const char *,mach_port_t)=dlsym(RTLD_DEFAULT,"bootstrap_register");
    mach_port_t *bootstrap=dlsym(RTLD_DEFAULT,"bootstrap_port");
    return publish && bootstrap ? publish(*bootstrap,name.UTF8String,port) : KERN_NOT_SUPPORTED;
}

static kern_return_t ASCheckPublication(NSString *name) {
    kern_return_t (*lookup)(mach_port_t,const char *,mach_port_t *)=dlsym(RTLD_DEFAULT,"bootstrap_look_up");
    mach_port_t *bootstrap=dlsym(RTLD_DEFAULT,"bootstrap_port");
    if (!lookup || !bootstrap) return KERN_NOT_SUPPORTED;
    mach_port_t port=MACH_PORT_NULL;
    kern_return_t result=lookup(*bootstrap,name.UTF8String,&port);
    if (MACH_PORT_VALID(port)) mach_port_deallocate(mach_task_self(),port);
    return result;
}

static SEL ASSelector(id object,NSString *name) {
    SEL selector=NSSelectorFromString(name);
    if (![object respondsToSelector:selector])
        @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable"
            reason:[NSString stringWithFormat:@"%@ does not implement %@",object ? NSStringFromClass([object class]) : @"nil",name] userInfo:nil];
    return selector;
}
static id ASGet(id object,NSString *name) {
    return ((id(*)(id,SEL))objc_msgSend)(object,ASSelector(object,name));
}
static id ASCall(id object,NSString *name,id value) {
    return ((id(*)(id,SEL,id))objc_msgSend)(object,ASSelector(object,name),value);
}
static void ASSet(id object,NSString *name,id value) {
    ((void(*)(id,SEL,id))objc_msgSend)(object,ASSelector(object,name),value);
}
static void ASVoid(id object,NSString *name) {
    if (object) ((void(*)(id,SEL))objc_msgSend)(object,ASSelector(object,name));
}

@implementation AGApplicationSupportServer {
    id _registration,_activation,_listener,_context;
    NSString *_bundleID,*_machName;
    NSMutableArray *_connections;
    NSRecursiveLock *_lock;
    mach_port_t _port;
    pid_t _clientPID;
    NSUInteger _initializationRequests;
    NSUInteger _connectionAttempts,_rejectedConnections;
    kern_return_t _publicationLookup;
    BOOL _published,_invalidated;
}
- (NSString *)machName { return _machName; }
- (pid_t)clientPID { [_lock lock]; pid_t pid=_clientPID; [_lock unlock]; return pid; }
- (NSDictionary *)diagnostics {
    [_lock lock];
    NSDictionary *result=@{@"clientPID":@(_clientPID),@"requests":@(_initializationRequests),
        @"published":@(_published),@"invalidated":@(_invalidated),
        @"connections":@(_connectionAttempts),@"rejected":@(_rejectedConnections),@"selfLookupStatus":@(_publicationLookup)};
    [_lock unlock];
    return result;
}
+ (instancetype)startForBundle:(NSString *)bundle sceneID:(NSString *)sceneID
                 configuration:(id)configuration error:(NSError **)error {
    AGApplicationSupportServer *server=[self new];
    server->_lock=[NSRecursiveLock new];
    server->_connections=[NSMutableArray new];
    server->_bundleID=[bundle copy];
    @try {
        if (!bundle.length || !sceneID.length || !configuration)
            @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:@"Missing target initialization geometry or identity" userInfo:nil];
        dlopen("/System/Library/PrivateFrameworks/UIKitServices.framework/UIKitServices",RTLD_LAZY|RTLD_GLOBAL);
        id identity=ASCall(NSClassFromString(@"FBSSceneIdentity"),@"identityForIdentifier:",sceneID);
        id manager=ASGet(NSClassFromString(@"FBSceneManager"),@"sharedInstance");
        ASSelector(manager,@"newSceneIdentityTokenForIdentity:");
        id token=[(id<AGSceneTokenFactory>)manager newSceneIdentityTokenForIdentity:identity];
        if (!token) @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:@"Cannot reserve target default scene token" userInfo:nil];
        id context=[ASGet(NSClassFromString(@"UISApplicationInitializationContext"),@"defaultContext") mutableCopy];
        ASSet(context,@"setDefaultSceneToken:",token);
        id display=[NSClassFromString(@"UISDisplayContext") alloc];
        display=((id(*)(id,SEL,id,id,id))objc_msgSend)(display,
            ASSelector(display,@"initWithDisplayConfiguration:displayEdgeInfo:exclusionArea:"),configuration,nil,nil);
        if (!display) @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:@"Cannot construct target initialization display context" userInfo:nil];
        if ([context respondsToSelector:NSSelectorFromString(@"setMainDisplayContext:")] &&
            [context respondsToSelector:NSSelectorFromString(@"setLaunchDisplayContext:")]) {
            ASSet(context,@"setMainDisplayContext:",display);
            ASSet(context,@"setLaunchDisplayContext:",display);
        } else ASSet(context,@"setDisplayContext:",display);
        server->_context=context;

        Protocol *protocol=objc_getProtocol("UISApplicationSupportXPCServerInterface");
        if (!protocol) @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:@"UIKit initialization protocol unavailable" userInfo:nil];
        class_addProtocol(self,protocol);
        NSString *domain=[@"dev.gomaton.uiinit." stringByAppendingString:NSUUID.UUID.UUIDString];
        NSString *service=@"com.apple.uis.applicationSupportService";
        Class services=NSClassFromString(@"BSServicesConfiguration");
        server->_registration=ASCall(services,@"registerDynamicDomainsFromPlist:",@{
            domain:@{@"Start":@"ManualSession",@"Services":@{service:@{}}}});
        server->_activation=ASCall(services,@"activateManualDomain:",domain);
        if (!server->_registration || !server->_activation)
            @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:@"Could not activate initialization service domain" userInfo:nil];
        __weak AGApplicationSupportServer *weakServer=server;
        server->_listener=ASCall(NSClassFromString(@"BSServiceConnectionListener"),@"listenerWithConfigurator:",^(id config) {
            ASSet(config,@"setDomain:",domain);
            ASSet(config,@"setService:",service);
            ASSet(config,@"setDelegate:",weakServer);
        });
        ASVoid(server->_listener,@"activate");
        // Match the reference's KVC access, including runtime-only properties.
        id endpoint=[[server->_listener valueForKey:@"endpoint"] valueForKey:@"_endpoint"];
        mach_port_t (*copyPort)(void *)=dlsym(RTLD_DEFAULT,"xpc_endpoint_copy_listener_port_4sim");
        if (!endpoint || !copyPort)
            @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:@"Initialization endpoint publication unavailable" userInfo:nil];
        server->_port=copyPort((__bridge void *)endpoint);
        if (!MACH_PORT_VALID(server->_port))
            @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:@"Initialization endpoint has no Mach port" userInfo:nil];
        server->_machName=[NSString stringWithFormat:@"dev.gomaton.uiinit.%d.%@",getpid(),NSUUID.UUID.UUIDString];
        kern_return_t result=ASRegister(server->_machName,server->_port);
        if (result!=KERN_SUCCESS)
            @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable" reason:[NSString stringWithFormat:@"Cannot publish initialization endpoint (%d)",result] userInfo:nil];
        server->_published=YES;
        server->_publicationLookup=ASCheckPublication(server->_machName);
        if (server->_publicationLookup!=KERN_SUCCESS)
            @throw [NSException exceptionWithName:@"ApplicationSupportUnavailable"
                reason:[NSString stringWithFormat:@"Published initialization endpoint cannot be looked up in host bootstrap (%d)",server->_publicationLookup] userInfo:nil];
        NSLog(@"[app-support] initialization endpoint ready for %@ scene=%@",bundle,sceneID);
        return server;
    } @catch (NSException *exception) {
        [server invalidate];
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.application-support" code:1
            userInfo:@{NSLocalizedDescriptionKey:exception.reason ?: exception.name}];
        return nil;
    }
}
- (void)listener:(id)listener didReceiveConnection:(id)connection withContext:(id)context {
    [_lock lock];_connectionAttempts++;[_lock unlock];
    @try {
        id identity=ASCall(NSClassFromString(@"RBSProcessIdentity"),@"identityForEmbeddedApplicationIdentifier:",_bundleID);
        id predicate=ASCall(NSClassFromString(@"RBSProcessPredicate"),@"predicateMatchingIdentity:",identity);
        id handle=((id(*)(id,SEL,id,NSError **))objc_msgSend)(NSClassFromString(@"RBSProcessHandle"),
            ASSelector(NSClassFromString(@"RBSProcessHandle"),@"handleForPredicate:error:"),predicate,NULL);
        id remote=ASGet(connection,@"remoteProcess");
        pid_t pid=((pid_t(*)(id,SEL))objc_msgSend)(remote,ASSelector(remote,@"pid"));
        pid_t expected=handle ? ((pid_t(*)(id,SEL))objc_msgSend)(handle,ASSelector(handle,@"pid")) : 0;
        [_lock lock];
        BOOL accepted=!_invalidated && pid>1 && pid==expected && (!_clientPID || _clientPID==pid);
        if (accepted) _clientPID=pid;
        [_lock unlock];
        if (!accepted) {
            [_lock lock];_rejectedConnections++;[_lock unlock];
            NSLog(@"[app-support] rejected initialization peer bundle=%@ pid=%d expected=%d",_bundleID,pid,expected);
            ASVoid(connection,@"invalidate"); return;
        }
        id interface=ASCall(NSClassFromString(@"BSMutableServiceInterface"),@"interfaceWithIdentifier:",@"com.apple.uis.applicationSupportService");
        id protocol=ASCall(NSClassFromString(@"BSObjCProtocol"),@"protocolForProtocol:",(id)objc_getProtocol("UISApplicationSupportXPCServerInterface"));
        ASSet(interface,@"setServer:",protocol);
        ((void(*)(id,SEL,NSInteger))objc_msgSend)(interface,ASSelector(interface,@"setClientMessagingExpectation:"),1);
        __weak AGApplicationSupportServer *weakServer=self;
        AGApplicationSupportServer *target=self;
        ASSet(connection,@"configureConnection:",^(id config) {
            ASSet(config,@"setServiceQuality:",ASGet(NSClassFromString(@"BSServiceQuality"),@"userInteractive"));
            ASSet(config,@"setInterface:",interface);
            ASSet(config,@"setInterfaceTarget:",target);
            ASSet(config,@"setTargetQueue:",(id)dispatch_get_main_queue());
            ASSet(config,@"setInvalidationHandler:",^(id expired) {
                AGApplicationSupportServer *live=weakServer;
                if (!live) return;
                [live->_lock lock];
                [live->_connections removeObjectIdenticalTo:expired];
                [live->_lock unlock];
            });
            ASSet(config,@"setInterruptionHandler:",^(id interrupted) {});
        });
        [_lock lock];
        if (_invalidated) { [_lock unlock]; ASVoid(connection,@"invalidate"); return; }
        [_connections addObject:connection];
        [_lock unlock];
        ASVoid(connection,@"activate");
    } @catch (NSException *exception) {
        [_lock lock];_rejectedConnections++;[_lock unlock];
        NSLog(@"[app-support] connection rejected: %@",exception.reason);
        @try { ASVoid(connection,@"invalidate"); } @catch (NSException *ignored) {}
    }
}
- (void)initializeClientWithParameters:(id)parameters completion:(void (^)(id,NSError *))completion {
    [_lock lock];
    _initializationRequests++;
    id context=_invalidated ? nil : _context;
    [_lock unlock];
    NSError *error=context ? nil : [NSError errorWithDomain:@"dev.gomaton.application-support" code:2
        userInfo:@{NSLocalizedDescriptionKey:@"Virtual display initialization has ended"}];
    NSLog(@"[app-support] serving initialization context bundle=%@ pid=%d available=%d",_bundleID,self.clientPID,context!=nil);
    if (completion) completion(context,error);
}
- (void)invalidate {
    [_lock lock];
    if (_invalidated) { [_lock unlock]; return; }
    _invalidated=YES;
    _context=nil;
    NSArray *connections=[_connections copy];
    [_connections removeAllObjects];
    [_lock unlock];
    for (id object in connections) @try { ASVoid(object,@"invalidate"); } @catch (NSException *e) { NSLog(@"[app-support] connection cleanup: %@",e.reason); }
    for (id object in @[_listener ?: NSNull.null,_activation ?: NSNull.null,_registration ?: NSNull.null]) {
        if (object==NSNull.null) continue;
        @try { ASVoid(object,@"invalidate"); } @catch (NSException *e) { NSLog(@"[app-support] service cleanup: %@",e.reason); }
    }
    if (_published) ASRegister(_machName,MACH_PORT_NULL);
    _published=NO;
    if (MACH_PORT_VALID(_port)) mach_port_deallocate(mach_task_self(),_port);
    _port=MACH_PORT_NULL;
    _listener=nil; _activation=nil; _registration=nil;
}
- (void)dealloc { [self invalidate]; }
@end
