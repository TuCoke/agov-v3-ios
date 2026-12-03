package com.genymobile.scrcpy.audio;

import android.media.AudioRecord;
import android.media.MediaCodec;
import android.os.Build;
import java.nio.ByteBuffer;
import com.autogov.utils.SystemAudio;

/** Reads PCM from the selected Android source using the v3 runtime context. */
public final class AudioDirectCapture implements AudioCapture {
    private final int source;
    private AudioRecord recorder;
    private AudioRecordReader reader;
    public AudioDirectCapture(AudioSource source) { this.source = source.getDirectAudioSource(); }
    public void checkCompatibility() throws AudioCaptureException {
        if (Build.VERSION.SDK_INT < 30) throw new AudioCaptureException("Android 11 or later required");
    }
    public void start() throws AudioCaptureException {
        try {
            recorder = SystemAudio.openRecorder(source);
            recorder.startRecording();
            if (recorder.getRecordingState() != AudioRecord.RECORDSTATE_RECORDING)
                throw new IllegalStateException("Recorder did not start");
            reader = new AudioRecordReader(recorder);
        } catch (Exception failure) {
            stop();
            AudioCaptureException error = new AudioCaptureException("Could not start recorder");
            error.initCause(failure);
            throw error;
        }
    }
    public void stop() {
        if (recorder != null) { recorder.release(); recorder = null; }
    }
    public int read(ByteBuffer data, MediaCodec.BufferInfo info) { return reader.read(data,info); }
}
