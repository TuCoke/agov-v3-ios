//go:build ios && sdkprobe

#import <UIKit/UIKit.h>
#include <stdlib.h>
#include <unistd.h>
#include <objc/runtime.h>
#include <dlfcn.h>

extern NSDictionary *AGCaptureProbe(NSArray *, int, int);
char *acceptanceNativeDiagnostics(void) {
    @autoreleasepool {
        __block NSDictionary *report;
        void (^work)(void)=^{
            UIScreen *screen=UIScreen.mainScreen;
            CGSize size=screen.nativeBounds.size;
            dlopen("/System/Library/PrivateFrameworks/AXRuntime.framework/AXRuntime",RTLD_NOW|RTLD_GLOBAL);
            NSMutableArray *axSelectors=[NSMutableArray array];
            Class ax=NSClassFromString(@"AXElement");
            for(int meta=0;meta<2;meta++){
                unsigned count=0;Method *methods=class_copyMethodList(meta ? object_getClass(ax) : ax,&count);
                for(unsigned i=0;i<count;i++){
                    NSString *name=NSStringFromSelector(method_getName(methods[i]));
                    if([name rangeOfString:@"app" options:NSCaseInsensitiveSearch].location!=NSNotFound ||
                       [name rangeOfString:@"pid" options:NSCaseInsensitiveSearch].location!=NSNotFound ||
                       [name rangeOfString:@"context" options:NSCaseInsensitiveSearch].location!=NSNotFound)
                        [axSelectors addObject:@{@"selector":name,@"classMethod":@(meta),@"types":@(method_getTypeEncoding(methods[i]))}];
                }
                free(methods);
            }
            report=[@{@"uid":@(getuid()),@"euid":@(geteuid()),
                @"capture":AGCaptureProbe(@[@"LCD",@"TVOut"],(int)size.width,(int)size.height),
                @"bundle":NSBundle.mainBundle.bundleIdentifier ?: @"",
                @"applicationState":@(UIApplication.sharedApplication.applicationState),
                @"scenes":@(UIApplication.sharedApplication.connectedScenes.count)} retain];
            NSMutableDictionary *extended=[report mutableCopy];extended[@"axSelectors"]=axSelectors;[report release];report=extended;
        };
        if(NSThread.isMainThread)work();else dispatch_sync(dispatch_get_main_queue(),work);
        NSData *data=[NSJSONSerialization dataWithJSONObject:report options:0 error:NULL];
        char *result=data ? strndup(data.bytes,data.length) : strdup("{}");
        [report release];
        return result;
    }
}
