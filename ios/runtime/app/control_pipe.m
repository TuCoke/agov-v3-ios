#import "control_pipe.h"
#import "frame_format.h"
#import "socket_io.h"

static const uint32_t maxControlBytes=4*1024*1024;

static NSDictionary *readMessage(int fd) {
    uint8_t prefix[4];
    if (!AGTransferBytes(fd,prefix,4,NO)) return nil;
    uint32_t count=AGReadWord(prefix);
    if (!count || count>maxControlBytes) return nil;
    NSMutableData *bytes=[NSMutableData dataWithLength:count];
    if (!AGTransferBytes(fd,bytes.mutableBytes,count,NO)) return nil;
    id object=[NSJSONSerialization JSONObjectWithData:bytes options:0 error:NULL];
    return [object isKindOfClass:NSDictionary.class] ? object : nil;
}

static BOOL writeMessage(int fd, NSDictionary *message) {
    NSData *data=[NSJSONSerialization dataWithJSONObject:message options:0 error:NULL];
    if (!data.length || data.length>maxControlBytes) return NO;
    uint8_t prefix[4];
    AGWriteWord(prefix,(uint32_t)data.length);
    return AGTransferBytes(fd,prefix,sizeof(prefix),YES) && AGTransferBytes(fd,(void *)data.bytes,data.length,YES);
}

static BOOL serveRequest(int fd, AGHostRequest handler) {
    NSDictionary *message=readMessage(fd);
    NSNumber *identifier=message[@"id"];
    NSString *operation=message[@"operation"];
    NSDictionary *parameters=message[@"parameters"];
    if (![identifier isKindOfClass:NSNumber.class] || ![operation isKindOfClass:NSString.class] ||
        ![parameters isKindOfClass:NSDictionary.class]) return NO;
    NSError *error=nil;
    NSDictionary *result=handler(operation,parameters,&error);
    NSDictionary *reply=result ? @{@"id":identifier,@"result":result} :
        @{@"id":identifier,@"error":error.localizedDescription ?: @"Host request failed"};
    return writeMessage(fd,reply);
}

@implementation AGControlPipe {
    int _client;
    NSLock *_exchange;
    uint64_t _sequence;
}
- (instancetype)initWithConnectedFD:(int)fd {
    if ((self=[super init])) {
        _client=fd;
        _exchange=[NSLock new];
    }
    return self;
}
+ (void)serveConnectedFD:(int)fd handler:(AGHostRequest)handler {
    for (;;) { @autoreleasepool { if (!serveRequest(fd,handler)) break; } }
    close(fd);
}
- (instancetype)initWithHandler:(AGHostRequest)handler {
    int sockets[2], enabled=1;
    if (socketpair(AF_UNIX,SOCK_STREAM,0,sockets)<0) { _client=-1; return nil; }
    for (int i=0;i<2;++i) {
        if (setsockopt(sockets[i],SOL_SOCKET,SO_NOSIGPIPE,&enabled,sizeof(enabled))<0) {
            close(sockets[0]); close(sockets[1]); _client=-1; return nil;
        }
    }
    self=[self initWithConnectedFD:sockets[0]];
    int server=sockets[1];
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED,0),^{
        [AGControlPipe serveConnectedFD:server handler:handler];
    });
    return self;
}
- (NSDictionary *)request:(NSString *)operation parameters:(NSDictionary *)parameters error:(NSError **)error {
    [_exchange lock];
    NSNumber *identifier=@(++_sequence);
    NSDictionary *reply=nil;
    if (_client>=0 && writeMessage(_client,@{@"id":identifier,@"operation":operation,@"parameters":parameters}))
        reply=readMessage(_client);
    if (![reply[@"id"] isEqual:identifier]) {
        if (_client>=0) { shutdown(_client,SHUT_RDWR); close(_client); _client=-1; }
        reply=nil;
    }
    [_exchange unlock];
    NSDictionary *result=reply[@"result"];
    if (!result && error) *error=[NSError errorWithDomain:@"dev.gomaton.control" code:1
        userInfo:@{NSLocalizedDescriptionKey:reply[@"error"] ?: @"Host control connection closed; result unknown"}];
    return result;
}
- (BOOL)connected { [_exchange lock]; BOOL live=_client>=0; [_exchange unlock]; return live; }
- (void)invalidate {
    [_exchange lock];
    if (_client>=0) { shutdown(_client,SHUT_RDWR); close(_client); _client=-1; }
    [_exchange unlock];
}
- (void)dealloc {
    if (_client>=0) { shutdown(_client,SHUT_RDWR); close(_client); }
}
@end
