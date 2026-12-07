//go:build ios

#import "device_api_ios.h"
#import <Foundation/Foundation.h>
#import <UserNotifications/UserNotifications.h>
#import <objc/message.h>
#import <dlfcn.h>
#import <ifaddrs.h>
#import <net/if.h>
#import <math.h>
#import <string.h>

@protocol AGDeviceAudioController <NSObject>
+ (instancetype)sharedAVSystemController;
- (BOOL)getVolume:(float *)volume forCategory:(NSString *)category;
- (BOOL)setVolumeTo:(float)volume forCategory:(NSString *)category;
@end
@protocol AGDeviceBrightnessClient <NSObject>
- (id)copyPropertyForKey:(NSString *)key;
@end
@protocol AGDeviceBulletinObserver <NSObject>
- (instancetype)initWithQueue:(dispatch_queue_t)queue calloutQueue:(dispatch_queue_t)calloutQueue;
- (void)getBulletinsWithCompletion:(void (^)(NSArray *))completion;
- (void)invalidate;
@end

static void AGDeviceLoadFrameworks(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        dlopen("/System/Library/PrivateFrameworks/Celestial.framework/Celestial", RTLD_NOW | RTLD_GLOBAL);
        dlopen("/System/Library/PrivateFrameworks/CoreBrightness.framework/CoreBrightness", RTLD_NOW | RTLD_GLOBAL);

        dlopen("/System/Library/Frameworks/SystemConfiguration.framework/SystemConfiguration", RTLD_NOW | RTLD_GLOBAL);
        dlopen("/usr/lib/libMobileGestalt.dylib", RTLD_NOW | RTLD_GLOBAL);
    });
}

char *BridgeDeviceIMEI(void) {
    @autoreleasepool { @try {
        AGDeviceLoadFrameworks();
        CFTypeRef (*copyAnswer)(CFStringRef) = dlsym(RTLD_DEFAULT, "MGCopyAnswer");
        if (!copyAnswer) return NULL;
        id value = CFBridgingRelease(copyAnswer(CFSTR("InternationalMobileEquipmentIdentity")));
        return [value isKindOfClass:NSString.class] && [value length] ? strdup([value UTF8String]) : NULL;
    } @catch (NSException *exception) { return NULL; } }
}

char *BridgeDeviceEthernetMAC(void) {
    @autoreleasepool { @try {
        AGDeviceLoadFrameworks();
        CFArrayRef (*copyAll)(void) = dlsym(RTLD_DEFAULT, "SCNetworkInterfaceCopyAll");
        CFStringRef (*getName)(CFTypeRef) = dlsym(RTLD_DEFAULT, "SCNetworkInterfaceGetBSDName");
        CFStringRef (*getType)(CFTypeRef) = dlsym(RTLD_DEFAULT, "SCNetworkInterfaceGetInterfaceType");
        CFStringRef (*getMAC)(CFTypeRef) = dlsym(RTLD_DEFAULT, "SCNetworkInterfaceGetHardwareAddressString");
        if (!copyAll || !getName || !getType || !getMAC) return NULL;
        NSMutableSet *up = [NSMutableSet set];
        struct ifaddrs *interfaces = NULL;
        if (getifaddrs(&interfaces) == 0) {
            for (struct ifaddrs *it = interfaces; it; it = it->ifa_next) {
                if (it->ifa_name && (it->ifa_flags & IFF_UP)) [up addObject:@(it->ifa_name)];
            }
            freeifaddrs(interfaces);
        }
        NSArray *all = CFBridgingRelease(copyAll());
        NSString *fallback = nil;
        for (id entry in all) {
            CFTypeRef item = (__bridge CFTypeRef)entry;
            NSString *type = (__bridge NSString *)getType(item);
            if (![type isEqualToString:@"Ethernet"]) continue;
            NSString *mac = (__bridge NSString *)getMAC(item);
            if (mac.length != 17 || [mac isEqualToString:@"00:00:00:00:00:00"]) continue;
            if (!fallback) fallback = mac;
            NSString *name = (__bridge NSString *)getName(item);
            if (name && [up containsObject:name]) return strdup(mac.UTF8String);
        }
        return fallback ? strdup(fallback.UTF8String) : NULL;
    } @catch (NSException *exception) { return NULL; } }
}

int BridgeDeviceBrightnessMode(void) {
    @autoreleasepool { @try {
        AGDeviceLoadFrameworks();
        Class cls = NSClassFromString(@"BrightnessSystemClient");
        if (![cls instancesRespondToSelector:@selector(copyPropertyForKey:)]) return -1;
        id<AGDeviceBrightnessClient> client = [cls new];
        id value = [client copyPropertyForKey:@"DisplayBrightnessAuto"];
        return [value isKindOfClass:NSNumber.class] ? ([value boolValue] ? 1 : 0) : -1;
    } @catch (NSException *exception) { return -1; } }
}

static id<AGDeviceAudioController> AGDeviceAudio(void) {
    AGDeviceLoadFrameworks();
    Class cls = NSClassFromString(@"AVSystemController");
    if (![cls respondsToSelector:@selector(sharedAVSystemController)]) return nil;
    return [(id)cls sharedAVSystemController];
}
int BridgeDeviceMusicVolume(void) {
    @autoreleasepool { @try {
        id<AGDeviceAudioController> audio = AGDeviceAudio();
        float volume = -1;
        if (![audio respondsToSelector:@selector(getVolume:forCategory:)] ||
            ![audio getVolume:&volume forCategory:@"Audio/Video"] || !isfinite(volume) || volume < 0) return -1;
        return (int)lroundf(fminf(volume, 1) * 100);
    } @catch (NSException *exception) { return -1; } }
}
void BridgeDeviceSetMusicVolume(int percent) {
    @autoreleasepool { @try {
        id<AGDeviceAudioController> audio = AGDeviceAudio();
        if ([audio respondsToSelector:@selector(setVolumeTo:forCategory:)]) {
            [audio setVolumeTo:fmaxf(0, fminf(100, percent)) / 100 forCategory:@"Audio/Video"];
        }
    } @catch (NSException *exception) {} }
}

// UIKit hosts receive notifications belonging to this application.
char *BridgeDeviceNotificationsJSON(void) {
    if (NSThread.isMainThread) return NULL;
    dispatch_semaphore_t done=dispatch_semaphore_create(0);
    NSMutableData *json=[NSMutableData data];
    [[UNUserNotificationCenter currentNotificationCenter] getDeliveredNotificationsWithCompletionHandler:^(NSArray<UNNotification *> *items) {
        NSMutableArray *rows=[NSMutableArray arrayWithCapacity:items.count];
        for (UNNotification *n in items) {
            UNNotificationContent *c=n.request.content;
            [rows addObject:@{@"PackageName":NSBundle.mainBundle.bundleIdentifier ?: @"",
                @"Id":n.request.identifier ?: @"", @"Tag":c.threadIdentifier ?: @"",
                @"Title":c.title ?: @"", @"Text":c.body ?: @""}];
        }
        NSData *bytes=[NSJSONSerialization dataWithJSONObject:rows options:0 error:NULL];
        if (bytes) [json appendData:bytes];
        dispatch_semaphore_signal(done);
    }];
    if (dispatch_semaphore_wait(done,dispatch_time(DISPATCH_TIME_NOW, 2*NSEC_PER_SEC)) || !json.length) return NULL;
    return strndup(json.bytes,json.length);
}
