package dev.agov.platform.capture;

import android.media.MediaCodec;
import java.nio.ByteBuffer;

public final class AvcOutput {
    private static native void packet(int displayId, ByteBuffer data, int offset, int length);

    public static void deliver(int displayId, MediaCodec codec, int index, MediaCodec.BufferInfo info) {
        try {
            if (info.size == 0) return;
            ByteBuffer buffer = codec.getOutputBuffer(index);
            if (buffer == null) throw new IllegalStateException("AVC output buffer unavailable");
            packet(displayId, buffer, info.offset, info.size);
        } finally {
            codec.releaseOutputBuffer(index, false);
        }
    }
}
