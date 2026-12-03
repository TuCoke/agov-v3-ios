package com.autogov.utils;

import android.content.Context;
import android.media.AudioFormat;
import android.media.AudioRecord;
import android.media.AudioTimestamp;
import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaFormat;
import android.media.MediaRecorder;
import android.os.Build;
import android.os.SystemClock;

import java.nio.ByteBuffer;

/** System output recorder for the script process. All hardware resources belong to run(). */
public final class SystemAudio {
    private static final int RATE = 48000;
    private static final int CHANNELS = AudioFormat.CHANNEL_IN_STEREO;
    private static final int PCM = AudioFormat.ENCODING_PCM_16BIT;
    private static final int FRAME_BYTES = 4;

    private static native boolean active(long session);
    private static native void packet(long session, byte[] bytes, long pts, boolean config);

    public static AudioRecord openRecorder(int source) throws Exception {
        int min = AudioRecord.getMinBufferSize(RATE, CHANNELS, PCM);
        if (min <= 0) throw new IllegalStateException("Unsupported 48 kHz stereo PCM format: " + min);
        AudioRecord.Builder builder = new AudioRecord.Builder()
                .setAudioSource(source)
                .setAudioFormat(new AudioFormat.Builder().setSampleRate(RATE)
                        .setChannelMask(CHANNELS).setEncoding(PCM).build())
                .setBufferSizeInBytes(min * 8);
        if (Build.VERSION.SDK_INT >= 31) {
            Context context = Utils.ctx();
            if (context != null) builder.setContext(context);
        }
        try {
            return builder.build();
        } catch (NullPointerException missingContext) {
            // Some framework builders assume that the script has an Application.
            try {
                return AudioRecordCompat.open(Utils.ctx(), min * 8,source);
            } catch (Exception failure) {
                failure.addSuppressed(missingContext);
                throw failure;
            }
        }
    }

    private static AudioRecord startRecorder(long session) throws Exception {
        int attempts = Build.VERSION.SDK_INT == 30 ? 5 : 1;
        for (int i = 0; i < attempts && active(session); i++) {
            AudioRecord record = null;
            boolean started = false;
            try {
                if (Build.VERSION.SDK_INT == 30) SystemClock.sleep(100);
                if (!active(session)) return null;
                record = openRecorder(MediaRecorder.AudioSource.REMOTE_SUBMIX);
                record.startRecording();
                if (record.getRecordingState() != AudioRecord.RECORDSTATE_RECORDING)
                    throw new IllegalStateException("AudioRecord did not enter recording state");
                started = true;
                return record;
            } catch (UnsupportedOperationException | IllegalStateException transientFailure) {
                if (i + 1 == attempts) throw new IllegalStateException(
                        Build.VERSION.SDK_INT == 30 ? "Android 11 system audio requires an unlocked device and foreground capture"
                                : "Could not start system audio", transientFailure);
            } finally {
                if (!started && record != null) record.release();
            }
        }
        return null;
    }

    public static void run(long session) throws Exception {
        if (Build.VERSION.SDK_INT < 30 || !active(session)) return;
        AudioRecord record;
        if (Build.VERSION.SDK_INT == 30) {
            try (AudioForeground foreground = AudioForeground.open()) {
                record = startRecorder(session);
            }
        } else {
            record = startRecorder(session);
        }
        if (record == null) return;
        try {
            MediaFormat format = MediaFormat.createAudioFormat(MediaFormat.MIMETYPE_AUDIO_AAC, RATE, 2);
            format.setInteger(MediaFormat.KEY_AAC_PROFILE, MediaCodecInfo.CodecProfileLevel.AACObjectLC);
            format.setInteger(MediaFormat.KEY_BIT_RATE, 128000);
            MediaCodec codec = MediaCodec.createEncoderByType(MediaFormat.MIMETYPE_AUDIO_AAC);
            try {
                codec.configure(format, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
                codec.start();
                pump(session, record, codec);
            } finally {
                codec.release();
            }
        } finally {
            record.release();
        }
    }

    private static void pump(long session, AudioRecord record, MediaCodec codec) {
        MediaCodec.BufferInfo info = new MediaCodec.BufferInfo();
        AudioTimestamp timestamp = new AudioTimestamp();
        long frames = 0, baseUs = System.nanoTime() / 1000, lastPts = -1;
        int input = -1;
        byte[] pendingConfig = null;
        while (active(session)) {
            if (input < 0) input = codec.dequeueInputBuffer(0);
            if (input >= 0) {
                ByteBuffer pcm = codec.getInputBuffer(input);
                if (pcm == null) throw new IllegalStateException("AAC input buffer unavailable");
                pcm.clear();
                int size = record.read(pcm, Math.min(pcm.remaining(), 4096), AudioRecord.READ_NON_BLOCKING);
                if (size < 0 || size % FRAME_BYTES != 0) throw new IllegalStateException("AudioRecord.read: " + size);
                if (size > 0) {
                    if (record.getTimestamp(timestamp, AudioTimestamp.TIMEBASE_MONOTONIC) == AudioRecord.SUCCESS)
                        baseUs = timestamp.nanoTime / 1000 - timestamp.framePosition * 1000000L / RATE;
                    long pts = Math.max(lastPts + 1, baseUs + frames * 1000000L / RATE);
                    codec.queueInputBuffer(input, 0, size, pts, 0);
                    frames += size / FRAME_BYTES;
                    lastPts = pts;
                    input = -1;
                }
            }
            int output = codec.dequeueOutputBuffer(info, 5000);
            if (output == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED) {
                ByteBuffer csd = codec.getOutputFormat().getByteBuffer("csd-0");
                if (csd != null) pendingConfig = copy(csd.duplicate());
            } else if (output >= 0) {
                try {
                    if (info.size > 0) {
                        ByteBuffer data = codec.getOutputBuffer(output);
                        if (data == null) throw new IllegalStateException("AAC output buffer unavailable");
                        data.position(info.offset);
                        data.limit(info.offset + info.size);
                        boolean config = (info.flags & MediaCodec.BUFFER_FLAG_CODEC_CONFIG) != 0;
                        if (!config && pendingConfig != null)
                            packet(session, pendingConfig, info.presentationTimeUs, true);
                        pendingConfig = null;
                        packet(session, copy(data), info.presentationTimeUs, config);
                    }
                    if ((info.flags & MediaCodec.BUFFER_FLAG_END_OF_STREAM) != 0) return;
                } finally {
                    codec.releaseOutputBuffer(output, false);
                }
            }
        }
    }

    private static byte[] copy(ByteBuffer data) {
        byte[] bytes = new byte[data.remaining()];
        data.get(bytes);
        return bytes;
    }
}
