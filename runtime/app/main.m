#import <UIKit/UIKit.h>
#import "worker.h"

extern void AGOVRun(void);
extern void AGFinishGroupClient(void);
extern BOOL AGConnectGroupHost(NSString *);
extern BOOL AGStartGroupHost(NSString *,UIView *,UIViewController *(^)(NSString *));
extern void AGScriptEndSession(void);
extern void AGScriptLifecycle(NSString *event);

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
@end

@implementation AGScriptController
- (void)viewDidLoad {
    [super viewDidLoad];
    self.view.backgroundColor = UIColor.systemBackgroundColor;
    UIButton *button = [UIButton buttonWithType:UIButtonTypeSystem];
    [button setTitle:@"运行脚本" forState:UIControlStateNormal];
    [button addTarget:self action:@selector(run:) forControlEvents:UIControlEventTouchUpInside];
    UIStackView *controls=[[UIStackView alloc] initWithArrangedSubviews:@[button]];
    if ([NSBundle.mainBundle.infoDictionary[@"AGDisplayRole"] isEqual:@"host"]) {
        UIButton *share=[UIButton buttonWithType:UIButtonTypeSystem];
        [share setTitle:@"打开并共享日志页面" forState:UIControlStateNormal];
        [share addTarget:self action:@selector(sharePage) forControlEvents:UIControlEventTouchUpInside];
        [controls addArrangedSubview:share];
    }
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
            [button setTitle:@"脚本已返回" forState:UIControlStateDisabled];
        });
    });
}
@end

@interface AGScriptApp : UIResponder <UIApplicationDelegate>
@property(nonatomic,strong) UIWindow *window;
@end

@implementation AGScriptApp
- (void)applicationDidEnterBackground:(UIApplication *)app { AGScriptLifecycle(@"pause"); }
- (void)applicationWillEnterForeground:(UIApplication *)app { AGScriptLifecycle(@"resume"); }
- (BOOL)application:(UIApplication *)app didFinishLaunchingWithOptions:(NSDictionary *)options {
    self.window = [[UIWindow alloc] initWithFrame:UIScreen.mainScreen.bounds];
    AGScriptController *controller=[AGScriptController new];
    self.window.rootViewController=[NSBundle.mainBundle.infoDictionary[@"AGSuperviseScript"] boolValue] ?
        [[UINavigationController alloc] initWithRootViewController:controller] : controller;
    [self.window makeKeyAndVisible];
    NSDictionary *info=NSBundle.mainBundle.infoDictionary;
    if ([info[@"AGDisplayRole"] isEqual:@"client"]) return YES;
    UIView *container=controller.view;
#ifdef AGOV_SIM_FIXTURES
    BOOL localProbe=getenv("AGOV_LOCAL_PROBE")!=NULL;
#ifdef AGOV_DEVICE_PROBE
    localProbe=!getenv("AGOV_SDK_CASE");
#endif
    if(localProbe){
        extern UIViewController *AGLocalProbePage(void);
        UIViewController *panel=AGLocalProbePage();
        [controller addChildViewController:panel];
        panel.view.frame=container.bounds;
        panel.view.autoresizingMask=UIViewAutoresizingFlexibleWidth|UIViewAutoresizingFlexibleHeight;
        [container addSubview:panel.view];
        [panel didMoveToParentViewController:controller];
    }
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
    controller.afterRun=^{ [host closeDisplays]; };
    if (info[@"AGDisplayGroup"] && !AGStartGroupHost(info[@"AGDisplayGroup"],container,^UIViewController *(NSString *bundle){ return controller.sharedPage.viewIfLoaded.window ? controller.sharedPage : nil; })) {
        NSLog(@"Could not open the configured App Group virtual display endpoint");
        return NO;
    }
    return YES;
}
@end

int main(int argc, char **argv) {
    @autoreleasepool {
        if (argc==2 && strcmp(argv[1],"--ag-script-worker")==0) return AGRunWorker();
        return UIApplicationMain(argc, argv, nil, NSStringFromClass(AGScriptApp.class));
    }
}
