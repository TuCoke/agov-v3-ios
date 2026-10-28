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
    /** 供 App 判断悬浮窗开着没有(按钮据此在"开/关"之间切换)。
     *  用静态标志而不是查 ActivityManager 的运行服务列表:后者在高版本被限制且慢。 */
    public static volatile boolean running = false;
    /** 上次启动失败的原因,供 App 提示用户。空=没失败过。 */
    public static volatile String lastError = "";

    private WindowManager wm;
    private View ball;
    private View closeZone; // 拖动时从底部浮出的 ✕ 区,拖进去松手即关闭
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
    // 停靠形态 = 贴边的半圆(宽度收一半 + D 字形背景)。
    // 早先是把整圆挪到屏幕外靠系统裁切,露出来的是弓形、那道直边是屏幕切的,
    // 看着像球滑出去了而不是吸住了 —— 所以不再有"隐进屏幕外多少"这个比例。
    private static final float DOCK_ALPHA = 0.40f;  // 停靠后的透明度
    private static final int CLOSE_DP = 64;         // 底部关闭区直径
    private static final int CLOSE_BOTTOM_DP = 96;  // 关闭区离屏幕底边的距离

    private ValueAnimator ballAnim;  // 当前吸附/停靠动画,手指按下要能打断
    private Runnable idleTask;
    private boolean docked = false;

    @Override
    public void onCreate() {
        super.onCreate();
        running = true;
        wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        try {
            addBall();
            lastError = "";
        } catch (Exception e) {
            // 绝不能静默:最常见的原因是悬浮窗权限被拒(MIUI 默认把 SYSTEM_ALERT_WINDOW
            // 设成 ignore,而 Settings.canDrawOverlays 仍可能返回 true,查不出来)。
            // 原来这里直接 stopSelf,现象是"服务起了又自己停、界面毫无痕迹",
            // 只能靠 adb appops get 才查得到 —— 真机上就这么浪费了一轮排查。
            android.util.Log.w("AutoAgent", "悬浮窗创建失败(多半是没有悬浮窗权限): " + e);
            lastError = "悬浮窗被系统拒绝(需要「显示在其他应用上层」权限)";
            running = false;
            stopSelf();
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

    /** 球:可触摸(拖动/点击),不抢焦点。初始为正方形窗口,配合 OVAL 背景才是正圆。
     *  停靠时宽度会被收成一半(半圆贴边),所以宽高必须是【具体像素】而不是 WRAP_CONTENT ——
     *  动画要直接补间 p.width。 */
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

    /** 停靠态背景:半圆(D 字形)——贴边那侧是平的,外侧是圆弧。
     *
     * 为什么不沿用圆形背景:原先靠"把整圆往屏幕外挪一截、让系统裁掉"来做停靠,
     * 露出来的是个被切掉一块的圆(弓形),边缘那道直边是屏幕切的、不是形状本身,
     * 看着像没放稳而不是吸住了。改成真半圆后,平边就是控件自己的边,贴合感才对。
     *
     * @param left true=停在左侧(平边在左、圆弧朝右)
     */
    private Drawable dockBg(boolean left) {
        float r = dp(BALL_DP) / 2f; // 圆角半径 = 半径,才是半圆而不是圆角矩形
        // 顺序:左上、右上、右下、左下,每个角两个值(x/y 半径)
        float[] radii = left
                ? new float[]{0, 0, r, r, r, r, 0, 0}
                : new float[]{r, r, 0, 0, 0, 0, r, r};
        GradientDrawable halo = new GradientDrawable();
        halo.setColor(0x333B82F6);
        halo.setCornerRadii(radii);
        GradientDrawable core = new GradientDrawable();
        core.setColor(0xEE3B82F6);
        core.setStroke(dp(1.5f), 0x77FFFFFF);
        core.setCornerRadii(radii);
        LayerDrawable ld = new LayerDrawable(new Drawable[]{halo, core});
        // 只在【外侧三边】缩进留光晕;贴边那侧不缩,否则平边和屏幕之间会露出一条缝
        if (left) ld.setLayerInset(1, 0, dp(3), dp(3), dp(3));
        else      ld.setLayerInset(1, dp(3), dp(3), 0, dp(3));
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
        boolean overClose; // 当前是否悬在关闭区上(变化时才触发动画,避免每帧重复)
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
                        // 动画被打断时宽度可能还停在展开到一半的地方,直接拖走就是个半圆在跟手。
                        // 这里补齐成整圆:拖动中的球必须是完整形态,不然落点和视觉都对不上。
                        p.width = dp(BALL_DP);
                        ball.setBackground(ballBg());
                        origX = p.x; origY = p.y;
                        downX = e.getRawX(); downY = e.getRawY();
                        showCloseZone(); // 一开始拖就把关闭区亮出来
                    }
                    p.x = origX + (int) (e.getRawX() - downX);
                    p.y = origY + (int) (e.getRawY() - downY);
                    try { wm.updateViewLayout(ball, p); } catch (Exception ignored) {}
                    boolean over = overCloseZone(p);
                    if (over != overClose) { overClose = over; highlightCloseZone(over); }
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    v.animate().alpha(IDLE_ALPHA).scaleX(1f).scaleY(1f).setDuration(140).start();
                    if (!moved) { togglePanel(); scheduleIdle(); return true; }
                    if (overClose) { // 落在 ✕ 里松手 = 关掉整个悬浮窗
                        hideCloseZone();
                        stopSelf();
                        return true;
                    }
                    hideCloseZone();
                    snapToEdge(p); // 内部会重新安排"静止后停靠"
                    return true;
            }
            return false;
        }
    }

    /** 用【当前实际宽度】算中心,不能写死球径 ——
     *  停靠时宽度只有一半,写死的话左右判断会在贴右边时算错。 */
    private boolean onLeftSide(WindowManager.LayoutParams p) {
        int w = p.width > 0 ? p.width : dp(BALL_DP);
        return p.x + w / 2 < screenW() / 2;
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

    /** 停靠:收成贴边的半圆 + 变淡。面板开着时不停靠(球得留在手边好关)。
     *
     * 做法是【宽度收一半 + 换 D 字形背景 + 紧贴屏幕边】,而不是把整圆挪到屏幕外靠裁切:
     * 裁出来的是弓形,那道直边是屏幕切的,看着像球没放稳滑出去了;
     * 收成真半圆之后平边是控件自身的边,才有"吸在边上"的观感。 */
    private void dock() {
        if (ball == null || docked || shown) return;
        WindowManager.LayoutParams p = (WindowManager.LayoutParams) ball.getLayoutParams();
        if (p == null) return;
        docked = true;
        boolean left = onLeftSide(p);
        int size = dp(BALL_DP), half = size / 2;
        int tx = left ? 0 : screenW() - half; // 紧贴屏幕边,不出界
        ball.setBackground(dockBg(left));
        ball.animate().alpha(DOCK_ALPHA).setDuration(260).start();
        animateBall(p, tx, p.y, half, new DecelerateInterpolator(), 260);
    }

    /** 唤醒:半圆展开回整圆(手指一碰就该整颗回来,否则点不准)。 */
    private void undock() {
        if (ball == null || !docked) return;
        WindowManager.LayoutParams p = (WindowManager.LayoutParams) ball.getLayoutParams();
        if (p == null) return;
        docked = false;
        int size = dp(BALL_DP), edge = dp(EDGE_DP);
        int tx = onLeftSide(p) ? edge : screenW() - size - edge;
        ball.setBackground(ballBg()); // 先换回圆形,展开过程中就不会是"圆角矩形在变宽"
        animateBall(p, tx, p.y, size, new OvershootInterpolator(0.9f), 220);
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
        animateBall(p, tx, ty, p.width, ip, ms);
    }

    /** 同时补间位置和【宽度】。停靠要把球收成半圆,宽度得跟着动 ——
     *  只改背景不改宽度的话,那是个"左右被压扁的圆",不是半圆。 */
    private void animateBall(final WindowManager.LayoutParams p, final int tx, final int ty,
                             final int tw, android.view.animation.Interpolator ip, long ms) {
        if (ballAnim != null) ballAnim.cancel(); // 上一个动画没跑完就被新意图取代
        final int sx = p.x, sy = p.y, sw = p.width;
        ValueAnimator a = ValueAnimator.ofFloat(0f, 1f);
        a.setDuration(ms);
        a.setInterpolator(ip);
        a.addUpdateListener(an -> {
            float f = (float) an.getAnimatedValue();
            p.x = (int) (sx + (tx - sx) * f);
            p.y = (int) (sy + (ty - sy) * f);
            p.width = (int) (sw + (tw - sw) * f);
            try { wm.updateViewLayout(ball, p); } catch (Exception ignored) {}
        });
        ballAnim = a;
        a.start();
    }

    // ---- 关闭区:拖动时从底部浮出的 ✕ 圈,把球拖进去松手就关掉悬浮窗 ----
    //
    // 选这个交互而不是长按菜单/双击:球已经有完整的拖拽逻辑,加关闭区是顺着现成的做;
    // 双击会和「单击展开日志」打架,长按菜单则多一步。这也是各家悬浮球的通行做法。

    private void showCloseZone() {
        if (closeZone != null) return;
        TextView z = new TextView(this);
        z.setText("✕");
        z.setTextColor(0xFFFFFFFF);
        z.setTextSize(20);
        z.setGravity(Gravity.CENTER);
        GradientDrawable g = new GradientDrawable();
        g.setShape(GradientDrawable.OVAL);
        g.setColor(0xCC3A3A3A);
        g.setStroke(dp(1), 0x55FFFFFF);
        z.setBackground(g);
        closeZone = z;
        WindowManager.LayoutParams p = new WindowManager.LayoutParams(
                dp(CLOSE_DP), dp(CLOSE_DP), overlayType(),
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                        | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE, // 别抢球的触摸事件
                PixelFormat.TRANSLUCENT);
        p.gravity = Gravity.TOP | Gravity.START;
        p.x = (screenW() - dp(CLOSE_DP)) / 2;
        p.y = screenH() - dp(CLOSE_DP) - dp(CLOSE_BOTTOM_DP);
        try {
            wm.addView(closeZone, p);
        } catch (Exception e) {
            closeZone = null;
            return;
        }
        z.setAlpha(0f);
        z.setScaleX(0.7f);
        z.setScaleY(0.7f);
        z.animate().alpha(1f).scaleX(1f).scaleY(1f).setDuration(160).start();
    }

    private void hideCloseZone() {
        if (closeZone == null) return;
        try { wm.removeView(closeZone); } catch (Exception ignored) {}
        closeZone = null;
    }

    /** 球心是否落进关闭区(判定半径放宽到直径,不必精确压中才算)。 */
    private boolean overCloseZone(WindowManager.LayoutParams ballP) {
        if (closeZone == null || ballP == null) return false;
        WindowManager.LayoutParams cp = (WindowManager.LayoutParams) closeZone.getLayoutParams();
        if (cp == null) return false;
        double bx = ballP.x + dp(BALL_DP) / 2.0, by = ballP.y + dp(BALL_DP) / 2.0;
        double cx = cp.x + dp(CLOSE_DP) / 2.0, cy = cp.y + dp(CLOSE_DP) / 2.0;
        return Math.hypot(bx - cx, by - cy) < dp(CLOSE_DP);
    }

    /** 进入/离开关闭区时给点视觉反馈,让人知道"松手就会关"。 */
    private void highlightCloseZone(boolean on) {
        if (closeZone == null) return;
        float s = on ? 1.25f : 1f;
        closeZone.animate().scaleX(s).scaleY(s).setDuration(120).start();
        if (ball != null) ball.animate().alpha(on ? 0.55f : 1f).setDuration(120).start();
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
     *  读不到再退回 su tail /data/local/tmp/autogov2(root 路径,或旧版 agent 还在往老位置写)。
     *  原来只走 AgentLauncher.tailLog(),而它是 Shell.su —— 无 root 恒返回空串,
     *  于是悬浮窗在非 root 机上永远一片空白。 */
    private String readLog(int lines) {
        java.io.File ext = getExternalFilesDir(null);
        if (ext != null) {
            String s = tailFile(new java.io.File(ext, "agent.log"), lines);
            if (!s.isEmpty()) return s;
        }
        return AgentLauncher.tailLog(this, lines);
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
        running = false;
        stopRefresh();
        cancelIdle();
        hideCloseZone();
        if (ballAnim != null) ballAnim.cancel();
        try { if (ball != null) wm.removeView(ball); } catch (Exception ignored) {}
        try { if (panel != null) wm.removeView(panel); } catch (Exception ignored) {}
        super.onDestroy();
    }

    @Override public int onStartCommand(Intent i, int f, int id) { return START_STICKY; }
    @Override public IBinder onBind(Intent i) { return null; }
}
