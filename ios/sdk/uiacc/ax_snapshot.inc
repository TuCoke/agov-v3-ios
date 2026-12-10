#include <sys/sysctl.h>
#include <errno.h>

// AX is serialized by the collector. Keep the diagnostic on the calling
// thread so simultaneous primary/secondary queries cannot overwrite it.
static _Thread_local int ag_ax_copy_status = 0;

static void ag_ax_set_timeout(CFTypeRef element, float seconds) {
    if (!element) return;
    static int (*setTimeout)(CFTypeRef, float) = NULL;
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        setTimeout = dlsym(RTLD_DEFAULT, "AXUIElementSetMessagingTimeout");
    });
    if (setTimeout) setTimeout(element, seconds);
}

static BOOL ag_ax_is_transient_error(int status) {
    // -25202 invalid element, -25204 cannotComplete, -25208 apiDisabled,
    // -25211 serverNotFound, -25215 stale observer/IPC after lock or lifecycle change.
    return status == -25202 || status == -25204 || status == -25208 ||
           status == -25211 || status == -25215;
}

static NSMethodSignature *ag_ax_method(id object, SEL selector, NSUInteger argc) {
    if (![object respondsToSelector:selector]) return nil;
    NSMethodSignature *signature = [object methodSignatureForSelector:selector];
    return signature.numberOfArguments == argc + 2 ? signature : nil;
}

static id ag_ax_object(id object, SEL selector) {
    const char *type = ag_ax_method(object, selector, 0).methodReturnType;
    return type && type[0] == '@' ? ((id(*)(id,SEL))objc_msgSend)(object, selector) : nil;
}

static NSDictionary *ag_ax_read_cache(id ui, NSArray *wanted) {
    static NSObject *cacheLock; static dispatch_once_t once;
    dispatch_once(&once, ^{cacheLock=[NSObject new];});
    @synchronized(cacheLock) {
    SEL enable = sel_registerName("enableCache:");
    SEL update = sel_registerName("updateCacheWithAttributes:");
    SEL disable = sel_registerName("disableCache");
    NSMethodSignature *signature = ag_ax_method(ui, update, 1);
    const char *type = [signature getArgumentTypeAtIndex:2];
    const char *enableType = [ag_ax_method(ui, enable, 1) getArgumentTypeAtIndex:2];
    if (!type || type[0] != '@' || !enableType) return nil;
    if (enableType[0] == 'B' || enableType[0] == 'c')
        ((void(*)(id,SEL,BOOL))objc_msgSend)(ui, enable, YES);
    else if (enableType[0] == '@')
        ((void(*)(id,SEL,id))objc_msgSend)(ui, enable, @YES);
    else return nil;
    @try {
        ((void(*)(id,SEL,id))objc_msgSend)(ui, update, wanted);
        id attrs = ag_ax_object(ui, sel_registerName("cachedAttributes"));
        return [attrs isKindOfClass:NSDictionary.class] ? [attrs copy] : nil;
    } @finally {
        if ([ui respondsToSelector:disable]) ((void(*)(id,SEL))objc_msgSend)(ui, disable);
    }
    }
}

// Do not cache this PID: the system-wide AX server can retain an old SpringBoard
// after a restart. Resolve the live process for every foreground snapshot.
static pid_t ag_ax_live_springboard_pid(void) {
    int mib[] = {CTL_KERN, KERN_PROC, KERN_PROC_ALL, 0};
    for (int attempt = 0; attempt < 3; ++attempt) {
        size_t size = 0;
        if (sysctl(mib, 4, NULL, &size, NULL, 0) != 0 || size == 0) return 0;
        if (size > SIZE_MAX - 16 * sizeof(struct kinfo_proc)) return 0;
        size += 16 * sizeof(struct kinfo_proc);
        struct kinfo_proc *processes = malloc(size);
        if (!processes) return 0;
        int result = sysctl(mib, 4, processes, &size, NULL, 0);
        int error = errno;
        pid_t pid = 0;
        if (result == 0) {
            for (size_t i = 0; i < size / sizeof(*processes); ++i) {
                if (processes[i].kp_eproc.e_ucred.cr_uid == 501 &&
                    strcmp(processes[i].kp_proc.p_comm, "SpringBoard") == 0) {
                    pid = processes[i].kp_proc.p_pid;
                    break;
                }
            }
        }
        free(processes);
        if (result == 0) return pid;
        if (error != ENOMEM) return 0;
    }
    return 0;
}

static NSDictionary *ag_ax_primary_snapshot_once(void) {
    CFTypeRef (*createApp)(int) = dlsym(RTLD_DEFAULT, "_AXUIElementCreateAppElementWithPid");
    int (*copyAttribute)(CFTypeRef, long long, CFTypeRef *) =
        dlsym(RTLD_DEFAULT, "AXUIElementCopyAttributeValue");
    Class uiClass = NSClassFromString(@"AXUIElement");
    SEL wrap = sel_registerName("uiElementWithAXElement:");
    if (!createApp || !copyAttribute || ![uiClass respondsToSelector:wrap]) return nil;

    pid_t pid = ag_ax_live_springboard_pid();
    if (pid <= 0) return nil;
    CFTypeRef springboard = createApp(pid);
    if (!springboard) return nil;
    ag_ax_set_timeout(springboard, 1.5f);
    CFTypeRef applications = NULL;
    @try {
        // 1102 is the same foreground application list used by currentApplications.
        int error = copyAttribute(springboard, 1102, &applications);
        ag_ax_copy_status = error;
        if (error != 0 || !applications ||
            CFGetTypeID(applications) != CFArrayGetTypeID() ||
            CFArrayGetCount((CFArrayRef)applications) == 0) return nil;
        CFTypeRef application = CFArrayGetValueAtIndex((CFArrayRef)applications, 0);
        id ui = ((id(*)(id, SEL, CFTypeRef))objc_msgSend)(uiClass, wrap, application);
        id snapshot = ag_ax_read_cache(ui, @[@(AXK_SNAPSHOT)])[@(AXK_SNAPSHOT)];
        return [snapshot isKindOfClass:NSDictionary.class] ? snapshot : nil;
    } @finally {
        if (applications) CFRelease(applications);
        CFRelease(springboard);
    }
}

static NSDictionary *ag_ax_target_snapshot_once(pid_t pid) {
    if (pid == 0) return ag_ax_primary_snapshot_once();
    if (pid <= 1) return nil;
    CFTypeRef (*createApp)(int) = dlsym(RTLD_DEFAULT, "_AXUIElementCreateAppElementWithPid");
    Class uiClass = NSClassFromString(@"AXUIElement");
    SEL wrap = sel_registerName("uiElementWithAXElement:");
    if (!createApp || ![uiClass respondsToSelector:wrap]) return nil;
    CFTypeRef application = createApp(pid);
    if (!application) return nil;
    ag_ax_set_timeout(application, 1.5f);
    BOOL trace=getenv("AGOV_AX_TRACE") && strcmp(getenv("AGOV_AX_TRACE"),"1")==0;
    NSTimeInterval began=trace ? NSProcessInfo.processInfo.systemUptime : 0;
    if(trace)NSLog(@"[AX trace] snapshot begin pid=%d",pid);
    @try {
        id ui = ((id(*)(id, SEL, CFTypeRef))objc_msgSend)(uiClass, wrap, application);
        id snapshot = ag_ax_read_cache(ui, @[@(AXK_SNAPSHOT)])[@(AXK_SNAPSHOT)];
        if ([snapshot isKindOfClass:NSDictionary.class]) {
            ag_ax_copy_status=0;
            if(trace)NSLog(@"[AX trace] pid=%d cache=ok ms=%.0f",pid,(NSProcessInfo.processInfo.systemUptime-began)*1000);
            return snapshot;
        }
        int (*copyAttribute)(CFTypeRef,long long,CFTypeRef *)=
            dlsym(RTLD_DEFAULT,"AXUIElementCopyAttributeValue");
        CFTypeRef raw=NULL;
        ag_ax_copy_status=copyAttribute ? copyAttribute(application,AXK_SNAPSHOT,&raw) : -10000;
        if(trace)NSLog(@"[AX trace] pid=%d cache=missing rawStatus=%d ms=%.0f",pid,ag_ax_copy_status,(NSProcessInfo.processInfo.systemUptime-began)*1000);
        @try {
            if (ag_ax_copy_status==0 && raw && CFGetTypeID(raw)==CFDictionaryGetTypeID())
                return [(__bridge NSDictionary *)raw copy];
            return nil;
        } @finally { if (raw) CFRelease(raw); }
    } @finally { CFRelease(application); }
}

static NSDictionary *ag_ax_target_snapshot(pid_t pid) {
    ax_load_frameworks();
    NSDictionary *snapshot = ag_ax_target_snapshot_once(pid);
    if (snapshot) return snapshot;
    if (ag_ax_is_transient_error(ag_ax_copy_status)) {
        usleep(60000);
        snapshot = ag_ax_target_snapshot_once(pid);
        if (snapshot) return snapshot;
    }

    // Coalesce recovery across callers, then recheck in case another caller
    // already restored the service. A valid snapshot, not a setting or count,
    // is the only readiness criterion.
    static pthread_mutex_t recoveryLock = PTHREAD_MUTEX_INITIALIZER;
    static NSTimeInterval nextRecovery = 0;
    pthread_mutex_lock(&recoveryLock);
    @try {
        snapshot = ag_ax_target_snapshot_once(pid);
        if (snapshot) return snapshot;
        // One failed display must not make every queued display repeat a
        // recovery cycle. Fast snapshot reads remain allowed throughout.
        if (NSProcessInfo.processInfo.systemUptime < nextRecovery) return nil;
        nextRecovery = NSProcessInfo.processInfo.systemUptime + 5.0;
        ax_invalidate_node_services();
        ax_initialize_node_services();
        NSTimeInterval deadline = NSProcessInfo.processInfo.systemUptime + 1.8;
        do {
            snapshot = ag_ax_target_snapshot_once(pid);
            if (snapshot) return snapshot;
            if (NSProcessInfo.processInfo.systemUptime >= deadline) break;
            usleep(60000);
        } while (YES);
        return nil;
    } @finally {
        // Helper startup itself is bounded to 3s; leave a full quiet period
        // after it finishes, including when an exception occurs.
        nextRecovery = MAX(nextRecovery,NSProcessInfo.processInfo.systemUptime + 2.0);
        pthread_mutex_unlock(&recoveryLock);
    }
}

static NSDictionary *ag_ax_primary_snapshot(void) {
    return ag_ax_target_snapshot(0);
}
