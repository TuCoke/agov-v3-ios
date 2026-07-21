package com.autoagent.overlay;

import android.app.Service;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.PixelFormat;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.widget.ScrollView;
import android.widget.TextView;

import com.autoagent.AgentLauncher;
import com.autoagent.Config;

/**
 * 悬浮窗:可拖动的小球 + (点开后)日志窗。**只显示、不带控件**——
 * 大小/字号/透明度都在 App 配置页用滑块调(存 Config),这里读 Config 并在 1.5s 刷新里近实时套用
 * (在 App 里拖滑块,悬浮窗跟着变)。日志窗「穿透」(NOT_TOUCHABLE):点击/远程注入直接落到底下 App。
 */
public class OverlayService extends Service {
    private WindowManager wm;
    private View ball;
    private ScrollView panel;   // 穿透:日志
    private TextView logView;
    private boolean shown = false;
    private final Handler h = new Handler(Looper.getMainLooper());
    private Runnable refresher;

    private static final int PANEL_Y = 300, X = 20;
    private static final int FONT_MIN = 7; // sp;字号 = FONT_MIN + ovFont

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

    private int overlayType() {
        return Build.VERSION.SDK_INT >= 26
                ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                : WindowManager.LayoutParams.TYPE_PHONE;
    }

    /** 球:可触摸(拖动/点击),不抢焦点。 */
    private WindowManager.LayoutParams lpBall() {
        WindowManager.LayoutParams p = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT, WindowManager.LayoutParams.WRAP_CONTENT,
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
    private int panelW() { return (int) (getResources().getDisplayMetrics().widthPixels * (0.30 + Config.overlaySizeProg(this) / 100.0 * 0.65)); }
    private int panelH() { return (int) (getResources().getDisplayMetrics().heightPixels * (0.22 + Config.overlaySizeProg(this) / 100.0 * 0.55)); }
    private float fontSp() { return FONT_MIN + Config.overlayFontProg(this); }
    private int bgColor() { // ovAlpha 0-100 → alpha 0x30..0xF0,越小越透
        int a = 0x30 + Config.overlayAlphaProg(this) * (0xF0 - 0x30) / 100;
        return (a << 24); // 黑底 + 可调 alpha
    }

    private void addBall() {
        TextView b = new TextView(this);
        b.setText("A");
        b.setTextColor(Color.WHITE);
        b.setTextSize(16);
        b.setBackgroundColor(0xCC3B82F6);
        b.setPadding(28, 18, 28, 18);
        ball = b;
        WindowManager.LayoutParams p = lpBall();
        p.x = X; p.y = 220;
        b.setOnTouchListener(new DragClick(p));
        wm.addView(ball, p);
    }

    /** 拖动 + 单击(开关日志窗)。 */
    private class DragClick implements View.OnTouchListener {
        final WindowManager.LayoutParams p;
        float downX, downY; int origX, origY; boolean moved;
        DragClick(WindowManager.LayoutParams p) { this.p = p; }
        @Override public boolean onTouch(View v, MotionEvent e) {
            switch (e.getAction()) {
                case MotionEvent.ACTION_DOWN:
                    downX = e.getRawX(); downY = e.getRawY(); origX = p.x; origY = p.y; moved = false;
                    return true;
                case MotionEvent.ACTION_MOVE:
                    int nx = origX + (int) (e.getRawX() - downX);
                    int ny = origY + (int) (e.getRawY() - downY);
                    if (Math.abs(nx - origX) > 12 || Math.abs(ny - origY) > 12) moved = true;
                    p.x = nx; p.y = ny; wm.updateViewLayout(ball, p);
                    return true;
                case MotionEvent.ACTION_UP:
                    if (!moved) togglePanel();
                    return true;
            }
            return false;
        }
    }

    private void togglePanel() {
        if (shown) removePanel(); else addPanel();
    }

    private void addPanel() {
        panel = new ScrollView(this);
        logView = new TextView(this);
        logView.setTextColor(Color.WHITE);
        logView.setTextSize(fontSp());
        logView.setPadding(16, 16, 16, 16);
        panel.addView(logView);
        panel.setBackgroundColor(bgColor());
        WindowManager.LayoutParams pp = lpPass(panelW(), panelH());
        pp.x = X; pp.y = PANEL_Y;
        wm.addView(panel, pp);
        shown = true;
        startRefresh();
    }

    private void removePanel() {
        stopRefresh();
        if (panel != null) { try { wm.removeView(panel); } catch (Exception ignored) {} panel = null; logView = null; }
        shown = false;
    }

    /** 按 Config 套用大小/字号/透明度(在 App 里拖滑块 → 这里近实时生效)。 */
    private void applyStyle() {
        if (panel == null || logView == null) return;
        logView.setTextSize(fontSp());
        panel.setBackgroundColor(bgColor());
        WindowManager.LayoutParams lp = (WindowManager.LayoutParams) panel.getLayoutParams();
        int nw = panelW(), nh = panelH();
        if (lp != null && (lp.width != nw || lp.height != nh)) {
            lp.width = nw; lp.height = nh;
            try { wm.updateViewLayout(panel, lp); } catch (Exception ignored) {}
        }
    }

    private void startRefresh() {
        refresher = new Runnable() {
            @Override public void run() {
                applyStyle(); // 近实时跟随 App 滑块
                new Thread(() -> {
                    final String log = AgentLauncher.tailLog(40);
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

    @Override
    public void onDestroy() {
        stopRefresh();
        try { if (ball != null) wm.removeView(ball); } catch (Exception ignored) {}
        try { if (panel != null) wm.removeView(panel); } catch (Exception ignored) {}
        super.onDestroy();
    }

    @Override public int onStartCommand(Intent i, int f, int id) { return START_STICKY; }
    @Override public IBinder onBind(Intent i) { return null; }
}
