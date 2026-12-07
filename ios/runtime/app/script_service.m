#import "script_service.h"

#import <Foundation/Foundation.h>
#import <arpa/inet.h>
#import <netinet/in.h>
#import <netinet/tcp.h>
#import <pthread.h>
#import <sys/socket.h>
#import <unistd.h>

// 由 Go 侧 (push_ios.go) 导出
extern int AGOVPushRun(const char *src);
extern void AGOVPushLogFd(int fd);

static int gClientFd = -1;
static pthread_mutex_t gSendLock;
static int gLogPipe[2] = {-1, -1};

// 帧格式：[4 字节大端长度][UTF-8 JSON]
static void sendFrame(NSDictionary *object) {
    NSData *json = [NSJSONSerialization dataWithJSONObject:object options:0 error:nil];
    if (json == nil) {
        return;
    }
    pthread_mutex_lock(&gSendLock);
    int fd = gClientFd;
    if (fd >= 0) {
        uint32_t length = htonl((uint32_t)json.length);
        NSMutableData *frame = [NSMutableData dataWithBytes:&length length:4];
        [frame appendData:json];
        size_t sent = 0;
        const uint8_t *bytes = frame.bytes;
        while (sent < frame.length) {
            ssize_t n = write(fd, bytes + sent, frame.length - sent);
            if (n <= 0) {
                break;
            }
            sent += (size_t)n;
        }
    }
    pthread_mutex_unlock(&gSendLock);
}

static void sendLog(NSString *message) {
    sendFrame(@{ @"event" : @"log", @"msg" : message });
}

// 把宿主管道里的日志逐行读出来，转发给已连接的 PC。
static void *log_reader(void *unused) {
    (void)unused;
    char buffer[4096];
    NSMutableString *pending = [NSMutableString string];
    for (;;) {
        ssize_t n = read(gLogPipe[0], buffer, sizeof(buffer));
        if (n <= 0) {
            break;
        }
        NSString *chunk = [[NSString alloc] initWithBytes:buffer length:(NSUInteger)n encoding:NSUTF8StringEncoding];
        if (chunk == nil) {
            continue;
        }
        [pending appendString:chunk];
        for (;;) {
            NSRange newline = [pending rangeOfString:@"\n"];
            if (newline.location == NSNotFound) {
                break;
            }
            NSString *line = [pending substringToIndex:newline.location];
            [pending deleteCharactersInRange:NSMakeRange(0, newline.location + 1)];
            sendLog(line);
        }
    }
    return NULL;
}

static BOOL readExact(int fd, void *buffer, size_t length) {
    size_t done = 0;
    while (done < length) {
        ssize_t n = read(fd, (uint8_t *)buffer + done, length - done);
        if (n <= 0) {
            return NO;
        }
        done += (size_t)n;
    }
    return YES;
}

static void handle_request(NSData *body) {
    NSError *error = nil;
    id object = [NSJSONSerialization JSONObjectWithData:body options:0 error:&error];
    if (![object isKindOfClass:[NSDictionary class]]) {
        sendFrame(@{ @"event" : @"error", @"msg" : @"invalid request" });
        return;
    }
    NSDictionary *request = (NSDictionary *)object;
    NSString *command = request[@"cmd"];
    if ([command isEqualToString:@"ping"]) {
        sendFrame(@{ @"event" : @"pong" });
        return;
    }
    if (![command isEqualToString:@"run"]) {
        sendFrame(@{ @"event" : @"error", @"msg" : @"unknown command" });
        return;
    }
    NSString *source = request[@"src"];
    if (![source isKindOfClass:[NSString class]] || source.length == 0) {
        sendFrame(@{ @"event" : @"error", @"msg" : @"missing src" });
        return;
    }
    AGOVPushLogFd(gLogPipe[1]);
    sendLog([NSString stringWithFormat:@"[push] 收到源码 %lu 字节", (unsigned long)source.length]);
    NSString *code = [source copy];
    dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
        int result = AGOVPushRun(code.UTF8String);
        sendFrame(@{ @"event" : @"done", @"code" : @(result) });
    });
}

static void serve_client(int fd) {
    gClientFd = fd;
    uint8_t header[4];
    while (readExact(fd, header, sizeof(header))) {
        uint32_t length = ((uint32_t)header[0] << 24) | ((uint32_t)header[1] << 16) |
                          ((uint32_t)header[2] << 8) | (uint32_t)header[3];
        if (length == 0 || length > 16 * 1024 * 1024) {
            break;
        }
        NSMutableData *body = [NSMutableData dataWithLength:length];
        if (!readExact(fd, body.mutableBytes, length)) {
            break;
        }
        handle_request(body);
    }
    pthread_mutex_lock(&gSendLock);
    if (gClientFd == fd) {
        gClientFd = -1;
    }
    pthread_mutex_unlock(&gSendLock);
    close(fd);
}

static void *accept_loop(void *arg) {
    uint16_t port = (uint16_t)(uintptr_t)arg;
    int server = socket(AF_INET, SOCK_STREAM, 0);
    if (server < 0) {
        return NULL;
    }
    int reuse = 1;
    setsockopt(server, SOL_SOCKET, SO_REUSEADDR, &reuse, sizeof(reuse));
    struct sockaddr_in address;
    memset(&address, 0, sizeof(address));
    address.sin_family = AF_INET;
    address.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    address.sin_port = htons(port);
    if (bind(server, (struct sockaddr *)&address, sizeof(address)) != 0) {
        NSLog(@"[AGPush] bind %d failed errno=%d", port, errno);
        close(server);
        return NULL;
    }
    NSLog(@"[AGPush] listening on %d", port);
    if (listen(server, 4) != 0) {
        close(server);
        return NULL;
    }
    for (;;) {
        int client = accept(server, NULL, NULL);
        if (client < 0) {
            continue;
        }
        int one = 1;
        setsockopt(client, IPPROTO_TCP, TCP_NODELAY, &one, sizeof(one));
        serve_client(client);
    }
    return NULL;
}

void AGScriptStartPushService(uint16_t port) {
    NSLog(@"[AGPush] service start port=%d", port);
    pthread_mutex_init(&gSendLock, NULL);
    if (pipe(gLogPipe) != 0) {
        return;
    }
    NSLog(@"[AGPush] pipe ready %d/%d", gLogPipe[0], gLogPipe[1]);
    pthread_t log_thread;
    pthread_create(&log_thread, NULL, log_reader, NULL);
    pthread_detach(log_thread);
    pthread_t accept_thread;
    pthread_create(&accept_thread, NULL, accept_loop, (void *)(uintptr_t)port);
    pthread_detach(accept_thread);
    NSLog(@"[AGPush] threads started");
}
