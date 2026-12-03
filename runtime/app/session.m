#import <Foundation/Foundation.h>
#import <JavaScriptCore/JavaScriptCore.h>
#import <UIKit/UIKit.h>

#import "worker.h"
static NSMutableDictionary<NSNumber *,void (^)(int)> *acknowledgements;
static AGEventHandler eventHandler;
typedef void (*AGRequestEventHandler)(uint64_t, void *, size_t, void *, size_t);
static AGRequestEventHandler requestHandler;
static NSMutableSet<NSNumber *> *pendingEvents;
static uint64_t nextEvent;

void AGRegisterScriptEventsV2(AGRequestEventHandler handler) {
    void (^install)(void)=^{ requestHandler=handler; };
    if (NSThread.isMainThread) install(); else dispatch_sync(dispatch_get_main_queue(),install);
}

// Never wait for Go on the UIKit thread. A callback may itself call Eval.
void AGScriptAcknowledgeEvent(uint64_t identifier, int status) {
    dispatch_async(dispatch_get_main_queue(), ^{
        NSNumber *key=@(identifier);
        void (^finish)(int)=acknowledgements[key];
        if (finish) { [acknowledgements removeObjectForKey:key]; finish(status); return; }
        if (![pendingEvents containsObject:key]) return;
        [pendingEvents removeObject:key];
        if (status) NSLog(@"Script event %llu failed (%d)",(unsigned long long)identifier,status);
    });
}
// Pages are owned by their script context and are released together on return.
static NSMutableDictionary<NSString *, UIViewController *> *pages;
static UIWindow *applicationWindow(void) {
    return UIApplication.sharedApplication.delegate.window;
}
static UIViewController *topController(void) {
    UIViewController *controller=applicationWindow().rootViewController;
    while (controller.presentedViewController) controller=controller.presentedViewController;
    if ([controller isKindOfClass:UINavigationController.class])
        return ((UINavigationController *)controller).visibleViewController;
    return controller;
}
static void closePage(NSString *identifier) {
    UIViewController *page=pages[identifier];
    [page willMoveToParentViewController:nil];
    [page.viewIfLoaded removeFromSuperview];
    [page removeFromParentViewController];
    [pages removeObjectForKey:identifier];
}
static BOOL openPage(NSString *identifier) {
    if (pages[identifier]) return YES;
    UIViewController *parent=topController();
    if (!parent) return NO;
    UIViewController *page=[UIViewController new];
    [parent addChildViewController:page];
    page.view.frame=parent.view.bounds;
    page.view.autoresizingMask=UIViewAutoresizingFlexibleWidth | UIViewAutoresizingFlexibleHeight;
    page.view.backgroundColor=UIColor.systemBackgroundColor;
    [parent.view addSubview:page.view];
    [page didMoveToParentViewController:parent];
    if (!pages) pages=[NSMutableDictionary dictionary];
    pages[identifier]=page;
    return YES;
}

static NSMutableDictionary<NSString *, JSContext *> *contexts;

static void sendEvent(NSString *context, NSString *message) {
    if (AGForwardWorkerEvent(context,message) || (!eventHandler && !requestHandler)) return;
    NSData *idBytes = [context dataUsingEncoding:NSUTF8StringEncoding];
    NSData *value = [message dataUsingEncoding:NSUTF8StringEncoding];
    if (requestHandler) {
        BOOL wait=[context isEqual:@"__autogo_lifecycle__"] && ([message isEqual:@"pause"] || [message isEqual:@"stop"]);
        uint64_t identifier=wait ? ++nextEvent : 0;
        if (wait) {
            if (!pendingEvents) pendingEvents=[NSMutableSet set];
            NSNumber *key=@(identifier);
            [pendingEvents addObject:key];
            dispatch_after(dispatch_time(DISPATCH_TIME_NOW,5*NSEC_PER_SEC),dispatch_get_main_queue(),^{
                if (![pendingEvents containsObject:key]) return;
                [pendingEvents removeObject:key];
                NSLog(@"Timed out waiting for script event %@",key);
            });
        }
        requestHandler(identifier,(void *)idBytes.bytes,idBytes.length,(void *)value.bytes,value.length);
    } else {
        eventHandler((void *)idBytes.bytes,idBytes.length,(void *)value.bytes,value.length);
    }
}

// Called by the independent event reader, never by the UIKit queue.
BOOL AGDispatchWorkerEvent(NSString *context,NSString *message,BOOL wait) {
    dispatch_semaphore_t completed=dispatch_semaphore_create(0);
    __block BOOL ok=YES;
    __block NSNumber *key=nil;
    dispatch_sync(dispatch_get_main_queue(),^{
        if (!requestHandler) return;
        NSData *k=[context dataUsingEncoding:NSUTF8StringEncoding], *v=[message dataUsingEncoding:NSUTF8StringEncoding];
        if (wait) {
            key=@(++nextEvent);
            if (!acknowledgements) acknowledgements=[NSMutableDictionary dictionary];
            acknowledgements[key]=^(int status){ ok=status==0; dispatch_semaphore_signal(completed); };
        }
        requestHandler(key.unsignedLongLongValue,(void *)k.bytes,k.length,(void *)v.bytes,v.length);
    });
    if (key && dispatch_semaphore_wait(completed,dispatch_time(DISPATCH_TIME_NOW,5*NSEC_PER_SEC))) {
        dispatch_sync(dispatch_get_main_queue(),^{ [acknowledgements removeObjectForKey:key]; });
        return NO;
    }
    return ok;
}

void AGScriptEndSession(void) {
    NSCAssert(NSThread.isMainThread, @"Session teardown requires main thread");
    for (NSString *key in pages.allKeys) closePage(key);
    [contexts removeAllObjects];
    contexts=nil;
    eventHandler=NULL;
    requestHandler=NULL;
    [pendingEvents removeAllObjects];
}

void AGScriptLifecycle(NSString *event) {
    if ([NSBundle.mainBundle.infoDictionary[@"AGSuperviseScript"] boolValue]) return;
    if (requestHandler || eventHandler || contexts) sendEvent(@"__autogo_lifecycle__",event);
}

extern void AGInstallUIKitBridge(JSContext *context);

static JSContext *contextFor(NSString *identifier) {
    if (!contexts) contexts=[NSMutableDictionary dictionary];
    JSContext *js=contexts[identifier];
    if (js) return js;
    js=[JSContext new];
    AGInstallUIKitBridge(js);
    js[@"go"]=@{@"send":^(NSString *message) { sendEvent(identifier,message ?: @""); }};
    js[@"print"]=^(NSString *line) {
        NSLog(@"[script] %@", line);
        [NSNotificationCenter.defaultCenter postNotificationName:@"AGScriptLog" object:line ?: @""];
    };
    void (^runOnUI)(JSValue *)=^(JSValue *callback) { [callback callWithArguments:@[]]; };
    js[@"app"]=@{
        @"window":^UIWindow *{ return applicationWindow(); },
        @"rootViewController":^UIViewController *{ return applicationWindow().rootViewController; },
        @"topViewController":^UIViewController *{ return topController(); },
        @"rootView":^UIView *{ return applicationWindow().rootViewController.view; },
        @"runOnMain":runOnUI
    };
    js[@"scriptUi"]=@{
        @"open":^BOOL{ return openPage(identifier); },
        @"openAndWait":^BOOL(double timeout){ return openPage(identifier); },
        @"awaitReady":^BOOL(double timeout){ return pages[identifier].view.window != nil; },
        @"isReady":^BOOL{ return pages[identifier].view.window != nil; },
        @"getRoot":^UIView *{ return pages[identifier].view; },
        @"getContext":^UIViewController *{ return pages[identifier]; },
        @"getActivity":^UIViewController *{ return pages[identifier]; },
        @"getViewController":^UIViewController *{ return pages[identifier]; },
        @"runOnUiThread":runOnUI,
        @"clear":^{ for (UIView *view in pages[identifier].view.subviews) [view removeFromSuperview]; },
        @"close":^{ closePage(identifier); }
    };
    contexts[identifier]=js;
    return js;
}

// Data is length-delimited so script results can contain embedded NUL.
int AGScriptEval(const void *identifier,size_t idLength,const void *source,size_t length,void **out,size_t *outSize, AGEventHandler handler) {
    @autoreleasepool {
        NSString *key=[[NSString alloc] initWithBytes:identifier length:idLength encoding:NSUTF8StringEncoding];
        NSString *script=[[NSString alloc] initWithBytes:source length:length encoding:NSUTF8StringEncoding];
        *out=NULL; *outSize=0;
        if (!key || !script) return 2;
        __block NSString *result;
        __block int status=0;
        void (^eval)(void)=^{
            eventHandler=handler;
            JSContext *js=contextFor(key);
            js.exception=nil;
            JSValue *value=[js evaluateScript:script];
            result=value.isUndefined ? @"" : value.toString;
            if (js.exception) { result=js.exception.toString; js.exception=nil; status=4; }
        };
        NSDictionary *remote=AGWorkerEval(key,script);
        if (remote) { result=remote[@"value"]; status=[remote[@"status"] intValue]; }
        else if (NSThread.isMainThread) eval(); else dispatch_sync(dispatch_get_main_queue(),eval);
        NSData *bytes=[result dataUsingEncoding:NSUTF8StringEncoding];
        if (bytes.length) {
            *out=malloc(bytes.length);
            if (!*out) return 3;
            memcpy(*out,bytes.bytes,bytes.length);
            *outSize=bytes.length;
        }
        return status;
    }
}
