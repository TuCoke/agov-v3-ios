#pragma once
#include <stdint.h>
#include <jni.h>
// 0 unavailable, 1 new, 2 unchanged, 3 caller must provide matching storage.
typedef struct { int width,height; uint64_t sequence; } AGNativeFrameInfo;
int agov_frames_init(JavaVM*,JNIEnv*);
int agov_frame_prepare(int);
void agov_frame_cooldown(void);
int agov_frame_pull(int,uint64_t,AGNativeFrameInfo*,unsigned char*,int,int);
