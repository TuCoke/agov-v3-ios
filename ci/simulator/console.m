#import <Foundation/Foundation.h>
#include <stdio.h>

// Built only into the simulator fixture so Go stdout and native stderr survive app termination.
__attribute__((constructor)) static void recordScriptOutput(void) {
    @autoreleasepool {
        NSString *path = [NSTemporaryDirectory() stringByAppendingPathComponent:@"script-console.log"];
        if (freopen(path.fileSystemRepresentation, "a", stdout)) setvbuf(stdout, NULL, _IONBF, 0);
        if (freopen(path.fileSystemRepresentation, "a", stderr)) setvbuf(stderr, NULL, _IONBF, 0);
    }
}
