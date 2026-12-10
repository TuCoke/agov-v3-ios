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

    /* JADX WARN: Multi-variable type inference failed */
    /* JADX WARN: Removed duplicated region for block: B:102:? A[SYNTHETIC] */
    /* JADX WARN: Removed duplicated region for block: B:55:0x00e3  */
    /* JADX WARN: Removed duplicated region for block: B:60:0x00f0  */
    /* JADX WARN: Removed duplicated region for block: B:63:0x00f7  */
    /* JADX WARN: Removed duplicated region for block: B:66:0x00fe A[Catch: InterruptedException -> 0x010f, TryCatch #5 {InterruptedException -> 0x010f, blocks: (B:64:0x00fa, B:66:0x00fe, B:67:0x0101, B:69:0x0105, B:70:0x0108, B:72:0x010c), top: B:87:0x00fa }] */
    /* JADX WARN: Removed duplicated region for block: B:69:0x0105 A[Catch: InterruptedException -> 0x010f, TryCatch #5 {InterruptedException -> 0x010f, blocks: (B:64:0x00fa, B:66:0x00fe, B:67:0x0101, B:69:0x0105, B:70:0x0108, B:72:0x010c), top: B:87:0x00fa }] */
    /* JADX WARN: Removed duplicated region for block: B:72:0x010c A[Catch: InterruptedException -> 0x010f, TRY_LEAVE, TryCatch #5 {InterruptedException -> 0x010f, blocks: (B:64:0x00fa, B:66:0x00fe, B:67:0x0101, B:69:0x0105, B:70:0x0108, B:72:0x010c), top: B:87:0x00fa }] */
    /* JADX WARN: Removed duplicated region for block: B:74:0x0111  */
    /* JADX WARN: Removed duplicated region for block: B:79:0x011d  */
    /* JADX WARN: Type inference failed for: r2v1, types: [com.genymobile.scrcpy.CallbackAudioEncoder$1] */
    /* JADX WARN: Type inference failed for: r2v11 */
    /* JADX WARN: Type inference failed for: r2v12 */
    /* JADX WARN: Type inference failed for: r2v3 */
    /* JADX WARN: Type inference failed for: r2v4 */
    /* JADX WARN: Type inference failed for: r2v5 */
    /* JADX WARN: Type inference failed for: r2v7 */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    public void runBlocking() throws java.lang.Throwable {
        final MediaCodec mediaCodec = MediaCodec.createEncoderByType("audio/mp4a-latm");
        this.mediaCodecThread = new HandlerThread("audio-encoder");
        this.mediaCodecThread.start();
        try {
            this.capture.checkCompatibility();
            this.capture.start();
            mediaCodec.setCallback(new MediaCodec.Callback() {
                @Override
                public void onInputBufferAvailable(MediaCodec codec, int index) {
                    try {
                        CallbackAudioEncoder.this.inputTasks.put(new InputTask(index));
                    } catch (InterruptedException unused) {
                        CallbackAudioEncoder.this.end();
                    }
                }

                @Override
                public void onOutputBufferAvailable(MediaCodec codec, int index, MediaCodec.BufferInfo info) {
                    try {
                        CallbackAudioEncoder.this.outputTasks.put(new OutputTask(index, info));
                    } catch (InterruptedException unused) {
                        CallbackAudioEncoder.this.end();
                    }
                }

                @Override
                public void onError(MediaCodec codec, MediaCodec.CodecException e) {
                    CallbackAudioEncoder.this.end();
                }

                @Override
                public void onOutputFormatChanged(MediaCodec codec, MediaFormat format) {
                }
            }, new android.os.Handler(this.mediaCodecThread.getLooper()));
            mediaCodec.configure(createFormat(this.bitRate), null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
            mediaCodec.start();
            this.inputThread = new Thread(new Runnable() {
                @Override
                public void run() {
                    m27lambda$runBlocking$0$comgenymobilescrcpyCallbackAudioEncoder(mediaCodec);
                }
            }, "audio-input");
            this.outputThread = new Thread(new Runnable() {
                @Override
                public void run() {
                    m28lambda$runBlocking$1$comgenymobilescrcpyCallbackAudioEncoder(mediaCodec);
                }
            }, "audio-output");
            this.inputThread.start();
            this.outputThread.start();
            synchronized (this) {
                while (!this.ended && !this.stopRequested) {
                    wait();
                }
            }
        } finally {
            this.stopRequested = true;
            if (this.inputThread != null) {
                this.inputThread.interrupt();
                try {
                    this.inputThread.join(1000);
                } catch (InterruptedException ignored) {
                }
            }
            if (this.outputThread != null) {
                this.outputThread.interrupt();
                try {
                    this.outputThread.join(1000);
                } catch (InterruptedException ignored) {
                }
            }
            try {
                mediaCodec.stop();
            } catch (IllegalStateException ignored) {
            }
            mediaCodec.release();
            this.capture.stop();
            if (this.mediaCodecThread != null) {
                this.mediaCodecThread.quitSafely();
            }
        }
    }

    /* renamed from: lambda$runBlocking$0$com-genymobile-scrcpy-CallbackAudioEncoder, reason: not valid java name */
    /* synthetic */ void m27lambda$runBlocking$0$comgenymobilescrcpyCallbackAudioEncoder(MediaCodec mediaCodec) {
        try {
            inputThread(mediaCodec, this.capture);
        } catch (IOException | InterruptedException unused) {
        } catch (Throwable th) {
            end();
            throw th;
        }
        end();
    }

    /* renamed from: lambda$runBlocking$1$com-genymobile-scrcpy-CallbackAudioEncoder, reason: not valid java name */
    /* synthetic */ void m28lambda$runBlocking$1$comgenymobilescrcpyCallbackAudioEncoder(MediaCodec mediaCodec) {
        try {
            outputThread(mediaCodec);
        } catch (InterruptedException unused) {
        } catch (Throwable th) {
            end();
            throw th;
        }
        end();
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
