package com.genymobile.scrcpy.video;

import android.media.MediaCodec;
import com.genymobile.scrcpy.video.SurfaceCapture;
import java.util.concurrent.atomic.AtomicBoolean;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class CaptureReset implements SurfaceCapture.CaptureListener {
    private final AtomicBoolean reset = new AtomicBoolean();
    private MediaCodec runningMediaCodec;

    public boolean consumeReset() {
        return this.reset.getAndSet(false);
    }

    public synchronized void reset() {
        this.reset.set(true);
        MediaCodec mediaCodec = this.runningMediaCodec;
        if (mediaCodec != null) {
            try {
                mediaCodec.signalEndOfInputStream();
            } catch (IllegalStateException unused) {
            }
        }
    }

    public synchronized void setRunningMediaCodec(MediaCodec mediaCodec) {
        this.runningMediaCodec = mediaCodec;
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture.CaptureListener
    public void onInvalidated() {
        reset();
    }
}
