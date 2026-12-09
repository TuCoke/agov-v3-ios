#import <Foundation/Foundation.h>
#import "jetsam_guard.h"
#import "overlay_runner.h"

// Standalone agoverlayd binary entrypoint for the 3-binary iOS bundle layout
// (AGScript / agoverlayd / floatball).
int main(int argc, char **argv) {
    @autoreleasepool {
        AGBypassJetsam();
        return AGRunOverlayHost();
    }
}
