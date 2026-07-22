package com.autogov.utils;

import android.app.UiAutomation;
import android.graphics.Rect;
import android.os.Bundle;
import android.os.HandlerThread;
import android.os.SystemClock;
import android.util.Base64;
import android.view.InputDevice;
import android.view.InputEvent;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.accessibility.AccessibilityNodeInfo;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.lang.reflect.Constructor;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * utils —— 设备端 Java 框架桥(对标 AutoGo,只做 Go 调不到的 Java 框架能力)。
 * shell 身份的 agent 用 app_process 常驻拉起:
 *   app_process -Djava.class.path=/data/local/tmp/utils.dex / com.autogov.utils.Utils
 * agent 经 stdin 逐行发命令,stdout 每条回一行(ok / err / "ok &lt;base64&gt;")。协议:
 *   注入(injectInputEvent,绝对像素 int):
 *     ping | t x y | d fid x y | m fid x y | u fid x y | s x1 y1 x2 y2 dur | k/kd/ku code
 *   控件树(UiAutomation,毫秒级、可 performAction、不用无障碍服务):
 *     ui.dump                         -> ok &lt;base64(JSON 节点数组)&gt;
 *     ui.click &lt;by&gt; &lt;b64val&gt;          -> 找首个匹配控件 performAction(CLICK)
 *     ui.settext &lt;by&gt; &lt;b64val&gt; &lt;b64text&gt; -> 匹配控件 performAction(SET_TEXT)
 *     ui.global &lt;code&gt;                -> 全局键(1=back 2=home 3=recents 4=notifications)
 *     by = text|textContains|desc|id|class
 */
public final class Utils {

    private static final int MODE_ASYNC = 0;
    private static Object imInstance;
    private static Method injectMethod;

    private static UiAutomation ua; // 懒连接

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
                String resp;
                try { resp = handle(line.trim()); }
                catch (Throwable e) { resp = "err"; }
                System.out.println(resp);
                System.out.flush();
            }
        } catch (Throwable ignored) {
        }
    }

    // ---------- 命令分发 ----------
    private static String handle(String line) throws Exception {
        if (line.isEmpty()) return "err";
        String[] p = line.split("\\s+");
        switch (p[0]) {
            case "ping": return "ok";
            // 注入
            case "t":  return b(tap(i(p[1]), i(p[2])));
            case "d":  return b(pointer(MotionEvent.ACTION_DOWN, i(p[1]), i(p[2]), i(p[3])));
            case "m":  return b(pointer(MotionEvent.ACTION_MOVE, i(p[1]), i(p[2]), i(p[3])));
            case "u":  return b(pointer(MotionEvent.ACTION_UP,   i(p[1]), i(p[2]), i(p[3])));
            case "s":  return b(swipe(i(p[1]), i(p[2]), i(p[3]), i(p[4]), i(p[5])));
            case "k":  return b(key(i(p[1]), true) & key(i(p[1]), false));
            case "kd": return b(key(i(p[1]), true));
            case "ku": return b(key(i(p[1]), false));
            // 控件树
            case "ui.dump":    return uiDump();
            case "ui.click":   return b(uiAct(p[1], d64(p[2]), null));
            case "ui.settext": return b(uiAct(p[1], d64(p[2]), d64(p[3])));
            case "ui.input":   return b(uiInput(d64(p[1]))); // 往当前焦点输入框写(支持中文)
            case "ui.global":  return b(uiGlobal(i(p[1])));
            default: return "err";
        }
    }

    private static int i(String s) { return (int) Float.parseFloat(s); }
    private static String b(boolean ok) { return ok ? "ok" : "err"; }
    private static String d64(String s) { return new String(Base64.decode(s, Base64.NO_WRAP), StandardCharsets.UTF_8); }

    // ---------- 注入(injectInputEvent)----------
    private static void initInjector() throws Exception {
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

    private static final List<Integer> ids = new ArrayList<>();
    private static final List<MotionEvent.PointerCoords> ptsC = new ArrayList<>();
    private static long downTime = 0;

    private static boolean key(int code, boolean down) {
        long now = SystemClock.uptimeMillis();
        return inject(new KeyEvent(now, now, down ? KeyEvent.ACTION_DOWN : KeyEvent.ACTION_UP,
                code, 0, 0, 0, 0, 0, InputDevice.SOURCE_KEYBOARD));
    }
    private static boolean tap(int x, int y) {
        boolean a = pointer(MotionEvent.ACTION_DOWN, 0, x, y);
        try { Thread.sleep(20); } catch (InterruptedException ignored) {}
        return a & pointer(MotionEvent.ACTION_UP, 0, x, y);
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
        return ok & pointer(MotionEvent.ACTION_UP, 0, x2, y2);
    }
    private static synchronized boolean pointer(int action, int fid, int x, int y) {
        long now = SystemClock.uptimeMillis();
        int idx = ids.indexOf(fid);
        if (action == MotionEvent.ACTION_DOWN) {
            if (idx < 0) {
                MotionEvent.PointerCoords c = new MotionEvent.PointerCoords();
                c.x = x; c.y = y; c.pressure = 1f; c.size = 1f;
                ids.add(fid); ptsC.add(c); idx = ids.size() - 1;
            } else { ptsC.get(idx).x = x; ptsC.get(idx).y = y; }
            if (ids.size() == 1) downTime = now;
            int a = (ids.size() == 1) ? MotionEvent.ACTION_DOWN
                    : MotionEvent.ACTION_POINTER_DOWN | (idx << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            return inject(build(a, now));
        } else if (action == MotionEvent.ACTION_MOVE) {
            if (idx < 0) return false;
            ptsC.get(idx).x = x; ptsC.get(idx).y = y;
            return inject(build(MotionEvent.ACTION_MOVE, now));
        } else {
            if (idx < 0) return false;
            ptsC.get(idx).x = x; ptsC.get(idx).y = y;
            int a = (ids.size() == 1) ? MotionEvent.ACTION_UP
                    : MotionEvent.ACTION_POINTER_UP | (idx << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            boolean ok = inject(build(a, now));
            ids.remove(idx); ptsC.remove(idx);
            return ok;
        }
    }
    private static MotionEvent build(int action, long now) {
        int n = ids.size();
        MotionEvent.PointerProperties[] props = new MotionEvent.PointerProperties[n];
        MotionEvent.PointerCoords[] cs = new MotionEvent.PointerCoords[n];
        for (int k = 0; k < n; k++) {
            MotionEvent.PointerProperties pp = new MotionEvent.PointerProperties();
            pp.id = ids.get(k); pp.toolType = MotionEvent.TOOL_TYPE_FINGER;
            props[k] = pp; cs[k] = ptsC.get(k);
        }
        return MotionEvent.obtain(downTime, now, action, n, props, cs,
                0, 0, 1f, 1f, 0, 0, InputDevice.SOURCE_TOUCHSCREEN, 0);
    }
    private static boolean inject(InputEvent ev) {
        try {
            Object r = injectMethod.invoke(imInstance, ev, MODE_ASYNC);
            return !(r instanceof Boolean) || (Boolean) r;
        } catch (Throwable e) { return false; }
        finally { if (ev instanceof MotionEvent) ((MotionEvent) ev).recycle(); }
    }

    // ---------- 控件树(UiAutomation)----------
    /** 懒建 UiAutomation 连接(需 shell/system 身份;= AutoGo/uiautomator 方案,不用无障碍服务)。 */
    private static synchronized UiAutomation ua() {
        if (ua != null) return ua;
        try {
            HandlerThread ht = new HandlerThread("ua");
            ht.setDaemon(true); // 别让它吊住 JVM:常驻时靠 main 的 readLine 循环存活,退出时能干净退
            ht.start();
            Class<?> iconn = Class.forName("android.app.IUiAutomationConnection");
            Object conn = Class.forName("android.app.UiAutomationConnection").getDeclaredConstructor().newInstance();
            Constructor<UiAutomation> ctor = UiAutomation.class.getDeclaredConstructor(android.os.Looper.class, iconn);
            ctor.setAccessible(true);
            UiAutomation u = ctor.newInstance(ht.getLooper(), conn);
            // connect():老版本无参;个别版本 connect(int flags)
            try { UiAutomation.class.getMethod("connect").invoke(u); }
            catch (NoSuchMethodException e) { UiAutomation.class.getMethod("connect", int.class).invoke(u, 0); }
            ua = u;
            return ua;
        } catch (Throwable e) {
            return null;
        }
    }

    private static String uiDump() {
        UiAutomation u = ua();
        if (u == null) return "err";
        try { u.waitForIdle(400, 3000); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = u.getRootInActiveWindow();
        if (root == null) return "err";
        StringBuilder sb = new StringBuilder("[");
        int[] cnt = {0};
        walk(root, sb, cnt);
        sb.append("]");
        return "ok " + Base64.encodeToString(sb.toString().getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
    }

    private static void walk(AccessibilityNodeInfo n, StringBuilder sb, int[] cnt) {
        if (n == null) return;
        Rect r = new Rect();
        n.getBoundsInScreen(r);
        if (cnt[0]++ > 0) sb.append(',');
        sb.append('{')
          .append("\"text\":\"").append(esc(n.getText())).append("\",")
          .append("\"desc\":\"").append(esc(n.getContentDescription())).append("\",")
          .append("\"id\":\"").append(esc(n.getViewIdResourceName())).append("\",")
          .append("\"class\":\"").append(esc(n.getClassName())).append("\",")
          .append("\"pkg\":\"").append(esc(n.getPackageName())).append("\",")
          .append("\"clickable\":").append(n.isClickable()).append(',')
          .append("\"x1\":").append(r.left).append(',').append("\"y1\":").append(r.top).append(',')
          .append("\"x2\":").append(r.right).append(',').append("\"y2\":").append(r.bottom)
          .append('}');
        for (int k = 0; k < n.getChildCount(); k++) walk(n.getChild(k), sb, cnt);
    }

    private static String esc(CharSequence cs) {
        if (cs == null) return "";
        StringBuilder o = new StringBuilder();
        for (int k = 0; k < cs.length(); k++) {
            char c = cs.charAt(k);
            switch (c) {
                case '"': o.append("\\\""); break;
                case '\\': o.append("\\\\"); break;
                case '\n': o.append("\\n"); break;
                case '\r': o.append("\\r"); break;
                case '\t': o.append("\\t"); break;
                default: if (c >= 0x20) o.append(c);
            }
        }
        return o.toString();
    }

    /** 找首个匹配控件,performAction。text!=null 走 SET_TEXT,否则 CLICK。 */
    private static boolean uiAct(String by, String val, String text) {
        UiAutomation u = ua();
        if (u == null) return false;
        try { u.waitForIdle(400, 3000); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = u.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo hit = find(root, by, val);
        if (hit == null) return false;
        if (text != null) {
            Bundle args = new Bundle();
            args.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, text);
            return hit.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args);
        }
        // 自身不可点则找可点祖先
        AccessibilityNodeInfo t = hit;
        while (t != null && !t.isClickable()) t = t.getParent();
        AccessibilityNodeInfo target = (t != null) ? t : hit;
        return target.performAction(AccessibilityNodeInfo.ACTION_CLICK);
    }

    private static AccessibilityNodeInfo find(AccessibilityNodeInfo n, String by, String val) {
        if (n == null) return null;
        if (match(n, by, val)) return n;
        for (int k = 0; k < n.getChildCount(); k++) {
            AccessibilityNodeInfo r = find(n.getChild(k), by, val);
            if (r != null) return r;
        }
        return null;
    }

    private static boolean match(AccessibilityNodeInfo n, String by, String val) {
        String t = s(n.getText()), d = s(n.getContentDescription()), id = s(n.getViewIdResourceName()), cl = s(n.getClassName());
        switch (by) {
            case "text": return t.equals(val);
            case "textContains": return t.contains(val);
            case "desc": return d.equals(val);
            case "id": return id.equals(val) || id.endsWith("/" + val);
            case "class": return cl.contains(val);
            default: return t.equals(val);
        }
    }
    private static String s(CharSequence c) { return c == null ? "" : c.toString(); }

    /** 往当前输入焦点控件写文本(支持中文/任意字符,走 ACTION_SET_TEXT,不依赖 IME/剪贴板)。 */
    private static boolean uiInput(String text) {
        UiAutomation u = ua();
        if (u == null) return false;
        try { u.waitForIdle(300, 2000); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = u.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo focus = root.findFocus(AccessibilityNodeInfo.FOCUS_INPUT);
        if (focus == null) return false;
        Bundle args = new Bundle();
        args.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, text);
        return focus.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args);
    }

    private static boolean uiGlobal(int code) {
        UiAutomation u = ua();
        return u != null && u.performGlobalAction(code);
    }
}
