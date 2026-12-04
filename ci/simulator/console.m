#import <UIKit/UIKit.h>
#import "../../runtime/tests/display_nodes_test.m"
#include <stdio.h>
#include <string.h>

// Built only into the simulator fixture so Go stdout and native stderr survive app termination.
__attribute__((constructor)) static void recordScriptOutput(void) {
    @autoreleasepool {
        if (getenv("AGOV_SDK_CASE")) {
            extern void AGSDKProbe(char *);
            [NSNotificationCenter.defaultCenter addObserverForName:UIApplicationDidBecomeActiveNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
                    static dispatch_once_t once;
                    dispatch_once(&once, ^{
                        dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0), ^{
                            AGSDKProbe((char *)NSTemporaryDirectory().fileSystemRepresentation);
                        });
                    });
                }];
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
