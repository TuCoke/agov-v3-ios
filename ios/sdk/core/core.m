//go:build ios

#import "core.h"
#import "runtime.h"
#import "native_ui.h"
#import "_cgo_export.h"
#import <dispatch/dispatch.h>
#import <unistd.h>
#import <stdlib.h>
#import <sys/sysctl.h>
#import <string.h>

static id unpack(ag_ios_result result) {
    if (result.code) {
        NSString *reason = result.data ? [[[NSString alloc] initWithBytes:result.data length:result.length encoding:NSUTF8StringEncoding] autorelease] : nil;
        NSLog(@"AGOV native error %d: %@", result.code, reason ?: @"Unknown native error");
        free(result.data);
        return nil;
    }
    if (!result.data) return nil;
    NSData *data = [NSData dataWithBytesNoCopy:result.data length:result.length freeWhenDone:YES];
    return [NSJSONSerialization JSONObjectWithData:data options:0 error:NULL];
}

extern int proc_pidpath(int pid, void *buffer, uint32_t buffersize);

static CGImageRef copyMainScreenSource(int *outWidth,int *outHeight,int *outRotation,BOOL fresh) {
    @autoreleasepool {
        NSDictionary *info = unpack(AGDisplayInfo());
        int w = [info[@"width"] intValue], h = [info[@"height"] intValue];
        if (w <= 0 || h <= 0 || (uint64_t)w*h > 32000000) return NULL;
        NSString *failure = nil;
        // Public/raw screenshots already have their own Go reuse window.
        // Force a new source here rather than stacking two 15 ms windows.
        if(fresh)AGInvalidateCaptureImage();
        CGImageRef image = AGCopyScreenImage(w,h,&failure);
        if (!image) { NSLog(@"AGOV capture: %@", failure); return NULL; }
        int rotation = [info[@"rotation"] intValue];
        if (rotation & 1) { int tmp=w; w=h; h=tmp; }
        *outWidth=w;*outHeight=h;*outRotation=rotation;
        return image;
    }
}
CGImageRef AGCopyMainScreenSource(int *w,int *h,int *rotation){return copyMainScreenSource(w,h,rotation,NO);}

void *BridgeScreenshotRaw(int *outWidth, int *outHeight, int *outBytesPerRow, int *outRotation) {
    @autoreleasepool {
        int w=0,h=0,rotation=0;
        CGImageRef image=copyMainScreenSource(&w,&h,&rotation,YES);
        if (!image) return NULL;
        void *pixels = calloc(h, (size_t)w*4);
        CGColorSpaceRef rgb = CGColorSpaceCreateDeviceRGB();
        CGContextRef context = pixels ? CGBitmapContextCreate(pixels,w,h,8,w*4,rgb,kCGBitmapByteOrder32Little|kCGImageAlphaPremultipliedFirst) : NULL;
        CGColorSpaceRelease(rgb);
        if (context) {
            AGDrawImage(context,image,w,h,rotation);
            CGContextRelease(context);
            *outWidth=w; *outHeight=h; *outBytesPerRow=w*4;
            if (outRotation) *outRotation = rotation * 90;
        } else { free(pixels); pixels=NULL; }
        CGImageRelease(image);
        return pixels;
    }
}

void BridgeTouchDownFinger(double pixelX, double pixelY, int finger) {
    @autoreleasepool {
        unpack(AGInput(@"motion.pointer", @{@"phase":@"down", @"x":@(pixelX), @"y":@(pixelY), @"id":@(finger)}));
    }
}

void BridgeTouchMoveFinger(double pixelX, double pixelY, int finger) {
    @autoreleasepool {
        unpack(AGInput(@"motion.pointer", @{@"phase":@"move", @"x":@(pixelX), @"y":@(pixelY), @"id":@(finger)}));
    }
}

void BridgeTouchUpFinger(double pixelX, double pixelY, int finger) {
    @autoreleasepool {
        unpack(AGInput(@"motion.pointer", @{@"phase":@"up", @"x":@(pixelX), @"y":@(pixelY), @"id":@(finger)}));
    }
}

void BridgePressHome(void) {
    @autoreleasepool {
        BridgePressKey(0x0c, 0x40);
    }
}

void BridgePressKey(uint32_t page, uint32_t usage) {
    @autoreleasepool {
        unpack(AGInput(@"ime.key", @{@"page":@(page), @"usage":@(usage)}));
    }
}

void BridgeNativeSize(double *outW, double *outH) {
    @autoreleasepool {
        NSDictionary *info = unpack(AGDisplayInfo());
        BOOL landscape = [info[@"rotation"] intValue] & 1;
        if (outW) *outW = [info[landscape ? @"height" : @"width"] doubleValue];
        if (outH) *outH = [info[landscape ? @"width" : @"height"] doubleValue];
    }
}

double BridgeScreenScale(void) {
    @autoreleasepool {
        return [unpack(AGDisplayInfo())[@"scale"] doubleValue];
    }
}

int BridgeScreenOrientation(void) {
    @autoreleasepool {
        return AGScreenRotation();
    }
}

int BridgeOpenApp(const char *bundleID) {
    @autoreleasepool {
        return bundleID && [unpack(AGApplication(@"app.launch", @{@"bundleId":@(bundleID)}))[@"submitted"] boolValue];
    }
}

void BridgeShowToast(const char *message, float x, float y,int durationMs) {
    @autoreleasepool {
        if(message) unpack(AGUtils(@"utils.toast", @{@"message":@(message), @"x":@(x), @"y":@(y), @"duration":@(durationMs)}));
    }
}

void BridgeInputText(const char *text) {
    @autoreleasepool {
        if(text) unpack(AGInput(@"ime.text", @{@"text":@(text)}));
    }
}

void BridgeConsoleCreate(int cid) {
    @autoreleasepool {
        [AGNativeUI createConsole:cid];
    }
}

void BridgeConsoleDestroy(int cid) {
    @autoreleasepool {
        [AGNativeUI destroyConsole:cid];
    }
}

void BridgeConsoleShow(int cid) {
    @autoreleasepool {
        [AGNativeUI showConsole:cid];
    }
}

void BridgeConsoleHide(int cid) {
    @autoreleasepool {
        [AGNativeUI hideConsole:cid];
    }
}

int BridgeConsoleIsVisible(int cid) {
    @autoreleasepool {
        return [AGNativeUI isConsoleVisible:cid] ? 1 : 0;
    }
}

void BridgeConsoleLog(int cid, const char *text, float r, float g, float b) {
    @autoreleasepool {
        if (!text) return;
        NSString *str = [NSString stringWithUTF8String:text];
        UIColor *color = [UIColor colorWithRed:r green:g blue:b alpha:1];
        [AGNativeUI consoleLog:cid text:str color:color];
    }
}

void BridgeConsoleClear(int cid) {
    @autoreleasepool {
        [AGNativeUI consoleClear:cid];
    }
}

void BridgeConsoleSetPosition(int cid, float x, float y) {
    @autoreleasepool {
        [AGNativeUI setConsolePosition:cid x:x y:y];
    }
}

void BridgeConsoleSetSize(int cid, float width, float height) {
    @autoreleasepool {
        [AGNativeUI setConsoleSize:cid width:width height:height];
    }
}

void BridgeConsoleSetFontSize(int cid, float size) {
    @autoreleasepool {
        [AGNativeUI setConsoleFontSize:cid size:(CGFloat)size];
    }
}

void BridgeConsoleSetBgColor(int cid, float r, float g, float b, float a) {
    @autoreleasepool {
        UIColor *color = [UIColor colorWithRed:r green:g blue:b alpha:a];
        [AGNativeUI setConsoleBgColor:cid color:color];
    }
}

char *BridgeSerialNumber(void) {
    @autoreleasepool {
        CFTypeRef (*copyAnswer)(CFStringRef) = AGSymbol("MGCopyAnswer");
        if (!copyAnswer) return NULL;
        CFTypeRef value = copyAnswer(CFSTR("SerialNumber"));
        char *serial = value && CFGetTypeID(value)==CFStringGetTypeID() ? strdup([(NSString *)value UTF8String]) : NULL;
        if(value) CFRelease(value);
        return serial;
    }
}

int BridgeIsScreenLocked(void) {
    @autoreleasepool {
        NSNumber *value=unpack(AGDevice(@"device.unlocked",@{}))[@"unlocked"];
        return value && !value.boolValue;
    }
}

void BridgeKeepScreenOn(void) {
    @autoreleasepool {
        unpack(AGDevice(@"device.keep_awake", @{@"on":@YES}));
    }
}

void BridgeWakeUp(void) {
    @autoreleasepool {
        // Use the state-aware implementation; two power presses immediately
        // blank a device which the first press has just woken.
        unpack(AGDevice(@"device.wake",@{}));
    }
}

extern int proc_pidinfo(int pid, int flavor, uint64_t arg, void *buffer, int buffersize);
#define PROC_PIDTASKINFO 4

struct my_proc_taskinfo {
    uint64_t pti_virtual_size;
    uint64_t pti_resident_size;
    uint64_t pti_total_user;
    uint64_t pti_total_system;
    uint64_t pti_threads_user;
    uint64_t pti_threads_system;
    int32_t  pti_policy;
    int32_t  pti_faults;
    int32_t  pti_pageins;
    int32_t  pti_cow_faults;
    int32_t  pti_messages_sent;
    int32_t  pti_messages_received;
    int32_t  pti_syscalls_mach;
    int32_t  pti_syscalls_unix;
    int32_t  pti_csw;
    int32_t  pti_threadnum;
    int32_t  pti_numrunning;
    int32_t  pti_priority;
};

int BridgeGetPidByName(const char *name) {
    @autoreleasepool {
        if (!name) return -1;
        int mib[4] = {CTL_KERN, KERN_PROC, KERN_PROC_ALL, 0};
        size_t size = 0;
        if (sysctl(mib, 4, NULL, &size, NULL, 0) < 0) return -1;
        struct kinfo_proc *procs = malloc(size);
        if (!procs) return -1;
        if (sysctl(mib, 4, procs, &size, NULL, 0) < 0) { free(procs); return -1; }
        int count = (int)(size / sizeof(struct kinfo_proc));
        int found = -1;
        for (int i = 0; i < count; i++) {
            if (strcmp(procs[i].kp_proc.p_comm, name) == 0) {
                found = procs[i].kp_proc.p_pid;
                break;
            }
        }
        free(procs);
        return found;
    }
}

int BridgeGetMemoryUsageKB(int pid) {
    @autoreleasepool {
        if (pid == 0) pid = getpid();
        struct my_proc_taskinfo ti;
        int ret = proc_pidinfo(pid, PROC_PIDTASKINFO, 0, &ti, sizeof(ti));
        if (ret <= 0) return -1;
        return (int)(ti.pti_resident_size / 1024);
    }
}

double BridgeGetCpuUsage(int pid) {
    @autoreleasepool {
        if (pid == 0) pid = getpid();
        struct my_proc_taskinfo ti1, ti2;
        int ret = proc_pidinfo(pid, PROC_PIDTASKINFO, 0, &ti1, sizeof(ti1));
        if (ret <= 0) return 0.0;

        usleep(200000);

        ret = proc_pidinfo(pid, PROC_PIDTASKINFO, 0, &ti2, sizeof(ti2));
        if (ret <= 0) return 0.0;

        uint64_t t1 = ti1.pti_total_user + ti1.pti_total_system;
        uint64_t t2 = ti2.pti_total_user + ti2.pti_total_system;
        double cpuTime = (double)(t2 - t1) / 1000000000.0;
        return cpuTime / 0.2 * 100.0;
    }
}

void BridgeReboot(void) {
    @autoreleasepool {
        unpack(AGDevice(@"device.reboot", @{}));
    }
}

int BridgeVpnStatus(void) {
    @autoreleasepool {
        return [unpack(AGDevice(@"device.vpn_status", @{}))[@"on"] boolValue];
    }
}

int BridgeSetVPNEnabled(int enabled) {
    @autoreleasepool {
        return [unpack(AGDevice(@"device.vpn_set", @{@"enabled":@(enabled!=0)}))[@"ok"] boolValue];
    }
}

int BridgeSetWiFiEnabled(int enabled) {
    @autoreleasepool {
        return [unpack(AGDevice(@"device.wifi_set", @{@"enabled":@(enabled!=0)}))[@"submitted"] boolValue];
    }
}

int BridgeAlert(const char *title, const char *message, const char *btn1, const char *btn2) {
    @autoreleasepool {
        NSString *t = title ? [NSString stringWithUTF8String:title] : @"";
        NSString *m = message ? [NSString stringWithUTF8String:message] : @"";
        NSString *b1 = btn1 ? [NSString stringWithUTF8String:btn1] : @"确定";
        NSString *b2 = btn2 ? [NSString stringWithUTF8String:btn2] : nil;
        NSNumber *index=unpack(AGUtils(@"utils.alert", @{@"title":t, @"content":m, @"buttons":b2 ? @[b1,b2] : @[b1]}))[@"index"];
        return index ? index.intValue : -1;
    }
}

char *BridgeInputAlert(const char *title, const char *message, const char *placeholder, const char *defaultText, const char *btn1, const char *btn2) {
    @autoreleasepool {
        NSString *t = title ? [NSString stringWithUTF8String:title] : @"";
        NSString *m = message ? [NSString stringWithUTF8String:message] : nil;
        NSString *p = placeholder ? [NSString stringWithUTF8String:placeholder] : @"";
        NSString *d = defaultText ? [NSString stringWithUTF8String:defaultText] : nil;
        NSString *b1 = btn1 ? [NSString stringWithUTF8String:btn1] : @"确定";
        NSString *b2 = btn2 ? [NSString stringWithUTF8String:btn2] : nil;
        NSDictionary *answer = unpack(AGUtils(@"utils.input_alert", @{@"title":t, @"content":m ?: @"", @"placeholder":p, @"default":d ?: @"", @"buttons":b2 ? @[b1,b2] : @[b1]}));
        NSString *result = [answer[@"confirm"] boolValue] ? answer[@"text"] : nil;
        if (!result) return NULL;
        return strdup(result.UTF8String);
    }
}

int BridgeKillApp(const char *bundleID) {
    @autoreleasepool {
        return bundleID && [unpack(AGApplication(@"app.stop", @{@"bundleId":@(bundleID)}))[@"stopped"] boolValue];
    }
}

char *BridgeFrontmostApp(void) {
    @autoreleasepool {
        NSString *value=unpack(AGApplication(@"app.foreground", @{}))[@"bundleId"];
        return value ? strdup(value.UTF8String) : NULL;
    }
}

int BridgeOpenURL(const char *url) {
    @autoreleasepool {
        return url && [unpack(AGApplication(@"app.open_url", @{@"url":@(url)}))[@"opened"] boolValue];
    }
}

char *BridgeGetAppList(int includeSystem) {
    @autoreleasepool {
        ag_ios_result r=AGApplication(@"app.list_all", @{@"system":@(includeSystem != 0)});
        char *json = !r.code && r.data ? strndup((char *)r.data,r.length) : NULL;
        free(r.data); return json;
    }
}

char *BridgeSelfBundleID(void) {
    @autoreleasepool {
        NSString *bid = [NSBundle bundleWithPath:AGApplicationBundlePath()].bundleIdentifier;
        if (bid.length) return strdup(bid.UTF8String);
        // Legacy standalone scripts may run from the host data container.
        char pathBuf[4096] = {0};
        if (proc_pidpath(getpid(), pathBuf, sizeof(pathBuf)) <= 0) return strdup("");
        NSString *dir = [NSString stringWithUTF8String:pathBuf];
        while (dir.length > 1) {
            dir = [dir stringByDeletingLastPathComponent];
            NSString *metaPath = [dir stringByAppendingPathComponent:
                @".com.apple.mobile_container_manager.metadata.plist"];
            NSDictionary *meta = [NSDictionary dictionaryWithContentsOfFile:metaPath];
            bid = meta[@"MCMMetadataIdentifier"];
            if (bid.length > 0) return strdup(bid.UTF8String);
        }

        return strdup("");
    }
}

char *BridgeGetAppName(const char *bundleID) {
    @autoreleasepool {
        if (!bundleID) return NULL;
        NSString *value=unpack(AGApplication(@"app.info", @{@"bundleId":@(bundleID)}))[@"name"];
        return value ? strdup(value.UTF8String) : NULL;
    }
}

char *BridgeGetAppVersion(const char *bundleID) {
    @autoreleasepool {
        if (!bundleID) return NULL;
        NSString *value=unpack(AGApplication(@"app.info", @{@"bundleId":@(bundleID)}))[@"version"];
        return value ? strdup(value.UTF8String) : NULL;
    }
}

char *BridgeGetAppBundlePath(const char *bundleID) {
    @autoreleasepool {
        if (!bundleID) return NULL;
        NSString *value=unpack(AGApplication(@"app.bundle_path", @{@"bundleId":@(bundleID)}))[@"path"];
        return value ? strdup(value.UTF8String) : NULL;
    }
}

char *BridgeGetAppDataPath(const char *bundleID) {
    @autoreleasepool {
        if (!bundleID) return NULL;
        NSString *value=unpack(AGApplication(@"app.data_path", @{@"bundleId":@(bundleID)}))[@"path"];
        return value ? strdup(value.UTF8String) : NULL;
    }
}

int BridgeIsAppInstalled(const char *bundleID) {
    @autoreleasepool {
        return bundleID && [unpack(AGApplication(@"app.installed", @{@"bundleId":@(bundleID)}))[@"installed"] boolValue];
    }
}

void *BridgeGetAppIcon(const char *bundleID, int *outLen) {
    @autoreleasepool {
        if (!outLen) return NULL;
        *outLen=0;
        if (!bundleID) return NULL;
        ag_ios_result r=AGApplication(@"app.icon", @{@"bundleId":@(bundleID)});
        if (r.code || r.length > INT_MAX) { free(r.data); return NULL; }
        *outLen=(int)r.length; return r.data;
    }
}

int BridgeUninstallApp(const char *bundleID) {
    @autoreleasepool {
        return bundleID && [unpack(AGApplication(@"app.uninstall", @{@"bundleId":@(bundleID)}))[@"uninstalled"] boolValue];
    }
}

int BridgeInstallApp(const char *ipaPath) {
    @autoreleasepool {
        return ipaPath && [unpack(AGApplication(@"app.install", @{@"path":@(ipaPath)}))[@"installed"] boolValue];
    }
}

int BridgeClearAppData(const char *bundleID) {
    @autoreleasepool {
        return bundleID && [unpack(AGApplication(@"app.clear", @{@"bundleId":@(bundleID)}))[@"cleared"] boolValue];
    }
}

void BridgeHudCreate(int hid) {
    @autoreleasepool {
        [AGNativeUI createHud:hid];
    }
}

void BridgeHudDestroy(int hid) {
    @autoreleasepool {
        [AGNativeUI destroyHud:hid];
    }
}

void BridgeHudShow(int hid) {
    @autoreleasepool {
        [AGNativeUI showHud:hid];
    }
}

void BridgeHudHide(int hid) {
    @autoreleasepool {
        [AGNativeUI hideHud:hid];
    }
}

int BridgeHudIsVisible(int hid) {
    @autoreleasepool {
        return [AGNativeUI isHudVisible:hid] ? 1 : 0;
    }
}

void BridgeHudSetPosition(int hid, float x1, float y1, float x2, float y2) {
    @autoreleasepool {
        [AGNativeUI setHudPosition:hid x1:x1 y1:y1 x2:x2 y2:y2];
    }
}

void BridgeHudSetBgColor(int hid, float r, float g, float b, float a) {
    @autoreleasepool {
        UIColor *color = [UIColor colorWithRed:r green:g blue:b alpha:a];
        [AGNativeUI setHudBgColor:hid color:color];
    }
}

void BridgeHudSetFontSize(int hid, float size) {
    @autoreleasepool {
        CGFloat scale = [UIScreen mainScreen].scale;
        [AGNativeUI setHudFontSize:hid size:size / scale];
    }
}

void BridgeHudSetText(int hid, const char *packed) {
    @autoreleasepool {
        if (!packed) return;
        NSString *str = [NSString stringWithUTF8String:packed];
        [AGNativeUI setHudText:hid packed:str];
    }
}

// ─── H264 Video Streaming ───

static void nativePacket(const uint8_t *p,int n) { goH264DataCallback((void *)p,n); }
static void nativeFrame(const uint8_t *p,int w,int h,int stride) { goRawFrameCallback((void *)p,w,h,stride); }

void BridgeH264SetCallback(void) {
    @autoreleasepool {
        if (AGH264CallbackSet(nativePacket) < 0) NSLog(@"AGOV H264SetCallback failed");
    }
}

void BridgeH264SetEncoderParams(int resolution, int bitrate, int fps) {
    @autoreleasepool {
        if (AGH264ParamsSet(resolution, bitrate, fps) < 0) NSLog(@"AGOV H264SetEncoderParams failed");
    }
}

void BridgeH264StartEncoding(void) {
    @autoreleasepool {
        if (AGH264Start() < 0) NSLog(@"AGOV H264StartEncoding failed");
    }
}

void BridgeH264StopEncoding(void) {
    @autoreleasepool {
        if (AGH264Stop() < 0) NSLog(@"AGOV H264StopEncoding failed");
    }
}

// ─── Raw Frame Capture ───

void BridgeRawFrameSetCallback(void) {
    @autoreleasepool {
        if (AGRawCallbackSet(nativeFrame) < 0) NSLog(@"AGOV RawFrameSetCallback failed");
    }
}

void BridgeRawFrameStart(void) {
    @autoreleasepool {
        if (AGRawStart() < 0) NSLog(@"AGOV RawFrameStart failed");
    }
}

void BridgeRawFrameStop(void) {
    @autoreleasepool {
        if (AGRawStop() < 0) NSLog(@"AGOV RawFrameStop failed");
    }
}

int BridgeSpawnRootBinary(const char *path, const char *argsJSON) {
    @autoreleasepool {
        if (!path || !path[0]) return -1;

        NSString *binaryPath = [NSString stringWithUTF8String:path];
        NSArray<NSString *> *arguments = nil;

        if (argsJSON && argsJSON[0]) {
            NSData *jsonData = [[NSString stringWithUTF8String:argsJSON] dataUsingEncoding:NSUTF8StringEncoding];
            id decoded = [NSJSONSerialization JSONObjectWithData:jsonData options:0 error:NULL];
            if ([decoded isKindOfClass:[NSArray class]]) {
                NSMutableArray<NSString *> *parsed = [NSMutableArray array];
                for (id item in (NSArray *)decoded) {
                    if ([item isKindOfClass:[NSString class]]) {
                        [parsed addObject:item];
                    }
                }
                arguments = parsed;
            }
        }

        if (geteuid()!=0) return -1;
        NSNumber *pid=unpack(AGUtils(@"utils.spawn", @{@"path":binaryPath, @"args":arguments ?: @[]}))[@"pid"];
        return pid ? pid.intValue : -1;
    }
}
