#pragma once
#import <Foundation/Foundation.h>
#include <errno.h>
#include <sys/socket.h>
#include <unistd.h>

static inline BOOL AGTransferBytes(int fd, void *bytes, size_t size, BOOL writing) {
    uint8_t *p=bytes;
    while (size) {
        ssize_t n=writing ? send(fd,p,size,0) : recv(fd,p,size,0);
        if (n<0 && errno==EINTR) continue;
        if (n<=0) return NO;
        p+=n;
        size-=(size_t)n;
    }
    return YES;
}
