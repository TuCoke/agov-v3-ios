package com.genymobile.scrcpy.audio;

import android.media.MediaCodec;
import java.nio.ByteBuffer;

/* loaded from: C:\Users\hb\AppData\Local\Temp\autogo204-review-tj0pielm\classes.dex */
public interface AudioCapture {
    void checkCompatibility() throws AudioCaptureException;

    int read(ByteBuffer byteBuffer, MediaCodec.BufferInfo bufferInfo);

    void start() throws AudioCaptureException;

    void stop();
}
