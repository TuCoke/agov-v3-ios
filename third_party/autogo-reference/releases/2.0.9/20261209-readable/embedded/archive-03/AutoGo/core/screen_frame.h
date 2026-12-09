#ifndef AUTOGO_SCREEN_FRAME_H
#define AUTOGO_SCREEN_FRAME_H
#include <stdint.h>
// ABSENT is not UNCHANGED: a removed source must never revive the previous frame.
enum { AG_ABSENT=-1, AG_FAILED=-2, AG_BAD_ALPHA=-3, AG_RESTART=-4,
       AG_UNCHANGED=0, AG_NEW=1, AG_SIZE=2 };
typedef struct { uint64_t sequence; int width,height; } AGFrameInfo;
int ag_frame_ready(int id);
int ag_pull_frame(int id,uint64_t seen,AGFrameInfo *info,unsigned char *pixels,int w,int h);
#endif
