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
#import <unistd.h>
#import <spawn.h>
#import <sys/wait.h>
#import <signal.h>
#import <errno.h>
#import <fcntl.h>
#import <pthread.h>
extern int proc_pidpath(int pid, void *buffer, uint32_t buffersize);
extern char **environ;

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

// Called only by the short-lived helper, before loading AX preferences.
static int ax_mobile_service_helper(void) {
    if (getuid() == 0 && (setgid(501) != 0 || setuid(501) != 0)) return 71;
    if (getuid() != 501 || geteuid() != 501) return 72;
    @autoreleasepool {
        ax_load_frameworks();
        void *library = dlopen("/usr/lib/libAccessibility.dylib", RTLD_NOW);
        void (*automation)(Boolean) = library ? dlsym(library, "_AXSSetAutomationEnabled") : NULL;
        void (*accessibility)(void) = library ? dlsym(library, "_AXSSetAccessibilityEnabled") : NULL;
        if (!automation || !accessibility) return 73;
        automation(true);
        accessibility();
    }
    return 0;
}

static NSString *ax_service_helper_path(void) {
    // Scripts run outside the IPA; their parent is the IPA's floatball launcher.
    // In-process collectors can also resolve their own executable's app directory.
    for (NSNumber *pid in @[@(getpid()), @(getppid())]) {
        char path[4096] = {0};
        if (proc_pidpath(pid.intValue, path, sizeof(path)) <= 0) continue;
        NSString *directory = [@(path) stringByDeletingLastPathComponent];
        while (directory.length > 1) {
            if ([directory.pathExtension isEqualToString:@"app"]) {
                NSString *helper = [directory stringByAppendingPathComponent:@"agoverlayd"];
                if (access(helper.fileSystemRepresentation, X_OK) == 0) return helper;
                break;
            }
            directory = directory.stringByDeletingLastPathComponent;
        }
    }
    return nil;
}

static BOOL ax_run_service_helper(void) {
    NSString *path = ax_service_helper_path();
    if (!path) return NO;
    char *args[] = {(char *)path.fileSystemRepresentation, "--autogo-ax-init", NULL};
    posix_spawn_file_actions_t actions;
    if (posix_spawn_file_actions_init(&actions) != 0) return NO;
    // Keep script/debug protocol streams private to the parent.
    int code = posix_spawn_file_actions_addopen(&actions, 0, "/dev/null", O_RDONLY, 0);
    if (!code) code = posix_spawn_file_actions_addopen(&actions, 1, "/dev/null", O_WRONLY, 0);
    if (!code) code = posix_spawn_file_actions_addopen(&actions, 2, "/dev/null", O_WRONLY, 0);
    pid_t child = -1;
    if (!code) code = posix_spawn(&child, args[0], &actions, NULL, args, environ);
    posix_spawn_file_actions_destroy(&actions);
    if (code != 0) return NO;
    int status = 0;
    for (int attempt = 0; attempt < 200; ++attempt) {
        pid_t result = waitpid(child, &status, WNOHANG);
        if (result == child) return WIFEXITED(status) && WEXITSTATUS(status) == 0;
        if (result < 0 && errno != EINTR) return NO;
        usleep(20000);
    }
    kill(child, SIGKILL);
    // Reap asynchronously so a stuck child cannot block the caller indefinitely.
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY, 0), ^{
        int ignored;
        while (waitpid(child, &ignored, 0) < 0 && errno == EINTR) {}
    });
    return NO;
}

static pthread_mutex_t ax_service_lock = PTHREAD_MUTEX_INITIALIZER;
static BOOL ax_service_initialized = NO;
static void ax_invalidate_node_services(void) {
    pthread_mutex_lock(&ax_service_lock);
    ax_service_initialized = NO;
    pthread_mutex_unlock(&ax_service_lock);
}

static void ax_initialize_node_services(void) {
    ax_load_frameworks();
    // Service readiness is checked by the snapshot caller. Failed reads may retry
    // initialization, but never launch a process for every polling iteration.
    static NSTimeInterval lastAttempt = -100;
    pthread_mutex_lock(&ax_service_lock);
    NSTimeInterval now = NSProcessInfo.processInfo.systemUptime;
    if (!ax_service_initialized && now - lastAttempt >= 2.0) {
        ax_service_initialized = getuid() == 501 ? ax_mobile_service_helper() == 0 : ax_run_service_helper();
        if (!ax_service_initialized) NSLog(@"[AutoGo AX] mobile initialization helper failed");
        lastAttempt = NSProcessInfo.processInfo.systemUptime;
    }
    pthread_mutex_unlock(&ax_service_lock);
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
