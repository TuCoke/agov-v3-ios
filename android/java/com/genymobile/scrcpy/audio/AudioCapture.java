package com.genymobile.scrcpy.audio;

import android.media.MediaCodec;
import java.nio.ByteBuffer;

public interface AudioCapture {
    void checkCompatibility() throws AudioCaptureException;

    int read(ByteBuffer byteBuffer, MediaCodec.BufferInfo bufferInfo);

    void start() throws AudioCaptureException;

    void stop();
}
