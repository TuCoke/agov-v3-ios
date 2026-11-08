package com.autoagent.a11y;

import android.accessibilityservice.AccessibilityService;
import android.accessibilityservice.AccessibilityServiceInfo;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.accessibility.AccessibilityEvent;
import android.view.accessibility.AccessibilityNodeInfo;

import java.util.ArrayList;
import java.util.List;

/**
 * 配对码读取（无障碍）。
 *
 * 【为什么要这个】安卓 11+ 免电脑拿 shell 只有「无线调试 + 一次配对码」一条路，
 * 而那个码只能在系统的配对框还开着时提交。我们离线版实测过三条填码入口全被堵死：
 *   · 悬浮窗 —— 配对框那一屏 mForceHideNonSystemOverlayWindow=true，系统强制隐藏
 *   · 我们自己的输入框 —— 一打开 Settings 就 onStop，配对会话当场作废
 *   · 通知栏内联回复 —— 部分 ROM 压根不渲染输入框
 * 所以只能"不打断那个框"地读：无障碍在后台看设置页的节点树，读到码直接配对，
 * 用户一个字都不用打、一步都不用离开。
 *
 * 只监听 com.android.settings（见 res/xml/accessibility_service_config.xml），
 * 读到就通过 {@link Bridge} 交给界面层去配对。
 */
public class PairCodeService extends AccessibilityService {

    private static final String TAG = "AutoAgentPair";
    private static final String SETTINGS = "com.android.settings";
    /** 窗口内容常分几次刷出来，等它稳一下再读。 */
    private static final long SETTLE_MS = 300;
    private static final int MAX_NODES = 400;
    /** 轮询间隔与窗口：配对是一次性动作，只在最近这段时间里盯着设置页。 */
    private static final long POLL_INTERVAL_MS = 1500;
    private static final long POLL_WINDOW_MS = 10 * 60 * 1000;
    private volatile long pollUntil;

    /** 界面层（OnboardActivity）注册这个来收码；没注册就忽略。 */
    public interface Bridge {
        void onCode(String code, String hostPort);
        void onSeen(boolean codeFound, boolean portFound);
    }

    private static volatile Bridge bridge;
    private static volatile boolean running;

    /**
     * 配对进度（"配对中…""已连接…""配对失败…"），给界面轮询显示。
     *
     * 【为什么配对由服务自己做，而不是交给界面】真机流程是：用户在「设置」里点
     * 「使用配对码配对设备」，那个页面一开，我们的 Activity 就 onPause 了。
     * 如果配对要靠 Activity 里的代码去发起，用户一停在设置页，配对就没人发起 ——
     * 读到了码也没用。所以配对必须由服务在后台自己跑，界面只负责显示进度。
     */
    private static volatile String status = "";
    private static volatile boolean pairing;
    /** 远程操控通道（文件命令驱动无障碍），只在服务存活期间有效。 */
    private RemoteDrive drive;

    public static String status() { return status; }
    public static boolean pairing() { return pairing; }

    private final Handler main = new Handler(Looper.getMainLooper());
    private String lastTried;

    public static void setBridge(Bridge b) { bridge = b; }
    public static boolean isRunning() { return running; }

    @Override
    protected void onServiceConnected() {
        super.onServiceConnected();
        running = true;
        AccessibilityServiceInfo info = getServiceInfo();
        if (info != null) {
            info.eventTypes = AccessibilityEvent.TYPE_WINDOW_STATE_CHANGED
                    | AccessibilityEvent.TYPE_WINDOW_CONTENT_CHANGED;
            info.feedbackType = AccessibilityServiceInfo.FEEDBACK_GENERIC;
            info.flags |= AccessibilityServiceInfo.FLAG_RETRIEVE_INTERACTIVE_WINDOWS;
            setServiceInfo(info);
        }
        Log.i(TAG, "配对码读取服务已连接");
        // 【连上就先读几次】系统常常是"配对框已经开着，我们才被绑定"（App 刚装/刚重开、
        // 用户先点开了配对框）。那种情况下再也不会来新事件，只靠 onAccessibilityEvent
        // 会一直等不到 —— 真机踩过：无障碍已连、码就在屏上、我们一动不动。
        main.postDelayed(readTask, 400);
        main.postDelayed(readTask, 1200);
        main.postDelayed(readTask, 2500);
        // 再挂一个"盯着设置页"的短周期轮询：只在当前活动窗口是设置时真去读，
        // 10 分钟后自动停（配对是一次性动作，不需要长期轮询）。
        pollUntil = System.currentTimeMillis() + POLL_WINDOW_MS;
        main.post(pollTask);

        // 远程操控通道（文件命令）：这台 MIUI 上 adb 注入被拦，改用无障碍代点。
        // 只在服务活着时生效，停止服务即失效。
        try {
            if (drive == null) drive = new RemoteDrive(this);
            drive.start();
            Log.i(TAG, "远程操控通道已启动");
        } catch (Throwable t) {
            Log.w(TAG, "远程操控通道启动失败", t);
        }
    }

    @Override
    public void onDestroy() {
        running = false;
        main.removeCallbacks(readTask);
        main.removeCallbacks(pollTask);
        if (drive != null) { drive.stop(); drive = null; }
        super.onDestroy();
    }

    @Override
    public void onAccessibilityEvent(AccessibilityEvent event) {
        if (event == null) return;
        CharSequence pkg = event.getPackageName();
        if (pkg == null || !SETTINGS.contentEquals(pkg)) return;
        // 设置页有动静就把轮询窗口顺延（用户正在配对）
        pollUntil = System.currentTimeMillis() + POLL_WINDOW_MS;
        // 内容会连着刷好几次，去抖：300ms 后只读一次
        main.removeCallbacks(readTask);
        main.postDelayed(readTask, SETTLE_MS);
    }

    /**
     * 短周期轮询：只在"当前活动窗口是设置"时才读。
     *
     * 为什么需要它：用户点开「使用配对码配对设备」后停在那儿，之后屏幕几乎不再产生事件
     * （那个框是静态的）。只靠事件驱动会在"我们绑定得比框晚"时永远读不到。
     */
    private final Runnable pollTask = new Runnable() {
        @Override
        public void run() {
            if (!running) return;
            if (System.currentTimeMillis() > pollUntil) return;   // 超窗口自动停
            if (isSettingsActive()) {
                readAndMaybePair();
            }
            main.postDelayed(this, POLL_INTERVAL_MS);
        }
    };

    private boolean isSettingsActive() {
        try {
            AccessibilityNodeInfo r = getRootInActiveWindow();
            if (r == null) return false;
            CharSequence p = r.getPackageName();
            return p != null && SETTINGS.contentEquals(p);
        } catch (Throwable t) {
            return false;
        }
    }

    private final Runnable readTask = new Runnable() {
        @Override
        public void run() {
            readAndMaybePair();
        }
    };

    private void readAndMaybePair() {
        // 【这里绝对不能因为"界面不在"就提前返回】
        //
        // bridge 是 OnboardActivity 注册的回调，用户在「设置」里看配对码时那个 Activity 已经
        // onPause、bridge 被置空。而"人在设置页、我们在后台读码"恰恰是唯一需要读码的场景 ——
        // 之前写成 `if (b == null) return;`，等于把唯一该干活的时候排除掉了：
        // 真机表现是配对框开着、码就在屏上、无障碍也连着，我们却一动不动。
        //
        // 现在的分工：界面只是"显示器"（显示进度），配对由服务自己做。
        Bridge b = bridge;

        // 【必须按"每个窗口"分别解析，不能把所有窗口的文字混在一起】
        //
        // 真机踩过：配对码对话框浮在「无线调试」页上面，两层都可见 ——
        // 底下那页有一个 IP:端口（例 192.168.10.195:40665），对话框里还有一个
        // （例 192.168.10.195:40001）。混在一起解析会得到"两个不同的端口"，
        // 按歧义规则直接当没读到，于是配对框开着、码就在屏上，我们一动不动。
        //
        // 按窗口分开解析就对了：对话框那个窗口里只有一组码和端口。
        boolean sawCode = false;
        for (List<String> texts : textsByWindow()) {
            PairScreenParser.Result r = PairScreenParser.parse(texts);
            if (r != null) {
                sawCode = true;
                if (r.code.equals(lastTried)) continue;    // 同一个码不重复试
                lastTried = r.code;
                Log.i(TAG, "读到配对码，开始配对");
                if (b != null) b.onCode(r.code, r.hostPort);
                pairInBackground(r.code, r.hostPort);
                return;
            }
            String codeOnly = PairScreenParser.codeOnly(texts);
            if (codeOnly != null) {
                sawCode = true;
                if (codeOnly.equals(lastTried)) continue;
                lastTried = codeOnly;
                Log.i(TAG, "只读到配对码（端口交给 mDNS），开始配对");
                if (b != null) b.onCode(codeOnly, null);
                pairInBackground(codeOnly, null);
                return;
            }
        }
        if (b != null) b.onSeen(sawCode, false);
    }

    /** 每个设置窗口各自一份文字列表（配对码和它的 IP:端口必须在同一个窗口里）。 */
    private java.util.List<List<String>> textsByWindow() {
        java.util.List<List<String>> out = new java.util.ArrayList<List<String>>();
        try {
            for (AccessibilityNodeInfo root : getRoots()) {
                if (root == null) continue;
                CharSequence p = root.getPackageName();
                if (p == null || !SETTINGS.contentEquals(p)) continue;
                List<String> texts = new ArrayList<String>();
                collect(root, texts);
                if (!texts.isEmpty()) out.add(texts);
            }
        } catch (Exception e) {
            Log.w(TAG, "读设置页失败", e);
        }
        return out;
    }

    /**
     * 在服务里自己完成配对。
     *
     * 【为什么不能等界面来调】用户在「设置」里看配对码时，我们的 Activity 已经 onPause，
     * 界面那侧的代码不会被执行；只有服务还活着。所以配对必须由服务发起。
     */
    private void pairInBackground(final String code, final String hostPort) {
        if (pairing) return;
        pairing = true;
        status = "配对中…";
        final android.content.Context app = getApplicationContext();
        new Thread(new Runnable() {
            @Override
            public void run() {
                boolean ok;
                try {
                    ok = com.autoagent.activator.Activator.wirelessPairAndActivate(
                            app, code, hostPort, new com.autoagent.activator.Activator.Log() {
                                @Override public void log(String s) {
                                    if (s != null && !s.isEmpty()) status = s;
                                }
                            });
                } catch (Throwable t) {
                    Log.w(TAG, "配对异常", t);
                    ok = false;
                }
                status = ok ? "已连接，本机引擎已启动" : "配对失败（码错 / 超时 / 配对窗口已关）";
                pairing = false;
            }
        }).start();
    }

    /** 取所有窗口的根节点；有交互窗口列表就用它，没有就退回当前活动窗口。 */
    private List<AccessibilityNodeInfo> getRoots() {
        List<AccessibilityNodeInfo> out = new ArrayList<AccessibilityNodeInfo>();
        try {
            List<android.view.accessibility.AccessibilityWindowInfo> windows = getWindows();
            if (windows != null && !windows.isEmpty()) {
                for (android.view.accessibility.AccessibilityWindowInfo w : windows) {
                    AccessibilityNodeInfo r = w == null ? null : w.getRoot();
                    if (r != null) out.add(r);
                }
            }
        } catch (Exception ignored) {
        }
        if (out.isEmpty()) {
            try {
                AccessibilityNodeInfo r = getRootInActiveWindow();
                if (r != null) out.add(r);
            } catch (Exception ignored) {
            }
        }
        return out;
    }

    private void collect(AccessibilityNodeInfo root, List<String> out) {
        java.util.ArrayDeque<AccessibilityNodeInfo> q = new java.util.ArrayDeque<AccessibilityNodeInfo>();
        q.add(root);
        int seen = 0;
        while (!q.isEmpty() && seen++ < MAX_NODES) {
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

    @Override
    public void onInterrupt() {
        // 不需要主动中断任何东西：读码是一次性动作
    }
}
