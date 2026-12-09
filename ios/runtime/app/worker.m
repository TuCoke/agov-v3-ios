#import "worker.h"
#import "control_pipe.h"
#import "frame_pipe.h"
#import "group_transport.h"
#import "jetsam_guard.h"
#include <spawn.h>
#include <fcntl.h>
#include <sys/wait.h>
extern char **environ;
extern void AGOVRun(void);

// These objects exist only in the supervised child. UIKit remains in the host.
static AGControlPipe *upstream;
@interface AGWorkerDisplay : NSObject <AGVirtualDisplayHost>
@end
@implementation AGWorkerDisplay
- (NSDictionary *)request:(NSString *)op parameters:(NSDictionary *)p error:(NSError **)err {
    return [upstream request:op parameters:p error:err];
}
@end
NSDictionary *AGWorkerEval(NSString *context,NSString *script) {
    if (!upstream) return nil;
    return [upstream request:@"script.eval" parameters:@{@"context":context,@"script":script} error:NULL] ?: @{@"status":@3};
}
int AGRunWorker(void) {
    AGBypassJetsam();
    upstream=[[AGControlPipe alloc] initWithConnectedFD:3];
    if (!AGInstallVirtualDisplayHost([AGWorkerDisplay new])) return 1;
    [AGFramePipe consumeFD:4 epoch:1 mapDisplay:nil onDisconnect:nil];
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
        [AGControlPipe serveConnectedFD:5 handler:^NSDictionary *(NSString *op,NSDictionary *p,NSError **err) {
            if (![op isEqual:@"event"]) return nil;
            return @{@"ok":@(AGDispatchWorkerEvent(p[@"context"],p[@"message"],[p[@"wait"] boolValue]))};
        }];
        _exit(1); // supervisor exited
    });
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{ AGOVRun(); _exit(0); });
    dispatch_main();
}

@interface AGWorkerSession : NSObject
@property(nonatomic) pid_t pid;
@property(nonatomic) BOOL paused;
@property(nonatomic,strong) AGControlPipe *events;
@property(nonatomic,strong) dispatch_queue_t queue;

@end
@implementation AGWorkerSession
@end
// Accessed only on the UIKit thread. Requests keep their specific session.
static AGWorkerSession *active;
BOOL AGForwardWorkerEvent(NSString *context,NSString *message) {
    AGWorkerSession *s=active;
    if (!s) return NO;
    dispatch_async(s.queue,^{
        if (s.pid>0 && !s.paused) [s.events request:@"event" parameters:@{@"context":context,@"message":message,@"wait":@NO} error:NULL];
    });
    return YES;
}
void AGControlWorker(NSString *action,void (^done)(NSString *)) {
    AGWorkerSession *s=active;
    if (!s) { done(@"脚本未运行"); return; }
    dispatch_async(s.queue,^{
        NSString *failure=nil;
        BOOL pause=[action isEqual:@"pause"], resume=[action isEqual:@"resume"], stop=[action isEqual:@"stop"];
        if (s.pid<=0 || (!pause && !resume && !stop)) failure=@"脚本已结束或命令无效";
        else if ((pause && s.paused) || (resume && !s.paused)) failure=@"脚本状态未改变";
        else {
            BOOL thaw=s.paused && (resume || stop);
            if (thaw && kill(s.pid,SIGCONT)<0) failure=@"恢复进程失败";
            else {
                if (thaw) s.paused=NO;
                NSDictionary *r=[s.events request:@"event" parameters:@{@"context":@"__autogo_lifecycle__",
                    @"message":action,@"wait":@(!resume)} error:NULL];
                if (![r[@"ok"] boolValue]) failure=@"生命周期回调失败或未确认";
                else if (!resume && kill(s.pid,pause ? SIGSTOP : SIGKILL)<0) failure=@"进程状态切换失败";
                else if (pause) s.paused=YES;
                if (failure && thaw && stop && kill(s.pid,SIGSTOP)==0) s.paused=YES;
            }
        }
        dispatch_async(dispatch_get_main_queue(),^{ done(failure); });
    });
}
BOOL AGStartWorker(UIView *container,UIViewController *(^factory)(NSString *),void (^ended)(int),NSError **error) {
    if (active) return NO;
    int local[3]={-1,-1,-1}, child[3]={-1,-1,-1};
    posix_spawn_file_actions_t actions;
    int code=posix_spawn_file_actions_init(&actions);
    if (code) return NO;
    for (int i=0;i<3 && !code;i++) {
        int p[2];
        if (socketpair(AF_UNIX,SOCK_STREAM,0,p)<0) { code=errno; break; }
        local[i]=p[0]; child[i]=fcntl(p[1],F_DUPFD,10); close(p[1]);
        if (child[i]<0) { code=errno; break; }
        int yes=1;
        if (setsockopt(local[i],SOL_SOCKET,SO_NOSIGPIPE,&yes,sizeof(yes))<0 ||
            setsockopt(child[i],SOL_SOCKET,SO_NOSIGPIPE,&yes,sizeof(yes))<0 ||
            fcntl(local[i],F_SETFD,FD_CLOEXEC)<0 || fcntl(child[i],F_SETFD,FD_CLOEXEC)<0) { code=errno; break; }
        if (i==2 && !AGConfigurePeer(local[i],8)) { code=errno; break; }
        code=posix_spawn_file_actions_adddup2(&actions,child[i],3+i);
    }
    pid_t pid=0;
    const char *path=NSBundle.mainBundle.executablePath.fileSystemRepresentation;
    char *argv[]={(char *)path,"--ag-script-worker",NULL};
    posix_spawnattr_t attr;
    if (!code) {
        code=posix_spawnattr_init(&attr);
        if (!code) {
            code=posix_spawnattr_setflags(&attr,POSIX_SPAWN_CLOEXEC_DEFAULT);
            for (int fd=0;fd<3 && !code;fd++)
                if (fcntl(fd,F_GETFD)>=0) code=posix_spawn_file_actions_addinherit_np(&actions,fd);
            if (!code) code=posix_spawn(&pid,path,&actions,&attr,argv,environ);
            posix_spawnattr_destroy(&attr);
        }
    }
    posix_spawn_file_actions_destroy(&actions);
    for (int i=0;i<3;i++) if (child[i]>=0) close(child[i]);
    if (code) {
        for (int i=0;i<3;i++) if (local[i]>=0) close(local[i]);
        if (error) *error=[NSError errorWithDomain:NSPOSIXErrorDomain code:code userInfo:nil];
        return NO;
    }
    AGApplicationDisplayHost *host=[[AGApplicationDisplayHost alloc] initWithContainer:container factory:factory remoteMediaFD:local[1]];
    int server=local[0];
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
        [AGControlPipe serveConnectedFD:server handler:^NSDictionary *(NSString *op,NSDictionary *p,NSError **err) {
            if (![op isEqual:@"script.eval"]) return [host request:op parameters:p error:err];
            NSData *k=[p[@"context"] dataUsingEncoding:NSUTF8StringEncoding], *v=[p[@"script"] dataUsingEncoding:NSUTF8StringEncoding];
            void *out=NULL; size_t n=0;
            int status=AGScriptEval(k.bytes,k.length,v.bytes,v.length,&out,&n,NULL);
            NSString *value=n ? [[NSString alloc] initWithBytes:out length:n encoding:NSUTF8StringEncoding] : @"";
            free(out);
            return @{@"status":@(status),@"value":value ?: @""};
        }];
    });
    AGWorkerSession *s=[AGWorkerSession new];
    active=s; s.pid=pid; s.events=[[AGControlPipe alloc] initWithConnectedFD:local[2]];
    s.queue=dispatch_queue_create("dev.gomaton.worker",DISPATCH_QUEUE_SERIAL);
    // Keep the child PID reserved until the serial control queue has finished
    // any outstanding signal; waitid observes exit without reaping the child.
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{
        siginfo_t info={0};
        while (waitid(P_PID,(id_t)pid,&info,WEXITED|WNOWAIT)<0 && errno==EINTR) {}
        dispatch_async(s.queue,^{
            int status=0; pid_t result;
            do { result=waitpid(pid,&status,0); } while (result<0 && errno==EINTR);
            s.pid=0; [s.events invalidate];
            dispatch_async(dispatch_get_main_queue(),^{
                if (active==s) active=nil;
                [host closeDisplays]; ended(result==pid && WIFEXITED(status) ? WEXITSTATUS(status) : -1);
            });
        });
    });
    return YES;
}
