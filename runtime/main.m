#import <Foundation/Foundation.h>
#include <stdlib.h>
extern void AGOVRun(void);
int main(void) {
    @autoreleasepool {
        dispatch_async(dispatch_get_global_queue(DISPATCH_QUEUE_PRIORITY_DEFAULT, 0), ^{
            AGOVRun();
            exit(0);
        });
        [[NSRunLoop mainRunLoop] run];
    }
    return 0;
}
