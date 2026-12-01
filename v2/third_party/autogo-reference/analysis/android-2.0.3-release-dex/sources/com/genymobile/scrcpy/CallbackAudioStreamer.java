package com.genymobile.scrcpy;

import android.media.MediaCodec;
import java.nio.ByteBuffer;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public final class CallbackAudioStreamer {
    private final AudioDataCallback callback;

    public CallbackAudioStreamer(AudioDataCallback audioDataCallback) {
        this.callback = audioDataCallback;
    }

    public void writePacket(ByteBuffer byteBuffer, MediaCodec.BufferInfo bufferInfo) {
        int i = bufferInfo.size;
        if (i <= 0) {
            return;
        }
        byte[] bArr = new byte[i];
        byteBuffer.get(bArr);
        this.callback.onAudioData(bArr, bufferInfo.presentationTimeUs, (bufferInfo.flags & 2) != 0);
    }
}
