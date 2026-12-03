#import "group_transport.h"
#import "display_host.h"
#import "control_pipe.h"
#include <sys/file.h>

// The App holds this listener for its process lifetime. The lock is released by
// the kernel on exit, so a new host can reclaim a stale socket after a crash.
BOOL AGStartGroupHost(NSString *group,UIView *container,UIViewController *(^factory)(NSString *)) {
    NSURL *root=AGGroupRoot(group);
    struct sockaddr_un address;
    if (!AGGroupAddress(root,&address)) return NO;
    int lock=open([[root URLByAppendingPathComponent:@"agv3.lock"] fileSystemRepresentation],
                  O_CREAT|O_RDWR|O_CLOEXEC|O_NOFOLLOW,0600);
    if (lock<0) return NO;
    if (flock(lock,LOCK_EX|LOCK_NB)<0) { close(lock); return NO; }
    int listener=socket(AF_UNIX,SOCK_STREAM,0);
    BOOL bound=NO;
    NSMutableData *key=[NSMutableData dataWithLength:32];
    struct stat prior;
    BOOL ready=listener>=0 && fcntl(listener,F_SETFD,FD_CLOEXEC)==0 &&
               SecRandomCopyBytes(kSecRandomDefault,32,key.mutableBytes)==0;
    if (ready && lstat(address.sun_path,&prior)==0) {
        ready=S_ISSOCK(prior.st_mode) && unlink(address.sun_path)==0;
    }
    if (ready) bound=bind(listener,(struct sockaddr *)&address,address.sun_len)==0;
    if (!bound || chmod(address.sun_path,0600)<0 || listen(listener,4)<0 ||
        ![key writeToURL:[root URLByAppendingPathComponent:@"agv3.key"] options:NSDataWritingAtomic error:NULL]) {
        if (listener>=0) close(listener);
        if (bound) unlink(address.sun_path);
        close(lock); return NO;
    }
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{
        dispatch_semaphore_t slots=dispatch_semaphore_create(4);
        for (;;) {
            int peer=accept(listener,NULL,NULL);
            if (peer<0) { if (errno==EINTR) continue; break; }
            if (dispatch_semaphore_wait(slots,DISPATCH_TIME_NOW)) { close(peer); continue; }
            dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
                @autoreleasepool {
                    int pair[2];
                    if (AGAuthenticateGroupPeer(peer,key,YES) && socketpair(AF_UNIX,SOCK_STREAM,0,pair)==0) {
                        BOOL ready=AGConfigurePeer(pair[0],5) && AGTransferMediaFD(peer,&pair[1],YES) &&
                                   AGConfigurePeer(peer,0);
                        close(pair[1]);
                        if (ready) {
                            AGApplicationDisplayHost *host=[[AGApplicationDisplayHost alloc]
                                initWithContainer:container factory:factory remoteMediaFD:pair[0]];
                            if (host) {
                                [AGControlPipe serveConnectedFD:peer handler:^NSDictionary *(NSString *op,NSDictionary *p,NSError **e) {
                                    return [host request:op parameters:p error:e];
                                }];
                                dispatch_sync(dispatch_get_main_queue(),^{ [host closeDisplays]; });
                            } else close(peer);
                        } else { close(pair[0]); close(peer); }
                    } else close(peer);
                }
                dispatch_semaphore_signal(slots);
            });
        }
        close(listener); unlink(address.sun_path); close(lock);
    });
    return YES;
}
