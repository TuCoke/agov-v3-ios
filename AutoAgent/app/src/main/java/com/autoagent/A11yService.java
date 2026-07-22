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

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;

/**
 * 无障碍服务:免 root 注入(dispatchGesture 点击/滑动/任意多点手势,不吃 INJECT_EVENTS)。
 *
 * 两个入口:
 *  1) 本地 TCP 桥(127.0.0.1:9099)—— 正式通路。agent(shell uid)连上来发一行手势指令,
 *     本服务(app uid)调 dispatchGesture 真正注入。用于 HyperOS 等 /dev/input + input 都被封的无 root 机。
 *     协议(一行一条,\n 结束):  "<durMs> <x1,y1> <x2,y2> ..."   例:
 *        "50 540,1200"            = 在 (540,1200) 点击(单点=tap)
 *        "300 100,200 900,200"    = 从 (100,200) 滑到 (900,200)
 *        "800 380,2100 720,2100 1050,2100 1050,2480" = 画锁屏图案(拐弯多点)
 *     坐标是绝对像素(agent 已按屏幕尺寸换算好)。回一行 "ok" / "err"。
 *  2) 广播(调试用):adb shell am broadcast -a com.autoagent.GESTURE --es path "x,y x,y" --ei dur 800
 *
 * root 下由 Shell.enableA11y 自动开启;无 root 但开了"USB安全设置"时可 adb settings put 开。
 */
public class A11yService extends AccessibilityService {
    public static volatile A11yService instance;
    static final String ACTION_GESTURE = "com.autoagent.GESTURE";
    static final int BRIDGE_PORT = 9099;
    private BroadcastReceiver rx;
    private volatile ServerSocket bridgeSock;
    private Thread bridgeThread;

    @Override
    public void onServiceConnected() {
        instance = this;
        Log.i("AutoAgent", "[a11y] 无障碍服务已连接(可 dispatchGesture / 读控件树)");
        // 广播入口(调试)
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
        // 本地 TCP 桥(正式通路)
        startBridge();
    }

    /** 起 127.0.0.1:9099 本地服务收 agent 的手势指令。 */
    private void startBridge() {
        if (bridgeThread != null) return;
        bridgeThread = new Thread(this::bridgeLoop, "a11y-bridge");
        bridgeThread.setDaemon(true);
        bridgeThread.start();
    }

    private void bridgeLoop() {
        while (instance == this) {
            try {
                ServerSocket ss = new ServerSocket();
                ss.setReuseAddress(true);
                ss.bind(new InetSocketAddress(InetAddress.getByName("127.0.0.1"), BRIDGE_PORT));
                bridgeSock = ss;
                Log.i("AutoAgent", "[a11y] 手势桥已监听 127.0.0.1:" + BRIDGE_PORT);
                while (instance == this) {
                    Socket s = ss.accept();
                    handleClient(s);   // 短连接:一次连接处理若干行后由对端关闭
                }
            } catch (Exception e) {
                Log.w("AutoAgent", "[a11y] 手势桥异常(2s 后重试): " + e.getMessage());
                closeBridge();
                try { Thread.sleep(2000); } catch (InterruptedException ie) { return; }
            }
        }
    }

    private void handleClient(Socket s) {
        try {
            s.setTcpNoDelay(true);
            BufferedReader in = new BufferedReader(new InputStreamReader(s.getInputStream(), StandardCharsets.UTF_8));
            OutputStream out = s.getOutputStream();
            String line;
            while ((line = in.readLine()) != null) {
                boolean ok = handleLine(line.trim());
                out.write((ok ? "ok\n" : "err\n").getBytes(StandardCharsets.UTF_8));
                out.flush();
            }
        } catch (Exception ignored) {
        } finally {
            try { s.close(); } catch (Exception ignored) {}
        }
    }

    /** 解析 "<dur> <x1,y1> <x2,y2> ..." 一行,提交 dispatchGesture。返回是否提交成功。 */
    private boolean handleLine(String line) {
        if (line.isEmpty()) return false;
        int sp = line.indexOf(' ');
        if (sp < 0) return false;
        int dur;
        try { dur = Integer.parseInt(line.substring(0, sp).trim()); }
        catch (NumberFormatException e) { return false; }
        String path = line.substring(sp + 1).trim();
        if (path.isEmpty()) return false;
        return doGesture(path, dur);
    }

    /** path: "x1,y1 x2,y2 ..." —— 按序连成一笔连续手势(单点=点击;多点=滑动/画图案)。 */
    boolean doGesture(String path, int durMs) {
        try {
            String[] pts = path.trim().split("\\s+");
            if (pts.length == 0) return false;
            Path p = new Path();
            boolean started = false;
            for (String pt : pts) {
                String[] xy = pt.split(",");
                if (xy.length < 2) continue;
                float x = Float.parseFloat(xy[0].trim());
                float y = Float.parseFloat(xy[1].trim());
                if (!started) { p.moveTo(x, y); started = true; } else p.lineTo(x, y);
            }
            if (!started) return false;
            if (pts.length == 1) p.lineTo(Float.parseFloat(pts[0].split(",")[0]) + 1f,
                                          Float.parseFloat(pts[0].split(",")[1]));  // 单点补一小段=有效 tap
            GestureDescription.StrokeDescription stroke =
                    new GestureDescription.StrokeDescription(p, 0, Math.max(1, durMs));
            GestureDescription gd = new GestureDescription.Builder().addStroke(stroke).build();
            boolean ok = dispatchGesture(gd, new GestureResultCallback() {
                @Override public void onCancelled(GestureDescription g) { Log.w("AutoAgent", "[a11y] 手势取消"); }
            }, null);
            return ok;
        } catch (Exception e) {
            Log.e("AutoAgent", "[a11y] doGesture 失败: " + e.getMessage());
            return false;
        }
    }

    private void closeBridge() {
        ServerSocket ss = bridgeSock;
        bridgeSock = null;
        if (ss != null) try { ss.close(); } catch (Exception ignored) {}
    }

    @Override public void onAccessibilityEvent(AccessibilityEvent e) { }

    @Override public void onInterrupt() { }

    @Override
    public boolean onUnbind(Intent intent) {
        try { if (rx != null) unregisterReceiver(rx); } catch (Exception ignored) {}
        instance = null;         // 让 bridgeLoop 退出
        closeBridge();
        if (bridgeThread != null) { bridgeThread.interrupt(); bridgeThread = null; }
        Log.i("AutoAgent", "[a11y] 无障碍服务断开");
        return super.onUnbind(intent);
    }
}
