#import "script_service.h"
#import <UIKit/UIKit.h>
#import "worker.h"
#import "system_overlay.h"
#import "overlay_runner.h"
#import "host_ui.h"
#import "jetsam_guard.h"
#import <TargetConditionals.h>
#include <dlfcn.h>
#include <spawn.h>
#include <sys/wait.h>
#include <unistd.h>
extern char **environ;

extern void AGOVRun(void);
#ifdef AGOV_PROJECT_RESOURCES
extern char *AGOVSyncResources(const char *);
#endif
extern void AGFinishGroupClient(void);
extern BOOL AGConnectGroupHost(NSString *);
extern BOOL AGStartGroupHost(NSString *,UIView *,UIViewController *(^)(NSString *));
extern void AGScriptEndSession(void);
extern void AGScriptLifecycle(NSString *event);

#ifdef AGOV_DEVICE_PROBE
static void AGProbeRootFrontBoard(void) {
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{
        int (*persona)(posix_spawnattr_t *,uid_t,uint32_t)=dlsym(RTLD_DEFAULT,"posix_spawnattr_set_persona_np");
        int (*uid)(posix_spawnattr_t *,uid_t)=dlsym(RTLD_DEFAULT,"posix_spawnattr_set_persona_uid_np");
        int (*gid)(posix_spawnattr_t *,gid_t)=dlsym(RTLD_DEFAULT,"posix_spawnattr_set_persona_gid_np");
        if (!persona || !uid || !gid) { NSLog(@"[FrontBoard bootstrap] persona API unavailable"); return; }
        posix_spawnattr_t attributes;
        int status=posix_spawnattr_init(&attributes);
        if (status) { NSLog(@"[FrontBoard bootstrap] spawnattr init=%d",status); return; }
        const char *stage="persona";
        status=persona(&attributes,99,1);
        if (!status) { stage="uid"; status=uid(&attributes,0); }
        if (!status) { stage="gid"; status=gid(&attributes,0); }
        pid_t child=0;
        const char *executable=NSBundle.mainBundle.executablePath.fileSystemRepresentation;
        char *arguments[]={(char *)executable,NULL};
        size_t count=0;
        while (environ[count]) count++;
        char **environment=calloc(count+2,sizeof(char *));
        if (!environment) { posix_spawnattr_destroy(&attributes); return; }
        for (size_t i=0;i<count;i++) environment[i]=environ[i];
        environment[count]="AGOV_FRONTBOARD_BOOTSTRAP_CHILD=1";
        NSLog(@"[FrontBoard bootstrap] parent uid=%d executable access=%d",getuid(),access(executable,X_OK));
        if (!status) { stage="spawn"; status=posix_spawn(&child,executable,NULL,&attributes,arguments,environment); }
        free(environment);
        posix_spawnattr_destroy(&attributes);
        if (status) { NSLog(@"[FrontBoard bootstrap] root start failed stage=%s errno=%d",stage,status); return; }
        int result=0;
        pid_t waited;
        do { waited=waitpid(child,&result,0); } while (waited<0 && errno==EINTR);
        NSLog(@"[FrontBoard bootstrap] child=%d wait=%d exit=%d signal=%d",child,waited,
            waited>0 && WIFEXITED(result) ? WEXITSTATUS(result) : -1,
            waited>0 && WIFSIGNALED(result) ? WTERMSIG(result) : 0);
    });
}
#endif

@interface AGLogController : UIViewController
@property(nonatomic) BOOL shared;
@end
@implementation AGLogController {
    UITextView *_log;
    NSUInteger _taps;
}
- (void)viewDidLoad {
    [super viewDidLoad];
    _log = [[UITextView alloc] initWithFrame:self.view.bounds];
    _log.autoresizingMask = UIViewAutoresizingFlexibleWidth | UIViewAutoresizingFlexibleHeight;
    _log.editable = NO;
    _log.backgroundColor = UIColor.systemBackgroundColor;
    _log.font = [UIFont monospacedSystemFontOfSize:14 weight:UIFontWeightRegular];
    [self.view addSubview:_log];
    if (self.shared) {
        UIButton *counter=[UIButton buttonWithType:UIButtonTypeSystem];
        [counter setTitle:@"点击次数 0" forState:UIControlStateNormal];
        [counter addTarget:self action:@selector(count:) forControlEvents:UIControlEventTouchUpInside];
        counter.translatesAutoresizingMaskIntoConstraints=NO;
        [self.view addSubview:counter];
        [NSLayoutConstraint activateConstraints:@[
            [counter.topAnchor constraintEqualToAnchor:self.view.safeAreaLayoutGuide.topAnchor constant:8],
            [counter.centerXAnchor constraintEqualToAnchor:self.view.centerXAnchor]
        ]];
        _log.textContainerInset=UIEdgeInsetsMake(56,8,8,8);
    }
    [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(appendLog:) name:@"AGScriptLog" object:nil];
}
- (void)count:(UIButton *)sender {
    [sender setTitle:[NSString stringWithFormat:@"点击次数 %lu",(unsigned long)++_taps] forState:UIControlStateNormal];
}
- (void)appendLog:(NSNotification *)notification {
    NSString *line=notification.object;
    [_log.textStorage appendAttributedString:[[NSAttributedString alloc] initWithString:[line stringByAppendingString:@"\n"]]];
    if (_log.textStorage.length > 65536) {
        NSRange excess=NSMakeRange(0,_log.textStorage.length-65536);
        [_log.textStorage deleteCharactersInRange:[_log.textStorage.string rangeOfComposedCharacterSequencesForRange:excess]];
    }
    [_log scrollRangeToVisible:NSMakeRange(_log.textStorage.length,0)];
}
@end

@interface AGScriptController : UIViewController
@property(nonatomic,weak) AGLogController *sharedPage;
@property(nonatomic,copy) void (^afterRun)(void);
@property(nonatomic) BOOL overlayScriptRunning;
@property(nonatomic,strong) UIButton *runButton;
@end

@implementation AGScriptController
- (void)viewDidLoad {
    [super viewDidLoad];
    self.view.backgroundColor = UIColor.systemBackgroundColor;
    UIButton *button = [UIButton buttonWithType:UIButtonTypeSystem];
    self.runButton=button;
    [button setTitle:@"运行脚本" forState:UIControlStateNormal];
    [button addTarget:self action:@selector(run:) forControlEvents:UIControlEventTouchUpInside];
    UIStackView *controls=[[UIStackView alloc] initWithArrangedSubviews:@[button]];
    if ([NSBundle.mainBundle.infoDictionary[@"AGDisplayRole"] isEqual:@"host"]) {
        UIButton *share=[UIButton buttonWithType:UIButtonTypeSystem];
        [share setTitle:@"打开并共享日志页面" forState:UIControlStateNormal];
        [share addTarget:self action:@selector(sharePage) forControlEvents:UIControlEventTouchUpInside];
        [controls addArrangedSubview:share];
    }
#ifdef AGOV_PROJECT_RESOURCES
    UIButton *sync=[UIButton buttonWithType:UIButtonTypeSystem];
    [sync setTitle:@"同步资源" forState:UIControlStateNormal];
    [sync addTarget:self action:@selector(syncResources:) forControlEvents:UIControlEventTouchUpInside];
    [controls addArrangedSubview:sync];
#endif
    controls.axis=UILayoutConstraintAxisVertical;
    if ([NSBundle.mainBundle.infoDictionary[@"AGSuperviseScript"] boolValue]) {
        for (NSArray *item in @[@[@"暂停",@"pause"],@[@"恢复",@"resume"],@[@"停止",@"stop"]]) {
            UIButton *command=[UIButton buttonWithType:UIButtonTypeSystem];
            [command setTitle:item[0] forState:UIControlStateNormal];
            command.accessibilityIdentifier=item[1];
            [command addTarget:self action:@selector(control:) forControlEvents:UIControlEventTouchUpInside];
            self.navigationItem.rightBarButtonItems=[(self.navigationItem.rightBarButtonItems ?: @[])
                arrayByAddingObject:[[UIBarButtonItem alloc] initWithCustomView:command]];
        }
    }
    controls.translatesAutoresizingMaskIntoConstraints = NO;
    [self.view addSubview:controls];
    [NSLayoutConstraint activateConstraints:@[
        [controls.centerXAnchor constraintEqualToAnchor:self.view.centerXAnchor],
        [controls.centerYAnchor constraintEqualToAnchor:self.view.centerYAnchor]
    ]];
}

#ifdef AGOV_PROJECT_RESOURCES
- (void)syncResources:(UIButton *)button {
    UIAlertController *panel=[UIAlertController alertControllerWithTitle:@"同步项目资源" message:@"粘贴电脑构建脚本显示的局域网地址。" preferredStyle:UIAlertControllerStyleAlert];
    [panel addTextFieldWithConfigurationHandler:^(UITextField *field){
        field.keyboardType=UIKeyboardTypeURL;
        field.autocorrectionType=UITextAutocorrectionTypeNo;
        field.autocapitalizationType=UITextAutocapitalizationTypeNone;
    }];
    [panel addAction:[UIAlertAction actionWithTitle:@"取消" style:UIAlertActionStyleCancel handler:nil]];
    [panel addAction:[UIAlertAction actionWithTitle:@"同步" style:UIAlertActionStyleDefault handler:^(UIAlertAction *action){
        NSString *address=[panel.textFields.firstObject.text copy];
        button.enabled=NO;
        dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0), ^{
            char *result=AGOVSyncResources(address.UTF8String);
            NSString *message=result ? [NSString stringWithUTF8String:result] : @"资源同步失败";
            free(result);
            dispatch_async(dispatch_get_main_queue(), ^{
                button.enabled=YES;
                UIAlertController *notice=[UIAlertController alertControllerWithTitle:@"同步资源" message:message preferredStyle:UIAlertControllerStyleAlert];
                [notice addAction:[UIAlertAction actionWithTitle:@"好" style:UIAlertActionStyleDefault handler:nil]];
                [self presentViewController:notice animated:YES completion:nil];
            });
        });
    }]];
    [self presentViewController:panel animated:YES completion:nil];
}
#endif
- (void)sharePage {
    AGLogController *page=[AGLogController new];
    page.shared=YES;
    page.modalPresentationStyle=UIModalPresentationPageSheet;
    self.sharedPage=page;
    [self presentViewController:page animated:YES completion:nil];
}
- (void)control:(UIButton *)button {
    AGControlWorker(button.accessibilityIdentifier,^(NSString *failure){
        self.navigationItem.prompt=failure ?: button.currentTitle;
    });
}
- (void)run:(UIButton *)button {
    NSDictionary *configuration=NSBundle.mainBundle.infoDictionary;
    if ([configuration[@"AGFrontBoardHost"] boolValue] &&
        ![configuration[@"AGSuperviseScript"] boolValue] &&
        ![configuration[@"AGDisplayRole"] isEqual:@"client"]) {
        if (self.overlayScriptRunning) {
            AGStopOverlayHost();
            self.overlayScriptRunning=NO;
            [button setTitle:@"运行脚本" forState:UIControlStateNormal];
            return;
        }
        button.enabled=NO;
        dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
            NSError *error=nil;
            BOOL ready=AGStartOverlayHost(&error);
            dispatch_async(dispatch_get_main_queue(),^{
                self.overlayScriptRunning=ready;
                button.enabled=YES;
                [button setTitle:ready ? @"停止脚本" : (error.localizedDescription ?: @"启动失败") forState:UIControlStateNormal];
            });
        });
        return;
    }
    if ([NSBundle.mainBundle.infoDictionary[@"AGSuperviseScript"] boolValue]) {
        NSError *error=nil;
        button.enabled=NO;
        if (!AGStartWorker(self.view,^UIViewController *(NSString *identifier){ return [AGLogController new]; },^(int status){
            AGScriptEndSession(); button.enabled=YES;
            [button setTitle:@"再次运行" forState:UIControlStateNormal];
        },&error)) {
            button.enabled=YES;
            [button setTitle:error.localizedDescription ?: @"启动失败" forState:UIControlStateNormal];
        }
        return;
    }
    button.enabled = NO;
    [button setTitle:@"运行中" forState:UIControlStateDisabled];
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
        NSDictionary *info=NSBundle.mainBundle.infoDictionary;
        if ([info[@"AGDisplayRole"] isEqual:@"client"] && !AGConnectGroupHost(info[@"AGDisplayGroup"])) {
            dispatch_async(dispatch_get_main_queue(), ^{
                button.enabled=YES;
                [button setTitle:@"连接宿主失败，点此重试" forState:UIControlStateNormal];
            });
            return;
        }
        AGOVRun();
        if ([info[@"AGDisplayRole"] isEqual:@"client"]) AGFinishGroupClient();
        dispatch_async(dispatch_get_main_queue(), ^{
            AGScriptEndSession();
            if (self.afterRun) self.afterRun();
            #ifdef AGOV_PROJECT_RESOURCES
            button.enabled=YES;
#else
            [button setTitle:@"脚本已返回" forState:UIControlStateDisabled];
#endif
        });
    });
}
@end

@interface AGScriptApp : UIResponder <UIApplicationDelegate>
@property(nonatomic,strong) UIWindow *window;
@property(nonatomic,strong) AGSystemOverlay *overlay;
@end

@implementation AGScriptApp
- (void)applicationDidEnterBackground:(UIApplication *)app { AGScriptLifecycle(@"pause"); }
- (void)applicationWillEnterForeground:(UIApplication *)app { AGScriptLifecycle(@"resume"); }
- (BOOL)application:(UIApplication *)app didFinishLaunchingWithOptions:(NSDictionary *)options {
#ifdef AGOV_DEVICE_PROBE
    if (getenv("AGOV_PROBE_ROOT_FRONTBOARD")) AGProbeRootFrontBoard();
    if (getenv("AGOV_TEST_OVERLAY_HOME")) {
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW,12*NSEC_PER_SEC),dispatch_get_main_queue(),^{
            extern void BridgePressHome(void);
            NSLog(@"[system-overlay test] requesting Home");
            BridgePressHome();
        });
    }
#endif
    self.window = [[UIWindow alloc] initWithFrame:UIScreen.mainScreen.bounds];
    AGScriptController *controller=[AGScriptController new];
    self.window.rootViewController=[NSBundle.mainBundle.infoDictionary[@"AGSuperviseScript"] boolValue] ?
        [[UINavigationController alloc] initWithRootViewController:controller] : controller;
    [self.window makeKeyAndVisible];
#ifdef AGOV_SOURCE_PUSH
    AGScriptStartPushService(18920);
#endif
    NSDictionary *info=NSBundle.mainBundle.infoDictionary;
    if ([info[@"AGDisplayRole"] isEqual:@"client"]) return YES;
    BOOL systemPreview=[info[@"AGSystemOverlayHost"] boolValue];
#ifdef AGOV_DEVICE_PROBE
    systemPreview=systemPreview || getenv("AGOV_SYSTEM_OVERLAY")!=NULL;
#endif
    if (systemPreview) {
        self.overlay=[AGSystemOverlay new];
        NSError *error=nil;
        if (![self.overlay start:&error]) {
            NSLog(@"[system-overlay] start failed: %@",error.localizedDescription);
            self.overlay=nil;
        }
    }
    UIView *container=self.overlay ? self.overlay.container : self.window;
#ifdef AGOV_SIM_FIXTURES
    BOOL localProbe=getenv("AGOV_LOCAL_PROBE")!=NULL;
#ifdef AGOV_DEVICE_PROBE
    localProbe=!getenv("AGOV_SDK_CASE");
#endif
#endif
    UIViewController *(^factory)(NSString *)=^UIViewController *(NSString *bundleID) {
#ifdef AGOV_SIM_FIXTURES
        if (localProbe || getenv("AGOV_SDK_CASE")) {
            extern UIViewController *AGSDKFixture(void);
            return AGSDKFixture();
        }
#endif
        return [[AGLogController alloc] init];
    };
    AGApplicationDisplayHost *host=[[AGApplicationDisplayHost alloc] initWithContainer:container factory:factory];
    if (!AGInstallVirtualDisplayHost(host)) return NO;
    BOOL developmentHost=dlsym(RTLD_DEFAULT,"AGStartDevService")!=NULL;
    if (developmentHost && !getenv("AGOV_DEV_TOKEN")) {
        NSString *token=[[[NSUUID.UUID.UUIDString stringByReplacingOccurrencesOfString:@"-" withString:@""] lowercaseString]
            stringByAppendingString:[[NSUUID.UUID.UUIDString stringByReplacingOccurrencesOfString:@"-" withString:@""] lowercaseString]];
        setenv("AGOV_DEV_TOKEN",token.UTF8String,1);
        setenv("AGOV_DEV_LAN","1",1);
    }
    if (developmentHost && !TARGET_OS_SIMULATOR && getenv("AGOV_DEV_TOKEN")) dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{
        NSError *error=nil;
        if (!AGStartDevelopmentHost(&error)) NSLog(@"Development host: %@",error.localizedDescription);
    });
    controller.afterRun=^{ [host closeDisplays]; };
    if (info[@"AGDisplayGroup"] && !AGStartGroupHost(info[@"AGDisplayGroup"],container,^UIViewController *(NSString *bundle){ return controller.sharedPage.viewIfLoaded.window ? controller.sharedPage : nil; })) {
        NSLog(@"Could not open the configured App Group virtual display endpoint");
        return NO;
    }
    UIViewController *tests=nil;
#ifdef AGOV_SIM_FIXTURES
    if (localProbe) { extern UIViewController *AGLocalProbePage(void); tests=AGLocalProbePage(); }
#endif
    if (developmentHost) self.window.rootViewController=AGHostInterface(controller,tests);
    if (!developmentHost && [info[@"AGAutoRun"] boolValue]) dispatch_async(dispatch_get_main_queue(),^{
        [controller loadViewIfNeeded];[controller run:controller.runButton];
    });
    return YES;
}
@end

int main(int argc, char **argv) {
    @autoreleasepool {
        AGBypassJetsam();
        if (argc==2 && strcmp(argv[1],"--ag-ax-init")==0) {
            int (*initializeAX)(void)=dlsym(RTLD_DEFAULT,"AXInitializeMobileServices");
            return initializeAX ? initializeAX() : 78;
        }
        if (argc==2 && strcmp(argv[1],"--ag-script-worker")==0) return AGRunWorker();
        if (argc>=2 && strcmp(argv[1],"--ag-overlay-host")==0) return AGRunOverlayHost();
#ifdef AGOV_DEVICE_PROBE
        if (getenv("AGOV_STOP_OVERLAY")) { AGStopOverlayHost(); return 0; }
        if (getenv("AGOV_DETACHED_OVERLAY")) {
            NSError *error=nil;
            if (!AGStartOverlayHost(&error)) NSLog(@"[overlay-host] launch failed: %@",error.localizedDescription);
            setenv("AGOV_OVERLAY_CONTROLLER","1",1);
            unsetenv("AGOV_SDK_CASE");
            unsetenv("AGOV_SYSTEM_OVERLAY");
        }
#endif

        if ([NSBundle.mainBundle.infoDictionary[@"AGFrontBoardSystemShell"] boolValue]) {
            void *framework=dlopen("/System/Library/PrivateFrameworks/FrontBoard.framework/FrontBoard",RTLD_NOW|RTLD_GLOBAL);
            void (*initializeShell)(id)=framework ? (void(*)(id))dlsym(framework,"FBSystemShellInitialize") : NULL;
            if (!initializeShell) {
                NSLog(@"FrontBoard system shell initialization is unavailable");
                return 78;
            }
            initializeShell(nil);
        }
        return UIApplicationMain(argc, argv, nil, NSStringFromClass(AGScriptApp.class));
    }
}
