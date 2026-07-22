package com.autoagent;

import android.accessibilityservice.AccessibilityService;
import android.accessibilityservice.GestureDescription;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.graphics.Path;
import android.os.Build;
import android.util.Log;
import android.view.accessibility.AccessibilityEvent;

/**
 * 无障碍服务:免 root 注入(dispatchGesture 点击/滑动/任意多点手势,不吃 INJECT_EVENTS)+ 读控件树入口。
 * 现阶段用广播当临时入口调试:
 *   adb shell am broadcast -a com.autoagent.GESTURE --es path "x1,y1 x2,y2 ..." [--ei dur 800]
 * 把路径点连成一笔手势(可画锁屏图案/滑动/点击)。后续正式接入走 agent→本地socket桥。
 * root 下由 Shell.enableA11y 自动开启;免 root 但开了"USB安全设置"时可 adb settings put 开。
 */
public class A11yService extends AccessibilityService {
    public static volatile A11yService instance;
    static final String ACTION_GESTURE = "com.autoagent.GESTURE";
    private BroadcastReceiver rx;

    @Override
    public void onServiceConnected() {
        instance = this;
        Log.i("AutoAgent", "[a11y] 无障碍服务已连接(可 dispatchGesture / 读控件树)");
        rx = new BroadcastReceiver() {
            @Override public void onReceive(Context c, Intent i) {
                String path = i.getStringExtra("path");
                int dur = i.getIntExtra("dur", 800);
                Log.i("AutoAgent", "[a11y] 收到手势广播 path=" + path + " dur=" + dur);
                if (path != null) doGesture(path, dur);
            }
        };
        IntentFilter f = new IntentFilter(ACTION_GESTURE);
        if (Build.VERSION.SDK_INT >= 33) registerReceiver(rx, f, Context.RECEIVER_EXPORTED);
        else registerReceiver(rx, f);
    }

    /** path: "x1,y1 x2,y2 x3,y3 ..." —— 按序连成一笔连续手势(能画拐弯的锁屏图案)。 */
    void doGesture(String path, int durMs) {
        try {
            String[] pts = path.trim().split("\\s+");
            if (pts.length == 0) return;
            Path p = new Path();
            for (int k = 0; k < pts.length; k++) {
                String[] xy = pts[k].split(",");
                float x = Float.parseFloat(xy[0].trim());
                float y = Float.parseFloat(xy[1].trim());
                if (k == 0) p.moveTo(x, y); else p.lineTo(x, y);
            }
            GestureDescription.StrokeDescription stroke =
                    new GestureDescription.StrokeDescription(p, 0, Math.max(50, durMs));
            GestureDescription gd = new GestureDescription.Builder().addStroke(stroke).build();
            boolean ok = dispatchGesture(gd, new GestureResultCallback() {
                @Override public void onCompleted(GestureDescription g) { Log.i("AutoAgent", "[a11y] 手势完成"); }
                @Override public void onCancelled(GestureDescription g) { Log.w("AutoAgent", "[a11y] 手势取消"); }
            }, null);
            Log.i("AutoAgent", "[a11y] dispatchGesture 提交=" + ok + " 点数=" + pts.length);
        } catch (Exception e) {
            Log.e("AutoAgent", "[a11y] doGesture 失败: " + e.getMessage());
        }
    }

    @Override public void onAccessibilityEvent(AccessibilityEvent e) { }

    @Override public void onInterrupt() { }

    @Override
    public boolean onUnbind(Intent intent) {
        try { if (rx != null) unregisterReceiver(rx); } catch (Exception ignored) {}
        instance = null;
        Log.i("AutoAgent", "[a11y] 无障碍服务断开");
        return super.onUnbind(intent);
    }
}
