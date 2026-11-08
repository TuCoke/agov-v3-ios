package com.autoagent.a11y;

import android.accessibilityservice.AccessibilityService;
import android.accessibilityservice.GestureDescription;
import android.graphics.Path;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.accessibility.AccessibilityNodeInfo;
import android.view.accessibility.AccessibilityWindowInfo;

import java.io.File;
import java.util.ArrayList;
import java.util.List;

/**
 * 远程操控通道（调试/运维用）：通过一个文本文件给无障碍服务下命令。
 *
 * 【为什么需要它】这台 MIUI 上 `adb shell input tap` 被系统拦掉了：
 *   SecurityException: Injecting input events requires the caller to have the INJECT_EVENTS permission
 * 也就是"拿到 shell 也点不动界面"。但无障碍服务点界面不需要 INJECT_EVENTS ——
 * 它是系统授权给无障碍的通道。于是我们用无障碍代劳：
 *
 *   电脑（adb 写文件） → cmd.txt → 无障碍服务执行 → res.txt（回结果）
 *
 * 命令：
 *   back                     返回键（无障碍的 GLOBAL_ACTION_BACK）
 *   click:文字               按文字找控件并点它
 *   tap:540,1600             在屏幕坐标点一下（dispatchGesture）
 *   dump                     把当前屏幕上的文字全部写进 res.txt
 *
 * 【只在配对/排障时用】文件放在本 App 的外部私有目录里，别的应用读不到写不了；
 * 没有命令文件时每 700ms 只做一次 stat，开销可以忽略。
 */
final class RemoteDrive {

    private static final String TAG = "AutoAgentDrive";
    private static final long POLL_MS = 700;

    private final AccessibilityService svc;
    private final Handler main = new Handler(Looper.getMainLooper());
    private File cmdFile;
    private File resFile;
    private String lastCmd = "";
    private boolean stopped;

    RemoteDrive(AccessibilityService svc) {
        this.svc = svc;
        // 【为什么用内部私有目录，而不是 getExternalFilesDir】
        // 外部目录 /sdcard/Android/data/<pkg>/files 归 shell:ext_data_rw 管，实测 App 读不了
        // （权限被拒），而内部目录可以用 `adb shell run-as <pkg>` 写，App 自己也能读写 ——
        // 两边都通，是这条通道唯一稳的位置。
        File dir = svc.getFilesDir();
        if (dir != null) {
            cmdFile = new File(dir, "cmd.txt");
            resFile = new File(dir, "res.txt");
        }
    }

    void start() {
        main.postDelayed(tick, POLL_MS);
    }

    void stop() {
        stopped = true;
        main.removeCallbacks(tick);
    }

    private final Runnable tick = new Runnable() {
        @Override
        public void run() {
            if (stopped) return;
            try { poll(); } catch (Throwable t) { Log.w(TAG, "执行命令失败", t); }
            main.postDelayed(this, POLL_MS);
        }
    };

    private void poll() {
        if (cmdFile == null || !cmdFile.exists()) return;
        String cmd = read(cmdFile).trim();
        if (cmd.isEmpty() || cmd.equals(lastCmd)) return;
        lastCmd = cmd;
        String result = exec(cmd);
        write(resFile, System.currentTimeMillis() + " " + cmd + " => " + result);
    }

    private String exec(String cmd) {
        if (cmd.equals("back")) {
            boolean ok = svc.performGlobalAction(AccessibilityService.GLOBAL_ACTION_BACK);
            return ok ? "ok" : "fail";
        }
        if (cmd.equals("home")) {
            boolean ok = svc.performGlobalAction(AccessibilityService.GLOBAL_ACTION_HOME);
            return ok ? "ok" : "fail";
        }
        if (cmd.equals("dump")) {
            List<String> texts = new ArrayList<String>();
            for (AccessibilityNodeInfo root : roots()) collect(root, texts);
            StringBuilder sb = new StringBuilder();
            for (String t : texts) {
                if (sb.length() > 0) sb.append(" | ");
                sb.append(t);
            }
            return sb.toString();
        }
        if (cmd.startsWith("click:")) {
            String want = cmd.substring(6).trim();
            AccessibilityNodeInfo n = find(want);
            if (n == null) return "未找到「" + want + "」";
            AccessibilityNodeInfo target = clickable(n);
            boolean ok = target != null && target.performAction(AccessibilityNodeInfo.ACTION_CLICK);
            return ok ? "ok" : "点了但没生效";
        }
        if (cmd.startsWith("tap:")) {
            String[] xy = cmd.substring(4).split(",");
            if (xy.length != 2) return "坐标格式应为 tap:x,y";
            float x, y;
            try {
                x = Float.parseFloat(xy[0].trim());
                y = Float.parseFloat(xy[1].trim());
            } catch (Exception e) {
                return "坐标不是数字";
            }
            return tap(x, y);
        }
        if (cmd.startsWith("swipe:")) {
            String[] p = cmd.substring(6).split(",");
            if (p.length != 4) return "坐标格式应为 swipe:x1,y1,x2,y2";
            float x1, y1, x2, y2;
            try {
                x1 = Float.parseFloat(p[0].trim());
                y1 = Float.parseFloat(p[1].trim());
                x2 = Float.parseFloat(p[2].trim());
                y2 = Float.parseFloat(p[3].trim());
            } catch (Exception e) {
                return "坐标不是数字";
            }
            Path path = new Path();
            path.moveTo(x1, y1);
            path.lineTo(x2, y2);
            GestureDescription.StrokeDescription stroke =
                    new GestureDescription.StrokeDescription(path, 0, 400);
            svc.dispatchGesture(new GestureDescription.Builder().addStroke(stroke).build(), null, null);
            return "已派发";
        }
        return "未知命令";
    }

    private String tap(float x, float y) {
        Path p = new Path();
        p.moveTo(x, y);
        GestureDescription.StrokeDescription stroke =
                new GestureDescription.StrokeDescription(p, 0, 60);
        GestureDescription gd = new GestureDescription.Builder().addStroke(stroke).build();
        svc.dispatchGesture(gd, null, null);
        return "已派发";
    }

    private List<AccessibilityNodeInfo> roots() {
        List<AccessibilityNodeInfo> out = new ArrayList<AccessibilityNodeInfo>();
        try {
            List<AccessibilityWindowInfo> ws = svc.getWindows();
            if (ws != null) {
                for (AccessibilityWindowInfo w : ws) {
                    AccessibilityNodeInfo r = w == null ? null : w.getRoot();
                    if (r != null) out.add(r);
                }
            }
        } catch (Throwable ignored) { }
        if (out.isEmpty()) {
            AccessibilityNodeInfo r = svc.getRootInActiveWindow();
            if (r != null) out.add(r);
        }
        return out;
    }

    private void collect(AccessibilityNodeInfo root, List<String> out) {
        java.util.ArrayDeque<AccessibilityNodeInfo> q = new java.util.ArrayDeque<AccessibilityNodeInfo>();
        q.add(root);
        int seen = 0;
        while (!q.isEmpty() && seen++ < 500) {
            AccessibilityNodeInfo n = q.poll();
            if (n == null) continue;
            CharSequence t = n.getText();
            if (t != null && t.length() > 0) out.add(t.toString());
            CharSequence d = n.getContentDescription();
            if (d != null && d.length() > 0) out.add(d.toString());
            for (int i = 0; i < n.getChildCount(); i++) {
                AccessibilityNodeInfo c = n.getChild(i);
                if (c != null) q.add(c);
            }
        }
    }

    private AccessibilityNodeInfo find(String text) {
        for (AccessibilityNodeInfo root : roots()) {
            AccessibilityNodeInfo n = findIn(root, text, 0);
            if (n != null) return n;
        }
        return null;
    }

    private AccessibilityNodeInfo findIn(AccessibilityNodeInfo n, String text, int depth) {
        if (n == null || depth > 40) return null;
        CharSequence t = n.getText();
        if (t != null && text.contentEquals(t)) return n;
        CharSequence d = n.getContentDescription();
        if (d != null && text.contentEquals(d)) return n;
        for (int i = 0; i < n.getChildCount(); i++) {
            AccessibilityNodeInfo r = findIn(n.getChild(i), text, depth + 1);
            if (r != null) return r;
        }
        return null;
    }

    /** 往上找第一个可点的祖先（很多文字项自己不可点，点击由父容器处理）。 */
    private AccessibilityNodeInfo clickable(AccessibilityNodeInfo n) {
        AccessibilityNodeInfo cur = n;
        for (int i = 0; i < 6 && cur != null; i++) {
            if (cur.isClickable()) return cur;
            cur = cur.getParent();
        }
        return n;
    }

    private String read(File f) {
        try {
            java.io.FileInputStream in = new java.io.FileInputStream(f);
            try {
                byte[] b = new byte[(int) Math.min(f.length(), 4096)];
                int n = in.read(b);
                return n <= 0 ? "" : new String(b, 0, n, "UTF-8");
            } finally {
                in.close();
            }
        } catch (Exception e) {
            return "";
        }
    }

    private void write(File f, String s) {
        try {
            java.io.FileOutputStream out = new java.io.FileOutputStream(f, false);
            try {
                out.write(s.getBytes("UTF-8"));
            } finally {
                out.close();
            }
        } catch (Exception e) {
            Log.w(TAG, "写结果失败", e);
        }
    }
}
