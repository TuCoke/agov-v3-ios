package com.genymobile.scrcpy;

import java.nio.ByteBuffer;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public final class CallbackStreamer {
    private final H264DataCallback callback;
    private final int displayId;

    public CallbackStreamer(H264DataCallback h264DataCallback, int i) {
        this.callback = h264DataCallback;
        this.displayId = i;
    }

    public void writePacket(ByteBuffer byteBuffer) {
        byte[] bArr = new byte[byteBuffer.remaining()];
        byteBuffer.get(bArr);
        this.callback.onH264Data(this.displayId, bArr);
    }
}
