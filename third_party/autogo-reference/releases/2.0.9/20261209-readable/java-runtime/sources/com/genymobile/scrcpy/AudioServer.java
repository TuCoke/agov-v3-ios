package com.genymobile.scrcpy;

import com.genymobile.scrcpy.audio.AudioSource;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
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
    public static void startEncoding(com.genymobile.scrcpy.AudioDataCallback r5) throws java.lang.Throwable {
        /*
            java.lang.String r0 = "Audio capture failed: "
            stopEncoding()
            r1 = 0
            com.genymobile.scrcpy.CallbackAudioStreamer r2 = new com.genymobile.scrcpy.CallbackAudioStreamer     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            r2.<init>(r5)     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            com.genymobile.scrcpy.audio.AudioDirectCapture r5 = new com.genymobile.scrcpy.audio.AudioDirectCapture     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            com.genymobile.scrcpy.audio.AudioSource r3 = com.genymobile.scrcpy.AudioServer.audioSource     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            r5.<init>(r3)     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            com.genymobile.scrcpy.CallbackAudioEncoder r3 = new com.genymobile.scrcpy.CallbackAudioEncoder     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            int r4 = com.genymobile.scrcpy.AudioServer.bitRate     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            r3.<init>(r5, r2, r4)     // Catch: java.lang.Throwable -> L31 com.genymobile.scrcpy.audio.AudioCaptureException -> L34
            com.genymobile.scrcpy.AudioServer.audioEncoder = r3     // Catch: com.genymobile.scrcpy.audio.AudioCaptureException -> L2f java.lang.Throwable -> L5d
            r3.runBlocking()     // Catch: com.genymobile.scrcpy.audio.AudioCaptureException -> L2f java.lang.Throwable -> L5d
            java.lang.Class<com.genymobile.scrcpy.AudioServer> r5 = com.genymobile.scrcpy.AudioServer.class
            monitor-enter(r5)
            com.genymobile.scrcpy.CallbackAudioEncoder r0 = com.genymobile.scrcpy.AudioServer.audioEncoder     // Catch: java.lang.Throwable -> L2c
            if (r0 != r3) goto L27
            com.genymobile.scrcpy.AudioServer.audioEncoder = r1     // Catch: java.lang.Throwable -> L2c
        L27:
            monitor-exit(r5)     // Catch: java.lang.Throwable -> L2c
        L28:
            r3.stop()
            goto L59
        L2c:
            r0 = move-exception
            monitor-exit(r5)     // Catch: java.lang.Throwable -> L2c
            throw r0
        L2f:
            r5 = move-exception
            goto L36
        L31:
            r5 = move-exception
            r3 = r1
            goto L5e
        L34:
            r5 = move-exception
            r3 = r1
        L36:
            java.io.PrintStream r2 = java.lang.System.out     // Catch: java.lang.Throwable -> L5d
            java.lang.StringBuilder r4 = new java.lang.StringBuilder     // Catch: java.lang.Throwable -> L5d
            r4.<init>(r0)     // Catch: java.lang.Throwable -> L5d
            java.lang.String r5 = r5.getMessage()     // Catch: java.lang.Throwable -> L5d
            java.lang.StringBuilder r5 = r4.append(r5)     // Catch: java.lang.Throwable -> L5d
            java.lang.String r5 = r5.toString()     // Catch: java.lang.Throwable -> L5d
            r2.println(r5)     // Catch: java.lang.Throwable -> L5d
            java.lang.Class<com.genymobile.scrcpy.AudioServer> r5 = com.genymobile.scrcpy.AudioServer.class
            monitor-enter(r5)
            com.genymobile.scrcpy.CallbackAudioEncoder r0 = com.genymobile.scrcpy.AudioServer.audioEncoder     // Catch: java.lang.Throwable -> L5a
            if (r0 != r3) goto L55
            com.genymobile.scrcpy.AudioServer.audioEncoder = r1     // Catch: java.lang.Throwable -> L5a
        L55:
            monitor-exit(r5)     // Catch: java.lang.Throwable -> L5a
            if (r3 == 0) goto L59
            goto L28
        L59:
            return
        L5a:
            r0 = move-exception
            monitor-exit(r5)     // Catch: java.lang.Throwable -> L5a
            throw r0
        L5d:
            r5 = move-exception
        L5e:
            java.lang.Class<com.genymobile.scrcpy.AudioServer> r0 = com.genymobile.scrcpy.AudioServer.class
            monitor-enter(r0)
            com.genymobile.scrcpy.CallbackAudioEncoder r2 = com.genymobile.scrcpy.AudioServer.audioEncoder     // Catch: java.lang.Throwable -> L6e
            if (r2 != r3) goto L67
            com.genymobile.scrcpy.AudioServer.audioEncoder = r1     // Catch: java.lang.Throwable -> L6e
        L67:
            monitor-exit(r0)     // Catch: java.lang.Throwable -> L6e
            if (r3 == 0) goto L6d
            r3.stop()
        L6d:
            throw r5
        L6e:
            r5 = move-exception
            monitor-exit(r0)     // Catch: java.lang.Throwable -> L6e
            throw r5
        */
        throw new UnsupportedOperationException("Method not decompiled: com.genymobile.scrcpy.AudioServer.startEncoding(com.genymobile.scrcpy.AudioDataCallback):void");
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
