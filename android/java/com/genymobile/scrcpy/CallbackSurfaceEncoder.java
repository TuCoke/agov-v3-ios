package com.genymobile.scrcpy;

import android.media.MediaCodec;
import android.media.MediaFormat;
import com.genymobile.scrcpy.util.Codec;
import com.genymobile.scrcpy.video.CaptureReset;
import com.genymobile.scrcpy.video.SurfaceCapture;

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
        this.stopRequested = false;
        com.genymobile.scrcpy.video.VideoCodec codec = com.genymobile.scrcpy.video.VideoCodec.H264;
        MediaCodec mediaCodec = createMediaCodec(codec);
        MediaFormat format = createFormat(codec.getMimeType(), this.videoBitRate, this.maxFps);
        this.capture.init(this.reset);
        try {
            boolean alive = true;
            while (alive && !this.stopRequested) {
                this.reset.consumeReset();
                this.capture.prepare();
                com.genymobile.scrcpy.device.Size size = this.capture.getSize();
                format.setInteger("width", size.getWidth());
                format.setInteger("height", size.getHeight());
                android.view.Surface surface = null;
                boolean captureStarted = false;
                boolean codecStarted = false;
                try {
                    mediaCodec.configure(format, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
                    surface = mediaCodec.createInputSurface();
                    this.capture.start(surface);
                    captureStarted = true;
                    mediaCodec.start();
                    codecStarted = true;
                    this.runningMediaCodec = mediaCodec;
                    this.reset.setRunningMediaCodec(mediaCodec);
                    if (!this.reset.consumeReset() && !this.stopRequested) {
                        encode(mediaCodec, this.streamer);
                    }
                    alive = !this.capture.isClosed() && !this.stopRequested;
                } finally {
                    this.runningMediaCodec = null;
                    this.reset.setRunningMediaCodec(null);
                    if (captureStarted) {
                        this.capture.stop();
                    }
                    if (codecStarted) {
                        try {
                            mediaCodec.stop();
                        } catch (IllegalStateException ignored) {
                        }
                    }
                    mediaCodec.reset();
                    if (surface != null) {
                        surface.release();
                    }
                }
            }
        } finally {
            mediaCodec.release();
            this.capture.release();
        }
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
