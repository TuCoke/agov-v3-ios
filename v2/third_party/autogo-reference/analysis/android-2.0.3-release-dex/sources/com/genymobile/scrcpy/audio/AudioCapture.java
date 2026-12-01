package com.genymobile.scrcpy.audio;

import android.media.MediaCodec;
import java.nio.ByteBuffer;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public interface AudioCapture {
    void checkCompatibility() throws AudioCaptureException;

    int read(ByteBuffer byteBuffer, MediaCodec.BufferInfo bufferInfo);

    void start() throws AudioCaptureException;

    void stop();
}
