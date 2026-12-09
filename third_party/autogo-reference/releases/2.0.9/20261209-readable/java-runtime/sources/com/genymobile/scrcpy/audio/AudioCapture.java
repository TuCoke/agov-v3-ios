package com.genymobile.scrcpy.audio;

import android.media.MediaCodec;
import java.nio.ByteBuffer;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public interface AudioCapture {
    void checkCompatibility() throws AudioCaptureException;

    int read(ByteBuffer byteBuffer, MediaCodec.BufferInfo bufferInfo);

    void start() throws AudioCaptureException;

    void stop();
}
