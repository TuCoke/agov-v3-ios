//go:build ios

#import "core.h"
#import <Foundation/Foundation.h>
#import <UIKit/UIKit.h>
#import <dispatch/dispatch.h>
#import <mach/mach.h>
#import <string.h>
#import <sys/utsname.h>
#include <notify.h>

// UIKit callers can originate on the Go script thread or in a UI callback.
static void onUIThread(dispatch_block_t work) {
    if (NSThread.isMainThread) work();
    else dispatch_sync(dispatch_get_main_queue(), work);
}

char *BridgeDeviceModel(void) {
    struct utsname info;
    if (uname(&info) != 0) return NULL;
    return strdup(info.machine);
}

char *BridgeSystemVersion(void) {
    __block char *version = NULL;
    onUIThread(^{
        const char *text = UIDevice.currentDevice.systemVersion.UTF8String;
        if (text) version = strdup(text);
    });
    return version;
}

int BridgeBatteryLevel(void) {
    __block int percent = -1;
    onUIThread(^{
        UIDevice *device = UIDevice.currentDevice;
        device.batteryMonitoringEnabled = YES;
        float level = device.batteryLevel;
        if (level >= 0) percent = (int)(level * 100.0f);
    });
    return percent;
}

int BridgeBatteryState(void) {
    __block int state = 0;
    onUIThread(^{
        UIDevice *device = UIDevice.currentDevice;
        device.batteryMonitoringEnabled = YES;
        state = (int)device.batteryState;
    });
    return state;
}

float BridgeScreenBrightness(void) {
    __block float brightness = 0;
    onUIThread(^{ brightness = (float)UIScreen.mainScreen.brightness; });
    return brightness;
}

int BridgeIsScreenOn(void) {
    // A background UIKit plugin can report zero brightness on a lit screen.
    int token=0;
    if(notify_register_check("com.apple.springboard.hasBlankedScreen",&token)!=NOTIFY_STATUS_OK)return 0;
    uint64_t blanked=0;int status=notify_get_state(token,&blanked);notify_cancel(token);
    return status==NOTIFY_STATUS_OK && blanked==0;
}

uint64_t BridgeTotalMemory(void) {
    return NSProcessInfo.processInfo.physicalMemory;
}

uint64_t BridgeAvailableMemory(void) {
    host_t host = mach_host_self();
    vm_statistics64_data_t stats;
    mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
    kern_return_t result = host_statistics64(host, HOST_VM_INFO64,
                                            (host_info64_t)&stats, &count);
    mach_port_deallocate(mach_task_self(), host);
    if (result != KERN_SUCCESS) return 0;
    return ((uint64_t)stats.free_count + stats.inactive_count) * vm_page_size;
}

void BridgeSetClipboard(const char *text) {
    if (!text) return;
    onUIThread(^{
        NSString *value = [NSString stringWithUTF8String:text];
        if (value) UIPasteboard.generalPasteboard.string = value;
    });
}

char *BridgeGetClipboard(void) {
    __block char *copy = NULL;
    onUIThread(^{
        const char *value = UIPasteboard.generalPasteboard.string.UTF8String;
        if (value) copy = strdup(value);
    });
    return copy;
}
