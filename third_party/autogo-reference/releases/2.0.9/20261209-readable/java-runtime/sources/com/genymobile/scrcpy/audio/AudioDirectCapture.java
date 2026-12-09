package com.genymobile.scrcpy.audio;

import android.content.ComponentName;
import android.content.Intent;
import android.media.AudioRecord;
import android.media.MediaCodec;
import android.os.Build;
import android.os.SystemClock;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.Workarounds;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.nio.ByteBuffer;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class AudioDirectCapture implements AudioCapture {
    private static final int CHANNELS = 2;
    private static final int CHANNEL_CONFIG = 12;
    private static final int CHANNEL_MASK = 12;
    private static final int ENCODING = 2;
    private static final int SAMPLE_RATE = 48000;
    private final int audioSource;
    private AudioRecordReader reader;
    private AudioRecord recorder;

    public AudioDirectCapture(AudioSource audioSource) {
        this.audioSource = audioSource.getDirectAudioSource();
    }

    private static AudioRecord createAudioRecord(int i) throws IllegalArgumentException {
        AudioRecord.Builder builder = new AudioRecord.Builder();
        if (Build.VERSION.SDK_INT >= 31) {
            builder.setContext(FakeContext.get());
        }
        builder.setAudioSource(i);
        builder.setAudioFormat(AudioConfig.createAudioFormat());
        int minBufferSize = AudioRecord.getMinBufferSize(48000, 12, 2);
        if (minBufferSize > 0) {
            builder.setBufferSizeInBytes(minBufferSize * 8);
        }
        return builder.build();
    }

    private static void startWorkaroundAndroid11() {
        Intent intent = new Intent("android.intent.action.MAIN");
        intent.addFlags(268435456);
        intent.addCategory("android.intent.category.LAUNCHER");
        intent.setComponent(new ComponentName(FakeContext.PACKAGE_NAME, "com.android.shell.HeapDumpActivity"));
        ServiceManager.getActivityManager().startActivity(intent);
    }

    private static void stopWorkaroundAndroid11() {
        ServiceManager.getActivityManager().forceStopPackage(FakeContext.PACKAGE_NAME);
    }

    private void tryStartRecording(int i, int i2) throws IllegalStateException, AudioCaptureException {
        while (true) {
            int i3 = i - 1;
            if (i <= 0) {
                return;
            }
            SystemClock.sleep(i2);
            try {
                startRecording();
                return;
            } catch (UnsupportedOperationException unused) {
                if (i3 == 0) {
                    throw new AudioCaptureException("Failed to start audio capture. On Android 11, make sure the device is unlocked.");
                }
                i = i3;
            }
        }
    }

    private void startRecording() throws IllegalStateException, AudioCaptureException {
        try {
            this.recorder = createAudioRecord(this.audioSource);
        } catch (NullPointerException unused) {
            this.recorder = Workarounds.createAudioRecord(this.audioSource, 48000, 12, 2, 12, 2);
        }
        this.recorder.startRecording();
        this.reader = new AudioRecordReader(this.recorder);
    }

    @Override // com.genymobile.scrcpy.audio.AudioCapture
    public void checkCompatibility() throws AudioCaptureException {
        if (Build.VERSION.SDK_INT < 30) {
            throw new AudioCaptureException("Audio capture requires Android 11 or higher");
        }
    }

    @Override // com.genymobile.scrcpy.audio.AudioCapture
    public void start() throws IllegalStateException, AudioCaptureException {
        if (Build.VERSION.SDK_INT == 30) {
            startWorkaroundAndroid11();
            try {
                tryStartRecording(5, 100);
                return;
            } finally {
                stopWorkaroundAndroid11();
            }
        }
        startRecording();
    }

    @Override // com.genymobile.scrcpy.audio.AudioCapture
    public void stop() {
        AudioRecord audioRecord = this.recorder;
        if (audioRecord != null) {
            audioRecord.release();
            this.recorder = null;
        }
    }

    @Override // com.genymobile.scrcpy.audio.AudioCapture
    public int read(ByteBuffer byteBuffer, MediaCodec.BufferInfo bufferInfo) {
        return this.reader.read(byteBuffer, bufferInfo);
    }
}
