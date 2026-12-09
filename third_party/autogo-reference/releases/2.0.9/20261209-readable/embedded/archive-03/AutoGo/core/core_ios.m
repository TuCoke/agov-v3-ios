//go:build ios

#import "core_ios.h"
#import "ios/STKit.h"
#import "_cgo_export.h"
#import <dispatch/dispatch.h>
#import <unistd.h>
#import <stdlib.h>
#import <sys/sysctl.h>
#import <string.h>

extern int proc_pidpath(int pid, void *buffer, uint32_t buffersize);

void *BridgeScreenshotRaw(int *outWidth, int *outHeight, int *outBytesPerRow) {
    return [STKit captureScreenRaw:outWidth height:outHeight bytesPerRow:outBytesPerRow];
}

void BridgeTouchDownFinger(double pixelX, double pixelY, int finger) {
    [STKit touchDownAtX:pixelX y:pixelY finger:finger];
}

void BridgeTouchMoveFinger(double pixelX, double pixelY, int finger) {
    [STKit touchMoveToX:pixelX y:pixelY finger:finger];
}

void BridgeTouchUpFinger(double pixelX, double pixelY, int finger) {
    [STKit touchUpAtX:pixelX y:pixelY finger:finger];
}

void BridgePressHome(void) {
    [STKit keyDownWithPage:STKeyPageConsumer usage:STKeyHome];
    usleep(100000);
    [STKit keyUpWithPage:STKeyPageConsumer usage:STKeyHome];
}

void BridgePressKey(uint32_t page, uint32_t usage) {
    [STKit keyDownWithPage:page usage:usage];
    usleep(100000);
    [STKit keyUpWithPage:page usage:usage];
}

void BridgeNativeSize(double *outW, double *outH) {
    CGSize s = [STKit nativeSize];
    if (outW) *outW = s.width;
    if (outH) *outH = s.height;
}

double BridgeScreenScale(void) {
    return (double)[STKit screenScale];
}

int BridgeScreenOrientation(void) {
    return [STKit screenOrientation];
}

int BridgeOpenApp(const char *bundleID) {
    if (!bundleID) return 0;
    return [STKit openApp:[NSString stringWithUTF8String:bundleID]] ? 1 : 0;
}

char *BridgeVdisplayRequest(const char *operation, const char *parametersJSON, char **outError) {
    @autoreleasepool {
        if (outError) *outError = NULL;
        NSString *op = operation ? [NSString stringWithUTF8String:operation] : nil;
        NSString *json = parametersJSON ? [NSString stringWithUTF8String:parametersJSON] : nil;
        NSError *error = nil;
        id parameters = json ? [NSJSONSerialization JSONObjectWithData:[json dataUsingEncoding:NSUTF8StringEncoding]
                                                               options:0 error:&error] : nil;
        if (!op.length || ![parameters isKindOfClass:[NSDictionary class]]) {
            if (outError) *outError = strdup("Invalid virtual display operation or parameter object");
            return NULL;
        }
        NSDictionary *result = [STKit vdisplayRequest:op parameters:parameters error:&error];
        if (!result) {
            if (outError) *outError = strdup((error.localizedDescription ?: @"Virtual display request failed").UTF8String);
            return NULL;
        }
        NSData *encoded = [NSJSONSerialization dataWithJSONObject:result options:0 error:&error];
        NSString *response = encoded ? [[NSString alloc] initWithData:encoded encoding:NSUTF8StringEncoding] : nil;
        if (!response) {
            if (outError) *outError = strdup("Cannot encode virtual display result");
            return NULL;
        }
        return strdup(response.UTF8String);
    }
}

void BridgeVdisplaySetCallback(void) {
    [STKit vdisplaySetTouchCallback:^(int displayId, int action, int x, int y) {
        goVdisplayTouchCallback(displayId, action, x, y);
    }];
}

void BridgeShowToast(const char *message, float x, float y,int durationMs) {
    if (!message) return;
    NSString *str = [NSString stringWithUTF8String:message];
    dispatch_sync(dispatch_get_main_queue(), ^{
        [STKit showSystemToast:str x:(CGFloat)x y:(CGFloat)y durationMs:(NSInteger)durationMs];
    });
}

void BridgeSetClipboard(const char *text) {
    if (!text) return;
    NSString *str = [NSString stringWithUTF8String:text];
    dispatch_sync(dispatch_get_main_queue(), ^{ [STKit setClipboard:str]; });
}

char *BridgeGetClipboard(void) {
    __block NSString *result = nil;
    dispatch_sync(dispatch_get_main_queue(), ^{ result = [STKit getClipboard]; });
    if (!result) return NULL;
    return strdup(result.UTF8String);
}

void BridgeInputText(const char *text) {
    if (!text) return;
    NSString *str = [NSString stringWithUTF8String:text];
    [STKit inputText:str];
}

void BridgeConsoleCreate(int cid) {
    [STKit createConsole:cid];
}

void BridgeConsoleDestroy(int cid) {
    [STKit destroyConsole:cid];
}

void BridgeConsoleShow(int cid) {
    [STKit showConsole:cid];
}

void BridgeConsoleHide(int cid) {
    [STKit hideConsole:cid];
}

int BridgeConsoleIsVisible(int cid) {
    return [STKit isConsoleVisible:cid] ? 1 : 0;
}

void BridgeConsoleLog(int cid, const char *text, float r, float g, float b) {
    if (!text) return;
    NSString *str = [NSString stringWithUTF8String:text];
    UIColor *color = [UIColor colorWithRed:r green:g blue:b alpha:1];
    [STKit consoleLog:cid text:str color:color];
}

void BridgeConsoleClear(int cid) {
    [STKit consoleClear:cid];
}

void BridgeConsoleSetPosition(int cid, float x, float y) {
    [STKit setConsolePosition:cid x:x y:y];
}

void BridgeConsoleSetSize(int cid, float width, float height) {
    [STKit setConsoleSize:cid width:width height:height];
}

void BridgeConsoleSetFontSize(int cid, float size) {
    [STKit setConsoleFontSize:cid size:(CGFloat)size];
}

void BridgeConsoleSetBgColor(int cid, float r, float g, float b, float a) {
    UIColor *color = [UIColor colorWithRed:r green:g blue:b alpha:a];
    [STKit setConsoleBgColor:cid color:color];
}

char *BridgeDeviceModel(void) {
    NSString *m = [STKit deviceModel];
    return m ? strdup(m.UTF8String) : NULL;
}

char *BridgeSystemVersion(void) {
    NSString *v = [STKit systemVersion];
    return v ? strdup(v.UTF8String) : NULL;
}

char *BridgeSerialNumber(void) {
    NSString *s = [STKit serialNumber];
    return s ? strdup(s.UTF8String) : NULL;
}

int BridgeBatteryLevel(void) {
    return [STKit batteryLevel];
}

int BridgeBatteryState(void) {
    return [STKit batteryState];
}

int BridgeIsScreenOn(void) {
    return [STKit isScreenOn] ? 1 : 0;
}

int BridgeIsScreenLocked(void) {
    return [STKit isScreenLocked] ? 1 : 0;
}

float BridgeScreenBrightness(void) {
    return [STKit screenBrightness];
}

uint64_t BridgeTotalMemory(void) {
    return [STKit totalMemory];
}

uint64_t BridgeAvailableMemory(void) {
    return [STKit availableMemory];
}

void BridgeKeepScreenOn(void) {
    [STKit keepScreenOn];
}

void BridgeWakeUp(void) {
    BridgePressKey(0x0C, 0x30);
    usleep(100000);
    BridgePressKey(0x0C, 0x30);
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

int BridgeGetMemoryUsageKB(int pid) {
    if (pid == 0) pid = getpid();
    struct my_proc_taskinfo ti;
    int ret = proc_pidinfo(pid, PROC_PIDTASKINFO, 0, &ti, sizeof(ti));
    if (ret <= 0) return -1;
    return (int)(ti.pti_resident_size / 1024);
}

double BridgeGetCpuUsage(int pid) {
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

void BridgeReboot(void) {
    [STKit rebootDevice];
}

int BridgeVpnStatus(void) {
    return [STKit vpnStatus] ? 1 : 0;
}

int BridgeSetVPNEnabled(int enabled) {
    return [STKit setVPNEnabled:(enabled != 0)] ? 1 : 0;
}

int BridgeSetWiFiEnabled(int enabled) {
    return [STKit setWiFiEnabled:(enabled != 0)] ? 1 : 0;
}

int BridgeAlert(const char *title, const char *message, const char *btn1, const char *btn2) {
    NSString *t = title ? [NSString stringWithUTF8String:title] : @"";
    NSString *m = message ? [NSString stringWithUTF8String:message] : @"";
    NSString *b1 = btn1 ? [NSString stringWithUTF8String:btn1] : @"确定";
    NSString *b2 = btn2 ? [NSString stringWithUTF8String:btn2] : nil;
    return [STKit showAlert:t message:m btn1:b1 btn2:b2];
}

char *BridgeInputAlert(const char *title, const char *message, const char *placeholder, const char *defaultText, const char *btn1, const char *btn2) {
    NSString *t = title ? [NSString stringWithUTF8String:title] : @"";
    NSString *m = message ? [NSString stringWithUTF8String:message] : nil;
    NSString *p = placeholder ? [NSString stringWithUTF8String:placeholder] : @"";
    NSString *d = defaultText ? [NSString stringWithUTF8String:defaultText] : nil;
    NSString *b1 = btn1 ? [NSString stringWithUTF8String:btn1] : @"确定";
    NSString *b2 = btn2 ? [NSString stringWithUTF8String:btn2] : nil;
    NSString *result = [STKit showInputAlert:t message:m placeholder:p defaultText:d btn1:b1 btn2:b2];
    if (!result) return NULL;
    return strdup(result.UTF8String);
}

int BridgeKillApp(const char *bundleID) {
    if (!bundleID) return 0;
    return [STKit killApp:[NSString stringWithUTF8String:bundleID]] ? 1 : 0;
}

char *BridgeFrontmostApp(void) {
    NSString *bid = [STKit frontmostAppBundleID];
    if (!bid) return NULL;
    return strdup(bid.UTF8String);
}

int BridgeOpenURL(const char *url) {
    if (!url) return 0;
    return [STKit openURL:[NSString stringWithUTF8String:url]] ? 1 : 0;
}

char *BridgeGetAppList(int includeSystem) {
    NSString *json = [STKit getAppListJSON:(includeSystem != 0)];
    if (!json) return strdup("[]");
    return strdup(json.UTF8String);
}

char *BridgeSelfBundleID(void) {
    NSString *bid = nil;
    char pathBuf[4096] = {0};
    proc_pidpath(getpid(), pathBuf, sizeof(pathBuf));
    NSString *binPath = @(pathBuf);
    // binPath: <AppBundle>/Runtime/debug
    // 向上找到 /var/mobile/Containers/Data/Application/<UUID>/
    NSString *dir = binPath;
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

char *BridgeGetAppName(const char *bundleID) {
    if (!bundleID) return NULL;
    NSString *name = [STKit getAppName:[NSString stringWithUTF8String:bundleID]];
    if (!name) return NULL;
    return strdup(name.UTF8String);
}

char *BridgeGetAppVersion(const char *bundleID) {
    if (!bundleID) return NULL;
    NSString *ver = [STKit getAppVersion:[NSString stringWithUTF8String:bundleID]];
    if (!ver) return NULL;
    return strdup(ver.UTF8String);
}

char *BridgeGetAppBundlePath(const char *bundleID) {
    if (!bundleID) return NULL;
    NSString *bundlePath = [STKit getAppBundlePath:[NSString stringWithUTF8String:bundleID]];
    if (!bundlePath) return NULL;
    return strdup(bundlePath.UTF8String);
}

char *BridgeGetAppDataPath(const char *bundleID) {
    if (!bundleID) return NULL;
    NSString *dataPath = [STKit getAppDataPath:[NSString stringWithUTF8String:bundleID]];
    if (!dataPath) return NULL;
    return strdup(dataPath.UTF8String);
}

int BridgeIsAppInstalled(const char *bundleID) {
    if (!bundleID) return 0;
    return [STKit isAppInstalled:[NSString stringWithUTF8String:bundleID]] ? 1 : 0;
}

void *BridgeGetAppIcon(const char *bundleID, int *outLen) {
    if (!bundleID || !outLen) return NULL;
    NSData *data = [STKit getAppIcon:[NSString stringWithUTF8String:bundleID]];
    if (!data || data.length == 0) { *outLen = 0; return NULL; }
    *outLen = (int)data.length;
    void *buf = malloc(data.length);
    memcpy(buf, data.bytes, data.length);
    return buf;
}

int BridgeUninstallApp(const char *bundleID) {
    if (!bundleID) return 0;
    return [STKit uninstallApp:[NSString stringWithUTF8String:bundleID]] ? 1 : 0;
}

int BridgeInstallApp(const char *ipaPath) {
    if (!ipaPath) return 0;
    return [STKit installApp:[NSString stringWithUTF8String:ipaPath]] ? 1 : 0;
}

int BridgeClearAppData(const char *bundleID) {
    if (!bundleID) return 0;
    return [STKit clearAppData:[NSString stringWithUTF8String:bundleID]] ? 1 : 0;
}

void BridgeHudCreate(int hid) {
    [STKit createHud:hid];
}

void BridgeHudDestroy(int hid) {
    [STKit destroyHud:hid];
}

void BridgeHudShow(int hid) {
    [STKit showHud:hid];
}

void BridgeHudHide(int hid) {
    [STKit hideHud:hid];
}

int BridgeHudIsVisible(int hid) {
    return [STKit isHudVisible:hid] ? 1 : 0;
}

void BridgeHudSetPosition(int hid, float x1, float y1, float x2, float y2) {
    [STKit setHudPosition:hid x1:x1 y1:y1 x2:x2 y2:y2];
}

void BridgeHudSetBgColor(int hid, float r, float g, float b, float a) {
    UIColor *color = [UIColor colorWithRed:r green:g blue:b alpha:a];
    [STKit setHudBgColor:hid color:color];
}

void BridgeHudSetFontSize(int hid, float size) {
    CGFloat scale = [UIScreen mainScreen].scale;
    [STKit setHudFontSize:hid size:size / scale];
}

void BridgeHudSetText(int hid, const char *packed) {
    if (!packed) return;
    NSString *str = [NSString stringWithUTF8String:packed];
    [STKit setHudText:hid packed:str];
}

// ─── H264 Video Streaming ───

void BridgeH264SetCallback(void) {
    [STKit h264SetCallback:^(const uint8_t *data, int length) {
        goH264DataCallback((void *)data, length);
    }];
}

void BridgeH264SetEncoderParams(int resolution, int bitrate, int fps) {
    [STKit h264SetEncoderParamsWithResolution:resolution bitrate:bitrate framerate:fps];
}

void BridgeH264StartEncoding(void) {
    [STKit h264StartEncoding];
}

void BridgeH264StopEncoding(void) {
    [STKit h264StopEncoding];
}

// Lifecycle invalidation and explicitly requested host snapshot replies only.
void BridgeVdisplaySetReceiver(void) {
    [STKit vdisplaySetFrameCallback:^(const uint8_t *data, int width, int height, int stride,
                                      int displayId, uint64_t sequence, int kind) {
        goVdisplayFrameCallback((void *)data, width, height, stride, displayId,
                               (unsigned long long)sequence, kind);
    }];
}

void BridgeRawFrameStop(void) {
    [STKit rawFrameStop];
}

int BridgeMainCaptureState(int *geometry, uint64_t *counters) {
    @autoreleasepool {
        return [STKit mainCaptureState:geometry counters:counters];
    }
}

int BridgeMainCaptureGeometry(int *geometry) {
    @autoreleasepool {
        return [STKit mainCaptureGeometry:geometry];
    }
}

int BridgeMainCaptureInto(uint8_t *destination, size_t capacity,
                                      const int *expected, BridgeMainCaptureMetrics *metrics) {
    @autoreleasepool {
        return [STKit mainCaptureInto:destination capacity:capacity
                                         expected:expected geometry:metrics->geometry
                                         counters:metrics->counters milliseconds:metrics->milliseconds];
    }
}

int BridgeVirtualCaptureInto(uint8_t *destination, size_t capacity,
    uint32_t contextID, int width, int height, double scale, BridgeVirtualCaptureMetrics *metrics) {
    @autoreleasepool {
        return [STKit virtualCaptureInto:destination capacity:capacity contextID:contextID
                                              width:width height:height scale:scale
                                           counters:metrics->counters milliseconds:metrics->milliseconds];
    }
}

int BridgeSpawnRootBinary(const char *path, const char *argsJSON) {
    if (!path || !path[0]) return -1;

    NSString *binaryPath = [NSString stringWithUTF8String:path];
    NSArray<NSString *> *arguments = nil;

    if (argsJSON && argsJSON[0]) {
        NSData *jsonData = [[NSString stringWithUTF8String:argsJSON] dataUsingEncoding:NSUTF8StringEncoding];
        id decoded = [NSJSONSerialization JSONObjectWithData:jsonData options:0 error:nil];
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

    return (int)[STKit spawnAsRoot:binaryPath arguments:arguments];
}
