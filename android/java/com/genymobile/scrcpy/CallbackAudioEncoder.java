package com.genymobile.scrcpy;

import android.media.MediaCodec;
import android.media.MediaFormat;
import android.os.HandlerThread;
import com.genymobile.scrcpy.audio.AudioCapture;
import java.io.IOException;
import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.BlockingQueue;

public final class CallbackAudioEncoder {
    private static final int CHANNELS = 2;
    private static final int DEFAULT_BIT_RATE = 128000;
    private static final int SAMPLE_RATE = 48000;
    private final int bitRate;
    private final AudioCapture capture;
    private volatile boolean ended;
    private final BlockingQueue<InputTask> inputTasks;
    private Thread inputThread;
    private HandlerThread mediaCodecThread;
    private final BlockingQueue<OutputTask> outputTasks;
    private Thread outputThread;
    private volatile boolean stopRequested;
    private final CallbackAudioStreamer streamer;

    private static class InputTask {
        private final int index;

        InputTask(int i) {
            this.index = i;
        }
    }

    private static class OutputTask {
        private final MediaCodec.BufferInfo bufferInfo;
        private final int index;

        OutputTask(int i, MediaCodec.BufferInfo bufferInfo) {
            this.index = i;
            this.bufferInfo = bufferInfo;
        }
    }

    public CallbackAudioEncoder(AudioCapture audioCapture, CallbackAudioStreamer callbackAudioStreamer) {
        this(audioCapture, callbackAudioStreamer, DEFAULT_BIT_RATE);
    }

    public CallbackAudioEncoder(AudioCapture audioCapture, CallbackAudioStreamer callbackAudioStreamer, int i) {
        this.inputTasks = new ArrayBlockingQueue(64);
        this.outputTasks = new ArrayBlockingQueue(64);
        this.ended = false;
        this.stopRequested = false;
        this.capture = audioCapture;
        this.streamer = callbackAudioStreamer;
        this.bitRate = i;
    }

    private static MediaFormat createFormat(int i) {
        MediaFormat mediaFormat = new MediaFormat();
        mediaFormat.setString("mime", "audio/mp4a-latm");
        mediaFormat.setInteger("bitrate", i);
        mediaFormat.setInteger("channel-count", 2);
        mediaFormat.setInteger("sample-rate", 48000);
        mediaFormat.setInteger("aac-profile", 2);
        return mediaFormat;
    }

    private void inputThread(MediaCodec mediaCodec, AudioCapture audioCapture) throws MediaCodec.CryptoException, InterruptedException, IOException {
        MediaCodec.BufferInfo bufferInfo = new MediaCodec.BufferInfo();
        while (!Thread.currentThread().isInterrupted() && !this.stopRequested) {
            InputTask inputTaskTake = this.inputTasks.take();
            if (this.stopRequested) {
                return;
            }
            int i = audioCapture.read(mediaCodec.getInputBuffer(inputTaskTake.index), bufferInfo);
            if (i > 0) {
                mediaCodec.queueInputBuffer(inputTaskTake.index, bufferInfo.offset, bufferInfo.size, bufferInfo.presentationTimeUs, bufferInfo.flags);
            } else {
                throw new IOException("Could not read audio: " + i);
            }
        }
    }

    private void outputThread(MediaCodec mediaCodec) throws InterruptedException {
        while (!Thread.currentThread().isInterrupted() && !this.stopRequested) {
            OutputTask outputTaskTake = this.outputTasks.take();
            if (this.stopRequested) {
                return;
            }
            try {
                this.streamer.writePacket(mediaCodec.getOutputBuffer(outputTaskTake.index), outputTaskTake.bufferInfo);
            } finally {
                mediaCodec.releaseOutputBuffer(outputTaskTake.index, false);
            }
        }
    }

    public void runBlocking() throws Exception {
        if (android.os.Build.VERSION.SDK_INT < 30 || stopRequested) return;
        capture.checkCompatibility();
        MediaCodec codec = MediaCodec.createEncoderByType("audio/mp4a-latm");
        try {
            mediaCodecThread = new HandlerThread("audio-codec");
            mediaCodecThread.start();
            codec.setCallback(new EncoderCallback(), new android.os.Handler(mediaCodecThread.getLooper()));
            codec.configure(createFormat(bitRate), null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
            capture.start();
            codec.start();
            inputThread = new Thread(() -> {
                try { inputThread(codec, capture); }
                catch (Exception failure) { if (!stopRequested) android.util.Log.w("AudioServer","PCM input failed",failure); }
                finally { end(); }
            }, "audio-input");
            outputThread = new Thread(() -> {
                try { outputThread(codec); }
                catch (Exception failure) { if (!stopRequested) android.util.Log.w("AudioServer","AAC output failed",failure); }
                finally { end(); }
            }, "audio-output");
            inputThread.start();
            outputThread.start();
            waitEnded();
        } finally {
            stopRequested = true;
            if (inputThread != null) inputThread.interrupt();
            if (outputThread != null) outputThread.interrupt();
            try { capture.stop(); }
            finally {
                if (mediaCodecThread != null) { mediaCodecThread.interrupt(); mediaCodecThread.quitSafely(); }
                try {
                    if (inputThread != null) inputThread.join();
                    if (outputThread != null) outputThread.join();
                    if (mediaCodecThread != null) mediaCodecThread.join();
                } finally { codec.release(); }
            }
        }
    }
    public void stop() {
        this.stopRequested = true;
        end();
    }

    /* JADX INFO: Access modifiers changed from: private */
    public synchronized void end() {
        this.ended = true;
        notify();
    }

    private synchronized void waitEnded() {
        while (!this.ended) {
            try {
                wait();
            } catch (InterruptedException unused) {
            }
        }
    }

    private final class EncoderCallback extends MediaCodec.Callback {
        @Override // android.media.MediaCodec.Callback
        public void onOutputFormatChanged(MediaCodec mediaCodec, MediaFormat mediaFormat) {
        }

        private EncoderCallback() {
        }

        @Override // android.media.MediaCodec.Callback
        public void onInputBufferAvailable(MediaCodec mediaCodec, int i) {
            if (CallbackAudioEncoder.this.stopRequested) {
                return;
            }
            try {
                CallbackAudioEncoder.this.inputTasks.put(new InputTask(i));
            } catch (InterruptedException unused) {
                CallbackAudioEncoder.this.end();
            }
        }

        @Override // android.media.MediaCodec.Callback
        public void onOutputBufferAvailable(MediaCodec mediaCodec, int i, MediaCodec.BufferInfo bufferInfo) {
            if (CallbackAudioEncoder.this.stopRequested) {
                return;
            }
            try {
                CallbackAudioEncoder.this.outputTasks.put(new OutputTask(i, bufferInfo));
            } catch (InterruptedException unused) {
                CallbackAudioEncoder.this.end();
            }
        }

        @Override // android.media.MediaCodec.Callback
        public void onError(MediaCodec mediaCodec, MediaCodec.CodecException codecException) {
            CallbackAudioEncoder.this.end();
        }
    }
}
