#import "overlay_runner.h"
#import "system_overlay.h"
#import "display_host.h"
#import <UIKit/UIKit.h>
#import <objc/message.h>
#import <objc/runtime.h>
#include "../../../third_party/trollspeed/pac_helper.h"
#include <dlfcn.h>
#include <spawn.h>
#include <notify.h>
#include <sys/wait.h>
#include <unistd.h>
#include <fcntl.h>
#include <poll.h>

// Plugin initialization/window hosting follows TrollSpeed (MIT), see
// third_party/trollspeed/LICENSE. The helper owns its UIKit run loop rather
// than borrowing the foreground application's scene or background allowance.
extern char **environ;
extern void AGOVRun(void);
extern NSString *AGRuntimeDocumentsPath(void);
static NSString *stopNotification;
static NSString *sessionPath(void) {
    return [AGRuntimeDocumentsPath() stringByAppendingPathComponent:
        getenv("AGOV_CONTROL_HOST") ? @"agov-script-session.plist" : @"agov-overlay-session.plist"];
}

@interface AGOverlayApplication : UIApplication
@property(nonatomic) BOOL eventSourcesReady;
@end
@implementation AGOverlayApplication
- (instancetype)init {
    if ((self=[super init])) {
        @try {
            id dispatcher=[self valueForKey:@"eventDispatcher"];
            SEL install=NSSelectorFromString(@"_installEventRunLoopSources:");
            if ([dispatcher respondsToSelector:install]) {
                ((void(*)(id,SEL,CFRunLoopRef))objc_msgSend)(dispatcher,install,CFRunLoopGetMain());
                self.eventSourcesReady=YES;
            } else {
                // TrollSpeed's iOS 15+ compatibility path: UIKit hides the
                // install selector but still calls its implementation in _run.
                IMP implementation=class_getMethodImplementation(UIApplication.class,NSSelectorFromString(@"_run"));
                uint32_t *instructions=make_sym_readable((void *)implementation);
                void (*installer)(id,SEL,CFRunLoopRef)=NULL;
                Dl_info source={0};
                if (instructions && dladdr(instructions,&source)) {
                    for (int i=0;i<0x140-2;i++) {
                        if (instructions[i]!=0xaa0003e2 || (instructions[i+1]&0xff000000)!=0xaa000000) continue;
                        uint32_t branch=instructions[i+2];
                        if ((branch&0xfc000000)!=0x94000000) continue;
                        int64_t displacement=(int64_t)((int32_t)(branch<<6)>>6)*4;
                        uint32_t *destination=(uint32_t *)((uintptr_t)&instructions[i+2]+displacement);
                        Dl_info target={0};
                        if (!dladdr(destination,&target) || target.dli_fbase!=source.dli_fbase ||
                            (*destination&0xff000000)!=0xb4000000) continue;
                        installer=make_sym_callable(destination);
                        break;
                    }
                }
                if (installer && dispatcher) {
                    installer(dispatcher,install,CFRunLoopGetMain());
                    self.eventSourcesReady=YES;
                }
            }
            if (!self.eventSourcesReady) {
                NSLog(@"[overlay-host] event run-loop sources unavailable; abort plugin startup");
                return self;
            }
            id fetcher=[NSClassFromString(@"UIEventFetcher") new];
            if (dispatcher && fetcher) {
                [dispatcher setValue:fetcher forKey:@"eventFetcher"];
                [fetcher setValue:dispatcher forKey:@"eventFetcherSink"];
                [self setValue:fetcher forKey:@"eventFetcher"];
            }
        } @catch (NSException *exception) {
            NSLog(@"[overlay-host] event setup: %@",exception.reason);
        }
    }
    return self;
}
@end

@interface AGOverlayDelegate : UIResponder <UIApplicationDelegate>
@property(nonatomic,strong) AGSystemOverlay *overlay;
@property(nonatomic,strong) AGApplicationDisplayHost *displayHost;
@property(nonatomic) BOOL started;
@end
@implementation AGOverlayDelegate
- (UIWindow *)window { return self.overlay.container.window; }
- (BOOL)application:(UIApplication *)application didFinishLaunchingWithOptions:(NSDictionary *)options {
    if (self.started) return YES;
    self.started=YES;
    self.overlay=[AGSystemOverlay new];
    NSError *error=nil;
    if (![self.overlay start:&error]) {
        NSLog(@"[overlay-host] window failed: %@",error.localizedDescription);
        return NO;
    }
    self.displayHost=[[AGApplicationDisplayHost alloc] initWithContainer:self.overlay.container factory:^UIViewController *(NSString *bundle) {
#ifdef AGOV_DEVICE_PROBE
        extern UIViewController *AGSDKFixture(void);
        return AGSDKFixture();
#else
        return [UIViewController new];
#endif
    }];
    if (!AGInstallVirtualDisplayHost(self.displayHost)) return NO;
    __weak AGOverlayDelegate *weakSelf=self;
    const char *stop=getenv("AGOV_OVERLAY_STOP_NOTIFICATION");
    if (stop) {
        int token=0;
        notify_register_dispatch(stop,&token,dispatch_get_main_queue(),^(int value) {
            notify_cancel(value);
            if (getenv("AGOV_CONTROL_HOST")) AGStopOverlayHost();
            [weakSelf.displayHost closeDisplays];
            [weakSelf.overlay stop];
            _exit(0);
        });
    }
    NSLog(@"[overlay-host] ready pid=%d uid=%d",getpid(),getuid());
    if (getenv("AGOV_OVERLAY_READY_FD")) {
        const char ready='R';
        if (write(3,&ready,1)!=1) { [self.displayHost closeDisplays]; [self.overlay stop]; _exit(78); }
        close(3);
    }
    alarm(0);
#ifdef AGOV_DEVICE_PROBE
    int screenToken=0;
    notify_register_dispatch("com.apple.springboard.hasBlankedScreen",&screenToken,dispatch_get_main_queue(),^(int token) {
        uint64_t blanked=0;
        if (notify_get_state(token,&blanked)==NOTIFY_STATUS_OK)
            NSLog(@"[overlay-host] screenBlanked=%llu",blanked);
    });
#endif
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
        if (getenv("AGOV_CONTROL_HOST")) {
            int (*start)(void)=dlsym(RTLD_DEFAULT,"AGStartDevService");
            if (!start || start()!=1) dispatch_async(dispatch_get_main_queue(),^{
                [weakSelf.displayHost closeDisplays];[weakSelf.overlay stop];_exit(78);
            });
            return;
        }
        const char *target=getenv("AGOV_UI_PREVIEW");
        if (target) {
            int (*preview)(const char *)=dlsym(RTLD_DEFAULT,"AGHostPreview");
            int result=preview ? preview(target) : -1;
            NSLog(@"[host-ui] preview result=%d",result);
            if (result>0) return;
        }
#ifdef AGOV_DEVICE_PROBE
        if (getenv("AGOV_SDK_CASE")) {
            extern void AGSDKProbe(char *);
            AGSDKProbe((char *)NSTemporaryDirectory().fileSystemRepresentation);
            return;
        }
#endif
        AGOVRun();
        dispatch_async(dispatch_get_main_queue(),^{
            [weakSelf.displayHost closeDisplays];
            [weakSelf.overlay stop];
            _exit(0);
        });
    });
    return YES;
}
@end

int AGRunOverlayHost(void) {
    @autoreleasepool {
        alarm(10); // A failed bootstrap must not leave an invisible helper.
        NSLog(@"[overlay-host] bootstrap pid=%d uid=%d",getpid(),getuid());
        NSLog(@"[overlay-host] bundle=%@ identifier=%@ executable=%@",
            NSBundle.mainBundle.bundlePath,NSBundle.mainBundle.bundleIdentifier,NSBundle.mainBundle.executablePath);
        for (NSString *name in @[@"GraphicsServices",@"BackBoardServices",@"SpringBoardServices",
                                @"FrontBoard",@"FrontBoardServices",@"RunningBoardServices"])
            dlopen([NSString stringWithFormat:@"/System/Library/PrivateFrameworks/%@.framework/%@",name,name].UTF8String,RTLD_NOW|RTLD_GLOBAL);
        void (*gs)(void)=dlsym(RTLD_DEFAULT,"GSInitialize");
        void (*display)(void)=dlsym(RTLD_DEFAULT,"BKSDisplayServicesStart");
        void (*initialize)(void)=dlsym(RTLD_DEFAULT,"UIApplicationInitialize");
        void (*instantiate)(Class)=dlsym(RTLD_DEFAULT,"UIApplicationInstantiateSingleton");
        if (!gs || !display || !initialize || !instantiate) { NSLog(@"[overlay-host] plugin API unavailable"); return 78; }
        gs(); display(); initialize();
        instantiate(AGOverlayApplication.class);
        UIApplication *app=UIApplication.sharedApplication;
        if (![(AGOverlayApplication *)app eventSourcesReady]) return 78;
        AGOverlayDelegate *delegate=[AGOverlayDelegate new];
        app.delegate=delegate;
        SEL accessibility=NSSelectorFromString(@"_accessibilityInit");
        if ([app respondsToSelector:accessibility]) ((void(*)(id,SEL))objc_msgSend)(app,accessibility);
        void (*events)(int)=dlsym(RTLD_DEFAULT,"GSEventInitialize");
        void (*push)(CFStringRef)=dlsym(RTLD_DEFAULT,"GSEventPushRunLoopMode");
        if (events) events(0);
        if (push) push(kCFRunLoopDefaultMode);
        SEL complete=NSSelectorFromString(@"__completeAndRunAsPlugin");
        if (![app respondsToSelector:complete]) return 78;
        ((void(*)(id,SEL))objc_msgSend)(app,complete);
        if (![delegate application:app didFinishLaunchingWithOptions:nil]) return 78;
        CFRunLoopRun();
        return 0;
    }
}

static BOOL startOverlayHost(NSDictionary<NSString *,NSString *> *overrides,NSError **error) {
    AGStopOverlayHost();
    stopNotification=[@"dev.gomaton.overlay.stop." stringByAppendingString:NSUUID.UUID.UUIDString];
    posix_spawnattr_t attributes;
    int code=posix_spawnattr_init(&attributes);
    if (code) return NO;
    int (*persona)(posix_spawnattr_t *,uid_t,uint32_t)=dlsym(RTLD_DEFAULT,"posix_spawnattr_set_persona_np");
    int (*uid)(posix_spawnattr_t *,uid_t)=dlsym(RTLD_DEFAULT,"posix_spawnattr_set_persona_uid_np");
    int (*gid)(posix_spawnattr_t *,gid_t)=dlsym(RTLD_DEFAULT,"posix_spawnattr_set_persona_gid_np");
    if (!persona || !uid || !gid) code=ENOSYS;
    if (!code) code=persona(&attributes,99,1);
    if (!code) code=uid(&attributes,0);
    if (!code) code=gid(&attributes,0);
    NSString *external=overrides[@"AGOV_OVERLAY_EXECUTABLE"];
    const char *path=(external ?: NSBundle.mainBundle.executablePath).fileSystemRepresentation;
    NSString *documents=AGRuntimeDocumentsPath();
    NSError *directoryError=nil;
    if (!documents.isAbsolutePath || ![NSFileManager.defaultManager createDirectoryAtPath:documents
        withIntermediateDirectories:YES attributes:nil error:&directoryError]) {
        posix_spawnattr_destroy(&attributes);
        if (error) *error=directoryError ?: [NSError errorWithDomain:NSPOSIXErrorDomain code:ENOENT userInfo:nil];
        return NO;
    }
    char *arguments[]={(char *)path,"--ag-overlay-host","--documents",(char *)documents.fileSystemRepresentation,
        "--bundle",(char *)NSBundle.mainBundle.bundlePath.fileSystemRepresentation,NULL};
    NSMutableDictionary *variables=[NSProcessInfo.processInfo.environment mutableCopy];
    if (!external) {
        const char *devToken=getenv("AGOV_DEV_TOKEN");
        if (devToken && strlen(devToken)) variables[@"AGOV_DEV_TOKEN"]=@(devToken);
        const char *devLan=getenv("AGOV_DEV_LAN");
        if (devLan && strlen(devLan)) variables[@"AGOV_DEV_LAN"]=@(devLan);
    }
    [variables addEntriesFromDictionary:overrides ?: @{}];
    variables[@"AGOV_OVERLAY_STOP_NOTIFICATION"]=stopNotification;
    variables[@"AGOV_OVERLAY_HOST"]=@"1";
    variables[@"AGOV_OVERLAY_READY_FD"]=@"3";
    [variables removeObjectForKey:@"AGOV_OVERLAY_CONTROLLER"];
    if (external) {
        [variables removeObjectForKey:@"AGOV_DEV_TOKEN"];
        [variables removeObjectForKey:@"AGOV_SDK_CASE"];
        [variables removeObjectForKey:@"AGOV_CONTROL_HOST"];
    }
    if (!overrides[@"AGOV_CONTROL_HOST"]) [variables removeObjectForKey:@"AGOV_CONTROL_HOST"];
    NSMutableArray<NSString *> *environment=[NSMutableArray new];
    for (NSString *key in variables) [environment addObject:[NSString stringWithFormat:@"%@=%@",key,variables[key]]];
    char **values=calloc(environment.count+1,sizeof(char *));
    if (!values) code=ENOMEM;
    for (NSUInteger i=0;values && i<environment.count;i++) values[i]=(char *)environment[i].UTF8String;
    pid_t pid=0;
    int ready[2]={-1,-1};
    posix_spawn_file_actions_t actions;
    BOOL actionsReady=NO;
    if (!code && pipe(ready)<0) code=errno;
    if (!code) {
        int duplicate=fcntl(ready[1],F_DUPFD_CLOEXEC,10);
        close(ready[1]); ready[1]=duplicate;
        if (duplicate<0 || fcntl(ready[0],F_SETFD,FD_CLOEXEC)<0) code=errno;
    }
    if (!code) { code=posix_spawn_file_actions_init(&actions); actionsReady=code==0; }
    if (!code) code=posix_spawn_file_actions_adddup2(&actions,ready[1],3);
    if (!code && external) {
        int (*changeDirectory)(posix_spawn_file_actions_t *,const char *)=dlsym(RTLD_DEFAULT,"posix_spawn_file_actions_addchdir_np");
        code=changeDirectory ? changeDirectory(&actions,external.stringByDeletingLastPathComponent.fileSystemRepresentation) : ENOSYS;
    }
    BOOL captureOutput=external!=nil || overrides[@"AGOV_UI_PREVIEW"]!=nil || overrides[@"AGOV_BUILTIN"]!=nil;
    if (!code && captureOutput) {
        NSString *log=[documents stringByAppendingPathComponent:@"script-console.log"];
        code=posix_spawn_file_actions_addopen(&actions,1,log.fileSystemRepresentation,O_WRONLY|O_CREAT|O_TRUNC,0600);
        if (!code) code=posix_spawn_file_actions_adddup2(&actions,1,2);
    }
    if (!code) code=posix_spawnattr_setflags(&attributes,POSIX_SPAWN_CLOEXEC_DEFAULT);
    for (int fd=0;fd<(captureOutput ? 1 : 3) && !code;fd++)
        if (fcntl(fd,F_GETFD)>=0) code=posix_spawn_file_actions_addinherit_np(&actions,fd);
    if (!code) code=posix_spawn(&pid,path,&actions,&attributes,arguments,values);
    if (actionsReady) posix_spawn_file_actions_destroy(&actions);
    if (ready[1]>=0) close(ready[1]);
    free(values);
    posix_spawnattr_destroy(&attributes);
    if (code) {
        if (ready[0]>=0) close(ready[0]);
        stopNotification=nil;
        if (error) *error=[NSError errorWithDomain:NSPOSIXErrorDomain code:code userInfo:nil];
        return NO;
    }
    NSLog(@"[overlay-host] spawned owned helper pid=%d",pid);
    [@{@"stop":stopNotification,@"pid":@(pid),@"bundle":variables[@"AGOV_TARGET_APP"] ?: @""} writeToFile:sessionPath() atomically:YES];
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{
        int status=0;
        while (waitpid(pid,&status,0)<0 && errno==EINTR) {}
        NSMutableDictionary *record=[[NSDictionary dictionaryWithContentsOfFile:sessionPath()] mutableCopy];
        if ([record[@"pid"] intValue]==pid) {
            record[@"ended"]=@YES;
            record[@"exitCode"]=@(WIFEXITED(status) ? WEXITSTATUS(status) : -1);
            [record writeToFile:sessionPath() atomically:YES];
        }
        NSLog(@"[overlay-host] helper ended status=%d",status);
    });
    struct pollfd waiting={ready[0],POLLIN,0};
    int available;
    do { available=poll(&waiting,1,8000); } while (available<0 && errno==EINTR);
    char acknowledgement=0;
    BOOL acknowledged=available>0 && read(ready[0],&acknowledgement,1)==1 && acknowledgement=='R';
    close(ready[0]);
    if (!acknowledged) {
        AGStopOverlayHost();
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.overlay" code:2
            userInfo:@{NSLocalizedDescriptionKey:@"独立预览宿主未确认就绪，请检查启动日志"}];
        return NO;
    }
    return YES;
}
BOOL AGStartOverlayHost(NSError **error) { return startOverlayHost(nil,error); }
BOOL AGStartDevelopmentHost(NSError **error) {return startOverlayHost(@{@"AGOV_CONTROL_HOST":@"1"},error);}
char *AGDevPreview(const char *bundle) {
    if (!bundle || !strlen(bundle)) return strdup("Missing application identifier");
    NSError *error=nil;
    if (!startOverlayHost(@{@"AGOV_UI_PREVIEW":@(bundle)},&error))
        return strdup((error.localizedDescription ?: @"Preview startup failed").UTF8String);
    return NULL;
}
char *AGDevBuiltin(void) {
    NSError *error=nil;
    if (!startOverlayHost(@{@"AGOV_BUILTIN":@"1"},&error))
        return strdup((error.localizedDescription ?: @"Built-in script startup failed").UTF8String);
    return NULL;
}
char *AGDevDocuments(void) {
    return strdup(AGRuntimeDocumentsPath().fileSystemRepresentation);
}
char *AGDevStatus(void) {
    NSDictionary *record=[NSDictionary dictionaryWithContentsOfFile:sessionPath()];
    pid_t pid=[record[@"pid"] intValue];
    BOOL running=pid>0 && ![record[@"ended"] boolValue] && (kill(pid,0)==0 || errno==EPERM);
    NSData *json=[NSJSONSerialization dataWithJSONObject:@{@"running":@(running),@"pid":@(pid),@"exitCode":record[@"exitCode"] ?: @0} options:0 error:nil];
    return strdup([[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding].UTF8String);
}
char *AGDevStart(const char *value) {
    @autoreleasepool {
        NSString *path=value ? [[NSString stringWithUTF8String:value] stringByResolvingSymlinksInPath] : nil;
        NSString *allowed=[AGRuntimeDocumentsPath() stringByAppendingPathComponent:@"Scripts/"];
        if (!path || ![path hasPrefix:allowed] || ![path.lastPathComponent isEqual:@"AGScript"])
            return strdup("Invalid uploaded program path");
        NSError *error=nil;
        if (!startOverlayHost(@{@"AGOV_OVERLAY_EXECUTABLE":path},&error))
            return strdup((error.localizedDescription ?: @"Script startup failed").UTF8String);
        return NULL;
    }
}
int AGToggleOverlayPreview(const char *bundle) {
    @autoreleasepool {
        NSString *target=bundle ? [NSString stringWithUTF8String:bundle] : nil;
        if (!target.length) return -1;
        NSDictionary *session=[NSDictionary dictionaryWithContentsOfFile:sessionPath()];
        pid_t pid=[session[@"pid"] intValue];
        if ([session[@"bundle"] isEqual:target] && pid>0 && (kill(pid,0)==0 || errno==EPERM)) {
            AGStopOverlayHost();
            return 0;
        }
        NSString *run=[[NSUUID.UUID.UUIDString stringByReplacingOccurrencesOfString:@"-" withString:@""] lowercaseString];
        NSError *error=nil;
        BOOL started=startOverlayHost(@{@"AGOV_SDK_CASE":@"frontboard-preview",
            @"AGOV_TARGET_APP":target,@"AGOV_DEVICE_RUN":run},&error);
        if (!started) NSLog(@"[overlay-host] preview launch failed: %@",error.localizedDescription);
        return started ? 1 : -1;
    }
}
void AGStopOverlayHost(void) {
    NSString *name=stopNotification ?: [NSDictionary dictionaryWithContentsOfFile:sessionPath()][@"stop"];
    if ([name hasPrefix:@"dev.gomaton.overlay.stop."]) notify_post(name.UTF8String);
    stopNotification=nil;
    [NSFileManager.defaultManager removeItemAtPath:sessionPath() error:nil];
}
