#import "group_transport.h"
#import "control_pipe.h"
#import "frame_pipe.h"
#import "host.h"
#import "preview.h"
#include <stdatomic.h>

static _Atomic int64_t nextDisplay;
// All panel state is confined to the UIKit thread. Only one thumbnail request
// per visible panel is outstanding, even if the source app is suspended.
@interface AGGroupPanel : NSObject
@property(nonatomic,strong) AGDisplayPreview *view;
@property(nonatomic,strong) AGControlPipe *pipe;
@property(nonatomic,strong) NSNumber *remote;
@property(nonatomic,copy) NSString *frameToken;
@property(nonatomic) BOOL polling;
@property(nonatomic) uint64_t generation;
- (void)hide;
@end
@implementation AGGroupPanel
- (void)hide {
    ++self.generation;
    [self.view hidePreview];
}
- (void)poll {
    if (self.polling || !self.view.superview || self.view.hidden) return;
    uint64_t generation=self.generation;
    self.polling=YES;
    if (!self.view.wantsFrame) {
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW,250*NSEC_PER_MSEC),dispatch_get_main_queue(),^{
            self.polling=NO;
            [self poll];
        });
        return;
    }
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{
        NSDictionary *r=[self.pipe request:@"preview-image" parameters:@{@"displayId":self.remote} error:NULL];
        // Older hosts return only the image on the matched request.
        BOOL matches = !r[@"displayId"] || [self.remote isEqual:r[@"displayId"]];
        NSData *data=matches && r[@"jpeg"] ? [[NSData alloc] initWithBase64EncodedString:r[@"jpeg"] options:0] : nil;
        UIImage *frame=data ? [UIImage imageWithData:data] : nil;
        dispatch_async(dispatch_get_main_queue(),^{
            self.polling=NO;
            if (generation!=self.generation) {
                [self poll]; // A new show may have been waiting for this request to finish.
                return;
            }
            if (self.frameToken && ![self.frameToken isEqual:r[@"token"]]) {
                // Cancel the old contact while its original scene token is still current.
                [self.view presentThumbnail:nil];
            }
            self.frameToken = frame ? r[@"token"] : nil;
            [self.view presentThumbnail:frame];
            if (self.view.superview)
                dispatch_after(dispatch_time(DISPATCH_TIME_NOW,(frame ? 150 : 1000)*NSEC_PER_MSEC),dispatch_get_main_queue(),^{ if (generation==self.generation) [self poll]; });
        });
    });
}
@end

static void onUI(void (^action)(void)) {
    if (NSThread.isMainThread) action(); else dispatch_sync(dispatch_get_main_queue(),action);
}
@interface AGGroupSession : NSObject
@property(nonatomic,strong) AGControlPipe *control;
@property(atomic) BOOL live;
@property(nonatomic,strong) NSMutableDictionary<NSNumber *,AGGroupPanel *> *panels;
@property(nonatomic) uint64_t epoch;
@property(nonatomic,strong) NSMutableDictionary<NSNumber *,NSNumber *> *localToRemote;
@property(nonatomic,strong) NSMutableDictionary<NSNumber *,NSNumber *> *remoteToLocal;
@end
@implementation AGGroupSession
@end

@interface AGRemoteDisplayHost : NSObject <AGVirtualDisplayHost>
@property(nonatomic,copy) NSString *group;
@property(nonatomic,strong) AGGroupSession *session;
@end

@implementation AGRemoteDisplayHost
- (AGGroupSession *)connect {
    @synchronized(self) {
        if (self.session.live) return self.session;
        NSURL *root=AGGroupRoot(self.group);
        struct sockaddr_un address;
        if (!AGGroupAddress(root,&address)) return nil;
        NSData *key=[NSData dataWithContentsOfURL:[root URLByAppendingPathComponent:@"agv3.key"]];
        int fd=socket(AF_UNIX,SOCK_STREAM,0), media=-1;
        if (fd<0) return nil;
        if (!AGConfigurePeer(fd,15) || key.length!=32 || connect(fd,(struct sockaddr *)&address,address.sun_len)<0 ||
            !AGAuthenticateGroupPeer(fd,key,NO) || !AGTransferMediaFD(fd,&media,NO) || !AGConfigurePeer(fd,15)) {
            close(fd); if (media>=0) close(media); return nil;
        }
        int cancel=dup(fd);
        if (cancel<0 || fcntl(cancel,F_SETFD,FD_CLOEXEC)<0) {
            if (cancel>=0) close(cancel); close(fd); close(media); return nil;
        }
        AGGroupSession *s=[AGGroupSession new];
        s.control=[[AGControlPipe alloc] initWithConnectedFD:fd];
        s.epoch=self.session.epoch+1;
        s.live=YES;
        s.panels=[NSMutableDictionary dictionary];
        s.localToRemote=[NSMutableDictionary dictionary];
        s.remoteToLocal=[NSMutableDictionary dictionary];
        self.session=s;
        [AGFramePipe consumeFD:media epoch:s.epoch mapDisplay:^int(int remote) {
            @synchronized(s) { return [s.remoteToLocal[@(remote)] intValue]; }
        } onDisconnect:^{
            s.live=NO;
            dispatch_async(dispatch_get_main_queue(),^{
                for (AGGroupPanel *p in s.panels.allValues) [p hide];
                [s.panels removeAllObjects];
            });
            shutdown(cancel,SHUT_RDWR); close(cancel);
        }];
        return s;
    }
}
- (NSDictionary *)request:(NSString *)op parameters:(NSDictionary *)params error:(NSError **)error {
    AGGroupSession *s=[self connect];
    if (!s) {
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.remote" code:1 userInfo:@{NSLocalizedDescriptionKey:@"Virtual display host unavailable"}];
        return nil;
    }
    NSMutableDictionary *request=[params mutableCopy];
    NSNumber *local=params[@"displayId"];
    if (local) {
        @synchronized(s) { request[@"displayId"]=s.localToRemote[local]; }
        if (!request[@"displayId"]) return nil;
    }
    if ([op isEqual:@"preview"] && local) {
        __block BOOL applied=NO;
        onUI(^{
            AGGroupPanel *panel=s.panels[local];
            UIView *container=UIApplication.sharedApplication.delegate.window;
            if ([params[@"command"] intValue]==2) {
                [panel hide]; applied=s.live && panel!=nil; return;
            }
            applied=s.live && [panel.view applyCommand:[params[@"command"] intValue] a:[params[@"a"] intValue]
                b:[params[@"b"] intValue] text:params[@"text"] inContainer:container];
            if (applied && [params[@"command"] intValue]==1) [panel poll];
        });
        return applied ? @{@"_connectionEpoch":@(s.epoch)} : nil;
    }
    NSDictionary *response=[s.control request:op parameters:request error:error];
    if (!response) {
        if (!s.control.connected) s.live=NO;
        return nil;
    }
    if (local && response[@"displayId"] && ![response[@"displayId"] isEqual:request[@"displayId"]]) {
        if (error) *error=[NSError errorWithDomain:@"dev.gomaton.remote" code:2
            userInfo:@{NSLocalizedDescriptionKey:@"Host response belongs to a different virtual display"}];
        return nil;
    }
    NSMutableDictionary *result=[response mutableCopy];
    result[@"_connectionEpoch"]=@(s.epoch);
    @synchronized(s) {
        if ([op isEqual:@"create"]) {
            NSNumber *remote=response[@"displayId"];
            if (remote.intValue<=0) return nil;
            int64_t identifier=atomic_fetch_add(&nextDisplay,1)+1;
            if (identifier>INT_MAX) return nil;
            local=@(identifier);
            s.localToRemote[local]=remote; s.remoteToLocal[remote]=local;
            result[@"displayId"]=local;
        } else if ([op isEqual:@"list"]) {
            NSMutableArray *rows=[NSMutableArray array];
            for (NSDictionary *row in response[@"displays"]) {
                NSNumber *mapped=s.remoteToLocal[row[@"displayId"]];
                if (mapped) { NSMutableDictionary *copy=[row mutableCopy]; copy[@"displayId"]=mapped; [rows addObject:copy]; }
            }
            result[@"displays"]=rows;
        } else if ([op isEqual:@"destroy"]) {
            [s.remoteToLocal removeObjectForKey:s.localToRemote[local] ?: @0];
            [s.localToRemote removeObjectForKey:local];
        } else if (result[@"displayId"] && local) result[@"displayId"]=local;
    }
    if ([op isEqual:@"create"]) {
        NSNumber *remote=response[@"displayId"];
        onUI(^{
            if (!s.live) return;
            AGGroupPanel *panel=[AGGroupPanel new];
            panel.pipe=s.control; panel.remote=remote;
            panel.view=[[AGDisplayPreview alloc] initWithDisplayId:local.intValue
                sourcePixels:CGSizeMake([params[@"width"] intValue],[params[@"height"] intValue])];
            dispatch_queue_t input=dispatch_queue_create("dev.gomaton.shared.input",DISPATCH_QUEUE_SERIAL);
            __weak AGGroupSession *weak=s;
            __weak AGGroupPanel *weakPanel=panel;
            panel.view.touchHandler=^(int display,int action,int x,int y){
                NSString *token=weakPanel.frameToken;
                dispatch_async(input,^{
                    AGGroupSession *current=weak;
                    if (!current.live) return;
                    NSMutableDictionary *event=[@{@"displayId":remote,@"action":@(action),@"fingerId":@0,@"x":@(x),@"y":@(y)} mutableCopy];
                    if (token) event[@"token"]=token;
                    [current.control request:@"touch" parameters:event error:NULL];
                    AGDeliverPreviewTouch(display,action,x,y);
                });
            };
            s.panels[local]=panel;
        });
    } else if ([op isEqual:@"destroy"] || [op isEqual:@"launch"]) {
        onUI(^{
            AGGroupPanel *panel=s.panels[local];
            if ([op isEqual:@"launch"] && [response[@"sourceReused"] boolValue]) {
                panel.generation++;
                [panel.view presentThumbnail:nil];
                panel.frameToken=nil;
                [panel poll];
            } else {
                [panel hide];
            }
            if ([op isEqual:@"destroy"]) [s.panels removeObjectForKey:local];
        });
    }
    return result;
}
@end

static AGRemoteDisplayHost *activeHost;
void AGFinishGroupClient(void) {
    @synchronized(activeHost) {
        activeHost.session.live=NO;
        [activeHost.session.control invalidate];
    }
}
BOOL AGConnectGroupHost(NSString *group) {
    @synchronized(AGRemoteDisplayHost.class) {
        if (!activeHost) {
            AGRemoteDisplayHost *host=[AGRemoteDisplayHost new];
            host.group=group;
            if (!AGInstallVirtualDisplayHost(host)) return NO;
            activeHost=host;
        }
        return [activeHost.group isEqual:group] && [activeHost connect]!=nil;
    }
}
