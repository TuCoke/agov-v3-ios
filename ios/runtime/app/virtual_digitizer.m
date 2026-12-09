#import "virtual_digitizer.h"
#import "jetsam_guard.h"
#import "preview.h"
#import <mach/mach_time.h>
#include <dlfcn.h>

typedef CFTypeRef AGHIDRef;
typedef struct {
    void (*notify)(void *,void *,void *,uint32_t,CFTypeRef);
    bool (*setProperty)(void *,void *,void *,CFStringRef,CFTypeRef);
    CFTypeRef (*copyProperty)(void *,void *,void *,CFStringRef);
    AGHIDRef (*copyEvent)(void *,void *,void *,uint32_t,AGHIDRef,uint32_t);
    int32_t (*setOutput)(void *,void *,void *,AGHIDRef);
} AGServiceCallbacks;

static AGHIDRef client,service;
static NSMutableDictionary<NSString *,NSDictionary *> *contacts;
static NSDictionary *properties;
static CFAbsoluteTime createdAt;
static AGHIDRef (*createHand)(CFAllocatorRef,uint64_t,uint32_t,uint32_t,uint32_t,uint32_t,uint32_t,double,double,double,double,double,bool,bool,uint32_t);
static AGHIDRef (*createFinger)(CFAllocatorRef,uint64_t,uint32_t,uint32_t,uint32_t,double,double,double,double,double,bool,bool,uint32_t);
static void (*appendEvent)(AGHIDRef,AGHIDRef,uint32_t);
static void (*setInteger)(AGHIDRef,uint32_t,int64_t);
static bool (*dispatchEvent)(AGHIDRef,AGHIDRef);

static BOOL fail(NSError **error,NSString *message) {
    if (error) *error=[NSError errorWithDomain:@"dev.gomaton.digitizer" code:1
        userInfo:@{NSLocalizedDescriptionKey:message}];
    return NO;
}
static void notify(void *a,void *b,void *c,uint32_t d,CFTypeRef e) {}
static bool setProperty(void *a,void *b,void *c,CFStringRef key,CFTypeRef value) { return false; }
static CFTypeRef copyProperty(void *a,void *b,void *c,CFStringRef key) {
    @autoreleasepool {
        id value=properties[(__bridge NSString *)key];
        return value ? CFRetain((__bridge CFTypeRef)value) : NULL;
    }
}
static AGHIDRef copyEvent(void *a,void *b,void *c,uint32_t type,AGHIDRef matching,uint32_t options) { return NULL; }
static int32_t setOutput(void *a,void *b,void *c,AGHIDRef event) { return (int32_t)0xe00002c7; }
static AGServiceCallbacks callbacks={notify,setProperty,copyProperty,copyEvent,setOutput};

BOOL AGPrepareVirtualDigitizer(NSError **error) {
    NSCAssert(NSThread.isMainThread,@"Digitizer requires the main run loop");
    if (service) return YES;
    void *iokit=dlopen("/System/Library/Frameworks/IOKit.framework/IOKit",RTLD_LAZY|RTLD_GLOBAL);
    if (!iokit) return fail(error,@"IOKit unavailable");
    dlopen("/System/Library/PrivateFrameworks/BackBoardServices.framework/BackBoardServices",RTLD_LAZY|RTLD_GLOBAL);
    dlopen("/System/Library/PrivateFrameworks/HID.framework/HID",RTLD_LAZY|RTLD_GLOBAL);
    AGHIDRef (*createClient)(CFAllocatorRef,int,CFDictionaryRef)=dlsym(RTLD_DEFAULT,"IOHIDEventSystemClientCreateWithType");
    int (*openClient)(AGHIDRef,uint32_t)=dlsym(RTLD_DEFAULT,"IOHIDEventSystemClientOpen");
    void (*schedule)(AGHIDRef,CFRunLoopRef,CFStringRef)=dlsym(RTLD_DEFAULT,"IOHIDEventSystemClientScheduleWithRunLoop");
    AGHIDRef (*createService)(AGHIDRef,CFDictionaryRef,const AGServiceCallbacks *,void *,void *)=dlsym(RTLD_DEFAULT,"IOHIDVirtualServiceClientCreate");
    createHand=dlsym(RTLD_DEFAULT,"IOHIDEventCreateDigitizerEvent");
    createFinger=dlsym(RTLD_DEFAULT,"IOHIDEventCreateDigitizerFingerEvent");
    appendEvent=dlsym(RTLD_DEFAULT,"IOHIDEventAppendEvent");
    setInteger=dlsym(RTLD_DEFAULT,"IOHIDEventSetIntegerValue");
    dispatchEvent=dlsym(RTLD_DEFAULT,"IOHIDVirtualServiceClientDispatchEvent");
    if (!createClient || !schedule || !createService || !createHand ||
        !createFinger || !appendEvent || !setInteger || !dispatchEvent)
    {
        NSMutableArray *missing=[NSMutableArray new];
        for (NSString *name in @[@"IOHIDEventSystemClientCreateWithType",@"IOHIDEventSystemClientOpen",
            @"IOHIDEventSystemClientScheduleWithRunLoop",@"IOHIDVirtualServiceClientCreate",
            @"IOHIDEventCreateDigitizerEvent",@"IOHIDEventCreateDigitizerFingerEvent",
            @"IOHIDEventAppendEvent",@"IOHIDEventSetIntegerValue",@"IOHIDVirtualServiceClientDispatchEvent"])
            if (!dlsym(RTLD_DEFAULT,name.UTF8String)) [missing addObject:name];
        return fail(error,[NSString stringWithFormat:@"Virtual digitizer API unavailable: %@",[missing componentsJoinedByString:@", "]]);
    }
    if (!client) {
        client=createClient(kCFAllocatorDefault,2,NULL);
        if (!client) return fail(error,@"HID client creation rejected");
        int status=openClient ? openClient(client,0) : 0;
        if (status) {
            CFRelease(client); client=NULL;
            return fail(error,[NSString stringWithFormat:@"HID client open rejected: 0x%x",status]);
        }
        schedule(client,CFRunLoopGetMain(),kCFRunLoopCommonModes);
    }
    properties=@{@"PrimaryUsagePage":@13,@"PrimaryUsage":@4,
        @"DeviceUsagePairs":@[@{@"DeviceUsagePage":@13,@"DeviceUsage":@4}],
        @"Product":@"AGOV Virtual Display Digitizer",@"Transport":@"Virtual",
        @"DisplayIntegrated":@YES,@"Built-In":@YES,@"MaxContacts":@10};
    service=createService(client,(__bridge CFDictionaryRef)properties,&callbacks,NULL,NULL);
    if (!service) return fail(error,@"Virtual digitizer service creation rejected");
    contacts=[NSMutableDictionary new];
    createdAt=CFAbsoluteTimeGetCurrent();
    return YES;
}

// Every report describes all contacts owned by this virtual service.
static BOOL sendContacts(NSDictionary<NSString *,NSDictionary *> *next,NSDictionary *released,NSError **error) {
    uint64_t timestamp=mach_absolute_time();
    uint32_t change=4;
    if (![[NSSet setWithArray:next.allKeys] isEqualToSet:[NSSet setWithArray:contacts.allKeys]]) change|=0x23;
    // BackBoard hit-tests the hand event before routing individual fingers.
    // A parent at (0,0) silently sends otherwise valid reports to the corner.
    NSString *primary=[[next.allKeys sortedArrayUsingSelector:@selector(compare:)] firstObject] ?: [[contacts.allKeys sortedArrayUsingSelector:@selector(compare:)] firstObject];
    NSDictionary *location=next[primary] ?: released[primary] ?: contacts[primary];
    AGHIDRef parent=createHand(kCFAllocatorDefault,timestamp,3,0,0,change,0,
        [location[@"x"] doubleValue],[location[@"y"] doubleValue],0,0,0,next.count>0,next.count>0,0);
    if (!parent) return fail(error,@"Cannot create digitizer event");
    setInteger(parent,4,next.count>0);
    setInteger(parent,0xb0019,1);
    NSMutableSet *keys=[NSMutableSet setWithArray:contacts.allKeys];
    [keys addObjectsFromArray:next.allKeys];
    for (NSString *key in [[keys allObjects] sortedArrayUsingSelector:@selector(compare:)]) {
        NSDictionary *old=contacts[key], *current=next[key], *point=current ?: released[key] ?: old;
        BOOL down=current!=nil;
        uint32_t mask=(!old || !current) ? 0x27 : 4;
        AGHIDRef child=createFinger(kCFAllocatorDefault,timestamp,[point[@"slot"] unsignedIntValue],
            [point[@"slot"] unsignedIntValue],mask,[point[@"x"] doubleValue],[point[@"y"] doubleValue],0,down?1:0,0,down,down,0);
        if (!child) { CFRelease(parent); return fail(error,@"Cannot create finger event"); }
        setInteger(child,0xb0019,1);
        appendEvent(parent,child,0);
        CFRelease(child);
    }
    BOOL submitted=dispatchEvent(service,parent);
    CFRelease(parent);
    if (!submitted) return fail(error,@"Virtual digitizer rejected event");
    [contacts setDictionary:next];
    return YES;
}

BOOL AGVirtualTouch(AGDisplayPreview *preview,int display,int action,int finger,int x,int y,NSError **error) {
    NSCAssert(NSThread.isMainThread,@"Digitizer input requires the main thread");
    if (display<=0 || finger<0 || finger>9 || action<0 || action>3)
        return fail(error,@"Invalid display, finger or action");
    if (action==3) { AGCancelVirtualTouches(display); return YES; }
    if (!AGPrepareVirtualDigitizer(error)) return NO;
    if (CFAbsoluteTimeGetCurrent()-createdAt<0.25) return fail(error,@"Digitizer is starting; retry the gesture");
    NSString *key=[NSString stringWithFormat:@"%d:%d",display,finger];
    NSDictionary *old=contacts[key];
    if ((action==0 && old) || (action!=0 && !old)) return fail(error,@"Touch phase does not match active contacts");
    AGResetIdleTimer();
    NSMutableDictionary *next=[contacts mutableCopy];
    if (action==1) {
        [next removeObjectForKey:key];
        CGPoint end;
        NSDictionary *released=nil;
        if ([preview normalizedScreenPoint:CGPointMake(x,y) result:&end]) {
            NSMutableDictionary *point=[old mutableCopy];
            point[@"x"]=@(end.x); point[@"y"]=@(end.y);
            released=@{key:point};
        }
        return sendContacts(next,released,error);
    }
    CGPoint normalized;
    if (![preview normalizedScreenPoint:CGPointMake(x,y) result:&normalized])
        return fail(error,@"Target preview is hidden, covered or outside the active window");
    NSNumber *slot=old[@"slot"];
    if (!slot) {
        NSMutableSet *used=[NSMutableSet new];
        for (NSDictionary *p in contacts.allValues) [used addObject:p[@"slot"]];
        for (int i=1;i<=10;i++) if (![used containsObject:@(i)]) { slot=@(i); break; }
        if (!slot) return fail(error,@"Virtual digitizer contact limit reached");
    }
    next[key]=@{@"display":@(display),@"slot":slot,@"x":@(normalized.x),@"y":@(normalized.y)};
    return sendContacts(next,nil,error);
}
void AGCancelVirtualTouches(int display) {
    if (!service || !contacts.count) return;
    AGResetIdleTimer();
    NSMutableDictionary *next=[contacts mutableCopy];
    for (NSString *key in contacts.allKeys)
        if ([contacts[key][@"display"] intValue]==display) [next removeObjectForKey:key];
    if (next.count==contacts.count) return;
    NSError *error=nil;
    if (!sendContacts(next,nil,&error)) NSLog(@"[digitizer] release failed: %@",error.localizedDescription);
}
