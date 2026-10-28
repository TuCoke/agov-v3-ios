package com.gomaton.local;

import android.content.Context;
import android.util.Log;

import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

/**
 * 本地内核(agent.bin -local)的客户端。
 *
 * 【这是整个脱机版的接缝】。UI 在 App 进程(普通 uid),真正干活的内核以 shell 身份跑在
 * /data/local/tmp/autogov2,两者之间只有这一条环回 HTTP。所以:
 *   · 内核没起来 = 这里全部超时/拒绝连接 → 界面老老实实说"内核未连接",不装作能用
 *   · 换内核实现(单进程/双进程)不影响这一层,协议就这五个接口
 *
 * 端口只绑 127.0.0.1。同机别的 App 也能打这个口,所以【将来必须带 token】——
 * 内核启动时生成、由我们在拉起它的时候传进去,这一层留了 token 字段先占位。
 */
public final class Kernel {
    private static final String TAG = "Gomaton";
    public static final String BASE = "http://127.0.0.1:9099";

    /**
     * 内核在不在。
     *
     * 【超时不能太短】原来给 500ms,在慢设备上(Android 7 的 x86 模拟器实测)首次连接
     * 加握手就超了 → 界面报"内核未连接",而内核明明在听、口令也对。这种假阴性最误导人:
     * 用户会去反复点激活,而每次激活都要铺几十兆资源。
     *
     * 【失败重试一次】第一次往往是慢在建连接上,第二次就快了。探活在后台线程,
     * 多等一下不影响界面。
     */
    public static boolean alive() {
        for (int i = 0; i < 2; i++) {
            try {
                String s = get("/status", 2000);
                Log.i(TAG, "探活响应(口令 " + token.length() + " 位): "
                        + (s == null ? "null" : s.substring(0, Math.min(80, s.length()))));
                if (s != null && s.contains("\"ok\"")) return true;
            } catch (Exception e) {
                // 【不要吞掉】探活失败的原因就是"内核未连接"这句话背后的全部真相 ——
                // 吞了之后只能靠猜(真机上为此白查了半天)。
                Log.w(TAG, "探活失败(第 " + (i + 1) + " 次): " + e);
            }
        }
        return false;
    }


    /**
     * 开始一个任务。返回 null 表示成功,否则是给人看的失败原因。
     *
     * 【模型配置随任务下发,不让内核自己存】内核是 shell 身份,读不到 App 的私有目录;
     * 而把用户的 Key 写到 shell 能读的共享位置(/data/local/tmp/autogov2)就等于半公开 ——
     * 同机任何应用都能读走。所以 Key 只在这条回环 HTTP 里走一次,内核用完就扔。
     */
    public static String start(Context c, String goal, int maxSteps) {
        try {
            JSONObject o = new JSONObject();
            o.put("goal", goal);
            o.put("maxSteps", maxSteps);
            o.put("base", Cfg.base(c));
            o.put("key", Cfg.key(c));
            o.put("model", Cfg.model(c));
            String r = post("/task", o.toString(), 8000);
            if (r == null) return "内核没有回应";
            JSONObject j = new JSONObject(r);
            if (j.optBoolean("ok", false)) return null;
            return j.optString("err", "内核拒绝了这次任务");
        } catch (Exception e) {
            // 【别把原始异常给用户看】"Failed to connect to /127.0.0.1:9099" 这种话
            // 只对我们有意义,对用户等于什么都没说。真实原因几乎总是"内核不在了"
            // (刚被「全部停止」掐了、或者被系统回收),所以直接告诉他该去按哪个按钮。
            Log.w(TAG, "发任务失败: " + e);
            return "内核连不上了 —— 点「激活内核」重新拉起";
        }
    }

    // 暂停/继续是同一个接口的两个值(on=1/0)。内核那边只认这一个开关 ——
    // 分成 /task/pause 和 /task/resume 两个 URL 的话两边容易记反(第一版就写错了)。
    public static void pause(boolean paused) { fire("/task/pause?on=" + (paused ? "1" : "0")); }

    public static void stop() { fire("/task/stop"); }

    /**
     * 请内核自己退出(「全部停止」用)。
     *
     * 【为什么是"请"它退,而不是杀】内核是 shell 身份的进程,APK 是普通应用,
     * 没有权限杀它 —— 只能通过这条回环 HTTP 让它自己走。
     */
    public static void shutdown() { fire("/shutdown"); }

    /**
     * 发一条不关心返回值的命令(暂停/停止/关机)。
     *
     * 【必须自己开线程】这几条命令都是从界面的点击直接调过来的,也就是在【主线程】上 ——
     * 而安卓禁止主线程做网络,会抛 NetworkOnMainThreadException,然后**正好被下面这个
     * catch 吞掉**。表现就是"点了停止没有任何反应,手机还在自己动",而日志里只有一行
     * 不起眼的警告。停止是这个产品的刹车,它静默失败是最不能接受的一种失败。
     */
    private static void fire(String path) {
        new Thread(() -> {
            try {
                post(path, "{}", 3000);
                Log.i(TAG, "已发给内核: " + path);
            } catch (Exception e) {
                Log.w(TAG, "内核命令失败 " + path + ": " + e);
            }
        }, "gomaton-cmd").start();
    }

    /**
     * 订阅步骤流(SSE)。阻塞,调用方自己开线程;返回即代表流断了。
     *
     * 每行形如 data: {…},三种:
     *   step   {"type":"step","no":3,"think":"…","action":"点击「WLAN」","level":"info"}
     *   state  {"type":"state","state":"running|paused|done|stopped|takeover|failed","note":"…"}
     *   acting {"type":"acting","tool":"tap"}  ← 内核【即将注入】,悬浮窗要立刻让开点击
     */
    public interface OnLine { void line(String json); }

    public static void events(OnLine cb) {
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL(BASE + "/events").openConnection();
            auth(conn);
            conn.setConnectTimeout(1500);
            conn.setReadTimeout(0); // 长连,不能超时
            conn.setRequestProperty("Accept", "text/event-stream");
            InputStream in = conn.getInputStream();
            BufferedReader br = new BufferedReader(new InputStreamReader(in, StandardCharsets.UTF_8));
            String line;
            while ((line = br.readLine()) != null) {
                if (line.startsWith("data:")) cb.line(line.substring(5).trim());
            }
        } catch (Exception e) {
            Log.i(TAG, "事件流结束: " + e);
        } finally {
            if (conn != null) conn.disconnect();
        }
    }

    // ---- 底层 ----

    /**
     * 本地 API 的口令。
     *
     * 只绑回环挡住了局域网,却挡不住【同机其它 App】—— 它们也能连回环。
     * APK 拉起内核时传一个随机口令进去(-apitoken),双方都有,别的应用没有。
     * 为空 = 内核那边也没设(开发期手动起内核时如此)。
     */
    private static String token = "";

    public static void setToken(String t) { token = t == null ? "" : t; }

    private static void auth(HttpURLConnection c) {
        if (!token.isEmpty()) c.setRequestProperty("X-Gomaton-Token", token);
    }

    private static String get(String path, int timeout) throws Exception {
        HttpURLConnection c = (HttpURLConnection) new URL(BASE + path).openConnection();
        auth(c);
        c.setConnectTimeout(timeout);
        c.setReadTimeout(timeout);
        try {
            return read(c.getInputStream());
        } finally {
            c.disconnect();
        }
    }

    private static String post(String path, String body, int timeout) throws Exception {
        HttpURLConnection c = (HttpURLConnection) new URL(BASE + path).openConnection();
        c.setRequestMethod("POST");
        auth(c);
        c.setConnectTimeout(timeout);
        c.setReadTimeout(timeout);
        c.setDoOutput(true);
        c.setRequestProperty("Content-Type", "application/json");
        try (OutputStream os = c.getOutputStream()) {
            os.write(body.getBytes(StandardCharsets.UTF_8));
        }
        try {
            return read(c.getInputStream());
        } finally {
            c.disconnect();
        }
    }

    private static String read(InputStream in) throws Exception {
        StringBuilder sb = new StringBuilder();
        BufferedReader br = new BufferedReader(new InputStreamReader(in, StandardCharsets.UTF_8));
        String l;
        while ((l = br.readLine()) != null) sb.append(l);
        return sb.toString();
    }

    private Kernel() {}
}
