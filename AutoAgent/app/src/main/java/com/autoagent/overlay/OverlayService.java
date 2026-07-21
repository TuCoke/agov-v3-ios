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
import android.widget.Toast;

import com.autoagent.AgentLauncher;
import com.autoagent.Config;

/**
 * 悬浮窗:一个可拖动的小球 + 日志窗(tail agent.log)。
 *
 *  - 日志窗【穿透】(FLAG_NOT_TOUCHABLE):点击/远程注入直接穿过去打到底下的 App,
 *    窗只用来看,不抢触摸(它每 1.5s 自动刷新并滚到底,不用手滑)。
 *  - 悬浮球保持可点(要拖动 + 单击开关 + 长按调尺寸),很小、停角上基本不挡。
 *  - 长按球:日志窗尺寸 小/中/大 循环,选择记入 Config 重启保留。
 */
public class OverlayService extends Service {
    private WindowManager wm;
    private View ball;
    private ScrollView panel;
    private TextView logView;
    private boolean panelShown = false;
    private final Handler h = new Handler(Looper.getMainLooper());
    private Runnable refresher;

    // 日志窗尺寸档位(屏宽/屏高的比例):小 / 中 / 大
    private static final float[] SZ_W = {0.50f, 0.72f, 0.92f};
    private static final float[] SZ_H = {0.30f, 0.45f, 0.62f};
    private static final String[] SZ_NAME = {"小", "中", "大"};

    @Override
    public void onCreate() {
        super.onCreate();
        wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        try {
            addBall();
        } catch (Exception e) {
            // 没授到悬浮窗权限会抛异常,静默(P1 自授权/引导后再显示)
            stopSelf();
        }
    }

    private int overlayType() {
        return Build.VERSION.SDK_INT >= 26
                ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                : WindowManager.LayoutParams.TYPE_PHONE;
    }

    /** 悬浮球:可获得触摸(拖动/点击),但不抢焦点。 */
    private WindowManager.LayoutParams lpBall() {
        WindowManager.LayoutParams p = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT, WindowManager.LayoutParams.WRAP_CONTENT,
                overlayType(),
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE,
                PixelFormat.TRANSLUCENT);
        p.gravity = Gravity.TOP | Gravity.START;
        return p;
    }

    /** 日志窗:穿透(NOT_TOUCHABLE)——触摸/注入直接落到底下 App。 */
    private WindowManager.LayoutParams lpPanel(int w, int hgt) {
        WindowManager.LayoutParams p = new WindowManager.LayoutParams(
                w, hgt, overlayType(),
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                        | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE,
                PixelFormat.TRANSLUCENT);
        p.gravity = Gravity.TOP | Gravity.START;
        return p;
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
        p.x = 20; p.y = 220;
        b.setOnTouchListener(new DragClick(p));
        wm.addView(ball, p);
    }

    /** 拖动 + 单击(开关日志窗) + 长按(循环尺寸)。 */
    private class DragClick implements View.OnTouchListener {
        final WindowManager.LayoutParams p;
        float downX, downY; int origX, origY; boolean moved; long downTime;
        DragClick(WindowManager.LayoutParams p) { this.p = p; }
        @Override public boolean onTouch(View v, MotionEvent e) {
            switch (e.getAction()) {
                case MotionEvent.ACTION_DOWN:
                    downX = e.getRawX(); downY = e.getRawY();
                    origX = p.x; origY = p.y; moved = false; downTime = e.getEventTime();
                    return true;
                case MotionEvent.ACTION_MOVE:
                    int nx = origX + (int) (e.getRawX() - downX);
                    int ny = origY + (int) (e.getRawY() - downY);
                    if (Math.abs(nx - origX) > 12 || Math.abs(ny - origY) > 12) moved = true;
                    p.x = nx; p.y = ny; wm.updateViewLayout(ball, p);
                    return true;
                case MotionEvent.ACTION_UP:
                    if (!moved) {
                        if (e.getEventTime() - downTime >= 500) cycleSize();  // 长按:换尺寸
                        else togglePanel();                                   // 单击:开关
                    }
                    return true;
            }
            return false;
        }
    }

    private void togglePanel() {
        if (panelShown) removePanel(); else addPanel();
    }

    /** 长按循环尺寸:换档 -> 持久化 -> 用新尺寸(重新)打开日志窗。 */
    private void cycleSize() {
        int idx = (Config.overlaySize(this) + 1) % SZ_W.length;
        Config.setOverlaySize(this, idx);
        if (panelShown) removePanel();
        addPanel();
        Toast.makeText(this, "日志窗尺寸: " + SZ_NAME[idx], Toast.LENGTH_SHORT).show();
    }

    private void addPanel() {
        panel = new ScrollView(this);
        logView = new TextView(this);
        logView.setTextColor(Color.WHITE);
        logView.setTextSize(9);
        logView.setPadding(16, 16, 16, 16);
        panel.addView(logView);
        panel.setBackgroundColor(0xE6000000);
        int idx = Math.max(0, Math.min(SZ_W.length - 1, Config.overlaySize(this)));
        int w   = (int) (getResources().getDisplayMetrics().widthPixels  * SZ_W[idx]);
        int hgt = (int) (getResources().getDisplayMetrics().heightPixels * SZ_H[idx]);
        WindowManager.LayoutParams p = lpPanel(w, hgt);
        p.x = 20; p.y = 300;
        wm.addView(panel, p);
        panelShown = true;
        startRefresh();
    }

    private void removePanel() {
        stopRefresh();
        if (panel != null) { wm.removeView(panel); panel = null; logView = null; }
        panelShown = false;
    }

    private void startRefresh() {
        refresher = new Runnable() {
            @Override public void run() {
                new Thread(() -> {
                    final String log = AgentLauncher.tailLog(40);
                    h.post(() -> {
                        if (logView != null) logView.setText(log);
                        // 穿透窗没法手滑,刷新后自动滚到底,始终显示最新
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
