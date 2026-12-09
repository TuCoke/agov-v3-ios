#import "jetsam_guard.h"
#include <dlfcn.h>
#include <stdint.h>
#include <unistd.h>

typedef struct {
    int32_t priority;
    uint64_t user_data;
} ag_memorystatus_priority_properties_t;

static int ag_memorystatus_control(uint32_t command, int32_t pid, uint32_t flags, void *buffer, size_t buffersize) {
    typedef int (*ms_fn)(uint32_t, int32_t, uint32_t, void *, size_t);
    static ms_fn fn = NULL;
    static dispatch_once_t onceToken;
    dispatch_once(&onceToken, ^{
        fn = (ms_fn)dlsym(RTLD_DEFAULT, "memorystatus_control");
    });
    if (!fn) return -1;
    return fn(command, pid, flags, buffer, buffersize);
}

static int ag_proc_track_dirty(pid_t pid, uint32_t flags) {
    typedef int (*dirty_fn)(pid_t, uint32_t);
    static dirty_fn fn = NULL;
    static dispatch_once_t onceToken;
    dispatch_once(&onceToken, ^{
        fn = (dirty_fn)dlsym(RTLD_DEFAULT, "proc_track_dirty");
    });
    if (!fn) return -1;
    return fn(pid, flags);
}

void AGBypassJetsam(void) {
    pid_t pid = getpid();
    // MEMORYSTATUS_CMD_SET_PRIORITY_PROPERTIES (1) -> JETSAM_PRIORITY_CRITICAL (19)
    ag_memorystatus_priority_properties_t props = { .priority = 19, .user_data = 0 };
    (void)ag_memorystatus_control(1, pid, 0, &props, sizeof(props));
    // MEMORYSTATUS_CMD_SET_JETSAM_HIGH_WATER_MARK (5) -> unlimited (-1)
    (void)ag_memorystatus_control(5, pid, (uint32_t)-1, NULL, 0);
    // MEMORYSTATUS_CMD_SET_JETSAM_TASK_LIMIT (6) -> unlimited (-1)
    (void)ag_memorystatus_control(6, pid, (uint32_t)-1, NULL, 0);
    // MEMORYSTATUS_CMD_SET_PROCESS_IS_MANAGED (7) -> unmanaged (0)
    (void)ag_memorystatus_control(7, pid, 0, NULL, 0);
    // Clear PROC_DIRTY_TRACK / PROC_DIRTY_ALLOW_IDLE_EXIT
    (void)ag_proc_track_dirty(pid, 0);
}

void AGResetIdleTimer(void) {
    typedef void (*reset_fn)(void);
    static reset_fn fn = NULL;
    static dispatch_once_t onceToken;
    dispatch_once(&onceToken, ^{
        void *handle = dlopen("/System/Library/PrivateFrameworks/BackBoardServices.framework/BackBoardServices", RTLD_LAZY);
        if (handle) {
            fn = (reset_fn)dlsym(handle, "BKSHIDServicesResetUserEventTimer");
        }
    });
    if (fn) {
        fn();
    }
}
