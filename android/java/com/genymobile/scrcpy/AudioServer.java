package com.genymobile.scrcpy;

import com.genymobile.scrcpy.audio.AudioSource;

public class AudioServer {
    private static CallbackAudioEncoder audioEncoder = null;
    private static AudioSource audioSource = AudioSource.OUTPUT;
    private static int bitRate = 128000;

    public static synchronized void setEncoderParams(int i, AudioSource audioSource2) {
        bitRate = i;
        audioSource = audioSource2;
    }

    public static synchronized void setAudioSource(String str) {
        AudioSource audioSourceFindByName = AudioSource.findByName(str);
        if (audioSourceFindByName != null) {
            audioSource = audioSourceFindByName;
        }
    }

    public static void startEncoding(AudioDataCallback callback) throws Exception {
        CallbackAudioEncoder next;
        synchronized (AudioServer.class) {
            if (audioEncoder != null) audioEncoder.stop();
            next = new CallbackAudioEncoder(new com.genymobile.scrcpy.audio.AudioDirectCapture(audioSource),
                new CallbackAudioStreamer(callback), bitRate);
            audioEncoder = next;
        }
        try { next.runBlocking(); }
        finally {
            synchronized (AudioServer.class) { if (audioEncoder == next) audioEncoder = null; }
        }
    }

    public static void stopEncoding() {
        CallbackAudioEncoder callbackAudioEncoder;
        synchronized (AudioServer.class) {
            callbackAudioEncoder = audioEncoder;
            audioEncoder = null;
        }
        if (callbackAudioEncoder != null) {
            callbackAudioEncoder.stop();
        }
    }
}
