package com.genymobile.scrcpy.audio;

import android.media.AudioFormat;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class AudioConfig {
    public static final int BYTES_PER_SAMPLE = 2;
    public static final int CHANNELS = 2;
    public static final int CHANNEL_CONFIG = 12;
    public static final int CHANNEL_MASK = 12;
    public static final int ENCODING = 2;
    public static final int MAX_READ_SIZE = 4096;
    public static final int SAMPLE_RATE = 48000;

    private AudioConfig() {
    }

    public static AudioFormat createAudioFormat() throws IllegalArgumentException {
        AudioFormat.Builder builder = new AudioFormat.Builder();
        builder.setEncoding(2);
        builder.setSampleRate(SAMPLE_RATE);
        builder.setChannelMask(12);
        return builder.build();
    }
}
