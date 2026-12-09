package com.genymobile.scrcpy;

import android.media.MediaCodec;
import android.media.MediaFormat;
import com.genymobile.scrcpy.util.Codec;
import com.genymobile.scrcpy.video.CaptureReset;
import com.genymobile.scrcpy.video.SurfaceCapture;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class CallbackSurfaceEncoder {
    private static final int DEFAULT_I_FRAME_INTERVAL = 10;
    private static final String KEY_MAX_FPS_TO_ENCODER = "max-fps-to-encoder";
    private static final int REPEAT_FRAME_DELAY_US = 100000;
    private final SurfaceCapture capture;
    private final float maxFps;
    private final CaptureReset reset = new CaptureReset();
    private volatile MediaCodec runningMediaCodec = null;
    private volatile boolean stopRequested = false;
    private final CallbackStreamer streamer;
    private final int videoBitRate;

    public CallbackSurfaceEncoder(SurfaceCapture surfaceCapture, CallbackStreamer callbackStreamer, int i, float f) {
        this.capture = surfaceCapture;
        this.streamer = callbackStreamer;
        this.videoBitRate = i;
        this.maxFps = f;
    }

    public void runBlocking() throws Exception {
        streamCapture();
    }

    public void stop() {
        this.stopRequested = true;
        try {
            this.capture.stop();
        } catch (Exception unused) {
        }
        MediaCodec mediaCodec = this.runningMediaCodec;
        if (mediaCodec != null) {
            try {
                try {
                    mediaCodec.signalEndOfInputStream();
                } catch (Exception unused2) {
                    mediaCodec.stop();
                }
            } catch (Exception unused3) {
            }
        }
        this.reset.reset();
    }

    /* JADX WARN: Removed duplicated region for block: B:40:0x00ae A[Catch: all -> 0x00c1, TRY_LEAVE, TryCatch #1 {all -> 0x00c1, blocks: (B:4:0x0020, B:6:0x0024, B:22:0x007d, B:23:0x0089, B:24:0x008c, B:26:0x0091, B:38:0x00a5, B:40:0x00ae, B:42:0x00b5, B:43:0x00b8, B:45:0x00bd, B:46:0x00c0), top: B:56:0x0020 }] */
    /* JADX WARN: Removed duplicated region for block: B:45:0x00bd A[Catch: all -> 0x00c1, TryCatch #1 {all -> 0x00c1, blocks: (B:4:0x0020, B:6:0x0024, B:22:0x007d, B:23:0x0089, B:24:0x008c, B:26:0x0091, B:38:0x00a5, B:40:0x00ae, B:42:0x00b5, B:43:0x00b8, B:45:0x00bd, B:46:0x00c0), top: B:56:0x0020 }] */
    /* JADX WARN: Removed duplicated region for block: B:62:0x00b5 A[EXC_TOP_SPLITTER, SYNTHETIC] */
    /* JADX WARN: Removed duplicated region for block: B:72:? A[Catch: all -> 0x00c1, SYNTHETIC, TRY_LEAVE, TryCatch #1 {all -> 0x00c1, blocks: (B:4:0x0020, B:6:0x0024, B:22:0x007d, B:23:0x0089, B:24:0x008c, B:26:0x0091, B:38:0x00a5, B:40:0x00ae, B:42:0x00b5, B:43:0x00b8, B:45:0x00bd, B:46:0x00c0), top: B:56:0x0020 }] */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    private void streamCapture() throws java.lang.Exception {
        /*
            r9 = this;
            r0 = 0
            r9.stopRequested = r0
            com.genymobile.scrcpy.video.VideoCodec r1 = com.genymobile.scrcpy.video.VideoCodec.H264
            android.media.MediaCodec r2 = createMediaCodec(r1)
            java.lang.String r1 = r1.getMimeType()
            int r3 = r9.videoBitRate
            float r4 = r9.maxFps
            android.media.MediaFormat r1 = createFormat(r1, r3, r4)
            com.genymobile.scrcpy.video.SurfaceCapture r3 = r9.capture
            com.genymobile.scrcpy.video.CaptureReset r4 = r9.reset
            r3.init(r4)
            r3 = 1
            r4 = r3
        L1e:
            if (r4 == 0) goto Lcb
            boolean r4 = r9.stopRequested     // Catch: java.lang.Throwable -> Lc1
            if (r4 != 0) goto Lcb
            com.genymobile.scrcpy.video.CaptureReset r4 = r9.reset     // Catch: java.lang.Throwable -> Lc1
            r4.consumeReset()     // Catch: java.lang.Throwable -> Lc1
            com.genymobile.scrcpy.video.SurfaceCapture r4 = r9.capture     // Catch: java.lang.Throwable -> Lc1
            r4.prepare()     // Catch: java.lang.Throwable -> Lc1
            com.genymobile.scrcpy.video.SurfaceCapture r4 = r9.capture     // Catch: java.lang.Throwable -> Lc1
            com.genymobile.scrcpy.device.Size r4 = r4.getSize()     // Catch: java.lang.Throwable -> Lc1
            java.lang.String r5 = "width"
            int r6 = r4.getWidth()     // Catch: java.lang.Throwable -> Lc1
            r1.setInteger(r5, r6)     // Catch: java.lang.Throwable -> Lc1
            java.lang.String r5 = "height"
            int r4 = r4.getHeight()     // Catch: java.lang.Throwable -> Lc1
            r1.setInteger(r5, r4)     // Catch: java.lang.Throwable -> Lc1
            r4 = 0
            r2.configure(r1, r4, r4, r3)     // Catch: java.lang.Throwable -> La0
            android.view.Surface r5 = r2.createInputSurface()     // Catch: java.lang.Throwable -> La0
            com.genymobile.scrcpy.video.SurfaceCapture r6 = r9.capture     // Catch: java.lang.Throwable -> L9d
            r6.start(r5)     // Catch: java.lang.Throwable -> L9d
            r2.start()     // Catch: java.lang.Throwable -> L98
            r9.runningMediaCodec = r2     // Catch: java.lang.Throwable -> L96
            com.genymobile.scrcpy.video.CaptureReset r6 = r9.reset     // Catch: java.lang.Throwable -> L96
            r6.setRunningMediaCodec(r2)     // Catch: java.lang.Throwable -> L96
            com.genymobile.scrcpy.video.CaptureReset r6 = r9.reset     // Catch: java.lang.Throwable -> L96
            boolean r6 = r6.consumeReset()     // Catch: java.lang.Throwable -> L96
            if (r6 != 0) goto L6e
            boolean r6 = r9.stopRequested     // Catch: java.lang.Throwable -> L96
            if (r6 != 0) goto L6e
            com.genymobile.scrcpy.CallbackStreamer r6 = r9.streamer     // Catch: java.lang.Throwable -> L96
            r9.encode(r2, r6)     // Catch: java.lang.Throwable -> L96
        L6e:
            com.genymobile.scrcpy.video.SurfaceCapture r6 = r9.capture     // Catch: java.lang.Throwable -> L96
            boolean r6 = r6.isClosed()     // Catch: java.lang.Throwable -> L96
            if (r6 != 0) goto L7c
            boolean r6 = r9.stopRequested     // Catch: java.lang.Throwable -> L96
            if (r6 != 0) goto L7c
            r6 = r3
            goto L7d
        L7c:
            r6 = r0
        L7d:
            r9.runningMediaCodec = r4     // Catch: java.lang.Throwable -> Lc1
            com.genymobile.scrcpy.video.CaptureReset r7 = r9.reset     // Catch: java.lang.Throwable -> Lc1
            r7.setRunningMediaCodec(r4)     // Catch: java.lang.Throwable -> Lc1
            com.genymobile.scrcpy.video.SurfaceCapture r4 = r9.capture     // Catch: java.lang.Throwable -> Lc1
            r4.stop()     // Catch: java.lang.Throwable -> Lc1
            r2.stop()     // Catch: java.lang.IllegalStateException -> L8c java.lang.Throwable -> Lc1
        L8c:
            r2.reset()     // Catch: java.lang.Throwable -> Lc1
            if (r5 == 0) goto L94
            r5.release()     // Catch: java.lang.Throwable -> Lc1
        L94:
            r4 = r6
            goto L1e
        L96:
            r0 = move-exception
            goto La4
        L98:
            r1 = move-exception
            r8 = r1
            r1 = r0
            r0 = r8
            goto La5
        L9d:
            r1 = move-exception
            r3 = r0
            goto La3
        La0:
            r1 = move-exception
            r3 = r0
            r5 = r4
        La3:
            r0 = r1
        La4:
            r1 = r3
        La5:
            r9.runningMediaCodec = r4     // Catch: java.lang.Throwable -> Lc1
            com.genymobile.scrcpy.video.CaptureReset r6 = r9.reset     // Catch: java.lang.Throwable -> Lc1
            r6.setRunningMediaCodec(r4)     // Catch: java.lang.Throwable -> Lc1
            if (r3 == 0) goto Lb3
            com.genymobile.scrcpy.video.SurfaceCapture r3 = r9.capture     // Catch: java.lang.Throwable -> Lc1
            r3.stop()     // Catch: java.lang.Throwable -> Lc1
        Lb3:
            if (r1 == 0) goto Lb8
            r2.stop()     // Catch: java.lang.IllegalStateException -> Lb8 java.lang.Throwable -> Lc1
        Lb8:
            r2.reset()     // Catch: java.lang.Throwable -> Lc1
            if (r5 == 0) goto Lc0
            r5.release()     // Catch: java.lang.Throwable -> Lc1
        Lc0:
            throw r0     // Catch: java.lang.Throwable -> Lc1
        Lc1:
            r0 = move-exception
            r2.release()
            com.genymobile.scrcpy.video.SurfaceCapture r1 = r9.capture
            r1.release()
            throw r0
        Lcb:
            r2.release()
            com.genymobile.scrcpy.video.SurfaceCapture r0 = r9.capture
            r0.release()
            return
        */
        throw new UnsupportedOperationException("Method not decompiled: com.genymobile.scrcpy.CallbackSurfaceEncoder.streamCapture():void");
    }

    private void encode(MediaCodec mediaCodec, CallbackStreamer callbackStreamer) {
        MediaCodec.BufferInfo bufferInfo = new MediaCodec.BufferInfo();
        boolean z = false;
        while (!z) {
            int iDequeueOutputBuffer = mediaCodec.dequeueOutputBuffer(bufferInfo, -1L);
            try {
                boolean z2 = (bufferInfo.flags & 4) != 0;
                if (iDequeueOutputBuffer >= 0 && bufferInfo.size > 0) {
                    callbackStreamer.writePacket(mediaCodec.getOutputBuffer(iDequeueOutputBuffer));
                }
                z = z2;
            } finally {
                if (iDequeueOutputBuffer >= 0) {
                    mediaCodec.releaseOutputBuffer(iDequeueOutputBuffer, false);
                }
            }
        }
    }

    private static MediaCodec createMediaCodec(Codec codec) throws Exception {
        return MediaCodec.createEncoderByType(codec.getMimeType());
    }

    private static MediaFormat createFormat(String str, int i, float f) {
        MediaFormat mediaFormat = new MediaFormat();
        mediaFormat.setString("mime", str);
        mediaFormat.setInteger("bitrate", i);
        mediaFormat.setInteger("frame-rate", 60);
        mediaFormat.setInteger("color-format", 2130708361);
        mediaFormat.setInteger("color-range", 2);
        mediaFormat.setInteger("i-frame-interval", 10);
        mediaFormat.setLong("repeat-previous-frame-after", 100000L);
        if (f > 0.0f) {
            mediaFormat.setFloat(KEY_MAX_FPS_TO_ENCODER, f);
        }
        return mediaFormat;
    }
}
