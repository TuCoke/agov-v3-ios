#ifdef AGOV_DEVICE_PROBE
#import <Foundation/Foundation.h>
#include <dlfcn.h>
#include <unistd.h>
#include <stdlib.h>

// Runs before Go's default-priority constructors in the diagnostic child.
// Reuses the installed executable's trusted executable mapping.
__attribute__((constructor(101)))
static void AGFrontBoardBootstrapProbe(void) {
    if (!getenv("AGOV_FRONTBOARD_BOOTSTRAP_CHILD")) return;
    alarm(8);
    @autoreleasepool {
        NSLog(@"[FrontBoard bootstrap] early child uid=%d euid=%d",getuid(),geteuid());
        if (geteuid()!=0) _exit(77);
        void *framework=dlopen("/System/Library/PrivateFrameworks/FrontBoard.framework/FrontBoard",RTLD_NOW|RTLD_GLOBAL);
        void (*initialize)(id)=framework ? (void(*)(id))dlsym(framework,"FBSystemShellInitialize") : NULL;
        if (!initialize) _exit(78);
        initialize(nil);
        NSLog(@"[FrontBoard bootstrap] early native initialization completed");
        _exit(0);
    }
}
#endif
