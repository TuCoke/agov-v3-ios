package com.autogov.utils;

import android.annotation.TargetApi;
import android.app.KeyguardManager;
import android.app.UiAutomation;
import android.content.AttributionSource;
import android.content.Context;
import android.content.ContextWrapper;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.Point;
import android.graphics.Rect;
import android.media.AudioManager;
import android.net.LocalServerSocket;
import android.net.LocalSocket;
import android.net.wifi.WifiManager;
import android.os.Build;
import android.os.Bundle;
import android.os.HandlerThread;
import android.os.PowerManager;
import android.os.Process;
import android.os.SystemClock;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.os.VibratorManager;
import android.util.Base64;
import android.view.InputDevice;
import android.view.InputEvent;
import android.view.KeyEvent;
import android.view.Display;
import android.view.MotionEvent;
import android.view.WindowManager;
import android.view.accessibility.AccessibilityNodeInfo;

import java.io.BufferedInputStream;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.io.BufferedOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * utils —— 设备端 Java 框架桥(对标 AutoGo,只做 Go 调不到的 Java 框架能力)。
 * shell 身份的 agent 用 app_process 拉起:
 *   app_process -Djava.class.path=/data/local/tmp/autogov2/utils.dex / com.autogov.utils.Utils
 * 本进程 LocalServerSocket("autogov-bridge") 监听 Unix 抽象 socket,agent 连上后【帧化一问一答】:
 *   请求/回执均 [4 字节大端长度][UTF-8 body](对标 AutoGo @ags.socket + 长度前缀,无 base64、无行长上限)。
 *   body 文本 = ok / err / "ok &lt;payload&gt;"。命令协议:
 *   注入(injectInputEvent,绝对像素 int):
 *     ping | t x y | d fid x y | m fid x y | u fid x y | s x1 y1 x2 y2 dur | k/kd/ku code
 *   控件树(UiAutomation,毫秒级、可 performAction、不用无障碍服务):
 *     ui.dump                         -> ok &lt;JSON 节点数组(原始,分帧传输)&gt;
 *     ui.click &lt;by&gt; &lt;b64val&gt;          -> 找首个匹配控件 performAction(CLICK)
 *     ui.settext &lt;by&gt; &lt;b64val&gt; &lt;b64text&gt; -> 匹配控件 performAction(SET_TEXT)
 *     ui.scroll &lt;by|-&gt; &lt;b64val&gt; &lt;dir&gt; -> 滚动可滚动容器(dir:0=向前/下翻 1=向后/上翻)
 *     ui.global &lt;code&gt;                -> 全局键(1=back 2=home 3=recents 4=notifications)
 *     by = text|textContains|textStartsWith|textMatches|desc|descContains|id|idContains|class
 *   设备(scrcpy 式:造系统 Context 伪装 com.android.shell,走框架 API,跨 ROM):
 *     dev.volget &lt;stream&gt;             -> ok &lt;当前&gt; &lt;最大&gt;(stream:3媒体5通知4闹钟2铃声)
 *     dev.volset &lt;stream&gt; &lt;v&gt;         -> 设音量(MIUI 也能,不像 shell 被拦)
 *     dev.vibrate &lt;ms&gt;                -> 震动
 *     dev.screen                      -> ok true/false(屏幕是否亮)
 */
public final class Utils {

    private static final int MODE_ASYNC = 0;
    private static Object imInstance;
    private static Method injectMethod;

    // 触摸设备指纹:让注入事件冒充【真触摸屏】而非虚拟来源(闲鱼等风控读 deviceId/pressure/size 判人机)。
    //   touchDeviceId  真触摸屏的 InputDevice id;找不到退回 0(= 旧行为:虚拟来源)。
    //   hasPressureAxis/hasSizeAxis  该屏是否上报压力/尺寸轴 —— 仅在上报时才逐帧仿真,
    //     否则保持恒定(无压感屏上真手指本来也恒定,乱加方差反而是新破绽)。
    private static int touchDeviceId = 0;
    private static boolean hasPressureAxis = false, hasSizeAxis = false;
    private static float pressureMin = 0f, pressureMax = 1f, sizeMin = 0f, sizeMax = 1f;
    private static final java.util.Random rng = new java.util.Random();

    private static UiAutomation ua; // 懒连接
    // 节点句柄缓存（对标 AutoGo 2.x 的 uiacc）：find 一次拿句柄，之后按句柄 performAction，
    // 不再每次全量 walk；窗口状态/内容/滚动变化时整体失效。
    private static final java.util.LinkedHashMap<Long, AccessibilityNodeInfo> nodeCache =
            new java.util.LinkedHashMap<Long, AccessibilityNodeInfo>(256, 0.75f, false) {
                @Override
                protected boolean removeEldestEntry(java.util.Map.Entry<Long, AccessibilityNodeInfo> e) {
                    return size() > 512;
                }
            };
    private static long nextNodeHandle = 0;
    // 1px 悬浮窗保活（对标 AutoGo 的 autoRefresh.js）
    private static android.view.View kaView;
    private static android.view.WindowManager kaWm;
    private static boolean kaSmall;
    private static String kaErr = "";
    // ---- Rhino JS 引擎（对标 AutoGo：SDK 逻辑可用 JS 热更）----
    private static org.mozilla.javascript.Context jsCx;
    private static long nextJsScope;
    private static final java.util.Map<String, org.mozilla.javascript.Scriptable> jsScopes = new java.util.HashMap<>();
    private static String jsErr = "";
    private static HandlerThread uaThread; // 连接失效/重建时必须退出旧处理线程。
    private static String uaErr = ""; // ua() 失败原因(随错误回执带出,见 ua())

    // 桥用 Unix 抽象 socket 与 agent 通信(对标 AutoGo @ags.socket,取代原 stdin/stdout 管道):
    // Java 侧 LocalServerSocket("autogov-bridge") 监听,agent DialUnix("@autogov-bridge") 连。
    // 只服务 agent 这一个客户端;它断开(read 得 EOF)即整进程退出,保证「桥随 agent 生死」,
    // 防止 UiAutomation 的非守护 binder 线程把本进程吊成孤儿、占死 UiAutomation 连接。
    private static boolean sdkProcess;
    private static final class JsDeadline extends RuntimeException {}
    private static final org.mozilla.javascript.ContextFactory sdkJsFactory =
            new org.mozilla.javascript.ContextFactory() {
                @Override protected void observeInstructionCount(org.mozilla.javascript.Context cx, int count) {
                    Long deadline = (Long) cx.getThreadLocal(this);
                    if (deadline != null && System.nanoTime() - deadline >= 0) throw new JsDeadline();
                }
            };

    static void reportRuntimeFailure(Throwable error) {
        String message = error.getMessage();
        if (error instanceof UnsatisfiedLinkError && message != null
                && (message.contains("com.vivo.framework.vperf.VPerformance")
                || message.contains("com.vivo.sars.VivoDisplayFrozenChecker")
                || message.contains("native_perf_lock") || message.contains("com.oplus.")
                || message.contains("com.xiaomi."))) {
            // Preserve the fatal reason even when the vendor stack itself adds no information.
            System.err.println(error);
            return;
        }
        error.printStackTrace(System.err);
    }

    public static void main(String[] args) {
        sdkProcess = args.length > 0 && ("sdk-v2".equals(args[0]) || "sdk-jni".equals(args[0]));
        try {
            initInjector();
        } catch (Throwable e) {
            // 注入器起不来（典型：MIUI 缺 com.miui.autoui stub）也要把 socket 起起来：
            // 否则客户端可能连到上一轮残留的进程，表现为"连上但永远不回帧"。
            System.err.println("agov-sdk-bridge-v2: injector unavailable: " + e);
            injectMethod = null;
        }
        if (args.length == 2 && args[0].equals("sdk-jni")) {
            try {
                ctx();
                System.load(args[1]);
                new Thread(() -> {
                    try {
                        sdkRun(new java.io.File(new java.io.File(args[1]).getParentFile(), "resources").getPath());
                        System.exit(0);
                    } catch (Throwable e) {
                        reportRuntimeFailure(e);
                        System.exit(1);
                    }
                }, "agov-script").start();
                android.os.Looper.loop();
            } catch (Throwable e) {
                reportRuntimeFailure(e);
                System.exit(1);
            }
            return;
        }
        boolean privateBridge = args.length == 3 && args[0].equals("sdk-v2");
        if (privateBridge && !args[1].matches("agov-sdk-[0-9]+")) {
            System.exit(1);
            return;
        }
        boolean scriptMode = privateBridge || (args.length == 1 && args[0].equals("sdk-v2"));
        LocalServerSocket server;
        try {
            server = new LocalServerSocket(privateBridge ? args[1] : (scriptMode ? "agov-sdk-bridge-v2" : "autogov-bridge"));
        } catch (Throwable e) {
            return;
        }
        try {
            // 三条桥接通道各自串行：慢查询与媒体生命周期不占输入锁。
            if (!privateBridge) {
                startAuxiliary(scriptMode ? "agov-sdk-input-v2" : "autogov-input", true);
                startAuxiliary(scriptMode ? "agov-sdk-media-v2" : "autogov-media-control", false);
            }
            int owner = privateBridge ? Integer.parseInt(args[2]) : 0;
            try (LocalSocket client = server.accept()) {
                if (owner > 0 && client.getPeerCredentials().getPid() != owner)
                    throw new IOException("bridge peer pid mismatch");
                serve(client, 0, privateBridge);
            }
        } catch (Throwable ignored) {
        } finally {
            try { server.close(); } catch (IOException ignored) {}
            if (privateBridge) {
                java.io.File dex = new java.io.File("/data/local/tmp/" + args[1], "utils.dex");
                dex.delete();
                dex.getParentFile().delete();
            }
        }
        System.exit(0);
    }

    public static void prepareScriptRuntime() {
        sdkProcess = true;
        try { initInjector(); }
        catch (Exception | LinkageError failure) {
            injectMethod = null;
            System.err.println("agov: input service unavailable: " + failure);
        }
        ctx();
    }

    private static native void sdkRun(String resources);
    private static final VirtualScreens jniScreens = new VirtualScreens();

    public static boolean prepareNativeFrame(int id) {
        if (!NativeFrames.available()) return false;
        if (id == 0) return NativeFrames.prepareMain();
        return jniScreens.enableNative(id);
    }

    private static byte[] sdkExchange(byte[] request) {
        try {
            String req = new String(request, StandardCharsets.UTF_8).trim();
            if (req.equals("cap.grab")) {
                byte[] frame = sdkCapture();
                if (frame != null) return frame;
                return "err capture_unavailable".getBytes(StandardCharsets.UTF_8);
            }
            if (req.startsWith("vdisplay.grab ")) {
                byte[] frame = jniScreens.get(Integer.parseInt(req.substring("vdisplay.grab ".length()))).latestFrame();
                return frame != null ? frame : "err capture_unavailable".getBytes(StandardCharsets.UTF_8);
            }
            String response = req.startsWith("plugin ") ? ScriptPlugin.exchange(req.substring(7)) : req.startsWith("vdisplay.") ? virtualCommand(jniScreens, req) : handle(req);
            byte[] bytes = response.getBytes(StandardCharsets.UTF_8);
            return bytes.length <= 32 * 1024 * 1024 ? bytes : "err response_too_large".getBytes(StandardCharsets.UTF_8);
        } catch (Exception e) {
            return ("err " + e.getClass().getSimpleName()).getBytes(StandardCharsets.UTF_8);
        }
    }

    private static boolean inputCommand(String req) {
        String cmd = req.split(" ", 2)[0];
        return cmd.equals("t") || cmd.equals("d") || cmd.equals("m") || cmd.equals("u")
                || cmd.equals("s") || cmd.equals("k") || cmd.equals("kd") || cmd.equals("ku")
                || cmd.equals("inj.diag");
    }

    private static void startAuxiliary(String name, boolean input) throws IOException {
        final LocalServerSocket listener = new LocalServerSocket(name);
        Thread worker = new Thread(() -> {
            while (true) {
                try (LocalSocket socket = listener.accept()) {
                    serve(socket, input ? 1 : 2);
                } catch (IOException e) {
                    // 辅助客户端断开只重新等待，不终止主桥与其他通道。
                    // accept 若持续失败可能立即返回，必须退避，不能空转占满 CPU。
                    try { Thread.sleep(100); }
                    catch (InterruptedException interrupted) {
                        Thread.currentThread().interrupt();
                        return;
                    }
                }
            }
        }, name);
        worker.setDaemon(true);
        worker.start();
    }

    /** 一问一答:读 [4 字节大端长度][UTF-8 body] 请求 → handle → 写同格式回执。
     * agent 断开时 readInt 抛 EOF → 上抛 → main 退出。协议对标 AutoGo(长度前缀,无 base64、无行长上限)。 */
    private static void serve(LocalSocket client, int lane) throws IOException {
        serve(client, lane, false);
    }

    private static void serve(LocalSocket client, int lane, boolean identified) throws IOException {
        // 抽象 socket 名可被枚举，不能只靠名字当访问控制。
        if (client.getPeerCredentials().getUid() != android.os.Process.myUid()) {
            throw new IOException("bridge peer uid mismatch");
        }
        DataInputStream in = new DataInputStream(new BufferedInputStream(client.getInputStream()));
        DataOutputStream out = new DataOutputStream(new BufferedOutputStream(client.getOutputStream()));
        boolean shareFrames = identified && android.os.Build.VERSION.SDK_INT >= 27
                && !Boolean.getBoolean("agov.sdk.inlineFrames");
        java.util.Set<String> touchPorts = new java.util.HashSet<>();
        try (VirtualScreens screens = new VirtualScreens()) {
            while (true) {
                int len = in.readInt();
                if (len < 0 || len > 32 * 1024 * 1024) throw new IOException("bad frame len " + len);
                int id = 0;
                if (identified) {
                    if (len < 4) throw new IOException("missing request ID");
                    id = in.readInt();
                    if (id == 0) throw new IOException("invalid request ID");
                    len -= 4;
                }
                byte[] body = new byte[len];
                in.readFully(body);
                String req = new String(body, StandardCharsets.UTF_8).trim();
                if ((lane == 1 && !inputCommand(req)) || (lane == 2 && !req.startsWith("vid."))) {
                    byte[] denied = "err wrong_channel".getBytes(StandardCharsets.UTF_8);
                    writeReply(out, id, denied);
                    continue;
                }
                // cap.grab 特判:回执体是二进制帧 [4:w LE][4:h LE][w*h*4 RGBA],不走文本路径。
                // 供 Go 侧找图找色进程内取帧(避开 screencap 起进程 ~150ms)。失败回 "err"。
                if (req.equals("cap.grab") || req.startsWith("vdisplay.grab ")) {
                    byte[] frame;
                    try {
                        frame = req.equals("cap.grab") ? (sdkProcess ? sdkCapture() : capGrab())
                                : screens.get(Integer.parseInt(req.substring("vdisplay.grab ".length()))).latestFrame();
                    } catch (Throwable e) { frame = null; }
                    if (frame == null) frame = "err".getBytes(StandardCharsets.UTF_8);
                    if (shareFrames && frame.length >= 64 * 1024
                            && writeSharedFrame(client, out, id, frame)) continue;
                    writeReply(out, id, frame);
                    continue;
                }
                String resp;
                try {
                    resp = req.startsWith("vdisplay.") ? virtualCommand(screens, req) : handle(req);
                }
                catch (Throwable e) { resp = "err"; }
                if (req.startsWith("touch.bind ") && resp.equals("ok")) {
                    String[] binding = req.split(" ", -1);
                    if (binding.length == 4) {
                        String port = d64(binding[1]);
                        if (binding[3].equals("1")) touchPorts.add(port);
                        else touchPorts.remove(port);
                    }
                }
                byte[] rb = resp.getBytes(StandardCharsets.UTF_8);
                writeReply(out, id, rb);
            }
        } finally {
            // Remove associations even when the Go script is killed rather than
            // calling Destroy. Kernel file closure destroys the uinput devices.
            for (String port : touchPorts)
                com.autogo.server.Touch.TouchDisplayBridge.binding(port, "", false);
        }
    }

    @TargetApi(27)
    private static boolean writeSharedFrame(LocalSocket client, DataOutputStream out, int id, byte[] frame)
            throws IOException {
        android.os.ParcelFileDescriptor descriptor;
        // Finish publishing before passing the descriptor. Fall back to inline
        // frames on Android builds that block descriptor duplication.
        try (android.os.SharedMemory shared = android.os.SharedMemory.create("agov-frame", frame.length)) {
            ByteBuffer mapped = shared.mapReadWrite();
            try { mapped.put(frame); } finally { android.os.SharedMemory.unmap(mapped); }
            if (!shared.setProtect(android.system.OsConstants.PROT_READ)) return false;
            android.os.Parcel parcel = android.os.Parcel.obtain();
            try {
                shared.writeToParcel(parcel, 0);
                parcel.setDataPosition(0);
                descriptor = parcel.readFileDescriptor();
            } finally { parcel.recycle(); }
        } catch (Exception | LinkageError e) {
            return false;
        }
        if (descriptor == null) return false;
        try (android.os.ParcelFileDescriptor owned = descriptor) {
            out.flush();
            client.setFileDescriptorsForSend(new java.io.FileDescriptor[] {owned.getFileDescriptor()});
            try {
                out.writeInt(-1);
                out.writeInt(id);
                out.writeInt(frame.length);
                out.flush();
            } finally { client.setFileDescriptorsForSend(null); }
        }
        return true;
    }

    private static void writeReply(DataOutputStream out, int id, byte[] payload) throws IOException {
        int prefix = id == 0 ? 0 : 4;
        if (payload.length > 32 * 1024 * 1024 - prefix)
            payload = "err response_too_large".getBytes(StandardCharsets.UTF_8);
        out.writeInt(prefix + payload.length);
        if (id != 0) out.writeInt(id);
        out.write(payload);
        out.flush();
    }

    private static String displayInfo(android.view.Display display) {
        if (display == null || !display.isValid()) return "err display unavailable";
        android.util.DisplayMetrics m = new android.util.DisplayMetrics();
        display.getRealMetrics(m);
        return "ok " + m.widthPixels + " " + m.heightPixels + " " + m.densityDpi + " " + display.getRotation();
    }

    private static String virtualCommand(VirtualScreens screens, String request) {
        String[] args = request.split(" ");
        try {
            if (request.equals("vdisplay.list") || request.equals("vdisplay.info")) {
                android.hardware.display.DisplayManager manager = (android.hardware.display.DisplayManager)ctx().getSystemService(Context.DISPLAY_SERVICE);
                org.json.JSONArray ids = new org.json.JSONArray();
                for (android.view.Display item : manager.getDisplays()) {
                    if (item.getDisplayId() <= 0 || !"AGOV Virtual Display".equals(item.getName())) continue;
                    int id = item.getDisplayId();
                    if (args[0].equals("vdisplay.info")) {
                        String top = com.autogo.GoJni.getTopPackageOnDisplay(id);
                        ids.put(new org.json.JSONObject().put("DisplayId", id).put("TopPackage", top == null ? "" : top));
                    } else ids.put(id);
                }
                return "ok " + ids;
            }
            if (args[0].equals("vdisplay.create"))
                return screens.create(ctx(), Integer.parseInt(args[1]), Integer.parseInt(args[2]), Integer.parseInt(args[3]));
            int handle = Integer.parseInt(args[1]);
            if (args[0].equals("vdisplay.destroy")) {
                screens.destroy(handle);
                return "ok";
            }
            VirtualScreens.Screen screen = screens.get(handle);
            int display = screen.id();
            switch (args[0]) {
                case "vdisplay.info": return displayInfo(screen.display.getDisplay());
                case "vdisplay.launch":
                    String taskFlags = Integer.toHexString(android.content.Intent.FLAG_ACTIVITY_NEW_TASK);
                    String target = args[2];
                    if (!target.matches("[a-zA-Z0-9_.]+(/[a-zA-Z0-9_.$]+)?"))
                        return "err invalid app package or component";
                    return virtualShell("/system/bin/am", "start", "-W", "--display", String.valueOf(display),
                            "-f", "0x" + taskFlags, "-a", "android.intent.action.MAIN",
                            "-c", "android.intent.category.LAUNCHER", target.contains("/") ? "-n" : "-p", target);
                case "vdisplay.touch":
                    return virtualTouch(screen, args[2], Integer.parseInt(args[3]), Integer.parseInt(args[4]), args.length > 5 ? Integer.parseInt(args[5]) : 0);
                case "vdisplay.key":
                    return virtualKey(screen, args[2], Integer.parseInt(args[3]));
                case "vdisplay.tap":
                case "vdisplay.swipe":
                case "vdisplay.swipe2": {
                    boolean tap = args[0].equals("vdisplay.tap");
                    int x = Integer.parseInt(args[2]), y = Integer.parseInt(args[3]);
                    int endX = tap ? x : Integer.parseInt(args[4]);
                    int endY = tap ? y : Integer.parseInt(args[5]);
                    int duration = tap ? 0 : Integer.parseInt(args[6]);
                    if (screen.touchDownTime != 0) return "err pointer already down";
                    Rect bounds = new Rect(0, 0, screen.reader.getWidth(), screen.reader.getHeight());
                    if (!bounds.contains(x, y) || !bounds.contains(endX, endY))
                        return "err coordinates outside the virtual display";
                    if (!tap && (duration < 1 || duration > 2000))
                        return "err swipe duration must be 1 to 2000 milliseconds";
                    return virtualGesture(display, x, y, endX, endY, duration, args[0].equals("vdisplay.swipe2"));
                }
                case "vdisplay.nodeaction":
                case "vdisplay.nodeclick":
                    return virtualNodeAction(display, new org.json.JSONArray(d64(args[2])));
                case "vdisplay.nodes":
                    return virtualNodes(display);
                default:
                    return "err unknown virtual display command";
            }
        } catch (Exception e) {
            Throwable cause = e.getCause() == null ? e : e.getCause();
            return "err " + cause;
        }
    }

    private static String virtualKey(VirtualScreens.Screen screen, String phase, int code) throws Exception {
        if (injectMethod == null || screen.id() <= 0 || code <= 0) return "err invalid display key";
        Long active = screen.keyDownTimes.get(code);
        if (!phase.equals("k") && !phase.equals("kd") && !phase.equals("ku")) return "err invalid key phase";
        if (phase.equals("ku") != (active != null)) return "err invalid key sequence";
        long downTime = active == null ? SystemClock.uptimeMillis() : active;
        if (!phase.equals("ku")) {
            try {
                if (!injectVirtualKey(screen.id(), code, KeyEvent.ACTION_DOWN, downTime)) return "err key down rejected";
            } catch (java.lang.reflect.InvocationTargetException denied) {
                if (phase.equals("k") && authorizedSecondaryInput(denied))
                    return virtualShell("su", "-c", "/system/bin/input -d " + screen.id() + " keyevent " + code);
                throw denied;
            }
            screen.keyDownTimes.put(code, downTime);
        }
        if (!phase.equals("kd")) {
            if (!injectVirtualKey(screen.id(), code, KeyEvent.ACTION_UP, downTime)) return "err key up rejected";
            screen.keyDownTimes.remove(code);
        }
        return "ok";
    }

    private static boolean injectVirtualKey(int displayId, int code, int action, long downTime) throws Exception {
        KeyEvent event = new KeyEvent(downTime, SystemClock.uptimeMillis(), action,
                code, 0, 0, -1, 0, 0, InputDevice.SOURCE_KEYBOARD);
        KeyEvent.class.getMethod("setDisplayId", int.class).invoke(event, displayId);
        return (Integer) KeyEvent.class.getMethod("getDisplayId").invoke(event) == displayId
                && Boolean.TRUE.equals(injectMethod.invoke(imInstance, event, 1));
    }

    private static float bezierProgress(float t) {
        return t * t * (3 - 2 * t);
    }

    private static String virtualTouch(VirtualScreens.Screen screen, String phase, int x, int y, int finger) throws Exception {
        synchronized (screen) {
            if (injectMethod == null || screen.id() <= 0) return "err display input unavailable";
            if (finger < 0 || finger > 9 || x < 0 || y < 0 ||
                    x >= screen.reader.getWidth() || y >= screen.reader.getHeight()) return "err invalid pointer";
            boolean down = phase.equals("d"), up = phase.equals("u"), cancel = phase.equals("c");
            if (!down && !up && !cancel && !phase.equals("m")) return "err invalid touch phase";
            android.util.SparseArray<android.graphics.Point> points = screen.fingers.clone();
            if (down == (points.indexOfKey(finger) >= 0)) return "err invalid pointer sequence";
            points.put(finger, new android.graphics.Point(x,y));
            int count = points.size(), index = points.indexOfKey(finger);
            int action = MotionEvent.ACTION_MOVE;
            if (cancel) action = MotionEvent.ACTION_CANCEL;
            if (down) action = count == 1 ? MotionEvent.ACTION_DOWN : MotionEvent.ACTION_POINTER_DOWN | (index << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            if (up) action = count == 1 ? MotionEvent.ACTION_UP : MotionEvent.ACTION_POINTER_UP | (index << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            long now = SystemClock.uptimeMillis();
            long start = down && count == 1 ? now : screen.touchDownTime;
            MotionEvent.PointerProperties[] ids = new MotionEvent.PointerProperties[count];
            MotionEvent.PointerCoords[] coords = new MotionEvent.PointerCoords[count];
            for (int i=0; i<count; i++) {
                ids[i] = new MotionEvent.PointerProperties();
                ids[i].id = points.keyAt(i);
                ids[i].toolType = MotionEvent.TOOL_TYPE_FINGER;
                coords[i] = new MotionEvent.PointerCoords();
                coords[i].x = points.valueAt(i).x;
                coords[i].y = points.valueAt(i).y;
                coords[i].size = 1;
                coords[i].pressure = cancel || (up && i == index) ? 0 : 1;
            }
            if (count == 1 && finger == 0) {
                if (!new com.autogo.server.vdisplay.NativePreview.Window(screen.id(), start, now, x, y,
                        imInstance, injectMethod).inject(action)) return "err display input rejected";
            } else {
                MotionEvent event = MotionEvent.obtain(start,now,action,count,ids,coords,0,0,1,1,0,0,InputDevice.SOURCE_TOUCHSCREEN,0);
                try {
                    MotionEvent.class.getMethod("setDisplayId",int.class).invoke(event,screen.id());
                    if (!Integer.valueOf(screen.id()).equals(MotionEvent.class.getMethod("getDisplayId").invoke(event))
                            || !Boolean.TRUE.equals(injectMethod.invoke(imInstance,event,1))) return "err display input rejected";
                } finally { event.recycle(); }
            }
            if (cancel) screen.fingers.clear();
            else if (up) screen.fingers.remove(finger);
            else screen.fingers.put(finger,points.get(finger));
            screen.touchDownTime = screen.fingers.size() == 0 ? 0 : start;
            return "ok";
        }
    }

    private static String virtualGesture(int display, int x, int y, int endX, int endY, int duration, boolean curved) throws Exception {
        if (display <= 0 || injectMethod == null) return "err display input unavailable";
        Method setDisplayId = MotionEvent.class.getMethod("setDisplayId", int.class);
        Method getDisplayId = MotionEvent.class.getMethod("getDisplayId");
        long downTime = android.os.SystemClock.uptimeMillis();
        int steps = duration == 0 ? 1 : Math.max(2, duration / 16);
        boolean down = false;
        float lastX = x, lastY = y;
        try {
            for (int index = 0; index <= steps; index++) {
                int action = index == 0 ? MotionEvent.ACTION_DOWN
                        : index == steps ? MotionEvent.ACTION_UP : MotionEvent.ACTION_MOVE;
                float fraction = (float) index / steps;
                if (curved) fraction = bezierProgress(fraction);
                lastX = x + fraction * (endX - x);
                lastY = y + fraction * (endY - y);
                long targetTime = downTime + (long) (duration == 0 ? 20 : duration) * index / steps;
                android.os.SystemClock.sleep(Math.max(0, targetTime - android.os.SystemClock.uptimeMillis()));
                if (!injectVirtualEvent(setDisplayId, getDisplayId, display, downTime, action, lastX, lastY))
                    return "err Android rejected input on display " + display;
                down = action != MotionEvent.ACTION_UP;
            }
            return "ok";
        } catch (java.lang.reflect.InvocationTargetException e) {
            if (!down && duration == 0 && authorizedSecondaryInput(e))
                return "err authorized display tap required";
            if (!down && duration > 0 && !curved && authorizedSecondaryInput(e))
                return virtualShell("su", "-c", "/system/bin/input -d " + display + " swipe "
                        + x + " " + y + " " + endX + " " + endY + " " + duration);
            if (!down && duration == 0 && e.getCause() instanceof SecurityException)
                return virtualAccessibilityClick(display, x, y);
            throw e;
        } finally {
            if (down) {
                try {
                    injectVirtualEvent(setDisplayId, getDisplayId, display, downTime,
                            MotionEvent.ACTION_CANCEL, lastX, lastY);
                } catch (Exception ignored) {}
            }
        }
    }

    static boolean injectVirtualEvent(Method setDisplayId, Method getDisplayId, int display,
            long downTime, int action, float x, float y) throws Exception {
        MotionEvent event = MotionEvent.obtain(downTime, android.os.SystemClock.uptimeMillis(), action, x, y, 0);
        try {
            event.setSource(InputDevice.SOURCE_TOUCHSCREEN);
            setDisplayId.invoke(event, display);
            return (Integer) getDisplayId.invoke(event) == display
                    && Boolean.TRUE.equals(injectMethod.invoke(imInstance, event, 1));
        } finally {
            event.recycle();
        }
    }

    private static boolean authorizedSecondaryInput(java.lang.reflect.InvocationTargetException error) {
        return sdkProcess && error.getCause() instanceof SecurityException
                && "1".equals(System.getenv("AGOV_PREVIEW_ROOT_INPUT"));
    }

    private static String virtualShell(String... command) throws Exception {
        java.lang.Process process = new ProcessBuilder(command).redirectErrorStream(true).start();
        try {
            boolean launch = command[0].equals("/system/bin/am") && command[1].equals("start");
            if (!process.waitFor(launch ? 8 : 3, java.util.concurrent.TimeUnit.SECONDS)) return "err command timed out";
            StringBuilder output = new StringBuilder();
            try (BufferedReader reader = new BufferedReader(new InputStreamReader(process.getInputStream(), StandardCharsets.UTF_8))) {
                String line;
                while ((line = reader.readLine()) != null) output.append(line).append(' ');
            }
            String result = output.toString().trim();
            if (launch && process.exitValue() == 0 && result.contains("Status: ok") && !result.contains("Error:") && !result.contains("Exception")) return "ok";
            return process.exitValue() == 0 && !result.contains("Error")
                    && !result.contains("Exception") && !result.contains("Warning:")
                    ? "ok" : "err " + (result.isEmpty() ? "exit " + process.exitValue() : result);
        } finally { process.destroy(); }
    }

    @TargetApi(30)
    private static java.util.List<android.view.accessibility.AccessibilityWindowInfo> virtualWindows(
            UiAutomation automation, int display) {
        android.accessibilityservice.AccessibilityServiceInfo info = automation.getServiceInfo();
        int flag = android.accessibilityservice.AccessibilityServiceInfo.FLAG_RETRIEVE_INTERACTIVE_WINDOWS
                | android.accessibilityservice.AccessibilityServiceInfo.FLAG_REPORT_VIEW_IDS;
        if ((info.flags & flag) != flag) {
            info.flags |= flag;
            automation.setServiceInfo(info);
        }
        long deadline = android.os.SystemClock.uptimeMillis() + 1200;
        java.util.List<android.view.accessibility.AccessibilityWindowInfo> windows;
        do {
            windows = automation.getWindowsOnAllDisplays().get(display);
            if (windows != null && !windows.isEmpty()) break;
            android.os.SystemClock.sleep(50);
        } while (android.os.SystemClock.uptimeMillis() < deadline);
        return windows;
    }

    private static synchronized String virtualNodeAction(int display, org.json.JSONArray key) throws Exception {
        if (display != 0 && Build.VERSION.SDK_INT < 30) return "err secondary display nodes require Android 11";
        int action;
        Bundle arguments = null;
        switch (key.optString(7, "click")) {
            case "copy": action = AccessibilityNodeInfo.ACTION_COPY; break;
            case "cut": action = AccessibilityNodeInfo.ACTION_CUT; break;
            case "paste": action = AccessibilityNodeInfo.ACTION_PASTE; break;
            case "select": action = AccessibilityNodeInfo.ACTION_SELECT; break;
            case "clearselect": action = AccessibilityNodeInfo.ACTION_CLEAR_SELECTION; break;
            case "show": action = AccessibilityNodeInfo.AccessibilityAction.ACTION_SHOW_ON_SCREEN.getId(); break;
            case "selection":
                String[] range = key.getString(8).split(",");
                action = AccessibilityNodeInfo.ACTION_SET_SELECTION;
                arguments = new Bundle();
                arguments.putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_START_INT,Integer.parseInt(range[0]));
                arguments.putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_END_INT,Integer.parseInt(range[1]));
                break;
            case "valid": case "visible": action = 0; break;
            case "click": action = AccessibilityNodeInfo.ACTION_CLICK; break;
            case "longclick": action = AccessibilityNodeInfo.ACTION_LONG_CLICK; break;
            case "forward": action = AccessibilityNodeInfo.ACTION_SCROLL_FORWARD; break;
            case "backward": action = AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD; break;
            case "collapse": action = AccessibilityNodeInfo.ACTION_COLLAPSE; break;
            case "expand": action = AccessibilityNodeInfo.ACTION_EXPAND; break;
            case "settext":
                action = AccessibilityNodeInfo.ACTION_SET_TEXT;
                arguments = new Bundle();
                arguments.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, key.getString(8));
                break;
            default: return "err invalid node action";
        }
        boolean temporary = sdkProcess && ua == null;
        UiAutomation automation = ua();
        if (automation == null) return "err no_uiautomation " + uaErr;
        try {
            java.util.List<android.view.accessibility.AccessibilityWindowInfo> windows = Build.VERSION.SDK_INT >= 30 ? virtualWindows(automation, display) : automation.getWindows();
            if (windows == null || windows.isEmpty()) return "err no windows on requested display";
            for (android.view.accessibility.AccessibilityWindowInfo window : windows) {
                AccessibilityNodeInfo target = matchVirtualNode(window.getRoot(), key);
                while (target != null) {
                    if (action == 0) {
                        if ("valid".equals(key.getString(7))) return target.refresh() ? "ok" : "err stale node";
                        target.setVisibleToUser(Boolean.parseBoolean(key.getString(8)));
                        return "ok";
                    }
                    if (target.isEnabled() && target.getActionList().contains(new AccessibilityNodeInfo.AccessibilityAction(action, null)))
                        return target.performAction(action, arguments) ? "ok" : "err node action rejected";
                    if (action != AccessibilityNodeInfo.ACTION_CLICK && action != AccessibilityNodeInfo.ACTION_LONG_CLICK && action != AccessibilityNodeInfo.ACTION_SCROLL_FORWARD && action != AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD && action != AccessibilityNodeInfo.ACTION_EXPAND && action != AccessibilityNodeInfo.ACTION_COLLAPSE) break;
                    target = target.getParent();
                }
            }
            return "err requested node action unavailable";
        } finally {
            if (temporary) releaseVirtualAutomation(automation);
        }
    }

    private static AccessibilityNodeInfo matchVirtualNode(AccessibilityNodeInfo node, org.json.JSONArray key) throws Exception {
        if (node == null) return null;
        Rect r = new Rect();
        node.getBoundsInScreen(r);
        if (r.centerX() == key.getInt(5) && r.centerY() == key.getInt(6)
                && s(node.getPackageName()).equals(key.getString(0)) && s(node.getClassName()).equals(key.getString(1))
                && s(node.getViewIdResourceName()).equals(key.getString(2)) && s(node.getText()).equals(key.getString(3))
                && s(node.getContentDescription()).equals(key.getString(4))) return node;
        for (int i=0; i<node.getChildCount(); i++) {
            AccessibilityNodeInfo found = matchVirtualNode(node.getChild(i), key);
            if (found != null) return found;
        }
        return null;
    }
    private static synchronized String virtualAccessibilityClick(int display, int x, int y) {
        boolean temporary = sdkProcess && ua == null;
        UiAutomation automation = ua();
        if (automation == null) return "err no_uiautomation " + uaErr;
        try {
            java.util.List<android.view.accessibility.AccessibilityWindowInfo> windows =
                    virtualWindows(automation, display);
            if (windows != null) {
                for (android.view.accessibility.AccessibilityWindowInfo window : windows) {
                    Rect bounds = new Rect();
                    window.getBoundsInScreen(bounds);
                    if (!bounds.contains(x, y)) continue;
                    AccessibilityNodeInfo target = clickableAt(window.getRoot(), x, y);
                    if (target != null && target.performAction(AccessibilityNodeInfo.ACTION_CLICK)) return "ok";
                    break; // The topmost covering window owns the point.
                }
            }
            return "err touch injection denied and no accessible click on display " + display;
        } finally {
            if (temporary) releaseVirtualAutomation(automation);
        }
    }

    // A background preview must not keep Android's sole automation connection
    // after a one-shot secondary-screen lookup or accessibility click.
    private static void releaseVirtualAutomation(UiAutomation automation) {
        try { UiAutomation.class.getMethod("disconnect").invoke(automation); }
        catch (ReflectiveOperationException error) { return; }
        ua = null;
        if (uaThread != null) { uaThread.quitSafely(); uaThread = null; }
        clearNodeCache();
    }

    private static AccessibilityNodeInfo clickableAt(AccessibilityNodeInfo node, int x, int y) {
        if (node == null || !node.isVisibleToUser()) return null;
        Rect bounds = new Rect();
        node.getBoundsInScreen(bounds);
        if (!bounds.contains(x, y)) return null;
        for (int i = node.getChildCount() - 1; i >= 0; i--) {
            AccessibilityNodeInfo child = clickableAt(node.getChild(i), x, y);
            if (child != null) return child;
        }
        return node.isEnabled() && node.isClickable() ? node : null;
    }

    @TargetApi(30)
    private static synchronized String virtualNodes(int display) {
        if (Build.VERSION.SDK_INT < 30) return "err secondary display nodes require Android 11";
        boolean temporary = sdkProcess && ua == null;
        UiAutomation automation = ua();
        if (automation == null) return "err no_uiautomation " + uaErr;
        try {
            java.util.List<android.view.accessibility.AccessibilityWindowInfo> windows =
                    virtualWindows(automation, display);
            StringBuilder json = new StringBuilder("[");
            int[] count = {0};
            if (windows != null) {
                for (android.view.accessibility.AccessibilityWindowInfo window : windows) {
                    walk(window.getRoot(), json, count, -1, 0);
                }
            }
            return "ok " + json.append(']');
        } finally {
            if (temporary) releaseVirtualAutomation(automation);
        }
    }

    // ---------- 屏幕采集(in-process 截屏;给 Go 侧找图找色进程内取帧,避开 screencap 起进程)----------
    // 以 shell/system 身份反射调 SurfaceControl.screenshot(w,h) 拿整屏 Bitmap(免 MediaProjection 授权)。
    // 帧字节 = [4:w LE][4:h LE][w*h*4 RGBA]。抓不到(如安全内容/该版本无此签名)返回 null,Go 回退 screencap。
    private static Method scScreenshot; // 反射缓存

    private static byte[] capGrab() throws Exception {
        int[] wh = displaySize();
        int w = wh[0], h = wh[1];
        if (w <= 0 || h <= 0) return null;
        if (scScreenshot == null) {
            Class<?> sc = Class.forName("android.view.SurfaceControl");
            scScreenshot = sc.getMethod("screenshot", int.class, int.class);
        }
        Bitmap bmp = (Bitmap) scScreenshot.invoke(null, w, h);
        return packCapture(bmp);
    }

    private static byte[] sdkCapture() throws Exception {
        UiAutomation automation = ua();
        if (automation != null) {
            Bitmap bitmap = automation.takeScreenshot();
            if (bitmap != null) {
                if (bitmap.getConfig() != Bitmap.Config.ARGB_8888) {
                    Bitmap original = bitmap;
                    try { bitmap = original.copy(Bitmap.Config.ARGB_8888, false); }
                    finally { original.recycle(); }
                }
                if (bitmap != null) return packCapture(bitmap);
            }
        }
        return capGrab();
    }

    private static byte[] packCapture(Bitmap bmp) {
        if (bmp == null) return null;
        int bw = bmp.getWidth(), bh = bmp.getHeight();
        // 先用 long 检查，避免高分辨率乘法溢出或超过 Go 桥的帧上限。
        long bytes = (long) bw * bh * 4;
        if (bw <= 0 || bh <= 0 || bytes > 32 * 1024 * 1024 - 8) {
            bmp.recycle();
            return null;
        }
        byte[] out = new byte[8 + (int) bytes];
        try {
            int stride = bmp.getRowBytes();
            int packedStride = bw * 4;
            if (stride == packedStride) {
                bmp.copyPixelsToBuffer(ByteBuffer.wrap(out, 8, (int) bytes));
            } else {
                long allocation = (long) stride * bh;
                if (stride < packedStride || allocation > 32 * 1024 * 1024) return null;
                ByteBuffer pixels = ByteBuffer.allocate((int) allocation);
                bmp.copyPixelsToBuffer(pixels);
                for (int y = 0; y < bh; y++)
                    System.arraycopy(pixels.array(), y * stride, out, 8 + y * packedStride, packedStride);
            }
        } finally { bmp.recycle(); }
        out[0] = (byte) bw; out[1] = (byte) (bw >> 8); out[2] = (byte) (bw >> 16); out[3] = (byte) (bw >> 24);
        out[4] = (byte) bh; out[5] = (byte) (bh >> 8); out[6] = (byte) (bh >> 16); out[7] = (byte) (bh >> 24);
        return out;
    }

    /** 真实显示分辨率(WindowManager.getDefaultDisplay().getRealSize);拿不到返回 {0,0}。 */
    private static int[] displaySize() {
        try {
            Context c = ctx();
            if (c != null) {
                WindowManager wm = (WindowManager) c.getSystemService(Context.WINDOW_SERVICE);
                if (wm != null) {
                    Display d = wm.getDefaultDisplay();
                    Point p = new Point();
                    d.getRealSize(p);
                    if (p.x > 0 && p.y > 0) return new int[]{p.x, p.y};
                }
            }
        } catch (Throwable ignore) {
        }
        return new int[]{0, 0};
    }

    // ---------- 命令分发 ----------
    private static String handle(String line) throws Exception {
        if (line.isEmpty()) return "err";
        // 按单空格切且保留空段(limit=-1):Go 侧参数一律单空格拼接,base64/整数不含空格;
        // 某个参数为空(如 ui.scroll 无选择器时的空 b64 值)会产生空段,必须保留,否则后续参数错位、越界。
        String[] p = line.split(" ", -1);
        switch (p[0]) {
            case "touch.info": {
                String info = com.autogo.server.Touch.TouchDisplayBridge.info(i(p[1]));
                return info == null ? "err display unavailable" : "ok " + Base64.encodeToString(info.getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
            }
            case "touch.bind": return b(com.autogo.server.Touch.TouchDisplayBridge.binding(d64(p[1]), d64(p[2]), p[3].equals("1")));
            case "touch.device": return "ok " + com.autogo.server.Touch.TouchDisplayBridge.deviceDisplay(d64(p[1]));
            case "overlay.command": return "ok " + com.autogo.server.overlay.NativeOverlays.command(ScriptAlert.overlayContext(ctx()), i(p[1]), i(p[2]), i(p[3]), d64(p[4]));
            case "window.prepare": return b(ScriptAlert.prepareWindow(ctx()));
            case "rhino.load": return ScriptRhino.load(d64(p[1]));
            case "rhino.call": return ScriptRhino.eval(d64(p[1]),d64(p[2]));
            case "alert.complete": return b(ScriptAlert.complete(Long.parseLong(p[1]),i(p[2])));
            case "ping": return "ok";
            // 注入
            case "t":  return b(tap(i(p[1]), i(p[2])));
            case "d":  return b(pointer(MotionEvent.ACTION_DOWN, i(p[3]), i(p[1]), i(p[2])));
            case "m":  return b(pointer(MotionEvent.ACTION_MOVE, i(p[3]), i(p[1]), i(p[2])));
            case "u":  return b(pointer(MotionEvent.ACTION_UP,   i(p[3]), i(p[1]), i(p[2])));
            case "s":  return b(swipe(i(p[1]), i(p[2]), i(p[3]), i(p[4]), i(p[5])));
            case "s2":  return b(swipe(i(p[1]), i(p[2]), i(p[3]), i(p[4]), i(p[5]), true));
            case "k":  return b(key(i(p[1]), true) && key(i(p[1]), false));
            case "kd": return b(key(i(p[1]), true));
            case "ku": return b(key(i(p[1]), false));
            case "inj.diag": return "ok devId=" + touchDeviceId // 验证探针:确认找到真触摸屏 + 压力/尺寸轴
                    + " pressure=" + hasPressureAxis + "[" + pressureMin + ".." + pressureMax + "]"
                    + " size=" + hasSizeAxis + "[" + sizeMin + ".." + sizeMax + "]";
            // 控件树
            case "ui.nodeaction": return virtualNodeAction(0,new org.json.JSONArray(d64(p[1])));
            case "ui.dump":    return uiDump();
            case "ui.find":       return uiFind(p[1], d64(p[2]));
            case "ui.clickh":     return b(uiHandleAct(lng(p[1]), AccessibilityNodeInfo.ACTION_CLICK, null));
            case "ui.longclickh": return b(uiHandleAct(lng(p[1]), AccessibilityNodeInfo.ACTION_LONG_CLICK, null));
            case "ui.settexth":   return b(uiHandleAct(lng(p[1]), AccessibilityNodeInfo.ACTION_SET_TEXT, d64(p[2])));
            case "ui.invalidate": clearNodeCache(); return "ok";
            case "toast.show": return b(ScriptAlert.toast(ctx(),d64(p[1]),Integer.parseInt(p[2]),Integer.parseInt(p[3]),Integer.parseInt(p[4])));
            case "toast": return b(toast(d64(p[1])));
            case "js.eval": return jsEval("", d64(p[1]));
            case "js.open.scope": {
                String id = d64(p[1]);
                if (id.isEmpty() || id.length() > 128) return "err invalid_context_id";
                String key = Long.toString(++nextJsScope);
                jsInit(key);
                return jsScopes.containsKey(key) ? "ok " + key : "err " + jsErr;
            }
            case "js.eval.scope": {
                String key = p[1];
                if (!jsScopes.containsKey(key)) return "err stale_context";
                return jsEval(key, p.length > 2 ? d64(p[2]) : "");
            }
            case "js.close.scope":
                if (!p[1].isEmpty()) jsScopes.remove(p[1]);
                return "ok";
            case "keepalive.start": return b(keepAlive(true)) + (kaErr.isEmpty() ? "" : " " + kaErr);
            case "keepalive.stop":  return b(keepAlive(false));
            case "ui.click":   return b(uiAct(p[1], d64(p[2]), null));
            case "ui.settext": return b(uiAct(p[1], d64(p[2]), d64(p[3])));
            case "ui.input":   return b(uiInput(d64(p[1]))); // 往当前焦点输入框写(支持中文)
            case "ui.global":  return b(uiGlobal(i(p[1])));
            case "ui.scroll":  return b(uiScroll(p[1], d64(p[2]), i(p[3]))); // by(可为"-")/b64val/dir(0前1后)
            // 设备能力(scrcpy 式:框架 API,跨 ROM 稳、避开 shell 命令改名/权限拦截)
            case "dev.volget": return devVolGet(i(p[1]));            // -> ok <cur> <max>
            case "dev.volset": return b(devVolSet(i(p[1]), i(p[2]))); // stream v
            case "dev.vibrate":return b(devVibrate(i(p[1])));         // ms
            case "dev.vibcancel": return b(devVibCancel());           // 取消震动
            case "dev.honorPower":
                if (Build.VERSION.SDK_INT < 34 || !"honor".equalsIgnoreCase(Build.BRAND)) return "err";
                try {
                    Class<?> sc = Class.forName("android.view.SurfaceControl");
                    Object token = sc.getMethod("getInternalDisplayToken").invoke(null);
                    if (token == null) return "err";
                    Object result = sc.getMethod("setDisplayPowerMode", android.os.IBinder.class, int.class)
                            .invoke(null, token, i(p[1]) == 0 ? 0 : 2);
                    return b(!Boolean.FALSE.equals(result));
                } catch (ReflectiveOperationException | RuntimeException unsupported) {
                    return "err";
                }
            case "dev.screen": return devScreen();                    // -> ok true/false
            case "dev.locked": return devLocked();                    // -> ok true/false(锁屏是否显示)
            case "pwr.wakelock": return b(pwrWakeLock(i(p[1]) != 0)); // 1=持有 0=释放 PARTIAL_WAKE_LOCK(息屏 CPU 不 suspend)
            case "pwr.wifilock": return b(pwrWifiLock(i(p[1]) != 0)); // 1=持有 0=释放 WifiLock(息屏 WiFi 不省电)
            // dev.diag:一条命令看清桥的两个基础能力。ua 那半截尤其重要 ——
            // UiAutomation 是全系统独占的槽位,被 scrcpy/uiautomator 占着时这里会写明原因。
            case "dev.displayinfo":
                android.hardware.display.DisplayManager dm=(android.hardware.display.DisplayManager)ctx().getSystemService(Context.DISPLAY_SERVICE);
                return displayInfo(dm.getDisplay(android.view.Display.DEFAULT_DISPLAY));
            case "dev.diag":   return "ok ctx=" + (ctx() != null) + " err=[" + ctxErr + "]"
                    + " ua=" + (ua() != null) + " uaerr=[" + uaErr + "]";
            case "ui.longclick": return b(uiAct2(p[1], d64(p[2]), AccessibilityNodeInfo.ACTION_LONG_CLICK)); // 长按控件
            case "ui.collapse":  return b(uiAct2(p[1], d64(p[2]), AccessibilityNodeInfo.ACTION_COLLAPSE));   // 折叠
            case "ui.expand":    return b(uiAct2(p[1], d64(p[2]), AccessibilityNodeInfo.ACTION_EXPAND));     // 展开
            // 焦点动作(复制/剪切/粘贴)【不套 b()】—— 它们要回具体原因,见 uiFocusAction。
            // 只回 "err" 的话,Go 侧只能报"桥不可用/无匹配控件/无输入焦点"三选一,
            // 而这三种的处理方式完全不同(重启 agent / 换选择器 / 先点输入框)。
            case "ui.copy":      return uiFocusAction(AccessibilityNodeInfo.ACTION_COPY);  // 复制焦点输入框选中文本
            case "ui.cut":       return uiFocusAction(AccessibilityNodeInfo.ACTION_CUT);   // 剪切
            case "ui.paste":     return uiFocusAction(AccessibilityNodeInfo.ACTION_PASTE); // 粘贴到焦点输入框
            case "ui.setsel":    return b(uiSetSelection(p[1], d64(p[2]), i(p[3]), i(p[4]))); // 设选区(by/b64val 空=焦点框)
            case "dev.clipget":  return devClipGet();                  // -> ok <b64(剪贴板文本)>
            case "dev.clipset":  return b(devClipSet(d64(p[1])));      // 设剪贴板(b64)
            case "dev.imei": {
                android.telephony.TelephonyManager tm = ctx().getSystemService(android.telephony.TelephonyManager.class);
                String id = tm == null ? null : tm.getImei();
                return id == null ? "err" : "ok " + id;
            }
            case "pkg.icon": {
                byte[] icon = com.genymobile.scrcpy.device.Device.getAppIconBytes(ctx().getPackageManager(), d64(p[1]));
                return icon == null ? "err" : "ok " + Base64.encodeToString(icon, Base64.NO_WRAP);
            }
            case "pkg.list": return scriptPackages(Boolean.parseBoolean(p[1]));
            case "alert.open": return ScriptAlert.open(ctx(), d64(p[1]), d64(p[2]), d64(p[3]), d64(p[4]));
            case "alert.poll": return ScriptAlert.poll(Long.parseLong(p[1]));
            case "pkg.label":  return pkgLabel(p[1]);                  // -> ok <b64(应用名)>
            // 投屏(虚拟屏 + MediaCodec 硬件编码,H.264 走独立 socket @autogov-video)。
            // 见 VideoEncoder 的类注释:为什么在 Java 侧做、为什么单开一条 socket。
            // 【必须收两组尺寸】:屏幕真实尺寸(投影的源)+ 编码尺寸(投影的目标)。
            // 只收一组的老写法让桥把编码尺寸当成了源矩形 → 只抓屏幕左上角一块。
            case "vid.start": return VideoEncoder.start(i(p[1]), i(p[2]), i(p[3]), i(p[4]), i(p[5]), i(p[6])); // dw dh ew eh bitrate fps
            case "vid.stop":  return VideoEncoder.stop();
            case "vid.cfg":   return VideoEncoder.setBitRate(i(p[1]));  // 运行中改码率,不断流
            case "vid.key":   return VideoEncoder.requestKeyFrame();    // 新观众加入时催一个关键帧
            case "vid.state": return VideoEncoder.isRunning() ? "ok 1" : "ok 0";
            default: return "err";
        }
    }

    private static int i(String s) { return (int) Float.parseFloat(s); }
    private static String b(boolean ok) { return ok ? "ok" : "err"; }
    private static String d64(String s) { return new String(Base64.decode(s, Base64.NO_WRAP), StandardCharsets.UTF_8); }

    // ---------- 注入(injectInputEvent)----------
    static void initInjector() throws Exception {
        try {
            Class<?> im = Class.forName("android.hardware.input.InputManager");
            imInstance = im.getMethod("getInstance").invoke(null);
        } catch (Throwable e) {
            Class<?> g = Class.forName("android.hardware.input.InputManagerGlobal");
            imInstance = g.getMethod("getInstance").invoke(null);
        }
        injectMethod = imInstance.getClass().getMethod("injectInputEvent", InputEvent.class, int.class);
        injectMethod.setAccessible(true);
        probeTouchDevice(); // 探真触摸屏 id + 压力/尺寸轴(非致命,失败退回 deviceId=0 旧行为)
    }

    // probeTouchDevice 找【真触摸屏】的 InputDevice id 与它是否上报压力/尺寸轴。
    // 失败静默(退回 touchDeviceId=0):shell 身份查 InputDevice 是普通 API,一般可用。
    private static void probeTouchDevice() {
        try {
            int best = 0;
            for (int id : InputDevice.getDeviceIds()) {
                InputDevice dev = InputDevice.getDevice(id);
                if (dev == null) continue;
                if ((dev.getSources() & InputDevice.SOURCE_TOUCHSCREEN) != InputDevice.SOURCE_TOUCHSCREEN) continue;
                best = id;
                InputDevice.MotionRange pr = dev.getMotionRange(MotionEvent.AXIS_PRESSURE);
                if (pr != null && pr.getMax() > pr.getMin()) { hasPressureAxis = true; pressureMin = pr.getMin(); pressureMax = pr.getMax(); }
                InputDevice.MotionRange sz = dev.getMotionRange(MotionEvent.AXIS_SIZE);
                if (sz != null && sz.getMax() > sz.getMin()) { hasSizeAxis = true; sizeMin = sz.getMin(); sizeMax = sz.getMax(); }
                break; // 取首个触摸屏即可(手机通常只有一块)
            }
            touchDeviceId = best;
        } catch (Throwable ignored) {}
    }

    // —— 触摸压力/尺寸逐帧仿真 ——
    // 真手指的 pressure/size 每帧都在飘(接触面积随按压深浅变),我们原来写死 1f =【方差为 0】,
    // 一条 SQL(所有值都相等?)即判机器。这里只在【设备确实上报该轴】时给一条会变的曲线:
    // 落下略轻 → 稳态偏重 → 抬起前变轻,叠帧间小噪声,并夹在设备声明的 [min,max] 内(不越界=不制造新破绽)。
    private static float modelPressure(long now, boolean releasing) {
        if (!hasPressureAxis) return 1f; // 无压感屏:真手指也恒定,保持 1
        float base;
        if (releasing) base = 0.30f + rng.nextFloat() * 0.10f;               // 抬起前变轻
        else if (now - downTime < 40) base = 0.40f + rng.nextFloat() * 0.15f; // 刚落下
        else base = 0.55f + rng.nextFloat() * 0.20f;                          // 稳态,略重且飘
        float p = base + (rng.nextFloat() - 0.5f) * 0.06f;                    // ±0.03 帧间噪声
        return clampF(p, Math.max(pressureMin, 0.05f), pressureMax);
    }
    private static float modelSize(long now, boolean releasing) {
        if (!hasSizeAxis) return 1f; // 无尺寸轴:不猜,保持旧值
        float base = releasing ? 0.06f : (0.08f + rng.nextFloat() * 0.06f); // 指腹接触面积,归一化小值
        float s = base + (rng.nextFloat() - 0.5f) * 0.02f;
        return clampF(s, Math.max(sizeMin, 0.02f), sizeMax);
    }
    private static float clampF(float v, float lo, float hi) {
        if (hi < lo) hi = lo;
        return v < lo ? lo : (v > hi ? hi : v);
    }

    private static final List<Integer> ids = new ArrayList<>();
    private static final List<MotionEvent.PointerCoords> ptsC = new ArrayList<>();
    private static long downTime = 0;

    private static final android.util.SparseLongArray primaryKeys = new android.util.SparseLongArray();

    private static boolean key(int code, boolean down) {
        synchronized (primaryKeys) {
            int index = primaryKeys.indexOfKey(code);
            if (code <= 0 || down == (index >= 0)) return false;
            long now = SystemClock.uptimeMillis();
            long start = down ? now : primaryKeys.valueAt(index);
            KeyEvent event = new KeyEvent(start, now, down ? KeyEvent.ACTION_DOWN : KeyEvent.ACTION_UP,
                    code, 0, 0, 0, 0, 0, InputDevice.SOURCE_KEYBOARD);
            if (!inject(event)) return false;
            if (down) primaryKeys.put(code, start);
            else primaryKeys.removeAt(index);
            return true;
        }
    }

    private static boolean tap(int x, int y) {
        if (!pointer(MotionEvent.ACTION_DOWN, 0, x, y)) return false;
        SystemClock.sleep(20);
        return pointer(MotionEvent.ACTION_UP, 0, x, y);
    }
    private static boolean swipe(int x1, int y1, int x2, int y2, int dur) {
        return swipe(x1, y1, x2, y2, dur, false);
    }

    private static boolean swipe(int x1, int y1, int x2, int y2, int dur, boolean curved) {
        if (dur < 20) dur = 20;
        int steps = Math.max(2, dur / 10);
        if (!pointer(MotionEvent.ACTION_DOWN, 0, x1, y1)) return false;
        int lastX = x1, lastY = y1;
        long start = SystemClock.uptimeMillis();
        for (int step = 1; step <= steps; step++) {
            SystemClock.sleep(Math.max(0, start + (long) dur * step / steps - SystemClock.uptimeMillis()));
            float fraction = (float) step / steps;
            if (curved) fraction = bezierProgress(fraction);
            int x = Math.round(x1 + (x2 - x1) * fraction);
            int y = Math.round(y1 + (y2 - y1) * fraction);
            if (!pointer(MotionEvent.ACTION_MOVE, 0, x, y)) {
                pointer(MotionEvent.ACTION_UP, 0, lastX, lastY);
                return false;
            }
            lastX = x;
            lastY = y;
        }
        return pointer(MotionEvent.ACTION_UP, 0, x2, y2);
    }
    private static final Object INPUT_LOCK = new Object();

    private static boolean pointer(int action, int fid, int x, int y) {
        synchronized (INPUT_LOCK) {
            return pointerLocked(action, fid, x, y);
        }
    }

    private static boolean pointerLocked(int action, int fid, int x, int y) {
        long now = SystemClock.uptimeMillis();
        int idx = ids.indexOf(fid);
        if (action == MotionEvent.ACTION_DOWN) {
            if (idx < 0) {
                MotionEvent.PointerCoords c = new MotionEvent.PointerCoords();
                c.x = x; c.y = y; c.pressure = 1f; c.size = 1f;
                ids.add(fid); ptsC.add(c); idx = ids.size() - 1;
            } else { return false; }
            if (ids.size() == 1) downTime = now;
            int a = (ids.size() == 1) ? MotionEvent.ACTION_DOWN
                    : MotionEvent.ACTION_POINTER_DOWN | (idx << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            if (inject(build(a, now))) return true;
            ids.remove(idx); ptsC.remove(idx);
            return false;
        } else if (action == MotionEvent.ACTION_MOVE) {
            if (idx < 0) return false;
            MotionEvent.PointerCoords previous = ptsC.get(idx);
            MotionEvent.PointerCoords next = new MotionEvent.PointerCoords(previous);
            next.x = x; next.y = y;
            ptsC.set(idx, next);
            if (inject(build(MotionEvent.ACTION_MOVE, now))) return true;
            ptsC.set(idx, previous);
            return false;
        } else {
            if (idx < 0) return false;
            MotionEvent.PointerCoords previous = ptsC.get(idx);
            MotionEvent.PointerCoords released = new MotionEvent.PointerCoords(previous);
            released.x = x; released.y = y;
            ptsC.set(idx, released);
            int a = (ids.size() == 1) ? MotionEvent.ACTION_UP
                    : MotionEvent.ACTION_POINTER_UP | (idx << MotionEvent.ACTION_POINTER_INDEX_SHIFT);
            boolean ok = inject(build(a, now));
            if (ok) { ids.remove(idx); ptsC.remove(idx); }
            else ptsC.set(idx, previous);
            return ok;
        }
    }
    private static MotionEvent build(int action, long now) {
        int n = ids.size();
        MotionEvent.PointerProperties[] props = new MotionEvent.PointerProperties[n];
        MotionEvent.PointerCoords[] cs = new MotionEvent.PointerCoords[n];
        // POINTER_UP/DOWN 的动作码高位带着指头下标;单指 UP 就是 0 号。取出来是为了
        // 只让【正在抬起的那根手指】压力变轻,别的手指还按着不能跟着变。
        int masked = action & MotionEvent.ACTION_MASK;
        int actIdx = (masked == MotionEvent.ACTION_POINTER_UP || masked == MotionEvent.ACTION_POINTER_DOWN)
                ? (action >> MotionEvent.ACTION_POINTER_INDEX_SHIFT) : 0;
        for (int k = 0; k < n; k++) {
            MotionEvent.PointerProperties pp = new MotionEvent.PointerProperties();
            pp.id = ids.get(k); pp.toolType = MotionEvent.TOOL_TYPE_FINGER;
            MotionEvent.PointerCoords c = ptsC.get(k);
            boolean releasing = (masked == MotionEvent.ACTION_UP)
                    || (masked == MotionEvent.ACTION_POINTER_UP && k == actIdx);
            c.pressure = modelPressure(now, releasing); // 逐帧仿真,打破"恒定 1.0 直线"
            c.size = modelSize(now, releasing);
            props[k] = pp; cs[k] = c;
        }
        // 第 11 参 deviceId:从写死的 0(虚拟来源)换成真触摸屏 id —— app 反查 InputDevice 也是真的。
        return MotionEvent.obtain(downTime, now, action, n, props, cs,
                0, 0, 1f, 1f, touchDeviceId, 0, InputDevice.SOURCE_TOUCHSCREEN, 0);
    }
    private static boolean inject(InputEvent ev) {
        if (injectMethod == null) return false; // 注入器不可用（见 main 的注释）
        try {
            Object r = injectMethod.invoke(imInstance, ev, MODE_ASYNC);
            return !(r instanceof Boolean) || (Boolean) r;
        } catch (Throwable e) { return false; }
        finally { if (ev instanceof MotionEvent) ((MotionEvent) ev).recycle(); }
    }

    // ---------- 控件树(UiAutomation)----------
    /** 懒建 UiAutomation 连接(需 shell/system 身份;= AutoGo/uiautomator 方案,不用无障碍服务)。
     *
     * 【失败原因必须留下来】(uaErr)。UiAutomation 是【全系统只有一个】的槽位:
     * scrcpy、uiautomator、另一个 agent、任何 UiTestAutomation 客户端占着,
     * 这里就会拿到 IllegalStateException: "UiAutomationService ... already registered!"。
     * 真机踩过:一个【孤儿 scrcpy server】(adb 客户端早退了,进程还在)占着这个槽,
     * 于是控件树/粘贴/滚动全废,而投屏照常(它走 SurfaceControl,和无障碍无关)——
     * 界面上只看到一句"失败(桥不可用/无匹配控件/无输入焦点)",三种原因并列摆着,
     * 谁也想不到去查 scrcpy。把异常原文带出去,这种问题就是一眼的事。
     * 排查:adb shell dumpsys accessibility(能正常打印 services:{} = 槽位空着)。 */
    private static synchronized UiAutomation ua() {
        if (ua != null) return ua;
        HandlerThread ht = null;
        try {
            ht = new HandlerThread("ua");
            ht.setDaemon(true); // 别让它吊住 JVM:常驻时靠 main 的 readLine 循环存活,退出时能干净退
            ht.start();
            Class<?> iconn = Class.forName("android.app.IUiAutomationConnection");
            Object conn = Class.forName("android.app.UiAutomationConnection").getDeclaredConstructor().newInstance();
            Constructor<UiAutomation> ctor = UiAutomation.class.getDeclaredConstructor(android.os.Looper.class, iconn);
            ctor.setAccessible(true);
            UiAutomation u = ctor.newInstance(ht.getLooper(), conn);
            // connect():老版本无参;个别版本 connect(int flags)
            try {
                if (sdkProcess && Build.VERSION.SDK_INT >= 24)
                    UiAutomation.class.getMethod("connect", int.class).invoke(u, UiAutomation.FLAG_DONT_SUPPRESS_ACCESSIBILITY_SERVICES);
                else UiAutomation.class.getMethod("connect").invoke(u);
            }
            catch (NoSuchMethodException e) { UiAutomation.class.getMethod("connect", int.class).invoke(u, 0); }
            ua = u;
            uaThread = ht;
            uaErr = "";
            try {
                u.setOnAccessibilityEventListener(new UiAutomation.OnAccessibilityEventListener() {
                    @Override public void onAccessibilityEvent(android.view.accessibility.AccessibilityEvent ev) {
                        if (ev == null) return;
                        int ty = ev.getEventType();
                        if (ty == android.view.accessibility.AccessibilityEvent.TYPE_WINDOW_STATE_CHANGED
                                || ty == android.view.accessibility.AccessibilityEvent.TYPE_WINDOW_CONTENT_CHANGED
                                || ty == android.view.accessibility.AccessibilityEvent.TYPE_VIEW_SCROLLED) {
                            clearNodeCache();
                        }
                    }
                });
            } catch (Throwable ignored) {}
            return ua;
        } catch (Throwable e) {
            if (ht != null) ht.quitSafely();
            // 原文照带(含 "already registered!" 那句),别自己概括 —— 概括就丢信息。
            Throwable cause = e.getCause() == null ? e : e.getCause();
            uaErr = cause.toString();
            return null;
        }
    }

    /** 取当前窗口的根节点;取不到就把缓存的 UiAutomation 连接【重建一次】再取。
     *
     * 【为什么要重建】ua 是懒建之后一直缓存的。而设备闲很久之后,那条 UiAutomation
     * 连接可能已经废了(binder 对端没了 / 系统在空闲期回收了它),此时
     * getRootInActiveWindow() 恒返回 null,而缓存里那个非空对象让我们永远不会重建 ——
     * 表现就是"这台机器的控件树和粘贴从某一刻起全废,重启 agent 才好"。
     *
     * 重建前必须 disconnect():UiAutomation 是全系统独占的槽位(见 ua() 的注释),
     * 不先放手,新连接会撞上 "already registered"。 */
    private static AccessibilityNodeInfo rootWithRetry(UiAutomation u) {
        AccessibilityNodeInfo root = null;
        try { root = u.getRootInActiveWindow(); } catch (Throwable ignored) {}
        if (root != null) return root;
        synchronized (Utils.class) {
            // disconnect() 是 @hide,公开 SDK 里没有,只能反射 —— 和上面 connect() 同一个原因。
            try { UiAutomation.class.getMethod("disconnect").invoke(u); } catch (Throwable ignored) {}
            ua = null;
            if (uaThread != null) { uaThread.quitSafely(); uaThread = null; }
        }
        UiAutomation again = ua();
        if (again == null) return null;
        try { again.waitForIdle(300, 1500); } catch (Throwable ignored) {}
        try { return again.getRootInActiveWindow(); } catch (Throwable e) { return null; }
    }

    /** 屏幕状态一句话,拼进错误回执:亮着还是灭着、锁没锁。
     *  取不到就返回空串 —— 诊断信息拿不到不该让主流程失败。 */
    private static String screenHint() {
        try {
            Context c = ctx();
            if (c == null) return "";
            android.os.PowerManager pm = (android.os.PowerManager) c.getSystemService(Context.POWER_SERVICE);
            KeyguardManager km = (KeyguardManager) c.getSystemService(Context.KEYGUARD_SERVICE);
            boolean on = pm != null && pm.isInteractive();
            boolean locked = km != null && km.isKeyguardLocked();
            return "screen=" + (on ? "on" : "off") + " locked=" + locked;
        } catch (Throwable e) {
            return "";
        }
    }

    // ---- 节点句柄（对标 AutoGo 2.x uiacc：find 一次拿句柄，之后按句柄 performAction）----
    // 主线程 Toast（对标 AutoGo utils.Toast）
    private static boolean toast(final String msg) {
        try {
            final Context c = ctx();
            if (c == null) return false;
            android.os.Handler h = new android.os.Handler(android.os.Looper.getMainLooper());
            h.post(new Runnable() {
                @Override public void run() {
                    try {
                        android.widget.Toast.makeText(c, msg == null ? "" : msg,
                                android.widget.Toast.LENGTH_SHORT).show();
                    } catch (Throwable ignored) {}
                }
            });
            return true;
        } catch (Throwable e) {
            return false;
        }
    }
    // ---- Rhino JS 引擎 ----
    private static synchronized void jsInit(String id) {
        if (jsScopes.containsKey(id)) return;
        if (jsScopes.size() >= 64 && !id.isEmpty()) {
            jsErr = "context_limit";
            return;
        }
        org.mozilla.javascript.Context cx = org.mozilla.javascript.Context.enter();
        try {
            cx.setOptimizationLevel(-1);   // Android 上不能生成字节码，走解释模式
            cx.setLanguageVersion(org.mozilla.javascript.Context.VERSION_ES6);
            // Rhino shell 的标准建法：new Global → newObject(global) → setPrototype
            // 不能把 global 再传给 initStandardObjects（会二次激活原型表，抛 IllegalStateException）
            org.mozilla.javascript.tools.shell.Global global =
                    new org.mozilla.javascript.tools.shell.Global(cx);
            org.mozilla.javascript.Scriptable scope = cx.newObject(global);
            scope.setPrototype(global);
            scope.setParentScope(null);
            org.mozilla.javascript.ScriptableObject.putProperty(scope, "context",
                    org.mozilla.javascript.Context.javaToJS(ctx(), scope));
            jsScopes.put(id, scope);
        } catch (Throwable e) {
            StringBuilder sb = new StringBuilder("" + e);
            StackTraceElement[] st = e.getStackTrace();
            for (int i = 0; i < st.length && i < 3; i++) sb.append(" | ").append(st[i].toString());
            jsErr = sb.toString();
        } finally {
            org.mozilla.javascript.Context.exit();
        }
    }

    private static String jsEval(String id, String src) {
        jsInit(id);
        org.mozilla.javascript.Scriptable jsScope = jsScopes.get(id);
        if (jsScope == null) return "err " + jsErr;
        org.mozilla.javascript.Context cx = sdkProcess ? sdkJsFactory.enterContext()
                : org.mozilla.javascript.Context.enter();
        try {
            cx.setOptimizationLevel(-1);
            if (sdkProcess) {
                cx.setInstructionObserverThreshold(4096);
                cx.putThreadLocal(sdkJsFactory, System.nanoTime() + 1_000_000_000L);
            }
            Object r = cx.evaluateString(jsScope, src, "agov-js", 1, null);
            return "ok " + org.mozilla.javascript.Context.toString(r);
        } catch (JsDeadline expired) {
            return "err js_timeout";
        } catch (Throwable e) {
            StringBuilder sb = new StringBuilder("err " + e);
            StackTraceElement[] st = e.getStackTrace();
            for (int i = 0; i < st.length && i < 3; i++) sb.append(" | ").append(st[i].toString());
            return sb.toString();
        } finally {
            org.mozilla.javascript.Context.exit();
        }
    }
    // ---- 1px 悬浮窗保活（对标 AutoGo 的 autoRefresh.js）----
    private static boolean keepAlive(boolean on) {
        Context c = ctx();
        if (c == null) { kaErr = "no_context"; return false; }
        if (!on) {
            try { if (kaWm != null && kaView != null) kaWm.removeView(kaView); } catch (Throwable ignored) {}
            kaWm = null; kaView = null; return true;
        }
        try {
            if (kaView != null) return true;
            final android.view.WindowManager wm =
                    (android.view.WindowManager) c.getSystemService(Context.WINDOW_SERVICE);
            if (wm == null) { kaErr = "no_window_manager"; return false; }
            final android.view.View v = new android.view.View(c);
            final android.view.WindowManager.LayoutParams p = new android.view.WindowManager.LayoutParams();
            p.width = 1; p.height = 1;
            try { p.type = android.view.WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY; }
            catch (Throwable e) { p.type = android.view.WindowManager.LayoutParams.TYPE_SYSTEM_ALERT; }
            p.flags = android.view.WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                    | android.view.WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE;
            p.format = android.graphics.PixelFormat.TRANSLUCENT;
            p.gravity = android.view.Gravity.TOP | android.view.Gravity.START;
            p.x = 0; p.y = 200;
            wm.addView(v, p);
            kaWm = wm; kaView = v;
            final android.os.Handler h = new android.os.Handler(android.os.Looper.getMainLooper());
            h.postDelayed(new Runnable() {
                @Override public void run() {
                    try {
                        int s = kaSmall ? 2 : 1;
                        p.width = s; p.height = s; kaSmall = !kaSmall;
                        wm.updateViewLayout(v, p);
                    } catch (Throwable ignored) {}
                    h.postDelayed(this, 500);
                }
            }, 500);
            return true;
        } catch (Throwable e) {
            kaErr = e.getClass().getSimpleName() + ": " + e.getMessage();
            return false;
        }
    }

    private static void clearNodeCache() {
        synchronized (nodeCache) { nodeCache.clear(); }
    }

    private static long rememberNode(AccessibilityNodeInfo n) {
        if (n == null) return 0;
        synchronized (nodeCache) {
            long h = ++nextNodeHandle;
            if (h <= 0) { nextNodeHandle = 1; h = 1; }
            nodeCache.put(h, n);
            return h;
        }
    }

    private static AccessibilityNodeInfo nodeOf(long h) {
        synchronized (nodeCache) { return nodeCache.get(h); }
    }

    private static long lng(String s) {
        try { return Long.parseLong(s.trim()); } catch (Throwable e) { return -1; }
    }

    /** ui.find：找首个匹配控件，缓存并返回 句柄 + 中心/矩形。 */
    private static String uiFind(String by, String val) {
        UiAutomation u = ua();
        if (u == null) return "err no_uiautomation " + uaErr;
        try { u.waitForIdle(200, 1500); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = rootWithRetry(u);
        if (root == null) return "err no_window " + screenHint();
        AccessibilityNodeInfo hit = find(root, by, val);
        if (hit == null) return "err not_found";
        long h = rememberNode(hit);
        Rect r = new Rect();
        hit.getBoundsInScreen(r);
        return "ok " + h + " " + r.centerX() + " " + r.centerY() + " "
                + r.left + " " + r.top + " " + r.right + " " + r.bottom;
    }

    /** 按句柄执行 action（CLICK/LONG_CLICK/SET_TEXT…）；不可用时向上找支持该 action 的祖先。 */
    private static boolean uiHandleAct(long h, int action, String text) {
        AccessibilityNodeInfo n = nodeOf(h);
        if (n == null) return false;
        if (action == AccessibilityNodeInfo.ACTION_SET_TEXT && text != null) {
            Bundle args = new Bundle();
            args.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, text);
            return n.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args);
        }
        AccessibilityNodeInfo t = n;
        while (t != null && (t.getActions() & action) == 0) t = t.getParent();
        if (t == null) t = n;
        return t.performAction(action);
    }
    private static String uiDump() {
        UiAutomation u = ua();
        // 【区分"槽位被占"和"这一帧没树"】。前者要 Go 侧去抢槽位(见 motion 的 reclaim),
        // 后者只是当下取不到,重试即可。都回一个光秃秃的 "err" 时,Go 侧只能瞎退到
        // `uiautomator dump` —— 而槽位被占时那条命令必然也失败,真机上白刷了 20 次进程。
        if (u == null) return "err no_uiautomation " + uaErr;
        try { u.waitForIdle(400, 3000); } catch (Throwable ignored) {}
        // 同样走重建:闲久了那条连接可能已经废了,而缓存让我们永远不重建(见 rootWithRetry)
        AccessibilityNodeInfo root = rootWithRetry(u);
        if (root == null) return "err no_window " + screenHint();
        StringBuilder sb = new StringBuilder("[");
        int[] cnt = {0};
        walk(root, sb, cnt, -1, 0);
        sb.append("]");
        // 原始 JSON 直接回,不再 base64:长度前缀分帧天然支持任意大小(对标 AutoGo,去掉自找的 64KB/×1.33 坑)。
        return "ok " + sb.toString();
    }

    // walk 前序 DFS 扁平化。cnt[0]=下一个扁平索引;parentIdx=父节点扁平索引(-1=根);childIndex=在父中的序号。
    // 除坐标/文本外,补齐【状态位】(供状态选择器)+【parent/index】(供树导航 GetParent/Children)。
    private static void walk(AccessibilityNodeInfo n, StringBuilder sb, int[] cnt, int parentIdx, int childIndex) {
        if (n == null) return;
        Rect r = new Rect();
        n.getBoundsInScreen(r);
        Rect parentBounds = new Rect();
        n.getBoundsInParent(parentBounds);
        int self = cnt[0];
        if (cnt[0]++ > 0) sb.append(',');
        sb.append('{')
          .append("\"text\":\"").append(esc(n.getText())).append("\",")
          .append("\"desc\":\"").append(esc(n.getContentDescription())).append("\",")
          .append("\"id\":\"").append(esc(n.getViewIdResourceName())).append("\",")
          .append("\"class\":\"").append(esc(n.getClassName())).append("\",")
          .append("\"pkg\":\"").append(esc(n.getPackageName())).append("\",")
          .append("\"clickable\":").append(n.isClickable()).append(',')
          .append("\"longClickable\":").append(n.isLongClickable()).append(',')
          .append("\"checkable\":").append(n.isCheckable()).append(',')
          .append("\"checked\":").append(n.isChecked()).append(',')
          .append("\"scrollable\":").append(n.isScrollable()).append(',')
          .append("\"editable\":").append(n.isEditable()).append(',')
          .append("\"enabled\":").append(n.isEnabled()).append(',')
          .append("\"selected\":").append(n.isSelected()).append(',')
          .append("\"focusable\":").append(n.isFocusable()).append(',')
          .append("\"focused\":").append(n.isFocused()).append(',')
          .append("\"password\":").append(n.isPassword()).append(',')
          .append("\"visible\":").append(n.isVisibleToUser()).append(',')
          .append("\"accessibilityFocused\":").append(n.isAccessibilityFocused()).append(',')
          .append("\"multiLine\":").append(n.isMultiLine()).append(',')
          .append("\"dismissable\":").append(n.isDismissable()).append(',')
          .append("\"contextClickable\":").append(n.isContextClickable()).append(',')
          .append("\"drawingOrder\":").append(n.getDrawingOrder()).append(',')
          .append("\"parentX1\":").append(parentBounds.left).append(',').append("\"parentY1\":").append(parentBounds.top).append(',')
          .append("\"parentX2\":").append(parentBounds.right).append(',').append("\"parentY2\":").append(parentBounds.bottom).append(',')
          .append("\"index\":").append(childIndex).append(',')
          .append("\"parent\":").append(parentIdx).append(',')
          .append("\"x1\":").append(r.left).append(',').append("\"y1\":").append(r.top).append(',')
          .append("\"x2\":").append(r.right).append(',').append("\"y2\":").append(r.bottom)
          .append('}');
        for (int k = 0; k < n.getChildCount(); k++) walk(n.getChild(k), sb, cnt, self, k);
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

    /** 找首个匹配控件,向上取支持该 action 的祖先(长按=climb 到 long-clickable),performAction。 */
    private static boolean uiAct2(String by, String val, int action) {
        UiAutomation u = ua();
        if (u == null) return false;
        try { u.waitForIdle(400, 3000); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = u.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo hit = find(root, by, val);
        if (hit == null) return false;
        AccessibilityNodeInfo t = hit;
        while (t != null && (t.getActions() & action) == 0) t = t.getParent();
        AccessibilityNodeInfo target = (t != null) ? t : hit;
        return target.performAction(action);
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
            case "textStartsWith": return t.startsWith(val);
            case "textMatches": try { return t.matches(val); } catch (Throwable e) { return false; }
            case "desc": return d.equals(val);
            case "descContains": return d.contains(val);
            case "id": return id.equals(val) || id.endsWith("/" + val);
            case "idContains": return id.contains(val);
            case "class": return cl.contains(val);
            default: return t.equals(val);
        }
    }
    private static String s(CharSequence c) { return c == null ? "" : c.toString(); }

    /** 滚动:by 为 "-"/空=首个可滚动容器;否则找匹配控件并向上取可滚动祖先。dir:0=向前/下翻,1=向后/上翻。 */
    private static boolean uiScroll(String by, String val, int dir) {
        UiAutomation u = ua();
        if (u == null) return false;
        try { u.waitForIdle(300, 2000); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = u.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo target;
        if (by == null || by.isEmpty() || by.equals("-")) {
            target = findScrollable(root);
        } else {
            AccessibilityNodeInfo hit = find(root, by, val);
            target = hit;
            while (target != null && !target.isScrollable()) target = target.getParent();
            if (target == null) target = findScrollable(root);
        }
        if (target == null) return false;
        int action = (dir == 1)
                ? AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD
                : AccessibilityNodeInfo.ACTION_SCROLL_FORWARD;
        return target.performAction(action);
    }

    private static AccessibilityNodeInfo findScrollable(AccessibilityNodeInfo n) {
        if (n == null) return null;
        if (n.isScrollable()) return n;
        for (int k = 0; k < n.getChildCount(); k++) {
            AccessibilityNodeInfo r = findScrollable(n.getChild(k));
            if (r != null) return r;
        }
        return null;
    }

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

    // ---------- 设备能力(scrcpy 式框架方案)----------
    // 裸 app_process 无 App、无 Context。这里照 scrcpy(Workarounds+FakeContext)在进程内造一个系统 Context,
    // 并把包名伪装成 com.android.shell —— 它正是 shell uid(2000)对应的包名,框架 AppOps 校验(uid↔包名一致)
    // 才会放行"写"类操作(如 MIUI/HyperOS 下用 shell 改音量会被拦,伪装 com.android.shell 后可用)。
    // 走框架 manager(AudioManager/Vibrator/PowerManager)而非 shell 命令:各 ROM/版本 API 签名稳定,
    // 不受 media→cmd media_session、vibrator→vibrator_manager 这类命令改名影响。参考 scrcpy 源。

    private static final String SHELL_PKG = "com.android.shell";
    private static Context fakeCtx;
    private static String ctxErr = ""; // ctx() 失败原因(dev.diag 查)

    private static void prepareShellThread(Class<?> activityThread, Object thread) {
        if (Build.VERSION.SDK_INT >= 31) {
            try {
                Field field = activityThread.getDeclaredField("mConfigurationController");
                field.setAccessible(true);
                if (field.get(thread) == null) {
                    Constructor<?> ctor = Class.forName("android.app.ConfigurationController")
                            .getDeclaredConstructor(Class.forName("android.app.ActivityThreadInternal"));
                    ctor.setAccessible(true);
                    field.set(thread, ctor.newInstance(thread));
                }
            } catch (ReflectiveOperationException | RuntimeException unavailable) {
                android.util.Log.d("AGOV", "ConfigurationController unavailable", unavailable);
            }
        }
        if ("ONYX".equalsIgnoreCase(Build.BRAND)) return;
        try {
            Field bound = activityThread.getDeclaredField("mBoundApplication");
            bound.setAccessible(true);
            if (bound.get(thread) != null) return;
            Class<?> bindData = Class.forName("android.app.ActivityThread$AppBindData");
            Constructor<?> ctor = bindData.getDeclaredConstructor();
            ctor.setAccessible(true);
            Object data = ctor.newInstance();
            Field appInfo = bindData.getDeclaredField("appInfo");
            appInfo.setAccessible(true);
            android.content.pm.ApplicationInfo info = new android.content.pm.ApplicationInfo();
            info.packageName = SHELL_PKG;
            appInfo.set(data, info);
            bound.set(thread, data);
        } catch (ReflectiveOperationException | RuntimeException unavailable) {
            android.util.Log.d("AGOV", "AppBindData unavailable", unavailable);
        }
    }

    /** 造(并缓存)一个伪装成 com.android.shell 的系统 Context;拿不到返回 null(调用方回退 shell)。 */
    static Context ctx() {
        if (fakeCtx != null) return fakeCtx;
        try {
            // getSystemContext 内部会 new Handler,要求本线程有 Looper;裸 app_process 主线程没有,先备一个。
            if (android.os.Looper.myLooper() == null) {
                android.os.Looper.prepareMainLooper();
            }
            Class<?> at = Class.forName("android.app.ActivityThread");
            Constructor<?> ctor = at.getDeclaredConstructor();
            ctor.setAccessible(true);
            Object thread = ctor.newInstance();
            trySetStatic(at, "sCurrentActivityThread", thread);
            trySetBool(at, thread, "mSystemThread", true);
            prepareShellThread(at, thread);
            Method m = at.getDeclaredMethod("getSystemContext");
            m.setAccessible(true);
            Context sys = ThemeCompatibility.getSystemContext(m, thread);
            if (sys == null) {
                ctxErr = "getSystemContext=null";
                return null;
            }
            fakeCtx = new ContextWrapper(sys) {
                @Override public String getPackageName() { return SHELL_PKG; }
                @Override public String getOpPackageName() { return SHELL_PKG; }
                @Override public Context getApplicationContext() { return this; }
                @TargetApi(31)
                @Override public AttributionSource getAttributionSource() {
                    if (Build.VERSION.SDK_INT >= 31) {
                        return new AttributionSource.Builder(Process.myUid()).setPackageName(SHELL_PKG).build();
                    }
                    return super.getAttributionSource();
                }
            };
        } catch (Throwable e) {
            Throwable r = e;
            while (r.getCause() != null && r.getCause() != r) {
                r = r.getCause();
            }
            String where = (r.getStackTrace().length > 0) ? (" @" + r.getStackTrace()[0]) : "";
            ctxErr = r.getClass().getName() + ": " + r.getMessage() + where;
            fakeCtx = null;
        }
        return fakeCtx;
    }

    /** 把 manager 内部的 Context/包名字段改成伪装身份,让框架"写"操作的 AppOps 校验用 com.android.shell。 */
    private static void patchIdentity(Object service) {
        if (service == null) return;
        Context c = ctx();
        for (String fn : new String[]{"mOriginalContext", "mApplicationContext", "mContext"}) {
            Field f = findField(service.getClass(), fn);
            if (f != null && Context.class.isAssignableFrom(f.getType())) {
                try { f.setAccessible(true); f.set(service, c); } catch (Throwable ignore) {}
            }
        }
        for (String fn : new String[]{"mPackageName", "mOpPackageName", "mIdentityPackageName"}) {
            Field f = findField(service.getClass(), fn);
            if (f != null && f.getType() == String.class) {
                try { f.setAccessible(true); f.set(service, SHELL_PKG); } catch (Throwable ignore) {}
            }
        }
    }

    private static Field findField(Class<?> c, String name) {
        for (; c != null; c = c.getSuperclass()) {
            try { return c.getDeclaredField(name); } catch (NoSuchFieldException ignore) {}
        }
        return null;
    }

    private static void trySetStatic(Class<?> cls, String name, Object val) {
        try { Field f = cls.getDeclaredField(name); f.setAccessible(true); f.set(null, val); } catch (Throwable ignore) {}
    }

    private static void trySetBool(Class<?> cls, Object target, String name, boolean val) {
        try { Field f = cls.getDeclaredField(name); f.setAccessible(true); f.setBoolean(target, val); } catch (Throwable ignore) {}
    }

    // stream:3=媒体 5=通知 4=闹钟 2=铃声。
    private static String devVolGet(int stream) {
        Context c = ctx();
        if (c == null) return "err";
        AudioManager am = (AudioManager) c.getSystemService(Context.AUDIO_SERVICE);
        if (am == null) return "err";
        try { return "ok " + am.getStreamVolume(stream) + " " + am.getStreamMaxVolume(stream); }
        catch (Throwable e) { return "err"; }
    }

    private static boolean devVolSet(int stream, int v) {
        Context c = ctx();
        if (c == null) return false;
        AudioManager am = (AudioManager) c.getSystemService(Context.AUDIO_SERVICE);
        if (am == null) return false;
        patchIdentity(am);
        try { am.setStreamVolume(stream, v, 0); return true; } catch (Throwable e) { return false; }
    }

    private static boolean devVibrate(int ms) {
        Context c = ctx();
        if (c == null) return false;
        try {
            Vibrator v;
            if (Build.VERSION.SDK_INT >= 31) {
                VibratorManager vm = (VibratorManager) c.getSystemService(Context.VIBRATOR_MANAGER_SERVICE);
                if (vm == null) return false;
                patchIdentity(vm);
                v = vm.getDefaultVibrator();
            } else {
                v = (Vibrator) c.getSystemService(Context.VIBRATOR_SERVICE);
            }
            if (v == null) return false;
            patchIdentity(v);
            if (Build.VERSION.SDK_INT >= 26) {
                v.vibrate(VibrationEffect.createOneShot(ms, VibrationEffect.DEFAULT_AMPLITUDE));
            } else {
                v.vibrate(ms);
            }
            return true;
        } catch (Throwable e) { return false; }
    }

    /** 取消震动(框架 Vibrator.cancel;对标 AutoGo CancelVibration,但用框架而非已废弃的 sysfs timed_output)。 */
    private static boolean devVibCancel() {
        Context c = ctx();
        if (c == null) return false;
        try {
            Vibrator v;
            if (Build.VERSION.SDK_INT >= 31) {
                VibratorManager vm = (VibratorManager) c.getSystemService(Context.VIBRATOR_MANAGER_SERVICE);
                if (vm == null) return false;
                patchIdentity(vm);
                v = vm.getDefaultVibrator();
            } else {
                v = (Vibrator) c.getSystemService(Context.VIBRATOR_SERVICE);
            }
            if (v == null) return false;
            patchIdentity(v);
            v.cancel();
            return true;
        } catch (Throwable e) { return false; }
    }

    private static String devScreen() {
        Context c = ctx();
        if (c == null) return "err";
        PowerManager pm = (PowerManager) c.getSystemService(Context.POWER_SERVICE);
        if (pm == null) return "err";
        try {
            boolean on = (Build.VERSION.SDK_INT >= 20) ? pm.isInteractive() : pm.isScreenOn();
            return "ok " + on;
        } catch (Throwable e) { return "err"; }
    }

    /** 锁屏是否显示(KeyguardManager)。unlocked = !locked。 */
    private static String devLocked() {
        Context c = ctx();
        if (c == null) return "err";
        KeyguardManager km = (KeyguardManager) c.getSystemService(Context.KEYGUARD_SERVICE);
        if (km == null) return "err";
        try { return "ok " + km.isKeyguardLocked(); } catch (Throwable e) { return "err"; }
    }

    // ---- 保活:framework 唤醒锁 / WiFi 锁 ----
    // 走 PowerManager/WifiManager 的正规锁,底层落到内核 wakeup_source,全机型通用 ——
    // 比只写 /sys/power/wake_lock(老内核接口,新机型可能没有)可靠。持静态引用防被 GC。
    private static PowerManager.WakeLock sWake;
    private static WifiManager.WifiLock sWifi;

    /** 持有/释放 PARTIAL_WAKE_LOCK:息屏 CPU 不 suspend(保活的根)。非引用计数,幂等。 */
    private static boolean pwrWakeLock(boolean on) {
        try {
            Context c = ctx();
            if (c == null) return false;
            PowerManager pm = (PowerManager) c.getSystemService(Context.POWER_SERVICE);
            if (pm == null) return false;
            if (sWake == null) {
                sWake = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "autogov:keepalive");
                sWake.setReferenceCounted(false);
            }
            if (on) { if (!sWake.isHeld()) sWake.acquire(); }
            else    { if (sWake.isHeld()) sWake.release(); }
            return true;
        } catch (Throwable e) { return false; }
    }

    /** 持有/释放 WifiLock(WIFI_MODE_FULL_HIGH_PERF):息屏 WiFi 不进省电轮询。非引用计数,幂等。 */
    private static boolean pwrWifiLock(boolean on) {
        try {
            Context c = ctx();
            if (c == null) return false;
            WifiManager wm = (WifiManager) c.getSystemService(Context.WIFI_SERVICE);
            if (wm == null) return false;
            if (sWifi == null) {
                sWifi = wm.createWifiLock(WifiManager.WIFI_MODE_FULL_HIGH_PERF, "autogov:keepalive");
                sWifi.setReferenceCounted(false);
            }
            if (on) { if (!sWifi.isHeld()) sWifi.acquire(); }
            else    { if (sWifi.isHeld()) sWifi.release(); }
            return true;
        } catch (Throwable e) { return false; }
    }

    /** 在当前焦点输入框上执行 action(复制/剪切/粘贴)。粘贴用系统剪贴板,复制/剪切作用于已选中文本。
     *
     * 【回具体原因,不回布尔】。这条路有四种失败,处理方式互不相同:
     *   no_uiautomation  控件树服务没连上(桥活着也可能这样:另一个进程占着 UiAutomation)→ 重启 agent
     *   no_window        取不到当前窗口(锁屏/黑屏/正在切窗口)                          → 亮屏解锁后重试
     *   no_focus         没有输入焦点                                                  → 先点一下输入框
     *   refused          焦点控件拒绝了这个动作(WebView 输入框常不支持粘贴;剪贴板空也会 false)→ 换逐字输入
     * 只回一个 boolean 的后果实测过:界面上永远显示"失败(桥不可用/无匹配控件/无输入焦点)",
     * 三种可能并列摆着,谁也不知道该做哪一步 —— 等于没有报错。
     * refused 时把焦点控件的类名和 editable 一起带回去,这两个值基本能定位是哪种输入框。 */
    private static String uiFocusAction(int action) {
        UiAutomation u = ua();
        if (u == null) return "err no_uiautomation " + uaErr;
        try { u.waitForIdle(300, 2000); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = rootWithRetry(u);
        if (root == null) return "err no_window " + screenHint();
        AccessibilityNodeInfo focus = root.findFocus(AccessibilityNodeInfo.FOCUS_INPUT);
        // 【把屏幕状态带上】"没有输入焦点"最常见的原因就是屏幕灭着/锁着 ——
        // 设备闲很久之后正是这个状态。只回 no_focus 的话,人会以为是控件树坏了。
        if (focus == null) return "err no_focus " + screenHint();
        if (focus.performAction(action)) return "ok";
        String cls = focus.getClassName() == null ? "?" : focus.getClassName().toString();
        return "err refused cls=" + cls + " editable=" + focus.isEditable();
    }

    /** 设置输入框选区(ACTION_SET_SELECTION)。by/val 为空则作用于当前焦点输入框。 */
    private static boolean uiSetSelection(String by, String val, int start, int end) {
        UiAutomation u = ua();
        if (u == null) return false;
        try { u.waitForIdle(300, 2000); } catch (Throwable ignored) {}
        AccessibilityNodeInfo root = u.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo hit = val.isEmpty()
                ? root.findFocus(AccessibilityNodeInfo.FOCUS_INPUT)
                : find(root, by, val);
        if (hit == null) return false;
        Bundle args = new Bundle();
        args.putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_START_INT, start);
        args.putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_END_INT, end);
        return hit.performAction(AccessibilityNodeInfo.ACTION_SET_SELECTION, args);
    }

    /** 读系统剪贴板文本(ClipboardManager + patchIdentity 伪装 com.android.shell)。-> ok <b64>。
     * 剪贴板【读】走 AppOps OP_READ_CLIPBOARD 严格校验"调用 uid 拥有该包":
     *   - 无root/shell 路径(uid 2000 拥有 com.android.shell):patchIdentity 后可读(通用场景)。
     *   - root 路径(uid 0 不拥有任何应用包):系统必拒,无解——属预期,非 bug。 */
    private static String devClipGet() {
        Context c = ctx();
        if (c == null) return "err";
        try {
            android.content.ClipboardManager cm =
                    (android.content.ClipboardManager) c.getSystemService(Context.CLIPBOARD_SERVICE);
            if (cm == null) return "err";
            patchIdentity(cm); // AppOps 用 com.android.shell 校验(shell 路径必需)
            android.content.ClipData clip = cm.getPrimaryClip();
            String s = "";
            if (clip != null && clip.getItemCount() > 0) {
                CharSequence t = clip.getItemAt(0).coerceToText(c);
                if (t != null) s = t.toString();
            }
            return "ok " + Base64.encodeToString(s.getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
        } catch (Throwable e) {
            return "err";
        }
    }

    /** 写系统剪贴板文本(setPrimaryClip 较宽松,root/shell 都可)。 */
    private static boolean devClipSet(String text) {
        Context c = ctx();
        if (c == null) return false;
        try {
            android.content.ClipboardManager cm =
                    (android.content.ClipboardManager) c.getSystemService(Context.CLIPBOARD_SERVICE);
            if (cm == null) return false;
            patchIdentity(cm);
            cm.setPrimaryClip(android.content.ClipData.newPlainText("", text));
            return true;
        } catch (Throwable e) {
            return false;
        }
    }

    /** 应用显示名(PackageManager.getApplicationLabel);shell 拿不到 label,靠框架。 */
    private static String scriptPackages(boolean includeSystem) throws Exception {
        PackageManager pm = ctx().getPackageManager();
        org.json.JSONArray result = new org.json.JSONArray();
        for (android.content.pm.PackageInfo info : pm.getInstalledPackages(0)) {
            ApplicationInfo app = info.applicationInfo;
            if (app == null) continue;
            boolean system = (app.flags & ApplicationInfo.FLAG_SYSTEM) != 0;
            if (system && !includeSystem) continue;
            String name = info.packageName;
            try { name = String.valueOf(pm.getApplicationLabel(app)); } catch (RuntimeException ignored) {}
            long version = android.os.Build.VERSION.SDK_INT >= 28 ? info.getLongVersionCode() : info.versionCode;
            result.put(new org.json.JSONObject().put("PackageName", info.packageName)
                    .put("AppName", name).put("VersionName", info.versionName == null ? "" : info.versionName)
                    .put("VersionCode", Long.toString(version)).put("IsSystemApp", system).put("Enabled", app.enabled));
        }
        return "ok " + result.toString();
    }

    private static String pkgLabel(String pkg) {
        Context c = ctx();
        if (c == null) return "err";
        try {
            PackageManager pm = c.getPackageManager();
            ApplicationInfo ai = pm.getApplicationInfo(pkg, 0);
            CharSequence label = pm.getApplicationLabel(ai);
            return "ok " + Base64.encodeToString(String.valueOf(label).getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
        } catch (Throwable e) { return "err"; }
    }
}
