package com.gomaton.local;

import android.content.Context;
import android.os.Handler;
import android.os.Looper;

import com.gomaton.local.overlay.OverlayService;

import org.json.JSONObject;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.CopyOnWriteArrayList;

/**
 * 一次任务的运行状态。【全进程唯一一份】。
 *
 * 为什么做成单例:同一次执行要同时出现在两个地方 —— 主界面的执行卡、盖在别的 App 上的
 * 悬浮面板。各存一份必然对不上(切出去再回来步骤就断了),而这正是自动化 App 最常用的
 * 使用方式:点了开始就切到被操作的 App 去看。
 *
 * 真实执行在内核里(Kernel),这里只做三件事:发起、订阅步骤流、把状态广播给界面。
 */
public final class Runner {

    // TAKEOVER =「需要你接手一下」(登录/验证码/支付)。
    // 【它不是失败】—— 混成 FAILED 用户就不知道该不该自己上手,而这一步只有他能做,
    // 这也是真机上最常见的收尾之一。
    public enum State { IDLE, RUNNING, PAUSED, DONE, FAILED, STOPPED, TAKEOVER }

    public interface Listener { void onRunChanged(); }

    private static final Runner I = new Runner();
    public static Runner get() { return I; }
    private Runner() {}

    private final Handler ui = new Handler(Looper.getMainLooper());
    private final List<Listener> listeners = new CopyOnWriteArrayList<>();
    private final List<Steps.Step> steps = new ArrayList<>();

    private State state = State.IDLE;
    private String goal = "";
    private String note = "";      // 收尾语 / 失败原因
    private boolean demo = false;  // 演示模式:不碰手机,只走一遍界面
    private Thread worker;

    public State state()   { return state; }
    public String goal()   { return goal; }
    public String note()   { return note; }
    public boolean demo()  { return demo; }
    public boolean busy()  { return state == State.RUNNING || state == State.PAUSED; }
    public List<Steps.Step> steps() { return steps; }

    public void addListener(Listener l)    { if (!listeners.contains(l)) listeners.add(l); }
    public void removeListener(Listener l) { listeners.remove(l); }

    private void notifyUi() {
        ui.post(() -> { for (Listener l : listeners) l.onRunChanged(); });
    }

    private void push(Steps.Step s) {
        steps.add(s);
        notifyUi();
    }

    private void setState(State s, String n) {
        state = s;
        if (n != null) note = n;
        notifyUi();
    }

    // ---- 对外动作 ----

    /**
     * 差的是哪一步。界面据此决定"点一下跳哪儿"。
     */
    public enum Need { NONE, MODEL, KERNEL }

    private volatile Need need = Need.NONE;
    public Need need() { return need; }

    /**
     * 开跑前把该有的东西一次查全,缺什么就说什么。返回 null = 齐了。
     *
     * 【为什么放在这里,不放在界面里】有两个入口会开任务:主界面那颗「开始执行」、
     * 以及悬浮条上的语音。检查只写在主界面的话,悬浮条那条就绕过去了 —— 用户对着条
     * 说完一句,拿到的是 "Failed to connect to /127.0.0.1:9099" 这种原始异常,
     * 完全不知道自己少做了哪一步。这个坑真机上踩到过。
     *
     * 【必须一次说全,不能报一个算一个】两样都缺的时候只说内核,用户去激活完再点,
     * 才被告知还要填模型 —— 白跑一趟。所以这里把缺的凑成一句话。
     *
     * 【只能在后台线程调】内核探活要等连接超时。
     */
    private String preflight(Context c) {
        boolean noKernel = !Kernel.alive();
        boolean noModel  = !Cfg.modelReady(c);

        // 指路优先给内核 —— 它是"点一下就好"的那一步,而填模型还要粘 Key。
        need = noKernel ? Need.KERNEL : (noModel ? Need.MODEL : Need.NONE);

        if (noKernel && noModel) return "还差两步:先点「激活内核」,再去设置里填模型";
        if (noKernel) return "内核还没激活 —— 点「激活内核」就好";
        if (noModel)  return "还没填模型 —— 去「设置」里选个服务商、粘上你的 Key";
        return null;
    }

    /**
     * 开跑。demo=true 时不连内核,只把界面走一遍(内核还没接上时用来看 UI)。
     * 返回 null 表示已开始,否则是【给人看的】拒绝原因 —— 调用方直接显示它就行。
     */
    public String start(Context c, String goal, boolean demo) {
        if (busy()) return "还有任务在跑,先停掉它";
        if (goal == null || goal.trim().isEmpty()) return "先写清楚要做什么";
        this.goal = goal.trim();
        this.demo = demo;
        this.note = "";
        steps.clear();
        setState(State.RUNNING, "");

        int max = Cfg.maxSteps(c);
        if (demo) {
            worker = new Thread(this::runDemo, "gomaton-demo");
        } else {
            Context app = c.getApplicationContext(); // 别把 Activity 拖进后台线程
            worker = new Thread(() -> runReal(app, max), "gomaton-run");
        }
        worker.setDaemon(true);
        worker.start();
        return null;
    }

    public void pause() {
        if (state == State.RUNNING) {
            setState(State.PAUSED, null);
            if (!demo) Kernel.pause(true);
        } else if (state == State.PAUSED) {
            setState(State.RUNNING, null);
            if (!demo) Kernel.pause(false);
        }
    }

    /**
     * 停止。
     *
     * 【不管本地状态是什么,都把停止发给内核】原来开头是 `if (!busy()) return;` ——
     * 而本地状态和内核的真实状态是会脱节的:事件流断过一次、App 进程被系统重启过,
     * 本地就变成"不在跑"了,内核那边却还在一步步操作手机。那恰恰是最需要刹车的时刻,
     * 按钮却什么都不做。
     *
     * 停止是安全动作,宁可多发一次也不能漏发。
     */
    public void stop() {
        if (!demo) Kernel.stop();   // 内部自己开线程,见 Kernel.fire
        if (busy()) setState(State.STOPPED, "已停止");
    }

    // ---- 真跑:发给内核,然后订阅它的步骤流 ----

    private void runReal(Context c, int max) {
        // 【必须先查再发】否则内核不在时,用户拿到的是 post 抛出的原始异常
        // ("Failed to connect to /127.0.0.1:9099") —— 那句话对他没有任何意义。
        String miss = preflight(c);
        if (miss != null) {
            setState(State.FAILED, miss);
            return;
        }
        String err = Kernel.start(c, goal, max);
        if (err != null) {
            setState(State.FAILED, err);
            return;
        }
        Kernel.events(json -> onEvent(c, json));
        // 流断了而状态还停在运行中 = 内核挂了(被 LMK 杀是已知风险),要如实说,
        // 不能让界面一直转圈让人以为还在跑。
        if (busy()) setState(State.FAILED, "内核连接中断(可能被系统回收),任务未完成");
    }

    /**
     * 一条内核事件。三种类型见 Kernel.events 的注释。
     *
     * 【为什么 acting 要单独处理】它不是给人看的,是给悬浮窗看的:内核马上要注入一次点击,
     * 而悬浮窗可拖可点就必然吃点击 —— 落在它身上的那一下会被它吞掉,表现是自动化
     * "莫名点不动"而日志全正常(最难查的一类)。收到就让悬浮窗让开几百毫秒。
     */
    private void onEvent(Context c, String json) {
        try {
            JSONObject o = new JSONObject(json);
            switch (o.optString("type", "step")) {
                case "acting":
                    OverlayService.passthrough(c, 400);
                    return;
                case "state":
                    applyState(o.optString("state", ""), o.optString("note", ""));
                    return;
                default:
                    push(new Steps.Step(o.optInt("no", steps.size() + 1),
                            o.optString("think", ""), o.optString("action", ""),
                            o.optString("level", "info")));
            }
        } catch (Exception ignored) {
        }
    }

    /**
     * 内核报来的状态。
     *
     * 【takeover 必须和 failed 分开】"需要人工接管"(登录/验证码/支付)是最常见的收尾,
     * 它不是失败 —— 混成"失败"用户就不知道该不该自己上手,而这一步只有他能做。
     */
    private void applyState(String s, String note) {
        switch (s) {
            case "running":  setState(State.RUNNING, note); break;
            case "paused":   setState(State.PAUSED, note); break;
            case "done":     setState(State.DONE, note.isEmpty() ? "完成" : note); break;
            case "stopped":  setState(State.STOPPED, note.isEmpty() ? "已停止" : note); break;
            case "takeover": setState(State.TAKEOVER, note.isEmpty() ? "需要你接手一下" : note); break;
            case "failed":   setState(State.FAILED, note.isEmpty() ? "失败" : note); break;
        }
    }

    // ---- 演示:内核还没接上时,把界面完整走一遍 ----

    /**
     * 演示脚本。
     *
     * 【action 必须是人话,不能是坐标】—— 悬浮条那一行显示的就是它。
     * 写成"点击 (938, 176)"的话,用户看到的是一串对他毫无意义的数字
     * (真机上试过,那一行读起来像报错)。所以内核回的 action 也要按这个规矩来:
     * 坐标属于诊断信息,归到展开态/App 内的执行卡里。
     */
    private static final String[][] DEMO = {
            {"我需要先打开设置。用包名直接拉起比在桌面上找图标稳,不受主题和图标位置影响。",
                    "打开设置", "ok"},
            {"设置首页已经出来了。目标是 WLAN,列表第一项就是「网络和互联网」,点它。",
                    "点击「网络和互联网」", "info"},
            {"进来看到 WLAN / 移动网络 / 热点三项。要连 Wi-Fi,点第一项 WLAN。",
                    "点击「WLAN」", "info"},
            {"WLAN 开关是关的,先打开,否则下面根本不会列出网络。",
                    "打开 WLAN 开关", "info"},
            {"正在扫描,列表还没刷出来。等一下再看,别急着点。",
                    "等待 2 秒", "warn"},
            {"列表里出现了名字带 Gomaton 的网络,点它连接。",
                    "点击「Gomaton-5G」", "info"},
            {"已经显示「已连接」,目标达成。",
                    "任务完成", "ok"},
    };

    private void runDemo() {
        try {
            for (int i = 0; i < DEMO.length; i++) {
                // 暂停时原地等,和真跑时的语义一致
                while (state == State.PAUSED) Thread.sleep(150);
                if (state != State.RUNNING) return;
                Thread.sleep(i == 0 ? 700 : 1400);
                if (state != State.RUNNING) return;
                push(new Steps.Step(i + 1, DEMO[i][0], DEMO[i][1], DEMO[i][2]));
            }
            Thread.sleep(600);
            if (state == State.RUNNING) setState(State.DONE, "演示结束 —— 这一趟没有碰你的手机");
        } catch (InterruptedException ignored) {
        }
    }
}
