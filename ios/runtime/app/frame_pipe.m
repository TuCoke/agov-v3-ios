#import "frame_pipe.h"
#import "host.h"
#import "socket_io.h"
#include <sys/time.h>

typedef struct {
    void *buf;
    size_t cap;
} AGReceiveWorkspace;

static BOOL receiveFrame(int fd,uint64_t epoch,int (^map)(int),AGReceiveWorkspace *ws) {
    uint8_t prefix[4],header[40];
    if (!AGTransferBytes(fd,prefix,sizeof(prefix),NO)) return NO;
    uint32_t size=AGReadWord(prefix);
    if (size==20) {
        uint8_t touch[20];
        if (!AGTransferBytes(fd,touch,sizeof(touch),NO) || memcmp(touch,"AGVT",4)) return NO;
        int display=AGReadWord(touch+4);
        if (map) display=map(display);
        AGDeliverPreviewTouch(display,AGReadWord(touch+8),AGReadWord(touch+12),AGReadWord(touch+16));
        return YES;
    }
    if (size<40 || size>40+128u*1024*1024 || !AGTransferBytes(fd,header,sizeof(header),NO)) return NO;
    AGFrameFields f;
    if (!AGReadHeader(header,size,&f)) return NO;
    size_t count=size-40;
    void *pixels=NULL;
    if (count) {
        if (count>ws->cap) {
            void *grown=realloc(ws->buf,count);
            if (!grown) return NO;
            ws->buf=grown;
            ws->cap=count;
        }
        pixels=ws->buf;
    }
    BOOL ok=!count || (pixels && AGTransferBytes(fd,pixels,count,NO));
    int display=map ? map(f.display) : (int)f.display;
    if (ok && display>0) AGDeliverVirtualFrame(pixels,f.width,f.height,f.stride,display,epoch,f.sequence,f.kind);
    // Shrink back if a single oversized frame (>16MiB) expanded the reusable workspace.
    if (ws->cap>16u*1024*1024 && count<=16u*1024*1024) {
        free(ws->buf);
        ws->buf=NULL;
        ws->cap=0;
    }
    return ok;
}

@interface AGFramePipe ()
@property(atomic,readwrite) BOOL connected;
@end
@implementation AGFramePipe {
    int _writer;
}
- (instancetype)initWithWriterFD:(int)fd {
    if ((self=[super init])) {
        _writer=fd;
        // A stopped media consumer must not pin the serial media queue and its
        // frame reservations indefinitely. Partial-write timeout retires the
        // connection below; never continue a truncated wire frame.
        struct timeval timeout={3,0};
        int noSignal=1;
        if(setsockopt(fd,SOL_SOCKET,SO_SNDTIMEO,&timeout,sizeof(timeout))<0 || setsockopt(fd,SOL_SOCKET,SO_NOSIGPIPE,&noSignal,sizeof(noSignal))<0)return nil;
        self.connected=YES;
    }
    return self;
}
+ (void)consumeFD:(int)fd epoch:(uint64_t)epoch mapDisplay:(int (^)(int))map onDisconnect:(void (^)(void))onDisconnect {
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
        AGReceiveWorkspace ws={NULL,0};
        while (receiveFrame(fd,epoch,map,&ws)) {}
        free(ws.buf);
        close(fd);
        if (onDisconnect) onDisconnect();
        AGDeliverVirtualFrame(NULL,0,0,0,-1,epoch,0,1);
    });
}
- (instancetype)init {
    int fds[2],enabled=1;
    _writer=-1;
    if (socketpair(AF_UNIX,SOCK_STREAM,0,fds)<0) return nil;
    if (setsockopt(fds[0],SOL_SOCKET,SO_NOSIGPIPE,&enabled,sizeof(enabled))<0) {
        close(fds[0]); close(fds[1]); return nil;
    }
    self=[self initWithWriterFD:fds[0]];
    __weak AGFramePipe *weakSelf=self;
    [AGFramePipe consumeFD:fds[1] epoch:1 mapDisplay:nil onDisconnect:^{ weakSelf.connected=NO; }];
    return self;
}
- (void)sendTouch:(int)display action:(int)action x:(int)x y:(int)y {
    uint8_t message[24];
    AGWriteWord(message,20); memcpy(message+4,"AGVT",4);
    AGWriteWord(message+8,display); AGWriteWord(message+12,action);
    AGWriteWord(message+16,x); AGWriteWord(message+20,y);
    if (self.connected && !AGTransferBytes(_writer,message,sizeof(message),YES)) {
        self.connected=NO; shutdown(_writer,SHUT_RDWR);
    }
}
- (void)send:(AGFrameFields)f pixels:(NSData *)pixels {
    if (!self.connected) return;
    if (pixels.length>128u*1024*1024 || !AGValidFrame(f,(uint32_t)pixels.length+40)) {
        shutdown(_writer,SHUT_RDWR); self.connected=NO; return;
    }
    uint8_t packet[44];
    AGWriteWord(packet,(uint32_t)pixels.length+40); AGWriteHeader(packet+4,f);
    if (!AGTransferBytes(_writer,packet,sizeof(packet),YES) || !AGTransferBytes(_writer,(void *)pixels.bytes,pixels.length,YES)) {
        self.connected=NO; shutdown(_writer,SHUT_RDWR);
    }
}
- (void)dealloc { if (_writer>=0) { shutdown(_writer,SHUT_RDWR); close(_writer); } }
@end
