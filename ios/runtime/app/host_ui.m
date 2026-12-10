#import "host_ui.h"
#import "overlay_runner.h"
#import <TargetConditionals.h>
#include <arpa/inet.h>
#include <ifaddrs.h>
#include <objc/message.h>

static NSString *hostLanAddress(void) {
    NSString *fallback = nil;
    struct ifaddrs *addrs = NULL;
    if (getifaddrs(&addrs) == 0) {
        for (struct ifaddrs *p = addrs; p != NULL; p = p->ifa_next) {
            if (!p->ifa_addr || p->ifa_addr->sa_family != AF_INET) continue;
            char buf[INET_ADDRSTRLEN] = {0};
            struct sockaddr_in *sin = (struct sockaddr_in *)p->ifa_addr;
            if (!inet_ntop(AF_INET, &sin->sin_addr, buf, sizeof(buf))) continue;
            NSString *ip = @(buf);
            if ([ip hasPrefix:@"127."]) continue;
            if (p->ifa_name && strcmp(p->ifa_name, "en0") == 0) {
                freeifaddrs(addrs);
                return [NSString stringWithFormat:@"%@:8820", ip];
            }
            if (!fallback) fallback = [NSString stringWithFormat:@"%@:8820", ip];
        }
        freeifaddrs(addrs);
    }
    return fallback ?: @"127.0.0.1:8820";
}

static void hostRequest(NSString *route, NSString *method, NSData *body, void (^done)(NSData *,NSString *)) {
    const char *token=getenv("AGOV_DEV_TOKEN");
    if (!token) { done(nil,@"请先在 IDE 点击「连接 iPhone」，再上传项目。"); return; }
    NSMutableURLRequest *request=[NSMutableURLRequest requestWithURL:[NSURL URLWithString:[@"http://127.0.0.1:8820" stringByAppendingString:route]]];
    request.HTTPMethod=method; request.HTTPBody=body; request.timeoutInterval=8;
    [request setValue:[@"Bearer " stringByAppendingString:@(token)] forHTTPHeaderField:@"Authorization"];
    [[[NSURLSession sharedSession] dataTaskWithRequest:request completionHandler:^(NSData *data,NSURLResponse *response,NSError *error){
        NSString *failure=error.localizedDescription;
        if (!failure && ((NSHTTPURLResponse *)response).statusCode!=200)
            failure=[[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding] ?: @"宿主请求失败";
        dispatch_async(dispatch_get_main_queue(),^{done(data,failure);});
    }] resume];
}

@interface AGHostLogs : UIViewController
@property(nonatomic,strong) UITextView *text;
@property(nonatomic,strong) NSTimer *timer;
@property(nonatomic) BOOL loading;
@end
@implementation AGHostLogs
- (void)viewDidLoad {
    [super viewDidLoad]; self.title=@"运行日志";
    self.text=[[UITextView alloc] initWithFrame:self.view.bounds];
    self.text.autoresizingMask=UIViewAutoresizingFlexibleWidth|UIViewAutoresizingFlexibleHeight;
    self.text.editable=NO; self.text.font=[UIFont monospacedSystemFontOfSize:12 weight:UIFontWeightRegular];
    self.text.backgroundColor=UIColor.systemBackgroundColor;
    [self.view addSubview:self.text];
    self.navigationItem.rightBarButtonItem=[[UIBarButtonItem alloc] initWithTitle:@"分享" style:0 target:self action:@selector(share)];
}
- (void)viewDidAppear:(BOOL)animated {
    [super viewDidAppear:animated]; [self refresh];
    __weak AGHostLogs *weak=self;
    self.timer=[NSTimer scheduledTimerWithTimeInterval:1 repeats:YES block:^(NSTimer *timer){[weak refresh];}];
}
- (void)viewWillDisappear:(BOOL)animated {[super viewWillDisappear:animated];[self.timer invalidate];self.timer=nil;}
- (void)refresh {
    if (self.loading) return; self.loading=YES;
    hostRequest(@"/v1/log",@"GET",nil,^(NSData *data,NSString *failure){
        self.loading=NO;
        NSString *text=failure ?: [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
        if (![self.text.text isEqual:text]) {self.text.text=text.length ? text : @"暂无脚本输出";[self.text scrollRangeToVisible:NSMakeRange(self.text.text.length,0)];}
    });
}
- (void)share {
    UIActivityViewController *sheet=[[UIActivityViewController alloc] initWithActivityItems:@[self.text.text ?: @""] applicationActivities:nil];
    sheet.popoverPresentationController.barButtonItem=self.navigationItem.rightBarButtonItem;
    [self presentViewController:sheet animated:YES completion:nil];
}
@end

@interface AGHostApplications : UITableViewController <UISearchResultsUpdating>
@property(nonatomic,copy) NSArray<NSDictionary *> *apps;
@property(nonatomic,copy) NSArray<NSDictionary *> *filtered;
@property(nonatomic,strong) UISearchController *search;
@end
@implementation AGHostApplications
- (void)viewDidLoad {
    [super viewDidLoad]; self.title=@"选择副屏 App";
    self.search=[[UISearchController alloc] initWithSearchResultsController:nil];
    self.search.searchResultsUpdater=self;self.search.obscuresBackgroundDuringPresentation=NO;
    self.navigationItem.searchController=self.search; self.definesPresentationContext=YES;
    hostRequest(@"/v1/apps",@"GET",nil,^(NSData *data,NSString *failure){
        id value=data ? [NSJSONSerialization JSONObjectWithData:data options:0 error:nil] : nil;
        self.apps=[value isKindOfClass:NSArray.class] ? value : @[];
        self.filtered=self.apps;[self.tableView reloadData];
        if (failure) self.navigationItem.prompt=failure;
    });
}
- (void)updateSearchResultsForSearchController:(UISearchController *)search {
    NSString *query=search.searchBar.text ?: @"";
    self.filtered=query.length ? [self.apps filteredArrayUsingPredicate:[NSPredicate predicateWithBlock:^BOOL(NSDictionary *app,NSDictionary *bindings){
        return [app[@"AppName"] localizedCaseInsensitiveContainsString:query] || [app[@"PackageName"] localizedCaseInsensitiveContainsString:query];
    }]] : self.apps;
    [self.tableView reloadData];
}
- (NSInteger)tableView:(UITableView *)table numberOfRowsInSection:(NSInteger)section {return self.filtered.count;}
- (UITableViewCell *)tableView:(UITableView *)table cellForRowAtIndexPath:(NSIndexPath *)path {
    UITableViewCell *cell=[table dequeueReusableCellWithIdentifier:@"app"] ?: [[UITableViewCell alloc] initWithStyle:UITableViewCellStyleSubtitle reuseIdentifier:@"app"];
    NSDictionary *app=self.filtered[path.row]; cell.textLabel.text=app[@"AppName"];cell.detailTextLabel.text=app[@"PackageName"];
    cell.accessoryType=UITableViewCellAccessoryDisclosureIndicator; return cell;
}
- (void)tableView:(UITableView *)table didSelectRowAtIndexPath:(NSIndexPath *)path {
    [table deselectRowAtIndexPath:path animated:YES];
    NSDictionary *app=self.filtered[path.row];
    UIAlertController *alert=[UIAlertController alertControllerWithTitle:app[@"AppName"] message:@"将结束当前测试脚本，打开该 App 的独立预览。目标 App 可能需要重新创建场景，未保存的页面不保证保留。" preferredStyle:UIAlertControllerStyleAlert];
    [alert addAction:[UIAlertAction actionWithTitle:@"取消" style:UIAlertActionStyleCancel handler:nil]];
    [alert addAction:[UIAlertAction actionWithTitle:@"打开副屏" style:UIAlertActionStyleDefault handler:^(UIAlertAction *action){
        NSData *body=[NSJSONSerialization dataWithJSONObject:@{@"bundle":app[@"PackageName"]} options:0 error:nil];
        hostRequest(@"/v1/preview",@"POST",body,^(NSData *data,NSString *failure){ self.navigationItem.prompt=failure ?: @"预览已启动；在标题栏放大、还原，内容区域可触摸"; });
    }]];
    [self presentViewController:alert animated:YES completion:nil];
}
@end

@interface AGHostHome : UITableViewController
@property(nonatomic,strong) UIViewController *script;
@property(nonatomic,copy) NSString *status;
@property(nonatomic,strong) NSTimer *timer;
@property(nonatomic) BOOL loading;
@end
@implementation AGHostHome
- (void)viewDidLoad {
    [super viewDidLoad];self.navigationItem.title=@"AutoAgent";self.status=@"正在查询运行状态…";
    self.navigationItem.rightBarButtonItem=[[UIBarButtonItem alloc] initWithBarButtonSystemItem:UIBarButtonSystemItemRefresh target:self action:@selector(refresh)];
    self.tableView.rowHeight=UITableViewAutomaticDimension;self.tableView.estimatedRowHeight=60;
}
- (void)viewDidAppear:(BOOL)animated {
    [super viewDidAppear:animated];[self refresh];__weak AGHostHome *weak=self;
    self.timer=[NSTimer scheduledTimerWithTimeInterval:2 repeats:YES block:^(NSTimer *timer){[weak refresh];}];
}
- (void)viewWillDisappear:(BOOL)animated {[super viewWillDisappear:animated];[self.timer invalidate];self.timer=nil;}
- (void)refresh {
    if(self.loading)return;self.loading=YES;
    hostRequest(@"/v1/status",@"GET",nil,^(NSData *data,NSString *failure){
        self.loading=NO;NSDictionary *state=data ? [NSJSONSerialization JSONObjectWithData:data options:0 error:nil] : nil;
        self.status=failure ?: ([state[@"running"] boolValue] ? [NSString stringWithFormat:@"脚本运行中 · PID %@",state[@"pid"]] : @"宿主已连接 · 脚本未运行");
        [self.tableView reloadData];
    });
}
- (NSInteger)numberOfSectionsInTableView:(UITableView *)table {return 3;}
- (NSInteger)tableView:(UITableView *)table numberOfRowsInSection:(NSInteger)section {return section==0 ? 2 : section==1 ? 3 : 2;}
- (NSString *)tableView:(UITableView *)table titleForHeaderInSection:(NSInteger)section {return @[@"设备与连接",@"脚本",@"副屏"][section];}
- (UITableViewCell *)tableView:(UITableView *)table cellForRowAtIndexPath:(NSIndexPath *)path {
    UITableViewCell *cell=[table dequeueReusableCellWithIdentifier:@"home"] ?: [[UITableViewCell alloc] initWithStyle:UITableViewCellStyleSubtitle reuseIdentifier:@"home"];
    cell.detailTextLabel.numberOfLines=0;cell.detailTextLabel.text=nil;cell.accessoryType=UITableViewCellAccessoryNone;
    if(path.section==0) {
        cell.textLabel.text=path.row==0 ? [NSString stringWithFormat:@"%@ · iOS %@",UIDevice.currentDevice.model,UIDevice.currentDevice.systemVersion] : self.status;
        cell.detailTextLabel.text=path.row==0 ? [NSString stringWithFormat:@"宿主 %@ (%@)",NSBundle.mainBundle.infoDictionary[@"CFBundleShortVersionString"],NSBundle.mainBundle.infoDictionary[@"CFBundleVersion"]] : [NSString stringWithFormat:@"局域网直连: %@（无需 iTunes）", hostLanAddress()];
    } else if(path.section==1) {
        cell.textLabel.text=@[@"启动已上传项目",@"停止项目与预览",@"运行 IPA 内置脚本"][path.row];
    } else {
        cell.textLabel.text=path.row==0 ? @"选择已安装 App 打开副屏" : @"副屏操作说明";
        cell.accessoryType=UITableViewCellAccessoryDisclosureIndicator;
    }
    return cell;
}
- (void)tableView:(UITableView *)table didSelectRowAtIndexPath:(NSIndexPath *)path {
    [table deselectRowAtIndexPath:path animated:YES];
    if(path.section==1) {
        hostRequest(path.row==0 ? @"/v1/start" : path.row==1 ? @"/v1/stop" : @"/v1/builtin",@"POST",nil,^(NSData *data,NSString *failure){
            if(failure){self.status=failure;[self.tableView reloadData];}else [self refresh];
        });
    } else if(path.section==2 && path.row==0) {
        [self.navigationController pushViewController:[[AGHostApplications alloc] initWithStyle:UITableViewStyleInsetGrouped] animated:YES];
    } else if(path.section==2) {
        UIAlertController *alert=[UIAlertController alertControllerWithTitle:@"副屏操作" message:@"标题栏可放大、还原和最小化，内容区域接收点击与滑动。后台脚本按 displayId 操作。跨 App 场景能力依赖设备授权，失败会显示日志，不会标记为通过。" preferredStyle:UIAlertControllerStyleAlert];
        [alert addAction:[UIAlertAction actionWithTitle:@"知道了" style:0 handler:nil]];[self presentViewController:alert animated:YES completion:nil];
    }
}
@end

UIViewController *AGHostInterface(UIViewController *scriptController,UIViewController *tests) {
    AGHostHome *home=[[AGHostHome alloc] initWithStyle:UITableViewStyleInsetGrouped]; home.script=scriptController;
    UINavigationController *main=[[UINavigationController alloc] initWithRootViewController:home];
    if (TARGET_OS_SIMULATOR) main=[[UINavigationController alloc] initWithRootViewController:scriptController];
    main.tabBarItem=[[UITabBarItem alloc] initWithTitle:@"运行" image:[UIImage systemImageNamed:@"play.circle"] tag:0];
    UINavigationController *logs=[[UINavigationController alloc] initWithRootViewController:[AGHostLogs new]];
    logs.tabBarItem=[[UITabBarItem alloc] initWithTitle:@"日志" image:[UIImage systemImageNamed:@"doc.text"] tag:1];
    NSMutableArray *tabs=[NSMutableArray arrayWithObjects:main,logs,nil];
    if(tests){tests.tabBarItem=[[UITabBarItem alloc] initWithTitle:@"SDK 验收" image:[UIImage systemImageNamed:@"checkmark.circle"] tag:2];tests.tabBarItem.accessibilityIdentifier=@"sdk-acceptance-tab";[tabs addObject:tests];}
    UITabBarController *root=[UITabBarController new];root.viewControllers=tabs;return root;
}
