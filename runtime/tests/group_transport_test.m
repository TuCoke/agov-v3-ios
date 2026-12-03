#import "../app/group_transport.h"

// Linkable iOS smoke test using real Unix sockets. Run inside a signed test
// environment to exercise LOCAL_PEERPID, the challenge and transferred rights.
static BOOL exchange(BOOL matching) {
    NSString *name=[NSString stringWithFormat:@"v%x",(unsigned)getpid()];
    NSURL *root=[NSURL fileURLWithPath:[NSTemporaryDirectory() stringByAppendingPathComponent:name]];
    struct sockaddr_un addr;
    if (!AGGroupAddress(root,&addr) ||
        ![NSFileManager.defaultManager createDirectoryAtURL:root withIntermediateDirectories:NO attributes:nil error:NULL]) return NO;
    int listener=socket(AF_UNIX,SOCK_STREAM,0);
    int peer=socket(AF_UNIX,SOCK_STREAM,0);
    BOOL passed=NO;
    if (listener>=0 && peer>=0 && bind(listener,(struct sockaddr *)&addr,addr.sun_len)==0 &&
        listen(listener,1)==0 && connect(peer,(struct sockaddr *)&addr,addr.sun_len)==0) {
        int server=accept(listener,NULL,NULL);
        if (server>=0) {
            NSMutableData *key=[NSMutableData dataWithLength:32];
            memset(key.mutableBytes,0x65,key.length);
            NSMutableData *clientKey=[key mutableCopy];
            if (!matching) ((uint8_t *)clientKey.mutableBytes)[0]^=1;
            dispatch_group_t work=dispatch_group_create();
            __block BOOL serverOK=NO;
            dispatch_group_async(work,dispatch_get_global_queue(QOS_CLASS_DEFAULT,0),^{
                BOOL verified=AGAuthenticateGroupPeer(server,key,YES);
                if (!verified) serverOK=!matching;
                if (verified && matching) {
                    int channel[2];
                    if (socketpair(AF_UNIX,SOCK_STREAM,0,channel)==0) {
                        uint8_t v=0;
                        serverOK=AGConfigurePeer(channel[0],4) && AGTransferMediaFD(server,&channel[1],YES) &&
                                 AGTransferBytes(channel[0],&v,1,NO) && v==0x46;
                        close(channel[0]); close(channel[1]);
                    }
                }
                close(server);
            });
            BOOL verified=AGAuthenticateGroupPeer(peer,clientKey,NO);
            BOOL clientOK=!verified && !matching;
            int media=-1;
            if (verified && matching && AGTransferMediaFD(peer,&media,NO)) {
                uint8_t v=0x46;
                clientOK=AGTransferBytes(media,&v,1,YES);
                close(media);
            }
            shutdown(peer,SHUT_RDWR);
            dispatch_group_wait(work,DISPATCH_TIME_FOREVER);
            passed=clientOK && serverOK;
        }
    }
    if (listener>=0) close(listener);
    if (peer>=0) close(peer);
    unlink(addr.sun_path);
    rmdir(root.fileSystemRepresentation);
    return passed;
}
int main(void) {
    @autoreleasepool { return exchange(YES) && exchange(NO) ? 0:1; }
}
