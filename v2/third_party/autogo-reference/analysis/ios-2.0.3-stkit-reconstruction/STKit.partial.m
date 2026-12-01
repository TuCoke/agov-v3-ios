// Reconstructed from the arm64 STKit.o. State and event delivery belong to
// the separately compiled backend. This file implements the API-facing layer.
#import "../../ios/AutoGo/core/STKit.h"
#import <unistd.h>
#import <dlfcn.h>
#import <sys/utsname.h>
#import <mach/mach.h>

const uint32_t STKeyPageConsumer = 0x0c, STKeyHome = 0x40, STKeyPower = 0x30;
const uint32_t STKeyVolumeUp = 0xe9, STKeyVolumeDown = 0xea, STKeyMute = 0xe2;
const uint32_t STKeyPlayPause = 0xcd, STKeyPlay = 0xb0, STKeyPause = 0xb1;
const uint32_t STKeyNextTrack = 0xb5, STKeyPrevTrack = 0xb6;

@protocol RecoveredAppMetadata
+ (id)applicationProxyForIdentifier:(NSString *)identifier;
+ (id)defaultWorkspace;
- (NSString *)localizedName;
- (NSString *)shortVersionString;
- (id)bundleURL;
- (id)dataContainerURL;
- (BOOL)isInstalled;
@end

static NSString *pathFromURL(id url) {
    if (![url isKindOfClass:NSURL.class]) return nil;
    NSString *path = [url path];
    return [path isKindOfClass:NSString.class] && path.length ? path : nil;
}
#import <IOSurface/IOSurfaceRef.h>
#import <vImage/Geometry.h>

static CGSize STRecoveredBaseSize;
static int STRecoveredRotation;
static CGFloat STRecoveredScale;
extern void STRecoveredSendTouch(int contact, int finger, double x, double y);

static void sendPoint(double x, double y, int finger, int contact) {
    const double w = STRecoveredBaseSize.width;
    const double h = STRecoveredBaseSize.height;
    if (!(w > 0 && h > 0)) return;

    double px = x, py = y;
    switch (STRecoveredRotation) {
        case 1: px = y;     py = h - x; break;
        case 2: px = w - x; py = h - y; break;
        case 3: px = w - y; py = x;     break;
    }
    STRecoveredSendTouch(contact, finger, px / w, py / h);
}

static IOSurfaceRef STRecoveredCaptureSurface;
static BOOL STRecoveredCaptureBaseLandscape;
static CGImageRef (*STRecoveredCreateImage)(struct __IOSurface *surface);
// Returns the cached quadrant when no observer exists. The observer path
// updates the cache and schedules the main-queue update on a change.
static int STRecoveredRefreshRotation(void);

static CGSize STRecoveredCaptureNativeSize;
// The original initializer resolves this renderer and the orientation observer.
static int (*STRecoveredRenderDisplay)(unsigned, CFStringRef, IOSurfaceRef, unsigned, unsigned);
static BOOL surfaceLocked;
static void *rotationBuffer;
static size_t rotationCapacity;

@protocol STOrientationEvent
- (NSInteger)orientation;
@end
@protocol STOrientationObserver
- (NSInteger)activeInterfaceOrientation;
- (void)setHandler:(void (^)(id<STOrientationEvent> event))handler;
@end
static id<STOrientationObserver> orientationObserver;
// Both callback paths in the release schedule the same overlay update.
#include "overlay-rotation.inc"

static int quadrant(NSInteger orientation) {
    switch (orientation) {
        case 2: return 2;
        case 3: return 3;
        case 4: return 1;
        default: return 0;
    }
}
static void updateOrientation(NSInteger orientation) {
    int next = quadrant(orientation);
    if (STRecoveredRotation == next) return;
    STRecoveredRotation = next;
    dispatch_async(dispatch_get_main_queue(), ^{ STRecoveredUpdateAllOverlayRotations(); });
}
static int STRecoveredRefreshRotation(void) {
    if (orientationObserver) updateOrientation(orientationObserver.activeInterfaceOrientation);
    return STRecoveredRotation;
}

// Geometry portion of +initialize. Script coordinates use the rendered size.
// The capture surface may start in a different orientation.
static void configureGeometry(CGSize native, CGSize bounds, CGFloat scale, NSString *model) {
    CGSize rendered = native;
    if (bounds.width > 0 && bounds.height > 0 && scale > 0) {
        CGSize rounded = CGSizeMake(llround(bounds.width * scale), llround(bounds.height * scale));
        if (rounded.width > 0 && rounded.height > 0) rendered = rounded;
    }
    STRecoveredBaseSize = CGSizeMake(fmin(rendered.width, rendered.height),
                                     fmax(rendered.width, rendered.height));
    if (!(native.width > 0 && native.height > 0)) native = rendered;
    STRecoveredCaptureBaseLandscape = native.width > native.height || [model isEqualToString:@"iPad8,1"];
    STRecoveredCaptureNativeSize = STRecoveredCaptureBaseLandscape
        ? CGSizeMake(STRecoveredBaseSize.height, STRecoveredBaseSize.width) : STRecoveredBaseSize;
    STRecoveredScale = scale;
}

@implementation STKit
// Only the display-related parts of the original initializer are reconstructed.
+ (void)initialize {
    if (self != STKit.class) return;
    void *quartz = dlopen("/System/Library/Frameworks/QuartzCore.framework/QuartzCore", RTLD_LAZY);
    void *ui = dlopen("/System/Library/Frameworks/UIKit.framework/UIKit", RTLD_LAZY);
    if (quartz) STRecoveredRenderDisplay = dlsym(quartz, "CARenderServerRenderDisplay");
    if (ui) STRecoveredCreateImage = dlsym(ui, "UICreateCGImageFromIOSurface");
    UIScreen *screen = UIScreen.mainScreen;
    configureGeometry(screen.nativeBounds.size, screen.bounds.size, screen.scale, [self deviceModel]);
    dlopen("/System/Library/PrivateFrameworks/FrontBoardServices.framework/FrontBoardServices", RTLD_LAZY);
    orientationObserver = [[NSClassFromString(@"FBSOrientationObserver") alloc] init];
    if (orientationObserver) {
        [orientationObserver setHandler:^(id<STOrientationEvent> event) {
            if (event) updateOrientation(event.orientation);
        }];
        STRecoveredRotation = quadrant(orientationObserver.activeInterfaceOrientation);
    }
}
+ (void *)captureScreenRaw:(int *)outWidth height:(int *)outHeight bytesPerRow:(int *)outStride {
    if (!STRecoveredRenderDisplay) return NULL;
    if (!STRecoveredCaptureSurface) {
        NSDictionary *properties = @{
            (__bridge NSString *)kIOSurfaceWidth: @((int)STRecoveredCaptureNativeSize.width),
            (__bridge NSString *)kIOSurfaceHeight: @((int)STRecoveredCaptureNativeSize.height),
            (__bridge NSString *)kIOSurfaceBytesPerElement: @4,
            (__bridge NSString *)kIOSurfacePixelFormat: @(0x42475241)
        };
        STRecoveredCaptureSurface = IOSurfaceCreate((__bridge CFDictionaryRef)properties);
        if (!STRecoveredCaptureSurface) return NULL;
    }
    if (surfaceLocked) {
        IOSurfaceUnlock(STRecoveredCaptureSurface, kIOSurfaceLockReadOnly, NULL);
        surfaceLocked = NO;
    }
    if (STRecoveredRenderDisplay(0, CFSTR("LCD"), STRecoveredCaptureSurface, 0, 0)) return NULL;
    IOSurfaceLock(STRecoveredCaptureSurface, kIOSurfaceLockReadOnly, NULL);
    surfaceLocked = YES;

    int width = (int)STRecoveredCaptureNativeSize.width;
    int height = (int)STRecoveredCaptureNativeSize.height;
    int stride = (int)IOSurfaceGetBytesPerRow(STRecoveredCaptureSurface);
    void *pixels = IOSurfaceGetBaseAddress(STRecoveredCaptureSurface);
    int quad = STRecoveredRefreshRotation();
    if (STRecoveredCaptureBaseLandscape) quad = (quad + 1) % 4;
    if (quad != 0) {
        int rotatedWidth = (quad & 1) ? height : width;
        int rotatedHeight = (quad & 1) ? width : height;
        int rotatedStride = rotatedWidth * 4;
        size_t needed = (size_t)rotatedStride * rotatedHeight;
        if (!rotationBuffer || rotationCapacity < needed) {
            void *replacement = malloc(needed);
            if (!replacement) goto output;
            free(rotationBuffer);
            rotationBuffer = replacement;
            rotationCapacity = needed;
        }
        vImage_Buffer source = {pixels, height, width, stride};
        vImage_Buffer dest = {rotationBuffer, rotatedHeight, rotatedWidth, rotatedStride};
        static const uint8_t turns[] = {0, 3, 2, 1};
        Pixel_8888 background = {0};
        uint8_t turn = (unsigned)quad < 4 ? turns[quad] : 0;
        if (vImageRotate90_ARGB8888(&source, &dest, turn, background, kvImageNoFlags) == kvImageNoError) {
            pixels = rotationBuffer;
            width = rotatedWidth;
            height = rotatedHeight;
            stride = rotatedStride;
        }
    }
output:
    if (outWidth) *outWidth = width;
    if (outHeight) *outHeight = height;
    if (outStride) *outStride = stride;
    return pixels;
}
+ (UIImage *)captureScreen {
    int width, height, stride;
    void *pixels = [self captureScreenRaw:&width height:&height bytesPerRow:&stride];
    if (!pixels) return nil;

    const int quad = STRecoveredRefreshRotation();
    if (!STRecoveredCaptureBaseLandscape && quad == 0 &&
        STRecoveredCreateImage && STRecoveredCaptureSurface) {
        CGImageRef image = STRecoveredCreateImage(STRecoveredCaptureSurface);
        if (image) {
            UIImage *result = [UIImage imageWithCGImage:image];
            CGImageRelease(image);
            if (result) return result;
        }
    }

    CGColorSpaceRef space = CGColorSpaceCreateDeviceRGB();
    CGContextRef context = CGBitmapContextCreate(pixels, width, height, 8, stride, space,
        kCGBitmapByteOrder32Little | kCGImageAlphaPremultipliedFirst);
    UIImage *result = nil;
    if (context) {
        CGImageRef image = CGBitmapContextCreateImage(context);
        if (image) {
            result = [UIImage imageWithCGImage:image];
            CGImageRelease(image);
        }
        CGContextRelease(context);
    }
    CGColorSpaceRelease(space);
    return result;
}
+ (void)touchDownAtX:(double)x y:(double)y { sendPoint(x, y, 0, 1); }
+ (void)touchMoveToX:(double)x y:(double)y { sendPoint(x, y, 0, 1); }
+ (void)touchUpAtX:(double)x y:(double)y { sendPoint(x, y, 0, 0); }
+ (void)touchDownAtX:(double)x y:(double)y finger:(int)finger { sendPoint(x, y, finger, 1); }
+ (void)touchMoveToX:(double)x y:(double)y finger:(int)finger { sendPoint(x, y, finger, 1); }
+ (void)touchUpAtX:(double)x y:(double)y finger:(int)finger { sendPoint(x, y, finger, 0); }

+ (CGSize)nativeSize {
    return (STRecoveredRotation & 1)
        ? CGSizeMake(STRecoveredBaseSize.height, STRecoveredBaseSize.width)
        : STRecoveredBaseSize;
}
+ (id<RecoveredAppMetadata>)_appProxyForBundleID:(NSString *)identifier {
    if (!identifier) return nil;
    Class<RecoveredAppMetadata> cls = (Class)NSClassFromString(@"LSApplicationProxy");
    return [cls applicationProxyForIdentifier:identifier];
}
+ (id)_appWorkspace {
    Class<RecoveredAppMetadata> cls = (Class)NSClassFromString(@"LSApplicationWorkspace");
    return [cls defaultWorkspace];
}
+ (NSString *)getAppName:(NSString *)identifier {
    return [[self _appProxyForBundleID:identifier] localizedName];
}
+ (NSString *)getAppVersion:(NSString *)identifier {
    return [[self _appProxyForBundleID:identifier] shortVersionString];
}
+ (NSString *)getAppBundlePath:(NSString *)identifier {
    return pathFromURL([[self _appProxyForBundleID:identifier] bundleURL]);
}
+ (NSString *)getAppDataPath:(NSString *)identifier {
    return pathFromURL([[self _appProxyForBundleID:identifier] dataContainerURL]);
}
+ (BOOL)isAppInstalled:(NSString *)identifier {
    return [[self _appProxyForBundleID:identifier] isInstalled];
}
+ (NSString *)deviceModel {
    struct utsname info = {0};
    uname(&info);
    return [NSString stringWithCString:info.machine encoding:NSUTF8StringEncoding];
}
+ (BOOL)isScreenOn { return UIScreen.mainScreen.brightness > 0; }
+ (uint64_t)availableMemory {
    vm_statistics64_data_t stats;
    mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
    if (host_statistics64(mach_host_self(), HOST_VM_INFO64,
                          (host_info64_t)&stats, &count) != KERN_SUCCESS) return 0;
    return (uint64_t)(stats.free_count + stats.inactive_count) * vm_page_size;
}
+ (void)setClipboard:(NSString *)text { UIPasteboard.generalPasteboard.string = text ?: @""; }
+ (NSString *)getClipboard { return UIPasteboard.generalPasteboard.string; }

+ (CGFloat)screenScale { return STRecoveredScale; }
+ (int)screenOrientation { return STRecoveredRotation; }
+ (NSString *)systemVersion { return UIDevice.currentDevice.systemVersion; }
+ (int)batteryState {
    UIDevice.currentDevice.batteryMonitoringEnabled = YES;
    return (int)UIDevice.currentDevice.batteryState;
}
+ (int)batteryLevel {
    UIDevice.currentDevice.batteryMonitoringEnabled = YES;
    float level = UIDevice.currentDevice.batteryLevel;
    return level < 0 ? -1 : (int)(level * 100.0f);
}
+ (float)screenBrightness { return (float)UIScreen.mainScreen.brightness; }
+ (uint64_t)totalMemory { return NSProcessInfo.processInfo.physicalMemory; }
+ (uid_t)currentUID { return getuid(); }
+ (BOOL)isRunningAsRoot { return getuid() == 0; }
@end
