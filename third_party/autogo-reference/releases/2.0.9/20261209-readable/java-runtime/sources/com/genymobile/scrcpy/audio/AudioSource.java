package com.genymobile.scrcpy.audio;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public enum AudioSource {
    OUTPUT("output", 8),
    MIC("mic", 1);

    private final int directAudioSource;
    private final String name;

    AudioSource(String str, int i) {
        this.name = str;
        this.directAudioSource = i;
    }

    public int getDirectAudioSource() {
        return this.directAudioSource;
    }

    public static AudioSource findByName(String str) {
        for (AudioSource audioSource : values()) {
            if (str.equals(audioSource.name)) {
                return audioSource;
            }
        }
        return null;
    }
}
