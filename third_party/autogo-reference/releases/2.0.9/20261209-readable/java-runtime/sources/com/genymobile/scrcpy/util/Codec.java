package com.genymobile.scrcpy.util;

import android.media.MediaCodec;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public interface Codec {

    public enum Type {
        VIDEO,
        AUDIO
    }

    int getId();

    String getMimeType();

    String getName();

    Type getType();

    static String getMimeType(MediaCodec mediaCodec) {
        String[] supportedTypes = mediaCodec.getCodecInfo().getSupportedTypes();
        if (supportedTypes.length > 0) {
            return supportedTypes[0];
        }
        return null;
    }
}
