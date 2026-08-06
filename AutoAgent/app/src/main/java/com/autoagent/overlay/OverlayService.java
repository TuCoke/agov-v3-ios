package com.autoagent.overlay;

import android.animation.ValueAnimator;
import android.app.Service;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.PixelFormat;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.LayerDrawable;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.view.animation.DecelerateInterpolator;
import android.view.animation.OvershootInterpolator;
import android.widget.ScrollView;
import android.widget.TextView;

import com.autoagent.AgentLauncher;
import com.autoagent.Config;

/**
 * 悬浮窗:可拖动的圆形小球 + (点开后)日志窗。**只显示、不带控件**——
 * 大小/字号/透明度都在 App 配置页用滑块调(存 Config),这里读 Config 并在 1.5s 刷新里近实时套用
 * (在 App 里拖滑块,悬浮窗跟着变)。日志窗「穿透」(NOT_TOUCHABLE):点击/远程注入直接落到底下 App。
 *
 * 球:松手后吸附到最近的一侧边缘(拖到哪停哪会挡住界面中间,远程操作时尤其碍事),
 * 静止时半透明淡出,按下时放大提亮 —— 让它在"看得见"和"不挡路"之间平衡。
 */
public class OverlayService extends Service {
    private WindowManager wm;
    private View ball;
    private ScrollView panel;   // 穿透:日志
    private TextView logView;
    private boolean shown = false;
    private final Handler h = new Handler(Looper.getMainLooper());
    private Runnable refresher;

    private static final int PANEL_Y = 300;
    private static final int FONT_MIN = 7;   // sp;字号 = FONT_MIN + ovFont
    private static final int BALL_DP = 50;   // 球直径
    private static final int EDGE_DP = 6;    // 吸附后与屏幕边的间距
    private static final float IDLE_ALPHA = 0.9f;   // 刚松手时的透明度
    // 停靠(dock):静止一会儿后隐入边缘 + 变淡,别一直杵着挡界面。
    // 这是 iOS AssistiveTouch / 各家悬浮球的通行做法:停靠让路,碰一下就回来。
    private static final long IDLE_DELAY = 2200;    // 静止多久开始隐入
    private static final float HIDE_RATIO = 0.40f;  // 隐进屏幕外的比例(留 60% 可见可点)
    private static final float DOCK_ALPHA = 0.40f;  // 停靠后的透明度

    private ValueAnimator ballAnim;  // 当前吸附/停靠动画,手指按下要能打断
    private Runnable idleTask;
    private boolean docked = false;

    @Override
    public void onCreate() {
        super.onCreate();
        wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        try {
            addBall();
        } catch (Exception e) {
            stopSelf(); // 没授到悬浮窗权限,静默
        }
    }

    private int dp(float v) {
        return (int) (v * getResources().getDisplayMetrics().density + 0.5f);
    }

    private int screenW() { return getResources().getDisplayMetrics().widthPixels; }

    private int screenH() { return getResources().getDisplayMetrics().heightPixels; }

    private int overlayType() {
        return Build.VERSION.SDK_INT >= 26
                ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                : WindowManager.LayoutParams.TYPE_PHONE;
    }

    /** 球:可触摸(拖动/点击),不抢焦点。固定为正方形窗口,配合 OVAL 背景才是正圆。 */
    private WindowManager.LayoutParams lpBall() {
        WindowManager.LayoutParams p = new WindowManager.LayoutParams(
                dp(BALL_DP), dp(BALL_DP),
                overlayType(), WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE, PixelFormat.TRANSLUCENT);
        p.gravity = Gravity.TOP | Gravity.START;
        return p;
    }

    /** 日志窗:穿透(NOT_TOUCHABLE),触摸/注入直接落到底下 App。 */
    private WindowManager.LayoutParams lpPass(int w, int hgt) {
        WindowManager.LayoutParams p = new WindowManager.LayoutParams(
                w, hgt, overlayType(),
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                        | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE,
                PixelFormat.TRANSLUCENT);
        p.gravity = Gravity.TOP | Gravity.START;
        return p;
    }

    // ---- 大小/字号/透明度(全部来自 App 配置页的滑块 → Config)----
    private int panelW() { return (int) (screenW() * (0.30 + Config.overlaySizeProg(this) / 100.0 * 0.65)); }
    private int panelH() { return (int) (screenH() * (0.22 + Config.overlaySizeProg(this) / 100.0 * 0.55)); }
    private float fontSp() { return FONT_MIN + Config.overlayFontProg(this); }
    private int bgColor() { // ovAlpha 0-100 → alpha 0x30..0xF0,越小越透
        int a = 0x30 + Config.overlayAlphaProg(this) * (0xF0 - 0x30) / 100;
        return (a << 24); // 黑底 + 可调 alpha
    }

    /** 圆形球背景:外圈淡光晕 + 内圈实色描边,纯 drawable 画,不依赖 elevation
     *  (悬浮窗按内容裁剪,真阴影会被切掉,用光晕层模拟更稳)。 */
    private Drawable ballBg() {
        GradientDrawable halo = new GradientDrawable();
        halo.setShape(GradientDrawable.OVAL);
        halo.setColor(0x333B82F6);
        GradientDrawable core = new GradientDrawable();
        core.setShape(GradientDrawable.OVAL);
        core.setColor(0xEE3B82F6);
        core.setStroke(dp(1.5f), 0x77FFFFFF);
        LayerDrawable ld = new LayerDrawable(new Drawable[]{halo, core});
        ld.setLayerInset(1, dp(3), dp(3), dp(3), dp(3)); // 内圈缩进,露出一圈光晕
        return ld;
    }

    private void addBall() {
        TextView b = new TextView(this);
        b.setText("A");
        b.setTextColor(Color.WHITE);
        b.setTextSize(17);
        b.setGravity(Gravity.CENTER); // 窗口固定方形,文字必须居中才在圆心
        b.setBackground(ballBg());
        b.setAlpha(IDLE_ALPHA);
        ball = b;
        WindowManager.LayoutParams p = lpBall();
        p.x = dp(EDGE_DP);
        p.y = dp(160);
        b.setOnTouchListener(new DragClick(p));
        wm.addView(ball, p);
        scheduleIdle(); // 刚出现也会自己隐到边上,不占地方
    }

    /** 拖动 + 单击(开关日志窗)+ 松手吸边。 */
    private class DragClick implements View.OnTouchListener {
        final WindowManager.LayoutParams p;
        float downX, downY; int origX, origY; boolean moved;
        DragClick(WindowManager.LayoutParams p) { this.p = p; }
        @Override public boolean onTouch(View v, MotionEvent e) {
            switch (e.getAction()) {
                case MotionEvent.ACTION_DOWN:
                    cancelIdle(); // 手放上来就别再往边上躲了
                    downX = e.getRawX(); downY = e.getRawY(); origX = p.x; origY = p.y; moved = false;
                    v.animate().alpha(1f).scaleX(1.12f).scaleY(1.12f).setDuration(110).start();
                    if (docked) undock(); // 停靠着的先整颗滑回来,否则半个球在屏外根本点不准
                    return true;
                case MotionEvent.ACTION_MOVE:
                    if (!moved) {
                        if (Math.abs(e.getRawX() - downX) <= 12 && Math.abs(e.getRawY() - downY) <= 12) {
                            return true; // 还在阈值内:当作点击,不动
                        }
                        // 真的开始拖了:打断可能正在跑的 undock 动画,并以【当前实际位置】重设基准,
                        // 否则会以动画开始前的旧坐标算偏移,球会瞬间跳一下。
                        moved = true;
                        if (ballAnim != null) ballAnim.cancel();
                        origX = p.x; origY = p.y;
                        downX = e.getRawX(); downY = e.getRawY();
                    }
                    p.x = origX + (int) (e.getRawX() - downX);
                    p.y = origY + (int) (e.getRawY() - downY);
                    try { wm.updateViewLayout(ball, p); } catch (Exception ignored) {}
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    v.animate().alpha(IDLE_ALPHA).scaleX(1f).scaleY(1f).setDuration(140).start();
                    if (!moved) { togglePanel(); scheduleIdle(); return true; }
                    snapToEdge(p); // 内部会重新安排"静止后停靠"
                    return true;
            }
            return false;
        }
    }

    private boolean onLeftSide(WindowManager.LayoutParams p) {
        return p.x + dp(BALL_DP) / 2 < screenW() / 2;
    }

    /** 吸附到最近一侧,并把纵向夹在屏幕内(拖出界后就再也拖不回来了)。
     *  用 Overshoot 而不是匀减速:轻微过冲再回弹,才是"吸"上去的手感。 */
    private void snapToEdge(final WindowManager.LayoutParams p) {
        int size = dp(BALL_DP), edge = dp(EDGE_DP);
        int targetX = onLeftSide(p) ? edge : screenW() - size - edge;
        int targetY = Math.max(dp(24), Math.min(p.y, screenH() - size - dp(48)));
        animateBall(p, targetX, targetY, new OvershootInterpolator(1.1f), 260);
        if (shown) movePanelToBallSide(targetX); // 面板跟着球换边,别一个左一个右
        scheduleIdle();
    }

    /** 停靠:隐入边缘只留一部分 + 变淡。面板开着时不停靠(球得留在手边好关)。 */
    private void dock() {
        if (ball == null || docked || shown) return;
        WindowManager.LayoutParams p = (WindowManager.LayoutParams) ball.getLayoutParams();
        if (p == null) return;
        docked = true;
        int size = dp(BALL_DP), hide = (int) (size * HIDE_RATIO);
        int tx = onLeftSide(p) ? -hide : screenW() - size + hide;
        ball.animate().alpha(DOCK_ALPHA).setDuration(260).start();
        animateBall(p, tx, p.y, new DecelerateInterpolator(), 260);
    }

    /** 唤醒:从边缘滑回完整位置(手指一碰就该整颗回来,否则点不准)。 */
    private void undock() {
        if (ball == null || !docked) return;
        WindowManager.LayoutParams p = (WindowManager.LayoutParams) ball.getLayoutParams();
        if (p == null) return;
        docked = false;
        int size = dp(BALL_DP), edge = dp(EDGE_DP);
        int tx = onLeftSide(p) ? edge : screenW() - size - edge;
        animateBall(p, tx, p.y, new OvershootInterpolator(0.9f), 220);
    }

    private void scheduleIdle() {
        cancelIdle();
        idleTask = this::dock;
        h.postDelayed(idleTask, IDLE_DELAY);
    }

    private void cancelIdle() {
        if (idleTask != null) { h.removeCallbacks(idleTask); idleTask = null; }
    }

    private void animateBall(final WindowManager.LayoutParams p, final int tx, final int ty,
                             android.view.animation.Interpolator ip, long ms) {
        if (ballAnim != null) ballAnim.cancel(); // 上一个动画没跑完就被新意图取代
        final int sx = p.x, sy = p.y;
        ValueAnimator a = ValueAnimator.ofFloat(0f, 1f);
        a.setDuration(ms);
        a.setInterpolator(ip);
        a.addUpdateListener(an -> {
            float f = (float) an.getAnimatedValue();
            p.x = (int) (sx + (tx - sx) * f);
            p.y = (int) (sy + (ty - sy) * f);
            try { wm.updateViewLayout(ball, p); } catch (Exception ignored) {}
        });
        ballAnim = a;
        a.start();
    }

    private void togglePanel() {
        if (shown) removePanel(); else addPanel();
    }

    /** 面板贴在球所在的那一侧。 */
    private void movePanelToBallSide(int ballX) {
        if (panel == null) return;
        WindowManager.LayoutParams lp = (WindowManager.LayoutParams) panel.getLayoutParams();
        if (lp == null) return;
        lp.x = panelXFor(ballX, lp.width);
        try { wm.updateViewLayout(panel, lp); } catch (Exception ignored) {}
    }

    private int panelXFor(int ballX, int panelWidth) {
        boolean onLeft = ballX + dp(BALL_DP) / 2 < screenW() / 2;
        return onLeft ? dp(8) : Math.max(dp(8), screenW() - panelWidth - dp(8));
    }

    /** 面板背景:圆角 + 可调透明度的深色底(直角贴边太生硬)。 */
    private Drawable panelBg() {
        GradientDrawable g = new GradientDrawable();
        g.setColor(bgColor());
        g.setCornerRadius(dp(12));
        g.setStroke(dp(0.5f), 0x22FFFFFF);
        return g;
    }

    private void addPanel() {
        panel = new ScrollView(this);
        logView = new TextView(this);
        logView.setTextColor(0xFFE6EDF3);
        logView.setTextSize(fontSp());
        logView.setPadding(dp(10), dp(8), dp(10), dp(8));
        panel.addView(logView);
        panel.setBackground(panelBg());
        int w = panelW();
        WindowManager.LayoutParams pp = lpPass(w, panelH());
        WindowManager.LayoutParams bp = (WindowManager.LayoutParams) ball.getLayoutParams();
        pp.x = panelXFor(bp != null ? bp.x : 0, w);
        pp.y = PANEL_Y;
        wm.addView(panel, pp);
        raiseBall(); // 面板是后加的,会盖在球上面 —— 球被压住就点不到、关不掉了
        shown = true;
        startRefresh();
    }

    /** 把球摘下再挂一次,让它回到最上层(悬浮窗按添加顺序叠,没有 z-index 可设)。 */
    private void raiseBall() {
        if (ball == null) return;
        try {
            WindowManager.LayoutParams bp = (WindowManager.LayoutParams) ball.getLayoutParams();
            wm.removeView(ball);
            wm.addView(ball, bp);
        } catch (Exception ignored) {}
    }

    private void removePanel() {
        stopRefresh();
        if (panel != null) { try { wm.removeView(panel); } catch (Exception ignored) {} panel = null; logView = null; }
        shown = false;
        scheduleIdle(); // 面板收起后,球恢复"静止就停靠"
    }

    /** 按 Config 套用大小/字号/透明度(在 App 里拖滑块 → 这里近实时生效)。 */
    private void applyStyle() {
        if (panel == null || logView == null) return;
        logView.setTextSize(fontSp());
        panel.setBackground(panelBg());
        WindowManager.LayoutParams lp = (WindowManager.LayoutParams) panel.getLayoutParams();
        int nw = panelW(), nh = panelH();
        if (lp != null && (lp.width != nw || lp.height != nh)) {
            lp.width = nw; lp.height = nh;
            WindowManager.LayoutParams bp = (WindowManager.LayoutParams) ball.getLayoutParams();
            lp.x = panelXFor(bp != null ? bp.x : 0, nw); // 宽度变了要重新贴边,否则会溢出屏幕
            try { wm.updateViewLayout(panel, lp); } catch (Exception ignored) {}
        }
    }

    private void startRefresh() {
        refresher = new Runnable() {
            @Override public void run() {
                applyStyle(); // 近实时跟随 App 滑块
                new Thread(() -> {
                    final String log = readLog(40);
                    h.post(() -> {
                        if (logView != null) logView.setText(log);
                        if (panel != null) panel.post(() -> panel.fullScroll(View.FOCUS_DOWN));
                    });
                }).start();
                h.postDelayed(this, 1500);
            }
        };
        h.post(refresher);
    }

    private void stopRefresh() { if (refresher != null) h.removeCallbacks(refresher); }

    /** 取日志末尾若干行。
     *
     *  先读 agent 写在【外部私有目录】的那份 —— app 直接可读,无 root 也能看;
     *  读不到再退回 su tail /data/local/tmp(root 路径,或旧版 agent 还在往老位置写)。
     *  原来只走 AgentLauncher.tailLog(),而它是 Shell.su —— 无 root 恒返回空串,
     *  于是悬浮窗在非 root 机上永远一片空白。 */
    private String readLog(int lines) {
        java.io.File ext = getExternalFilesDir(null);
        if (ext != null) {
            String s = tailFile(new java.io.File(ext, "agent.log"), lines);
            if (!s.isEmpty()) return s;
        }
        return AgentLauncher.tailLog(lines);
    }

    /** 只读文件尾部 64KB 再取后 N 行 —— 日志会长到几 MB,整个读进来会卡住刷新线程。 */
    private String tailFile(java.io.File f, int lines) {
        if (!f.exists()) return "";
        try (java.io.RandomAccessFile raf = new java.io.RandomAccessFile(f, "r")) {
            long len = raf.length();
            int want = 64 * 1024;
            long from = Math.max(0, len - want);
            raf.seek(from);
            byte[] buf = new byte[(int) Math.min(want, len - from)];
            raf.readFully(buf);
            String[] all = new String(buf, "UTF-8").split("\n");
            int start = Math.max(0, all.length - lines);
            StringBuilder sb = new StringBuilder();
            for (int i = start; i < all.length; i++) sb.append(all[i]).append('\n');
            return sb.toString();
        } catch (Exception e) {
            return "";
        }
    }

    @Override
    public void onDestroy() {
        stopRefresh();
        cancelIdle();
        if (ballAnim != null) ballAnim.cancel();
        try { if (ball != null) wm.removeView(ball); } catch (Exception ignored) {}
        try { if (panel != null) wm.removeView(panel); } catch (Exception ignored) {}
        super.onDestroy();
    }

    @Override public int onStartCommand(Intent i, int f, int id) { return START_STICKY; }
    @Override public IBinder onBind(Intent i) { return null; }
}
