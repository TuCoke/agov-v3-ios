//go:build ios

#import "device_ios.h"
#import <Foundation/Foundation.h>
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
        dlopen("/System/Library/PrivateFrameworks/BulletinBoard.framework/BulletinBoard", RTLD_NOW | RTLD_GLOBAL);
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

static NSString *AGDeviceBulletinString(id bulletin, NSString *name) {
    SEL selector = NSSelectorFromString(name);
    if (![bulletin respondsToSelector:selector]) return @"";
    id value = ((id (*)(id, SEL))objc_msgSend)(bulletin, selector);
    return [value isKindOfClass:NSString.class] ? value : @"";
}
char *BridgeDeviceNotificationsJSON(void) {
    @autoreleasepool {
        id<AGDeviceBulletinObserver> observer = nil;
        @try {
            AGDeviceLoadFrameworks();
            Class cls = NSClassFromString(@"BBObserver");
            if (![cls instancesRespondToSelector:@selector(initWithQueue:calloutQueue:)] ||
                ![cls instancesRespondToSelector:@selector(getBulletinsWithCompletion:)] ||
                ![cls instancesRespondToSelector:@selector(invalidate)]) return NULL;
            dispatch_queue_t queue = dispatch_queue_create("autogo.device.notifications", DISPATCH_QUEUE_SERIAL);
            observer = [(id)[cls alloc] initWithQueue:queue calloutQueue:queue];
            if (!observer) return NULL;
            dispatch_semaphore_t done = dispatch_semaphore_create(0);
            __block NSData *json = nil;
            [observer getBulletinsWithCompletion:^(NSArray *items) {
                @autoreleasepool { @try {
                    if (![items isKindOfClass:NSArray.class]) return;
                    NSMutableArray *rows = [NSMutableArray arrayWithCapacity:items.count];
                    for (id bulletin in items) {
                        [rows addObject:@{@"PackageName":AGDeviceBulletinString(bulletin, @"sectionID"),
                            @"Id":AGDeviceBulletinString(bulletin, @"bulletinID"), @"Tag":@"",
                            @"Title":AGDeviceBulletinString(bulletin, @"title"),
                            @"Text":AGDeviceBulletinString(bulletin, @"message")}];
                    }
                    json = [NSJSONSerialization dataWithJSONObject:rows options:0 error:NULL];
                } @catch (NSException *exception) {} @finally { dispatch_semaphore_signal(done); } }
            }];
            // 独立回调队列，不依赖 Go 调用线程或 UIKit 主线程泵事件；失败/超时返回空。
            if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 5 * NSEC_PER_SEC)) != 0) return NULL;
            if (!json) return NULL;
            NSString *text = [[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding];
            return text ? strdup(text.UTF8String) : NULL;
        } @catch (NSException *exception) { return NULL; }
        @finally { @try { [observer invalidate]; } @catch (NSException *exception) {} }
    }
}
