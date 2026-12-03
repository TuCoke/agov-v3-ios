package com.genymobile.scrcpy;

import android.media.MediaCodec;
import android.media.MediaFormat;
import com.genymobile.scrcpy.util.Codec;
import com.genymobile.scrcpy.video.VideoCodec;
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

    private void streamCapture() throws Exception {
        VideoCodec format = VideoCodec.H264;
        MediaCodec codec = createMediaCodec(format);
        try {
            capture.init(reset);
            while (!stopRequested && !capture.isClosed()) {
                reset.consumeReset();
                capture.prepare();
                com.genymobile.scrcpy.device.Size size = capture.getSize();
                MediaFormat options = createFormat(format.getMimeType(), videoBitRate, maxFps);
                options.setInteger(MediaFormat.KEY_WIDTH, size.getWidth());
                options.setInteger(MediaFormat.KEY_HEIGHT, size.getHeight());
                android.view.Surface surface = null;
                try {
                    codec.configure(options, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
                    surface = codec.createInputSurface();
                    capture.start(surface);
                    codec.start();
                    runningMediaCodec = codec;
                    reset.setRunningMediaCodec(codec);
                    if (!reset.consumeReset() && !stopRequested) encode(codec, streamer);
                } finally {
                    runningMediaCodec = null;
                    reset.setRunningMediaCodec(null);
                    try { capture.stop(); }
                    finally {
                        try { codec.reset(); }
                        finally { if (surface != null) surface.release(); }
                    }
                }
            }
        } finally {
            try { codec.release(); } finally { capture.release(); }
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
