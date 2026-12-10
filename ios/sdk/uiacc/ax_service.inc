// Initialize AX as mobile in a short-lived copy of our own signed executable.
// The root rendering/input process keeps its identity unchanged.
#include <spawn.h>
#include <sys/wait.h>
#include <fcntl.h>
#include <unistd.h>
#include <signal.h>
#include <pthread.h>
#include <errno.h>
extern char **environ;

int AXInitializeMobileServices(void) {
    if (geteuid()==0 && (setgid(501)!=0 || setuid(501)!=0)) return 71;
    if (getuid()!=501 || geteuid()!=501) return 72;
    @autoreleasepool {
        ax_load_frameworks();
        void *lib=dlopen("/usr/lib/libAccessibility.dylib",RTLD_NOW);
        void (*automation)(Boolean)=lib ? dlsym(lib,"_AXSSetAutomationEnabled") : NULL;
        void (*accessibility)(void)=lib ? dlsym(lib,"_AXSSetAccessibilityEnabled") : NULL;
        void (*appAccessibility)(Boolean)=lib ? dlsym(lib,"_AXSSetApplicationAccessibilityEnabled") : NULL;
        if (!automation || !accessibility) return 73;
        automation(true);
        if (appAccessibility) appAccessibility(true);
        accessibility();
    }
    return 0;
}
static pthread_mutex_t ax_service_lock=PTHREAD_MUTEX_INITIALIZER;
static BOOL ax_service_initialized=NO;
static int ax_service_last_status=-1;
static NSString *ax_service_diagnostic(void) {
    pthread_mutex_lock(&ax_service_lock);
    NSString *value=[NSString stringWithFormat:@"AX init=%@ helperStatus=%d uid=%d",ax_service_initialized?@"ready":@"not-ready",ax_service_last_status,getuid()];
    pthread_mutex_unlock(&ax_service_lock);return value;
}
static void ax_invalidate_node_services(void) {
    pthread_mutex_lock(&ax_service_lock);ax_service_initialized=NO;pthread_mutex_unlock(&ax_service_lock);
}
static void ax_initialize_node_services(void) {
    ax_load_frameworks();
    static NSTimeInterval lastAttempt=-100;
    pthread_mutex_lock(&ax_service_lock);
    @try {
        NSTimeInterval now=NSProcessInfo.processInfo.systemUptime;
        if (ax_service_initialized || now-lastAttempt<2) return;
        lastAttempt=now;
        if (getuid()==501) {ax_service_last_status=AXInitializeMobileServices();ax_service_initialized=ax_service_last_status==0;return;}
        NSString *path=NSBundle.mainBundle.executablePath;
        if (!path.length) {ax_service_last_status=ENOENT;return;}
        char *args[]={(char *)path.fileSystemRepresentation,"--ag-ax-init",NULL};
        posix_spawn_file_actions_t actions;
        int setup=posix_spawn_file_actions_init(&actions);if(setup!=0){ax_service_last_status=setup;return;}
        int code=posix_spawn_file_actions_addopen(&actions,0,"/dev/null",O_RDONLY,0);
        if(!code)code=posix_spawn_file_actions_addopen(&actions,1,"/dev/null",O_WRONLY,0);
        if(!code)code=posix_spawn_file_actions_addopen(&actions,2,"/dev/null",O_WRONLY,0);
        pid_t child=-1;if(!code)code=posix_spawn(&child,args[0],&actions,NULL,args,environ);
        posix_spawn_file_actions_destroy(&actions);if(code){ax_service_last_status=code;return;}
        int status=0;
        for(int i=0;i<150;i++){
            pid_t result=waitpid(child,&status,WNOHANG);
            if(result==child){ax_service_last_status=WIFEXITED(status)?WEXITSTATUS(status):128+(WIFSIGNALED(status)?WTERMSIG(status):0);ax_service_initialized=ax_service_last_status==0;return;}
            if(result<0 && errno!=EINTR){ax_service_last_status=errno;return;}
            usleep(20000);
        }
        ax_service_last_status=ETIMEDOUT;kill(child,SIGKILL);
        dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{int ignored;while(waitpid(child,&ignored,0)<0 && errno==EINTR){}});
    } @finally {pthread_mutex_unlock(&ax_service_lock);}
}
