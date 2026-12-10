//go:build ios && cgo

#import <AudioToolbox/AudioToolbox.h>
#import <AVFoundation/AVFoundation.h>
#import <Foundation/Foundation.h>
#include "audio_ios.h"
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

extern void goAudioStreamCallback(void *data, int length, long long ptsUs, int isConfig);

#define AG_AUDIO_BUFFERS 4
#define AG_AUDIO_BUFFER_BYTES 4096

typedef struct {
    AudioQueueRef queue;
    AudioQueueBufferRef buffers[AG_AUDIO_BUFFERS];
    uint64_t generation;
    uint64_t startNs;
    int sentConfig;
    int channels;
    double sampleRate;
} AGAudioSessionState;

static NSLock *gAudioLock;
static AGAudioSessionState gAudioState;
static BOOL gAudioRunning;

static void AGAudioEnsureInit(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        gAudioLock = [[NSLock alloc] init];
        memset(&gAudioState, 0, sizeof(gAudioState));
    });
}

static uint64_t AGAudioNowNs(void) {
    return clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
}

static int AGAudioCopyConfigLocked(AGAudioSessionState *st, uint8_t outBuf[256]) {
    if (st->sentConfig || !st->queue) return 0;
    st->sentConfig = 1;

    UInt32 cookieSize = 0;
    if (AudioQueueGetPropertySize(st->queue, kAudioQueueProperty_MagicCookie, &cookieSize) == noErr &&
        cookieSize > 0 && cookieSize <= 256) {
        if (AudioQueueGetProperty(st->queue, kAudioQueueProperty_MagicCookie, outBuf, &cookieSize) == noErr &&
            cookieSize > 0) {
            return (int)cookieSize;
        }
    }

    // Fallback 2-byte AAC-LC AudioSpecificConfig:
    // objectType=2 (AAC-LC), samplingFreqIndex=3 (48kHz), channelConfig=channels (1 or 2).
    uint8_t freqIdx = 3; // 48000 Hz
    uint8_t ch = (uint8_t)(st->channels == 1 ? 1 : 2);
    outBuf[0] = (uint8_t)((2 << 3) | (freqIdx >> 1));
    outBuf[1] = (uint8_t)(((freqIdx & 1) << 7) | (ch << 3));
    return 2;
}

static void AGAudioInputCallback(void *inUserData,
                                 AudioQueueRef inAQ,
                                 AudioQueueBufferRef inBuffer,
                                 const AudioTimeStamp *inStartTime,
                                 UInt32 inNumPackets,
                                 const AudioStreamPacketDescription *inPacketDesc) {
    (void)inUserData;
    (void)inStartTime;
    @autoreleasepool {
        AGAudioEnsureInit();
        uint8_t cfgBuf[256];
        int cfgLen = 0;
        [gAudioLock lock];
        BOOL active = gAudioRunning && gAudioState.queue == inAQ;
        uint64_t startNs = gAudioState.startNs;
        if (active && !gAudioState.sentConfig) {
            cfgLen = AGAudioCopyConfigLocked(&gAudioState, cfgBuf);
        }
        [gAudioLock unlock];

        if (!active) return;

        if (cfgLen > 0) {
            goAudioStreamCallback(cfgBuf, cfgLen, 0, 1);
        }

        long long ptsUs = (long long)((AGAudioNowNs() - startNs) / 1000ULL);
        if (inBuffer && inBuffer->mAudioData && inBuffer->mAudioDataByteSize > 0) {
            if (inPacketDesc && inNumPackets > 0) {
                const uint8_t *base = (const uint8_t *)inBuffer->mAudioData;
                for (UInt32 i = 0; i < inNumPackets; i++) {
                    UInt32 len = inPacketDesc[i].mDataByteSize;
                    SInt64 off = inPacketDesc[i].mStartOffset;
                    if (len > 0 && off >= 0 && (UInt64)off + (UInt64)len <= inBuffer->mAudioDataByteSize) {
                        goAudioStreamCallback((void *)(base + off), (int)len, ptsUs, 0);
                    }
                }
            } else {
                goAudioStreamCallback(inBuffer->mAudioData, (int)inBuffer->mAudioDataByteSize, ptsUs, 0);
            }
        }

        [gAudioLock lock];
        BOOL stillActive = gAudioRunning && gAudioState.queue == inAQ;
        if (stillActive) {
            AudioQueueEnqueueBuffer(inAQ, inBuffer, 0, NULL);
        }
        [gAudioLock unlock];
    }
}

int AGAudioStart(void) {
    @autoreleasepool {
        AGAudioEnsureInit();
        [gAudioLock lock];
        if (gAudioRunning) {
            [gAudioLock unlock];
            return 0;
        }

        NSError *sessionErr = nil;
        AVAudioSession *session = [AVAudioSession sharedInstance];
        [session setCategory:AVAudioSessionCategoryPlayAndRecord
                 withOptions:(AVAudioSessionCategoryOptionMixWithOthers |
                              AVAudioSessionCategoryOptionDefaultToSpeaker |
                              AVAudioSessionCategoryOptionAllowBluetooth)
                       error:&sessionErr];
        [session setActive:YES error:&sessionErr];

        AudioStreamBasicDescription fmt;
        memset(&fmt, 0, sizeof(fmt));
        fmt.mFormatID = kAudioFormatMPEG4AAC;
        fmt.mSampleRate = 48000.0;
        fmt.mChannelsPerFrame = 2;
        fmt.mFramesPerPacket = 1024;

        AudioQueueRef queue = NULL;
        OSStatus status = AudioQueueNewInput(&fmt, AGAudioInputCallback, NULL, NULL, kCFRunLoopCommonModes, 0, &queue);
        if (status != noErr || !queue) {
            // Retry mono 48kHz if stereo input is unavailable on this device.
            fmt.mChannelsPerFrame = 1;
            status = AudioQueueNewInput(&fmt, AGAudioInputCallback, NULL, NULL, kCFRunLoopCommonModes, 0, &queue);
            if (status != noErr || !queue) {
                [gAudioLock unlock];
                return (int)status;
            }
        }

        UInt32 bitrate = 128000;
        AudioQueueSetProperty(queue, kAudioQueueProperty_EncodeBitRate, &bitrate, sizeof(bitrate));

        for (int i = 0; i < AG_AUDIO_BUFFERS; i++) {
            AudioQueueBufferRef buf = NULL;
            status = AudioQueueAllocateBuffer(queue, AG_AUDIO_BUFFER_BYTES, &buf);
            if (status != noErr || !buf) {
                AudioQueueDispose(queue, true);
                [gAudioLock unlock];
                return (int)status;
            }
            gAudioState.buffers[i] = buf;
            AudioQueueEnqueueBuffer(queue, buf, 0, NULL);
        }

        gAudioState.queue = queue;
        gAudioState.generation++;
        gAudioState.startNs = AGAudioNowNs();
        gAudioState.sentConfig = 0;
        gAudioState.channels = (int)fmt.mChannelsPerFrame;
        gAudioState.sampleRate = fmt.mSampleRate;
        gAudioRunning = YES;

        status = AudioQueueStart(queue, NULL);
        if (status != noErr) {
            gAudioRunning = NO;
            gAudioState.queue = NULL;
            AudioQueueDispose(queue, true);
            [gAudioLock unlock];
            return (int)status;
        }

        [gAudioLock unlock];
        return 0;
    }
}

int AGAudioStop(void) {
    @autoreleasepool {
        AGAudioEnsureInit();
        [gAudioLock lock];
        AudioQueueRef queue = gAudioState.queue;
        gAudioRunning = NO;
        gAudioState.queue = NULL;
        gAudioState.generation++;
        memset(gAudioState.buffers, 0, sizeof(gAudioState.buffers));
        [gAudioLock unlock];

        if (queue) {
            AudioQueueStop(queue, true);
            AudioQueueDispose(queue, true);
        }
        return 0;
    }
}
