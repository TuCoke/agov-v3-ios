#import <UIKit/UIKit.h>
#import "jetsam_guard.h"
#import "system_overlay.h"

// Standalone floatball binary entrypoint for the 3-binary iOS bundle layout.
// Renders the floating control ball and forwards pause/resume/stop events over
// the shared overlay socket (/tmp/agov_overlay.sock or AGOV_OVERLAY_SOCK).
@interface AGFloatballApp : UIResponder <UIApplicationDelegate>
@property(nonatomic, strong) AGSystemOverlay *overlay;
@end

@implementation AGFloatballApp
- (BOOL)application:(UIApplication *)application didFinishLaunchingWithOptions:(NSDictionary *)launchOptions {
    AGBypassJetsam();
    self.overlay = [AGSystemOverlay new];
    NSError *error = nil;
    if (![self.overlay start:&error]) {
        NSLog(@"[floatball] system overlay start failed: %@", error.localizedDescription);
        return NO;
    }
    return YES;
}
@end

int main(int argc, char **argv) {
    @autoreleasepool {
        AGBypassJetsam();
        return UIApplicationMain(argc, argv, nil, NSStringFromClass(AGFloatballApp.class));
    }
}
