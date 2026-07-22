package com.autogov.utils;

import android.os.SystemClock;
import android.view.InputDevice;
import android.view.InputEvent;
import android.view.KeyEvent;
import android.view.MotionEvent;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * utils —— 设备端 Java 框架桥(对标 AutoGo shell.dex 的角色,但只做"Go 调不到的 Java 框架能力")。
 * 由 shell 身份的 agent 用 app_process 常驻拉起:
 *   app_process -Djava.class.path=/data/local/tmp/utils.dex / com.autogov.utils.Utils
 * agent 经其 stdin 逐行发命令,stdout 每条回一行 ok/err。协议(绝对像素,int):
 *   ping                          健康探测
 *   t <x> <y>                     点击
 *   d <fid> <x> <y>               手指按下(fid=0..9,支持多指)
 *   m <fid> <x> <y>               手指移动
 *   u <fid> <x> <y>               手指抬起
 *   s <x1> <y1> <x2> <y2> <dur>   滑动(单指)
 *   k <code> / kd <code> / ku <code>   按键 单击/按下/抬起
 *   (预留)ui.* 控件树(UiAutomation)/ clip.* 剪贴板 / text 中文输入 —— 后续实现
 *
 * 注入走隐藏 API InputManager.injectInputEvent(不吃 INJECT_EVENTS、不用无障碍、跨 ROM;= AutoGo 方案)。
 */
public final class Utils {

    private static final int MODE_ASYNC = 0; // INJECT_INPUT_EVENT_MODE_ASYNC
    private static Object imInstance;
    private static Method injectMethod;

    // 活动手指(保序:MotionEvent 的 pointerIndex 按此顺序)
    private static final List<Integer> ids = new ArrayList<>();
    private static final List<MotionEvent.PointerCoords> pts = new ArrayList<>();
    private static long downTime = 0;

    public static void main(String[] args) {
        try {
            initInjector();
        } catch (Throwable e) {
            System.out.println("err init " + e);
            System.out.flush();
            return;
        }
        System.out.println("ready");
        System.out.flush();
        try {
            BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
            String line;
            while ((line = in.readLine()) != null) {
                boolean ok;
                try { ok = handle(line.trim()); }
                catch (Throwable e) { ok = false; }
                System.out.println(ok ? "ok" : "err");
                System.out.flush();
            }
        } catch (Throwable ignored) {
        }
    }

    private static void initInjector() throws Exception {
        // 安卓14 起 getInstance 移到 InputManagerGlobal;先老后新。
        try {
            Class<?> im = Class.forName("android.hardware.input.InputManager");
            imInstance = im.getMethod("getInstance").invoke(null);
        } catch (Throwable e) {
            Class<?> g = Class.forName("android.hardware.input.InputManagerGlobal");
            imInstance = g.getMethod("getInstance").invoke(null);
        }
        injectMethod = imInstance.getClass().getMethod("injectInputEvent", InputEvent.class, int.class);
        injectMethod.setAccessible(true);
    }

    private static boolean handle(String line) {
        if (line.isEmpty()) return false;
        String[] p = line.split("\\s+");
        switch (p[0]) {
            case "ping": return true;
            case "t":  return tap(i(p[1]), i(p[2]));
            case "d":  return pointer(MotionEvent.ACTION_DOWN, i(p[1]), i(p[2]), i(p[3]));
            case "m":  return pointer(MotionEvent.ACTION_MOVE, i(p[1]), i(p[2]), i(p[3]));
            case "u":  return pointer(MotionEvent.ACTION_UP,   i(p[1]), i(p[2]), i(p[3]));
            case "s":  return swipe(i(p[1]), i(p[2]), i(p[3]), i(p[4]), i(p[5]));
            case "k":  return key(i(p[1]), true) & key(i(p[1]), false);
            case "kd": return key(i(p[1]), true);
            case "ku": return key(i(p[1]), false);
            // 预留:后续在此接 UiAutomation 控件树 / 剪贴板 / 中文输入
            default:   return false;
        }
    }

    private static int i(String s) { return (int) Float.parseFloat(s); }

    private static boolean key(int code, boolean down) {
        long now = SystemClock.uptimeMillis();
        KeyEvent ev = new KeyEvent(now, now, down ? KeyEvent.ACTION_DOWN : KeyEvent.ACTION_UP,
                code, 0, 0, 0, 0, 0, InputDevice.SOURCE_KEYBOARD);
        return inject(ev);
    }

    private static boolean tap(int x, int y) {
        boolean a = pointer(MotionEvent.ACTION_DOWN, 0, x, y);
        try { Thread.sleep(20); } catch (InterruptedException ignored) {}
        boolean b = pointer(MotionEvent.ACTION_UP, 0, x, y);
        return a && b;
    }

    private static boolean swipe(int x1, int y1, int x2, int y2, int dur) {
        if (dur < 20) dur = 20;
        int steps = Math.max(2, dur / 10);
        boolean ok = pointer(MotionEvent.ACTION_DOWN, 0, x1, y1);
        for (int s = 1; s <= steps; s++) {
            float t = (float) s / steps;
            ok &= pointer(MotionEvent.ACTION_MOVE, 0, (int) (x1 + (x2 - x1) * t), (int) (y1 + (y2 - y1) * t));
            try { Thread.sleep(dur / steps); } catch (InterruptedException ignored) {}
        }
        ok &= pointer(MotionEvent.ACTION_UP, 0, x2, y2);
        return ok;
    }

    /** 维护多指状态合成一个多指 MotionEvent。action=DOWN/MOVE/UP,自动转 POINTER_DOWN/UP。 */
    private static synchronized boolean pointer(int action, int fid, int x, int y) {
        long now = SystemClock.uptimeMillis();
        int idx = ids.indexOf(fid);
        if (action == MotionEvent.ACTION_DOWN) {
            if (idx < 0) {
                MotionEvent.PointerCoords c = new MotionEvent.PointerCoords();
                c.x = x; c.y = y; c.pressure = 1f; c.size = 1f;
                ids.add(fid); pts.add(c); idx = ids.size() - 1;
            } else { pts.get(idx).x = x; pts.get(idx).y = y; }
            if (ids.size() == 1) downTime = now;
            int a = (ids.size() == 1) ? MotionEvent.ACTION_DOWN
                    : MotionEvent.ACTION_POINTER_DOWN | (idx << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            return inject(build(a, now));
        } else if (action == MotionEvent.ACTION_MOVE) {
            if (idx < 0) return false;
            pts.get(idx).x = x; pts.get(idx).y = y;
            return inject(build(MotionEvent.ACTION_MOVE, now));
        } else {
            if (idx < 0) return false;
            pts.get(idx).x = x; pts.get(idx).y = y;
            int a = (ids.size() == 1) ? MotionEvent.ACTION_UP
                    : MotionEvent.ACTION_POINTER_UP | (idx << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            boolean ok = inject(build(a, now));
            ids.remove(idx); pts.remove(idx);
            return ok;
        }
    }

    private static MotionEvent build(int action, long now) {
        int n = ids.size();
        MotionEvent.PointerProperties[] props = new MotionEvent.PointerProperties[n];
        MotionEvent.PointerCoords[] cs = new MotionEvent.PointerCoords[n];
        for (int k = 0; k < n; k++) {
            MotionEvent.PointerProperties pp = new MotionEvent.PointerProperties();
            pp.id = ids.get(k);
            pp.toolType = MotionEvent.TOOL_TYPE_FINGER;
            props[k] = pp;
            cs[k] = pts.get(k);
        }
        return MotionEvent.obtain(downTime, now, action, n, props, cs,
                0, 0, 1f, 1f, 0, 0, InputDevice.SOURCE_TOUCHSCREEN, 0);
    }

    private static boolean inject(InputEvent ev) {
        try {
            Object r = injectMethod.invoke(imInstance, ev, MODE_ASYNC);
            return !(r instanceof Boolean) || (Boolean) r;
        } catch (Throwable e) {
            return false;
        } finally {
            if (ev instanceof MotionEvent) ((MotionEvent) ev).recycle();
        }
    }
}
