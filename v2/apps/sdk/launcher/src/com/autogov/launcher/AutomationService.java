package com.autogov.launcher;

import android.accessibilityservice.AccessibilityService;
import android.accessibilityservice.GestureDescription;
import android.graphics.Bitmap;
import android.graphics.Path;
import android.os.Build;
import android.util.Log;
import android.view.accessibility.AccessibilityEvent;
import android.view.accessibility.AccessibilityNodeInfo;

import java.util.concurrent.CountDownLatch;
import java.util.concurrent.Executor;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

/**
 * 无障碍服务：截图 / 手势 / 节点树的入口（对标 AutoGo 的 uiacc.js 走的那条路）。
 *
 * 普通 App 不能 UiAutomation.connect()，但无障碍服务可以：
 *   · dispatchGesture   → 点击/滑动（API 24+）
 *   · takeScreenshot    → 截图（API 30+）
 *   · getRootInActiveWindow → 节点树
 *
 * 启用一次即可（设置 → 无障碍 → AutoAgent）。
 */
public class AutomationService extends AccessibilityService {
    private static final String TAG = "AutoGoGo";
    private static volatile AutomationService instance;

    public static AutomationService get() { return instance; }

    @Override
    public void onServiceConnected() {
        instance = this;
        Log.i(TAG, "AutomationService connected");
    }

    @Override
    public void onAccessibilityEvent(AccessibilityEvent event) { /* 节点缓存失效留给上层 */ }

    @Override
    public void onInterrupt() { }

    @Override
    public void onDestroy() {
        instance = null;
        super.onDestroy();
    }

    /** 点击（返回是否受理）。 */
    public boolean tap(int x, int y) {
        if (Build.VERSION.SDK_INT < 24) return false;
        Path p = new Path();
        p.moveTo(x, y);
        GestureDescription.StrokeDescription stroke =
                new GestureDescription.StrokeDescription(p, 0, 40);
        GestureDescription d = new GestureDescription.Builder().addStroke(stroke).build();
        return dispatchGesture(d, null, null);
    }

    /** 滑动。 */
    public boolean swipe(int x1, int y1, int x2, int y2, int durMs) {
        if (Build.VERSION.SDK_INT < 24) return false;
        Path p = new Path();
        p.moveTo(x1, y1);
        p.lineTo(x2, y2);
        GestureDescription.StrokeDescription stroke =
                new GestureDescription.StrokeDescription(p, 0, Math.max(durMs, 50));
        GestureDescription d = new GestureDescription.Builder().addStroke(stroke).build();
        return dispatchGesture(d, null, null);
    }

    void dispatchDisplayGesture(org.json.JSONObject spec, java.util.function.Consumer<String> result) {
        try {
            int displayId = spec.getInt("displayId");
            if (displayId < 0 || (displayId > 0 && Build.VERSION.SDK_INT < 30)) {
                result.accept("invalid display");
                return;
            }
            android.hardware.display.DisplayManager manager = getSystemService(android.hardware.display.DisplayManager.class);
            android.view.Display display = manager.getDisplay(displayId);
            if (display == null || !display.isValid()) {
                result.accept("display unavailable");
                return;
            }
            android.graphics.Point size = new android.graphics.Point();
            display.getRealSize(size);
            GestureDescription.Builder builder = new GestureDescription.Builder();
            if (Build.VERSION.SDK_INT >= 30) builder.setDisplayId(displayId);
            org.json.JSONArray strokes = spec.getJSONArray("strokes");
            if (strokes.length() == 0 || strokes.length() > GestureDescription.getMaxStrokeCount())
                throw new IllegalArgumentException("invalid stroke count");
            for (int i = 0; i < strokes.length(); i++) {
                org.json.JSONObject stroke = strokes.getJSONObject(i);
                org.json.JSONArray points = stroke.getJSONArray("points");
                if (points.length() == 0 || points.length() > 256)
                    throw new IllegalArgumentException("invalid point count");
                Path path = new Path();
                for (int j = 0; j < points.length(); j++) {
                    org.json.JSONObject point = points.getJSONObject(j);
                    int x = point.getInt("x"), y = point.getInt("y");
                    if (x < 0 || y < 0 || x >= size.x || y >= size.y)
                        throw new IllegalArgumentException("point outside target display");
                    if (j == 0) path.moveTo(x, y); else path.lineTo(x, y);
                }
                builder.addStroke(new GestureDescription.StrokeDescription(path,
                        stroke.getLong("startMillis"), stroke.getLong("durationMillis")));
            }
            if (!dispatchGesture(builder.build(), new GestureResultCallback() {
                @Override public void onCompleted(GestureDescription gesture) { result.accept("completed"); }
                @Override public void onCancelled(GestureDescription gesture) { result.accept("cancelled"); }
            }, null)) result.accept("rejected");
        } catch (Exception e) {
            result.accept(e.getMessage() == null ? "gesture failed" : e.getMessage());
        }
    }

    /** 截图，返回 Bitmap（失败返回 null）。API 30+ 同步等待。 */
    public Bitmap screenshot() {
        if (Build.VERSION.SDK_INT < 30) return null;
        final CountDownLatch latch = new CountDownLatch(1);
        final AtomicReference<Bitmap> out = new AtomicReference<>(null);
        Executor ex = new Executor() {
            @Override public void execute(Runnable r) { r.run(); }
        };
        try {
            takeScreenshot(android.view.Display.DEFAULT_DISPLAY, ex,
                    new TakeScreenshotCallback() {
                        @Override public void onSuccess(ScreenshotResult result) {
                            out.set(Bitmap.wrapHardwareBuffer(result.getHardwareBuffer(), result.getColorSpace()));
                            // 硬件 Bitmap 不能直接 compress，复制成软件位图
                            if (out.get() != null) {
                                out.set(out.get().copy(Bitmap.Config.ARGB_8888, false));
                            }
                            latch.countDown();
                        }
                        @Override public void onFailure(int errorCode) {
                            Log.i(TAG, "takeScreenshot fail code=" + errorCode);
                            latch.countDown();
                        }
                    });
            latch.await(3, TimeUnit.SECONDS);
        } catch (Throwable e) {
            Log.i(TAG, "takeScreenshot exception: " + e);
            return null;
        }
        return out.get();
    }

    /** 当前窗口根节点（节点树入口）。 */
    public AccessibilityNodeInfo root() {
        try { return getRootInActiveWindow(); } catch (Throwable e) { return null; }
    }
}
