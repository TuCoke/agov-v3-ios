#import <UIKit/UIKit.h>
#import "../../runtime/tests/display_nodes_test.m"
#include <stdio.h>

// Built only into the simulator fixture so Go stdout and native stderr survive app termination.
__attribute__((constructor)) static void recordScriptOutput(void) {
    @autoreleasepool {
        if (getenv("AGOV_TEST_NODES")) {
            [NSNotificationCenter.defaultCenter addObserverForName:UIApplicationDidBecomeActiveNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
                    BOOL ok=AGTestDisplayNodeRouting();
                    NSString *result=ok ? @"PASS" : @"FAIL";
                    [result writeToFile:[NSTemporaryDirectory() stringByAppendingPathComponent:@"node-routing.txt"]
                             atomically:YES encoding:NSUTF8StringEncoding error:nil];
                }];
        }
        NSString *path = [NSTemporaryDirectory() stringByAppendingPathComponent:@"script-console.log"];
        if (freopen(path.fileSystemRepresentation, "a", stdout)) setvbuf(stdout, NULL, _IONBF, 0);
        if (freopen(path.fileSystemRepresentation, "a", stderr)) setvbuf(stderr, NULL, _IONBF, 0);
    }
}
