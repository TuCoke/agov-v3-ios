#pragma once
#import <Foundation/Foundation.h>
#import "socket_io.h"
#import <CommonCrypto/CommonHMAC.h>
#import <Security/SecRandom.h>
#include <sys/un.h>
#include <sys/stat.h>
#include <fcntl.h>

static inline NSURL *AGGroupRoot(NSString *group) {
    if (![group hasPrefix:@"group."]) return nil;
    return [NSFileManager.defaultManager containerURLForSecurityApplicationGroupIdentifier:group];
}

static inline BOOL AGGroupAddress(NSURL *root, struct sockaddr_un *addr) {
    if (!root) return NO;
    const char *path=[[root URLByAppendingPathComponent:@"agv3.sock"] fileSystemRepresentation];
    if (!path || strlen(path)>=sizeof(addr->sun_path)) return NO;
    memset(addr,0,sizeof(*addr));
    addr->sun_family=AF_UNIX;
    strcpy(addr->sun_path,path);
    addr->sun_len=SUN_LEN(addr);
    return YES;
}

static inline BOOL AGConfigurePeer(int fd,int seconds) {
    int enabled=1;
    struct timeval timeout={seconds,0};
    return setsockopt(fd,SOL_SOCKET,SO_NOSIGPIPE,&enabled,sizeof(enabled))==0 &&
        setsockopt(fd,SOL_SOCKET,SO_RCVTIMEO,&timeout,sizeof(timeout))==0 &&
        setsockopt(fd,SOL_SOCKET,SO_SNDTIMEO,&timeout,sizeof(timeout))==0 &&
        fcntl(fd,F_SETFD,FD_CLOEXEC)==0;
}

// Proofs bind a fresh challenge from each side and distinguish the two roles.
static inline BOOL AGAuthenticateGroupPeer(int fd,NSData *key,BOOL server) {
    uid_t uid; gid_t gid; pid_t pid=0; socklen_t pidSize=sizeof(pid);
    if (getpeereid(fd,&uid,&gid)<0 || uid!=geteuid() ||
        getsockopt(fd,SOL_LOCAL,LOCAL_PEERPID,&pid,&pidSize)<0 || pidSize!=sizeof(pid) || pid<=0) return NO;
    if (key.length!=32 || !AGConfigurePeer(fd,4)) return NO;
    uint8_t exchange[65], expected[32], received[32];
    uint8_t *local=exchange+(server ? 0:32);
    uint8_t *remote=exchange+(server ? 32:0);
    if (SecRandomCopyBytes(kSecRandomDefault,32,local)!=0) return NO;
    if (!AGTransferBytes(fd,local,32,YES) || !AGTransferBytes(fd,remote,32,NO)) return NO;
    exchange[64]=server ? 'H':'C';
    CCHmac(kCCHmacAlgSHA256,key.bytes,key.length,exchange,sizeof(exchange),expected);
    if (!AGTransferBytes(fd,expected,32,YES) || !AGTransferBytes(fd,received,32,NO)) return NO;
    exchange[64]=server ? 'C':'H';
    CCHmac(kCCHmacAlgSHA256,key.bytes,key.length,exchange,sizeof(exchange),expected);
    unsigned diff=0;
    for (unsigned i=0;i<sizeof(expected);++i) diff|=expected[i]^received[i];
    return diff==0;
}

// The authenticated control connection transfers the matching media capability.
static inline BOOL AGTransferMediaFD(int control,int *media,BOOL sending) {
    char tag='M';
    struct iovec io={&tag,1};
    union { struct cmsghdr align; char buf[CMSG_SPACE(sizeof(int))]; } rights={0};
    struct msghdr msg={0};
    msg.msg_iov=&io; msg.msg_iovlen=1;
    msg.msg_control=rights.buf; msg.msg_controllen=sizeof(rights.buf);
    if (sending) {
        struct cmsghdr *c=CMSG_FIRSTHDR(&msg);
        c->cmsg_level=SOL_SOCKET; c->cmsg_type=SCM_RIGHTS;
        c->cmsg_len=CMSG_LEN(sizeof(int)); memcpy(CMSG_DATA(c),media,sizeof(int));
    }
    ssize_t n;
    do { n=sending ? sendmsg(control,&msg,0) : recvmsg(control,&msg,0); } while(n<0 && errno==EINTR);
    if (n!=1 || sending) return n==1;
    int count=0,accepted=-1;
    for (struct cmsghdr *c=CMSG_FIRSTHDR(&msg);c;c=CMSG_NXTHDR(&msg,c)) {
        if (c->cmsg_level!=SOL_SOCKET || c->cmsg_type!=SCM_RIGHTS || c->cmsg_len<CMSG_LEN(0)) continue;
        size_t bytes=c->cmsg_len-CMSG_LEN(0);
        for (size_t i=0;i+sizeof(int)<=bytes;i+=sizeof(int)) {
            int value; memcpy(&value,(char *)CMSG_DATA(c)+i,sizeof(value));
            if (++count==1) accepted=value; else close(value);
        }
    }
    if (count!=1 || (msg.msg_flags&MSG_CTRUNC) || tag!='M' || !AGConfigurePeer(accepted,0)) {
        if (accepted>=0) close(accepted);
        return NO;
    }
    *media=accepted; return YES;
}
