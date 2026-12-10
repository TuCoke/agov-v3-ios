package com.genymobile.scrcpy;

import com.genymobile.scrcpy.audio.AudioSource;

public class AudioServer {
    private static CallbackAudioEncoder audioEncoder = null;
    private static AudioSource audioSource = AudioSource.OUTPUT;
    private static int bitRate = 128000;

    public static void setEncoderParams(int i, AudioSource audioSource2) {
        bitRate = i;
        audioSource = audioSource2;
    }

    public static void setAudioSource(String str) {
        AudioSource audioSourceFindByName = AudioSource.findByName(str);
        if (audioSourceFindByName != null) {
            audioSource = audioSourceFindByName;
        }
    }

    /* JADX WARN: Removed duplicated region for block: B:54:0x0061 A[EXC_TOP_SPLITTER, SYNTHETIC] */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    public static void startEncoding(com.genymobile.scrcpy.AudioDataCallback callback) throws java.lang.Throwable {
        stopEncoding();
        CallbackAudioEncoder encoder = null;
        try {
            CallbackAudioStreamer streamer = new CallbackAudioStreamer(callback);
            com.genymobile.scrcpy.audio.AudioDirectCapture capture = new com.genymobile.scrcpy.audio.AudioDirectCapture(audioSource);
            encoder = new CallbackAudioEncoder(capture, streamer, bitRate);
            synchronized (AudioServer.class) {
                audioEncoder = encoder;
            }
            encoder.runBlocking();
        } catch (com.genymobile.scrcpy.audio.AudioCaptureException e) {
            System.out.println("Audio capture failed: " + e.getMessage());
        } finally {
            synchronized (AudioServer.class) {
                if (audioEncoder == encoder) {
                    audioEncoder = null;
                }
            }
            if (encoder != null) {
                encoder.stop();
            }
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
