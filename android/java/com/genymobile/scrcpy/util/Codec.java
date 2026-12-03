package com.genymobile.scrcpy.util;

import android.media.MediaCodec;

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
