#import <UIKit/UIKit.h>
#import "../../runtime/tests/display_nodes_test.m"
#include <stdio.h>
#include <string.h>

// Built only into the simulator fixture so Go stdout and native stderr survive app termination.
__attribute__((constructor)) static void recordScriptOutput(void) {
    @autoreleasepool {
        if (getenv("AGOV_OVERLAY_HOST")) return;
        if (getenv("AGOV_SDK_CASE")) {
            extern void AGSDKProbe(char *);
            static dispatch_once_t probeOnce;
            void (^startProbe)(NSNotification *)=^(NSNotification *note) {
                if (getenv("AGOV_OVERLAY_HOST") || getenv("AGOV_OVERLAY_CONTROLLER")) return;
                dispatch_once(&probeOnce, ^{
                    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0), ^{
                        AGSDKProbe((char *)NSTemporaryDirectory().fileSystemRepresentation);
                    });
                });
            };
            [NSNotificationCenter.defaultCenter addObserverForName:UIApplicationDidBecomeActiveNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:startProbe];
            [NSNotificationCenter.defaultCenter addObserverForName:UISceneDidActivateNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:startProbe];
        }
        if (getenv("AGOV_TEST_NODES")) {
            [NSNotificationCenter.defaultCenter addObserverForName:UIApplicationDidBecomeActiveNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
                    BOOL ok=AGTestDisplayNodeRouting();
                    NSString *result=ok ? @"PASS" : @"FAIL";
                    [result writeToFile:[NSTemporaryDirectory() stringByAppendingPathComponent:@"node-routing.txt"]
                             atomically:YES encoding:NSUTF8StringEncoding error:nil];
                }];
        }
        NSString *file = @"script-console.log";
        const char *run = getenv("AGOV_DEVICE_RUN");
        if (run) {
            if (strlen(run) != 32 || strspn(run, "abcdef0123456789") != 32) return;
            file = [NSString stringWithFormat:@"sdk-trace-%s.log",run];
        }
        NSString *path = [NSTemporaryDirectory() stringByAppendingPathComponent:file];
        if (freopen(path.fileSystemRepresentation, "a", stdout)) setvbuf(stdout, NULL, _IONBF, 0);
        if (freopen(path.fileSystemRepresentation, "a", stderr)) setvbuf(stderr, NULL, _IONBF, 0);
    }
}

UIViewController *AGSDKFixture(void) {
    UIViewController *page=[UIViewController new];
    page.view.backgroundColor=UIColor.redColor;
    UIButton *button=[UIButton buttonWithType:UIButtonTypeSystem];
    button.frame=CGRectMake(10,10,100,50);
    button.accessibilityIdentifier=@"counter";
    [button setTitle:@"zero" forState:UIControlStateNormal];
    if (@available(iOS 14.0,*)) {
        [button addAction:[UIAction actionWithHandler:^(UIAction *action) {
            UIButton *sender=action.sender;
            [sender setTitle:@"one" forState:UIControlStateNormal];
        }] forControlEvents:UIControlEventTouchUpInside];
    }
    [page.view addSubview:button];
    UITextField *input=[[UITextField alloc] initWithFrame:CGRectMake(10,70,190,48)];
    input.accessibilityIdentifier=@"input";
    [page.view addSubview:input];
    UIScrollView *scroll=[[UIScrollView alloc] initWithFrame:CGRectMake(0,140,250,180)];
    scroll.contentSize=CGSizeMake(250,700);
    UILabel *mark=[[UILabel alloc] initWithFrame:CGRectMake(10,75,80,30)];
    mark.accessibilityIdentifier=@"scrollmark"; mark.text=@"scroll";
    [scroll addSubview:mark]; [page.view addSubview:scroll];
    return page;
}

// The page is linked only in diagnostic builds.
extern int AGSDKToggleLocalPreview(void);
extern int AGSDKTogglePreviewBundle(const char *bundle);
extern void AGSDKLocalProbe(const char *,const char *,const char *,const char *,const char *,const char *);
@interface AGLocalProbe : UITableViewController
@property(nonatomic,copy) NSArray<NSString *> *cases;
@property(nonatomic,strong) NSMutableDictionary *results;
@property(nonatomic,strong) NSMutableArray<NSString *> *queue;
@property(nonatomic,copy) NSString *active;
@property(nonatomic,copy) NSArray<NSString *> *target;
@end
@implementation AGLocalProbe
- (void)viewDidLoad {
    [super viewDidLoad];
    self.title=@"SDK 真机验收";
    self.cases=[@"apkctl app console device dotocr files https hud images ime imgui media motion opencv ppocr-v2 ppocr-v5 storages system uiacc utils vdisplay yolo core resource webui h264 h264-vdisplay live-h264 live-vdisplay preview-touch cross-app" componentsSeparatedByString:@" "];
    self.results=[[[NSUserDefaults standardUserDefaults] dictionaryForKey:@"probe-results"] mutableCopy] ?: [NSMutableDictionary new];
    for(NSString *name in self.results.allKeys){
        if([self.results[name][@"status"] isEqual:@"运行中"])
            self.results[name]=@{@"case":name,@"status":@"中断",@"error":@"上次运行结束前 App 已退出"};
    }
    self.navigationItem.rightBarButtonItem=[[UIBarButtonItem alloc] initWithTitle:@"全测" style:UIBarButtonItemStylePlain target:self action:@selector(all)];
    self.navigationItem.leftBarButtonItem=[[UIBarButtonItem alloc] initWithTitle:@"分享报告" style:UIBarButtonItemStylePlain target:self action:@selector(share)];
    UIButton *preview=[UIButton buttonWithType:UIButtonTypeSystem];
    preview.frame=CGRectMake(0,0,self.tableView.bounds.size.width,48);
    [preview setTitle:@"打开本机副屏" forState:UIControlStateNormal];
    [preview addTarget:self action:@selector(togglePreview:) forControlEvents:UIControlEventTouchUpInside];
    UIView *header=[[UIView alloc] initWithFrame:CGRectMake(0,0,self.tableView.bounds.size.width,96)];
    [header addSubview:preview];
    UIButton *external=[UIButton buttonWithType:UIButtonTypeSystem];
    external.frame=CGRectMake(0,48,header.bounds.size.width,48);
    [external setTitle:@"打开外部 App 副屏" forState:UIControlStateNormal];
    [external addTarget:self action:@selector(externalPreview:) forControlEvents:UIControlEventTouchUpInside];
    [header addSubview:external];
    self.tableView.tableHeaderView=header;
    self.tableView.rowHeight=UITableViewAutomaticDimension;
    self.tableView.estimatedRowHeight=62;
}
- (void)externalPreview:(UIButton *)button {
    if (self.active) return;
    UIAlertController *a=[UIAlertController alertControllerWithTitle:@"外部 App 副屏"
        message:@"使用独立预览宿主，主 App 切到后台后仍保留窗口。需要 FrontBoard 版权限；不会自动结束目标 App。" preferredStyle:UIAlertControllerStyleAlert];
    [a addTextFieldWithConfigurationHandler:^(UITextField *f) { f.text=@"com.ss.iphone.ugc.Aweme"; f.autocapitalizationType=UITextAutocapitalizationTypeNone; }];
    [a addAction:[UIAlertAction actionWithTitle:@"取消" style:UIAlertActionStyleCancel handler:nil]];
    [a addAction:[UIAlertAction actionWithTitle:@"打开／关闭" style:UIAlertActionStyleDefault handler:^(UIAlertAction *action) {
        NSString *bundle=[a.textFields.firstObject.text copy];
        self.active=@"external-preview";
        button.enabled=NO;
        dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
            int state=AGSDKTogglePreviewBundle(bundle.UTF8String);
            dispatch_async(dispatch_get_main_queue(),^{
                self.active=nil;
                button.enabled=YES;
                [button setTitle:state>0 ? @"关闭外部 App 副屏" : state==0 ? @"打开外部 App 副屏" : @"场景打开失败，查看日志" forState:UIControlStateNormal];
            });
        });
    }]];
    [self presentViewController:a animated:YES completion:nil];
}
- (void)togglePreview:(UIButton *)button {
    button.enabled=NO;
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
        int state=AGSDKToggleLocalPreview();
        dispatch_async(dispatch_get_main_queue(),^{
            [button setTitle:state>0 ? @"关闭本机副屏" : state==0 ? @"打开本机副屏" : @"打开失败，点此重试" forState:UIControlStateNormal];
            button.enabled=YES;
        });
    });
}
- (NSInteger)tableView:(UITableView *)table numberOfRowsInSection:(NSInteger)section {return self.cases.count;}
- (UITableViewCell *)tableView:(UITableView *)table cellForRowAtIndexPath:(NSIndexPath *)path{
    UITableViewCell *cell=[table dequeueReusableCellWithIdentifier:@"probe"] ?: [[UITableViewCell alloc] initWithStyle:UITableViewCellStyleSubtitle reuseIdentifier:@"probe"];
    NSString *name=self.cases[path.row]; NSDictionary *result=self.results[name];
    cell.textLabel.text=name;
    cell.detailTextLabel.numberOfLines=0;
    NSString *detail=result[@"error"] ?: result[@"packets"] ?: @"";
    cell.detailTextLabel.text=result ? [NSString stringWithFormat:@"%@  %@",result[@"status"],detail] : @"点此运行";
    cell.accessibilityIdentifier=[@"probe-" stringByAppendingString:name];
    return cell;
}
- (void)tableView:(UITableView *)table didSelectRowAtIndexPath:(NSIndexPath *)path {
    [table deselectRowAtIndexPath:path animated:YES];
    if(self.active)return;
    NSString *name=self.cases[path.row];
    if(![name isEqual:@"cross-app"]){[self begin:@[name]];return;}
    UIAlertController *a=[UIAlertController alertControllerWithTitle:@"跨 App 接管" message:@"先打开目标 App，再填写其当前页面的文字。" preferredStyle:UIAlertControllerStyleAlert];
    for(NSString *hint in @[@"Bundle ID",@"进程名",@"页面文字"]){[a addTextFieldWithConfigurationHandler:^(UITextField *f){f.placeholder=hint;f.autocapitalizationType=UITextAutocapitalizationTypeNone;}];}
    [a addAction:[UIAlertAction actionWithTitle:@"取消" style:UIAlertActionStyleCancel handler:nil]];
    [a addAction:[UIAlertAction actionWithTitle:@"运行" style:UIAlertActionStyleDefault handler:^(UIAlertAction *action){
        self.target=@[a.textFields[0].text ?: @"",a.textFields[1].text ?: @"",a.textFields[2].text ?: @""];
        [self begin:@[name]];
    }]];
    [self presentViewController:a animated:YES completion:nil];
}
- (void)all {if(!self.active)[self begin:self.cases];}
- (void)begin:(NSArray *)names{
    self.queue=[names mutableCopy];
    for(NSString *name in names)[self.results removeObjectForKey:name];
    [self next];
}
- (void)save {
    [[NSUserDefaults standardUserDefaults] setObject:self.results forKey:@"probe-results"];
    [self.tableView reloadData];
}
- (void)next {
    self.active=self.queue.firstObject;
    self.navigationItem.rightBarButtonItem.enabled=!self.active;
    if(!self.active){self.title=@"SDK 真机验收";return;}
    NSString *name=self.active;
    [self.queue removeObjectAtIndex:0];
    self.title=[NSString stringWithFormat:@"正在测 %@",name];
    self.results[name]=@{@"case":name,@"status":@"运行中"};
    [self save];
    NSArray *target=self.target ?: @[@"",@"",@""];
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0), ^{
        NSString *run=[[NSUUID.UUID.UUIDString stringByReplacingOccurrencesOfString:@"-" withString:@""] lowercaseString];
        NSString *dir=NSTemporaryDirectory();
        AGSDKLocalProbe(dir.fileSystemRepresentation,name.UTF8String,run.UTF8String,[target[0] UTF8String],[target[1] UTF8String],[target[2] UTF8String]);
        NSString *prefix=[dir stringByAppendingPathComponent:[@"sdk-" stringByAppendingString:run]];
        NSString *file=[prefix stringByAppendingString:@".json"];
        NSData *data=[NSData dataWithContentsOfFile:file];
        NSDictionary *result=data?[NSJSONSerialization JSONObjectWithData:data options:0 error:nil]:nil;
        [[NSFileManager defaultManager] removeItemAtPath:file error:nil];
        if([name isEqual:@"h264"])[[NSFileManager defaultManager] removeItemAtPath:[prefix stringByAppendingString:@".h264"] error:nil];
        dispatch_async(dispatch_get_main_queue(), ^{
            self.results[name]=result ?: @{@"case":name,@"status":@"无回执"};
            [self save];[self next];
        });
    });
}
- (void)share {
    NSData *data=[NSJSONSerialization dataWithJSONObject:self.results options:NSJSONWritingPrettyPrinted error:nil];
    NSURL *url=[NSURL fileURLWithPath:[NSTemporaryDirectory() stringByAppendingPathComponent:@"sdk-report.json"]];
    if(![data writeToURL:url atomically:YES])return;
    UIActivityViewController *v=[[UIActivityViewController alloc] initWithActivityItems:@[url] applicationActivities:nil];
    v.popoverPresentationController.barButtonItem=self.navigationItem.leftBarButtonItem;
    [self presentViewController:v animated:YES completion:nil];
}
@end
UIViewController *AGLocalProbePage(void){
    return [[UINavigationController alloc] initWithRootViewController:[[AGLocalProbe alloc] initWithStyle:UITableViewStyleInsetGrouped]];
}
