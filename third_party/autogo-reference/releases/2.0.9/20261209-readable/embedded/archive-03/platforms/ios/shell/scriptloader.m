#import <Foundation/Foundation.h>
#import <stdlib.h>
#import <unistd.h>

extern int memorystatus_control(uint32_t command, int32_t pid, uint32_t flags, void *buffer, size_t buffersize);
extern int proc_track_dirty(pid_t pid, uint32_t flags);

typedef struct { int32_t priority; int32_t user_data; } memorystatus_priority_properties_t;

static void BypassJetsam(void) {
    pid_t me = getpid();
    memorystatus_priority_properties_t props = { 19, 0 };
    memorystatus_control(1, me, 0, &props, sizeof(props));
    memorystatus_control(5, me, -1, NULL, 0);
    memorystatus_control(6, me, -1, NULL, 0);
    memorystatus_control(6, me, 0, NULL, 0);
    memorystatus_control(7, me, 0, NULL, 0);
    proc_track_dirty(me, 0);
}

extern void GoMain(void);

int main(int argc, char *argv[]) {
    @autoreleasepool {
        BypassJetsam();
        dispatch_async(dispatch_get_global_queue(0, 0), ^{
            GoMain();
            exit(0);
        });

        [[NSRunLoop mainRunLoop] run];
    }
    return 0;
}
