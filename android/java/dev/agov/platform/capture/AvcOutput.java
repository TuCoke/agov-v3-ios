package dev.agov.platform.capture;

import android.media.MediaCodec;
import java.nio.ByteBuffer;

public final class AvcOutput {
    private static native void sessionPacket(long session, ByteBuffer data, int offset, int length);

    public static void deliver(long session, MediaCodec codec, int index, MediaCodec.BufferInfo info) {
        try {
            if (info.size == 0) return;
            ByteBuffer buffer = codec.getOutputBuffer(index);
            if (buffer == null) throw new IllegalStateException("AVC output buffer unavailable");
            sessionPacket(session, buffer, info.offset, info.size);
        } finally {
            codec.releaseOutputBuffer(index, false);
        }
    }
}
