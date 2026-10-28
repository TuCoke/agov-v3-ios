package com.gomaton.local.asr;

import android.content.Context;
import android.util.Log;

import org.json.JSONObject;
import org.vosk.Model;
import org.vosk.Recognizer;
import org.vosk.android.RecognitionListener;
import org.vosk.android.SpeechService;
import org.vosk.android.SpeechStreamService;
import org.vosk.android.StorageService;

import java.io.InputStream;

/**
 * 离线语音识别(Vosk,Apache-2.0)。模型打在 APK 里,**不联网、不要 Key、不出境**。
 *
 * 【为什么选离线而不是云端 ASR】用户可以在任何时候对着悬浮条说话 —— 包括在别人的 App 里、
 * 在没信号的地铁上。而且语音是最敏感的那类数据,能不出手机就不出。
 * 代价是 APK 多 ~52MB(42MB 模型 + libvosk),以及中文错字率比云端高一档。
 *
 * 【错字率怎么补】下游正好是 LLM —— 「打开小红薯 搜索露营」这种它能还原意图。
 * 这是这个产品白拿的便宜:识别不完美不等于任务跑错。
 *
 * 用法:
 *   Asr.get().prepare(ctx, ok -> …)          // 首次会解包模型(几秒),放后台
 *   Asr.get().startMic(cb)  / stopMic()     // 按住说话 / 松手
 *   Asr.get().fromWav(is, cb)               // 调试:直接喂一段 16k 单声道 wav
 */
public final class Asr {

    private static final String TAG = "Gomaton";

    /** 模型在 assets 里的目录名。里面必须有一个 uuid 文件(见 build-apk.ps1 的说明)。 */
    private static final String ASSET_DIR = "model-cn";

    /** Vosk 的模型要求 16k 单声道 —— 采集参数必须一致,不然识别结果是一串乱码。 */
    public static final float SAMPLE_RATE = 16000f;

    /** 模型准备结果。【一定要带成败】只在成功时回调的话,界面上那句"正在准备…"永远消不掉。 */
    public interface Ready { void done(boolean ok); }

    public interface Callback {
        /** 说话中的即时结果(会不断变),给界面做"边说边显示"。 */
        void partial(String text);
        /**
         * **松手后**的完整一段话(Vosk 中途切出来的几句已经拼好了)。
         * 中途那些"一句说完"走的是 partial —— 见 Bridge.onResult 的注释。
         */
        void result(String text);
        /** 出错(模型没准备好、没麦克风权限、录音被占用…),msg 是给人看的。 */
        void error(String msg);
    }

    private static final Asr I = new Asr();
    public static Asr get() { return I; }
    private Asr() {}

    private volatile Model model;
    private volatile boolean preparing = false;
    private SpeechService mic;
    private SpeechStreamService stream;
    private final java.util.List<Ready> waiting = new java.util.ArrayList<>();

    public boolean ready() { return model != null; }
    public boolean listening() { return mic != null; }

    /**
     * 解包并加载模型。幂等,可以随便多调。
     *
     * 【为什么要"解包"】Vosk 要在文件系统上按路径读模型,而 assets 里的东西是压在 APK 里的,
     * 所以第一次启动要把 42MB 拷到私有目录(之后靠 uuid 文件判断,不再重复拷)。
     * 这一下有几秒,必须放后台 —— 压在主线程上就是启动白屏。
     */
    public void prepare(Context c, Ready onDone) {
        if (model != null) {
            if (onDone != null) onDone.done(true);
            return;
        }
        synchronized (waiting) {
            if (onDone != null) waiting.add(onDone);
            // 【已经在解包了就只排队,不要再解一次】解包是几十兆的文件拷贝,
            // 两个入口(主界面预热 + 用户点自检)同时进来会互相踩。
            if (preparing) return;
            preparing = true;
        }
        StorageService.unpack(c, ASSET_DIR, "vosk",
                m -> {
                    model = m;
                    preparing = false;
                    Log.i(TAG, "[asr] 语音模型已就绪");
                    flush(true);
                },
                e -> {
                    preparing = false;
                    Log.w(TAG, "[asr] 语音模型解包失败: " + e);
                    flush(false);
                });
    }

    /** 把排队等模型的人一次性叫醒(成功/失败都要叫,不然调用方一直等)。 */
    private void flush(boolean ok) {
        java.util.List<Ready> ls;
        synchronized (waiting) {
            ls = new java.util.ArrayList<>(waiting);
            waiting.clear();
        }
        for (Ready r : ls) r.done(ok);
    }

    /** 开始听(按住说话)。 */
    public synchronized void startMic(Callback cb) {
        if (model == null) {
            cb.error("语音模型还没准备好,稍等一下");
            return;
        }
        if (mic != null) return; // 已经在听
        try {
            Recognizer rec = new Recognizer(model, SAMPLE_RATE);
            mic = new SpeechService(rec, SAMPLE_RATE);
            mic.startListening(new Bridge(cb));
        } catch (Exception e) {
            mic = null;
            // 最常见的两种:没给录音权限、后台录音被系统静音(前台服务类型没带 microphone)
            cb.error("打不开麦克风: " + e.getMessage());
        }
    }

    /**
     * 松手:停止听。
     *
     * 用 stop() 而不是 cancel() —— stop 会把最后那一小段音频也识别完再回调 onFinalResult,
     * cancel 是直接扔掉。用户说完最后两个字就松手是常态,cancel 会把它们吃掉。
     */
    public synchronized void stopMic() {
        if (mic != null) {
            mic.stop();
            mic = null;
        }
    }

    /**
     * 调试入口:直接识别一段 wav(16k 单声道 PCM)。
     *
     * 【为什么需要它】模拟器没有真麦克风,"音频→文字→派任务"这条链只能这么验。
     * 前 44 字节是 wav 头,要跳过 —— Vosk 吃的是裸 PCM。
     */
    public synchronized void fromWav(InputStream wav, Callback cb) {
        if (model == null) {
            cb.error("语音模型还没准备好");
            return;
        }
        try {
            if (wav.skip(44) != 44) {
                cb.error("wav 文件太短");
                return;
            }
            Recognizer rec = new Recognizer(model, SAMPLE_RATE);
            stream = new SpeechStreamService(rec, wav, SAMPLE_RATE);
            stream.start(new Bridge(cb));
        } catch (Exception e) {
            cb.error("识别 wav 失败: " + e.getMessage());
        }
    }

    /**
     * Vosk 的回调 → 我们的回调。
     *
     * 【必须解 JSON】Vosk 给的是 {"text":"打开设置"} / {"partial":"打开"} 这种,
     * 原样丢给界面的话用户看到的是一串花括号。
     */
    private final class Bridge implements RecognitionListener {
        private final Callback cb;
        /** 按住期间攒下来的完整话。Vosk 会把一段话切成好几个 onResult(见下面的注释)。 */
        private final StringBuilder acc = new StringBuilder();
        Bridge(Callback cb) { this.cb = cb; }

        @Override public void onPartialResult(String json) {
            cb.partial(acc + pick(json, "partial"));
        }

        /**
         * Vosk 认为"一句话说完了"。
         *
         * 【这不等于用户说完了,所以绝对不能在这儿回调 result】Vosk 是靠**静音**判断
         * 一句话结束的 —— 用户中途换气、停下来想一下,它就给一次 onResult。
         * 早先的实现把它当成"说完了"直接派任务,于是"还没说完就启动了"(用户反馈)。
         *
         * 真正的"说完"信号只有一个:**用户松手**(见 onFinalResult)。
         * 所以这里只把这一句攒起来,接着听。
         */
        @Override public void onResult(String json) {
            acc.append(pick(json, "text"));
            cb.partial(acc.toString());
        }

        /**
         * 松手了(stopMic → Vosk 把尾音处理完)。这才是把整段话交出去的时刻。
         *
         * 【空也要回调】一句话都没听到时(静音、没麦克风权限)Vosk 给的是 {"text":""} ——
         * 不回调的话调用方的界面就永远停在"识别中"。
         */
        @Override public void onFinalResult(String json) {
            acc.append(pick(json, "text"));
            String all = acc.toString();
            acc.setLength(0);
            cb.result(all);
        }

        @Override public void onError(Exception e)         { cb.error("识别出错: " + e.getMessage()); }
        @Override public void onTimeout()                  { /* 静音超时:接着听,松手才算说完 */ }
    }

    private static String pick(String json, String key) {
        try {
            // 中文识别结果里词之间会有空格("打开 设置"),去掉更像一句话
            return new JSONObject(json).optString(key, "").replace(" ", "").trim();
        } catch (Exception e) {
            return "";
        }
    }
}
