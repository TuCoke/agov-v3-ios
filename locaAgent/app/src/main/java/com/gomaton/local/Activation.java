package com.gomaton.local;

import android.os.Handler;
import android.os.Looper;

import java.util.List;
import java.util.concurrent.CopyOnWriteArrayList;

/**
 * 一次「激活内核」的进展。【全进程唯一一份】,和 {@link Runner} 同一个套路。
 *
 * 【为什么非要有这个东西】激活是这个 App 里最慢的一步:要把 66MB 资源从 APK 里铺出去,
 * 再依次试 root / adb-tcp / 无线调试,总共十几秒到几十秒。原来的实现把进展写进
 * KernelService 的一个字段和通知栏,主界面【从不读它】,只在点完 3 秒后刷一次界面 ——
 * 于是用户看到的是:弹一句"正在激活,十几秒…",然后什么都没有,按钮也没变化。
 * 真机上第一次用就卡在这儿:他不知道在进行、不知道成没成、更不知道为什么不成。
 *
 * 所以这里把三件事变成可看的:**现在在干哪一步、大概到哪儿了、成了还是没成为什么**。
 */
public final class Activation {

    public enum State {
        /** 没在激活 */
        IDLE,
        /** 正在铺资源 / 正在试各条路 */
        WORKING,
        /** 内核已经跑起来了 */
        OK,
        /** 自动那几条路都不通,需要用户做一件事(开无线调试 / 借电脑) */
        NEEDS_USER,
        /** 出错了(资源铺不出去之类) */
        FAILED
    }

    public interface Listener { void onActivationChanged(); }

    private static final Activation I = new Activation();
    public static Activation get() { return I; }
    private Activation() {}

    private final Handler ui = new Handler(Looper.getMainLooper());
    private final List<Listener> listeners = new CopyOnWriteArrayList<>();

    private volatile State state = State.IDLE;
    private volatile String phase = "";     // 现在在干什么(一句人话)
    private volatile int percent = 0;       // 0~100
    private volatile String detail = "";    // 结束语:成功走了哪条路 / 失败原因和下一步

    public State state()  { return state; }
    public String phase() { return phase; }
    public int percent()  { return percent; }
    public String detail(){ return detail; }
    public boolean working() { return state == State.WORKING; }

    public void addListener(Listener l)    { if (!listeners.contains(l)) listeners.add(l); }
    public void removeListener(Listener l) { listeners.remove(l); }

    private void fire() {
        ui.post(() -> { for (Listener l : listeners) l.onActivationChanged(); });
    }

    /** 开始了。 */
    public void begin() {
        state = State.WORKING;
        phase = "准备开始…";
        detail = "";
        percent = 0;
        fire();
    }

    /**
     * 报一步进展。
     *
     * 【百分比只能往前走】各个阶段是分段报的(铺资源 0~70、试各条路 70~100),
     * 中间有重试和回退,不夹这一下的话进度条会往回跳 —— 那比没有进度条更让人不安。
     */
    public void step(String phase, int percent) {
        // 【只在"正在激活"时接受进展】看护线程每 15 秒也会走一遍激活流程,而报进展的代码
        // (Deploy / Activator 里那些 step)是不分手点还是自动的 —— 不拦这一下,自动重试
        // 就会把已经结束的卡片改回"正在拉起内核…",标题和内容互相矛盾(真机上实测过:
        // 卡片明明在说"需要你开无线调试",标题却是"用调试端口拉起内核…")。
        if (state != State.WORKING) return;
        this.phase = phase;
        if (percent > this.percent) this.percent = Math.min(percent, 100);
        fire();
    }

    /** 成了。way = root / adb / wireless。 */
    public void ok(String way) {
        state = State.OK;
        phase = "内核已经跑起来了";
        percent = 100;
        detail = "这次走的是「" + wayName(way) + "」。以后开机后再点一次就行。";
        fire();
    }

    /** 点了激活,但内核本来就在跑。也要给个明确回应,别让按钮像没反应。 */
    public void already() {
        state = State.OK;
        phase = "内核本来就在跑";
        percent = 100;
        detail = "不用再激活了,直接说一句话或者点「开始执行」就行。";
        fire();
    }

    /** 自动的路都不通,要用户做一件事。 */
    public void needsUser(String what) {
        state = State.NEEDS_USER;
        phase = "还需要你做一件事";
        detail = what;
        fire();
    }

    /** 彻底失败(铺资源出错之类)。 */
    public void fail(String why) {
        state = State.FAILED;
        phase = "激活没成功";
        detail = why;
        fire();
    }

    /** 界面上"知道了"用:把卡片收回去。 */
    public void dismiss() {
        state = State.IDLE;
        phase = "";
        detail = "";
        percent = 0;
        fire();
    }

    private static String wayName(String way) {
        if ("root".equals(way)) return "root";
        if ("adb".equals(way)) return "adb 调试端口";
        if ("wireless".equals(way)) return "无线调试";
        return way == null ? "未知" : way;
    }
}
