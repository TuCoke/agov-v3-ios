// Shared helpers for batch AX snapshots and screen geometry.
#import <Foundation/Foundation.h>
#import <CoreFoundation/CoreFoundation.h>
#import <CoreGraphics/CoreGraphics.h>
#import <dlfcn.h>
#import <math.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <stdint.h>
#import <string.h>

#define BB(expr) ((expr) ? (id)kCFBooleanTrue : (id)kCFBooleanFalse)
#define AXK_LABEL     2001  // NSString  accessibilityLabel
#define AXK_FRAME     2003  // AXValue(CGRect) 屏幕系 frame
#define AXK_TRAITS    2004  // NSNumber  UIAccessibilityTraits 位图
#define AXK_VALUE     2006  // id        accessibilityValue
#define AXK_BUNDLE    3003  // NSString  进程 bundle id
#define AXK_ROLE      5003  // NSString  UIKit 类名
#define AXK_CLASS2    5004  // NSString  次要类名
#define AXK_IDENT     5019  // NSString  accessibilityIdentifier
#define AXK_ENABLED   5034  // NSNumber  isAccessibilityElement / enabled
#define AXK_SNAPSHOT  5039  // NSDictionary  UIAccessibilitySnapshotKey* 子树

static CGRect gScreenPt = {{0, 0}, {0, 0}};
static CGFloat gScreenScale = 0;

static void ax_load_frameworks(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        const char *frameworks[] = {
            "/System/Library/Frameworks/UIKit.framework/UIKit",
            "/System/Library/PrivateFrameworks/AXRuntime.framework/AXRuntime",
            "/System/Library/PrivateFrameworks/AccessibilityUI.framework/AccessibilityUI",
            "/System/Library/PrivateFrameworks/AccessibilityUIUtilities.framework/AccessibilityUIUtilities",
            NULL,
        };
        for (int i = 0; frameworks[i]; i++) dlopen(frameworks[i], RTLD_NOW);
    });
}

static void ax_initialize_node_services(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        ax_load_frameworks();
        void *accessibility = dlopen("/usr/lib/libAccessibility.dylib", RTLD_NOW);
        if (!accessibility) return;
        void (*enableAutomation)(Boolean) = dlsym(accessibility, "_AXSSetAutomationEnabled");
        if (enableAutomation) enableAutomation(true);
    });
}

static CGSize ax_display_point_size(id screen) {
    if (!screen) return CGSizeZero;

    CGRect nativeBounds = ((CGRect (*)(id, SEL))objc_msgSend)(
        screen, sel_registerName("nativeBounds"));
    CGFloat nativeScale = 0;
    SEL nativeScaleSel = sel_registerName("nativeScale");
    if (((BOOL (*)(id, SEL, SEL))objc_msgSend)(
            screen, sel_registerName("respondsToSelector:"), nativeScaleSel)) {
        nativeScale = ((CGFloat (*)(id, SEL))objc_msgSend)(screen, nativeScaleSel);
    }

    if (nativeBounds.size.width > 0 && nativeBounds.size.height > 0 && nativeScale > 0) {
        return CGSizeMake((CGFloat)llround(nativeBounds.size.width / nativeScale),
                          (CGFloat)llround(nativeBounds.size.height / nativeScale));
    }

    CGRect bounds = ((CGRect (*)(id, SEL))objc_msgSend)(
        screen, sel_registerName("bounds"));
    if (bounds.size.width > 0 && bounds.size.height > 0) {
        return bounds.size;
    }

    CGFloat scale = ((CGFloat (*)(id, SEL))objc_msgSend)(
        screen, sel_registerName("scale"));
    if (nativeBounds.size.width > 0 && nativeBounds.size.height > 0 && scale > 0) {
        return CGSizeMake((CGFloat)llround(nativeBounds.size.width / scale),
                          (CGFloat)llround(nativeBounds.size.height / scale));
    }

    return CGSizeZero;
}

static void ax_probe_screen(void) {
    Class screenClass = objc_getClass("UIScreen");
    id screen = ((id (*)(Class, SEL))objc_msgSend)(screenClass, sel_registerName("mainScreen"));
    CGFloat scale = ((CGFloat (*)(id, SEL))objc_msgSend)(screen, sel_registerName("scale"));
    CGSize size = ax_display_point_size(screen);
    if (size.width > 0 && size.height > 0 && scale > 0) {
        gScreenPt = CGRectMake(0, 0, fmin(size.width, size.height), fmax(size.width, size.height));
        gScreenScale = scale;
        return;
    }
    gScreenPt = CGRectMake(0, 0, 414, 896);
    gScreenScale = 3;
}

static CGRect ax_parse_frame_value(id v) {
    if (!v) return CGRectZero;
    NSString *s = [v description];
    if (!s.length) return CGRectZero;
    float x = 0, y = 0, w = 0, h = 0;
    if (sscanf(s.UTF8String,
               "%*[^=]= x:%f y:%f w:%f h:%f",
               &x, &y, &w, &h) == 4) {
        return CGRectMake(x, y, w, h);
    }
    return CGRectZero;
}

static NSString *ax_stringify(id v) {
    if (!v || v == (id)kCFNull) return nil;
    if ([v isKindOfClass:NSAttributedString.class]) return [(NSAttributedString *)v string];
    if ([v isKindOfClass:[NSString class]]) return (NSString *)v;
    return [v description];
}

static BOOL ax_is_button(uint64_t traits, NSString *role, NSString *cls) {
    if (traits & 0x1ULL) return YES;
    return [role hasSuffix:@"Button"] || [role isEqualToString:@"button"] ||
        [cls hasSuffix:@"Button"] || [cls isEqualToString:@"button"];
}
