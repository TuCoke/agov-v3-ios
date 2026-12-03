#pragma once
#include <stdint.h>
#include <string.h>

// AGVF/1 fields occupy ten big-endian words. The length prefix is separate.
typedef struct {
    uint32_t display, width, height, stride;
    uint64_t sequence;
    uint32_t kind;
} AGFrameFields;

static inline uint32_t AGReadWord(const uint8_t *p) {
    return ((uint32_t)p[0]<<24) | ((uint32_t)p[1]<<16) | ((uint32_t)p[2]<<8) | p[3];
}
static inline void AGWriteWord(uint8_t *p,uint32_t n) {
    p[0]=n>>24; p[1]=n>>16; p[2]=n>>8; p[3]=n;
}
static inline int AGValidFrame(AGFrameFields f,uint32_t length) {
    if (!f.display || f.display>INT32_MAX || !f.sequence) return 0;
    if (f.kind==1 || f.kind==2) return !f.width && !f.height && !f.stride && length==40;
    return !f.kind && f.width && f.height && f.width<=8192 && f.height<=8192 &&
        f.stride==4*f.width && (uint64_t)f.stride*f.height<=128u*1024*1024 &&
        length==40+(uint64_t)f.stride*f.height;
}
static inline void AGWriteHeader(uint8_t *p,AGFrameFields f) {
    memcpy(p,"AGVF",4); AGWriteWord(p+4,1); AGWriteWord(p+8,f.display);
    AGWriteWord(p+12,f.width); AGWriteWord(p+16,f.height); AGWriteWord(p+20,f.stride);
    AGWriteWord(p+24,1); AGWriteWord(p+28,(uint32_t)(f.sequence>>32));
    AGWriteWord(p+32,(uint32_t)f.sequence); AGWriteWord(p+36,f.kind);
}
static inline int AGReadHeader(const uint8_t *p,uint32_t length,AGFrameFields *f) {
    if (memcmp(p,"AGVF",4) || AGReadWord(p+4)!=1 || AGReadWord(p+24)!=1) return 0;
    f->display=AGReadWord(p+8); f->width=AGReadWord(p+12); f->height=AGReadWord(p+16);
    f->stride=AGReadWord(p+20); f->sequence=((uint64_t)AGReadWord(p+28)<<32)|AGReadWord(p+32);
    f->kind=AGReadWord(p+36); return AGValidFrame(*f,length);
}
