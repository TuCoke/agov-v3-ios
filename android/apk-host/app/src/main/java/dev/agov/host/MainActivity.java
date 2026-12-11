package dev.agov.host;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.graphics.Typeface;
import android.os.Build;
import android.os.Bundle;
import android.provider.Settings;
import android.text.InputFilter;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.webkit.JavascriptInterface;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;
import rikka.shizuku.Shizuku;
import java.io.File;
import java.net.HttpURLConnection;
import java.net.URL;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Single-screen AGOV Cloud mobile host: compact status bar + collapsible activation helper + embedded WebUI.
 * 极简单屏云控宿主：顶部精简状态栏 + 按需展开激活面板（Root 自动 / 无线调试 / 电脑 ADB）+ 主体直接内嵌云控配置页。
 */
public final class MainActivity extends Activity {
    private static final int REQ_SHIZUKU = 1001;
    private static final int REQ_NOTIF = 1002;

    private final ExecutorService executor = Executors.newSingleThreadExecutor();
    private TextView statusBadge;
    private LinearLayout activatePanel;
    private TextView activateHint;
    private TextView logView;
    private WebView webView;
    private Button togglePanelBtn;
    private boolean panelExpanded = false;

    private final Shizuku.OnRequestPermissionResultListener shizukuListener = (reqCode, grantResult) -> {
        if (reqCode == REQ_SHIZUKU) {
            runOnUiThread(() -> {
                if (grantResult == PackageManager.PERMISSION_GRANTED) {
                    doStartScript();
                } else {
                    toast("Shizuku 权限被拒绝");
                }
            });
        }
    };

    @SuppressLint({"SetJavaScriptEnabled", "SetTextI18n"})
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        String verLabel = "";
        try {
            String vn = getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
            if (vn != null && !vn.isEmpty()) {
                verLabel = " v" + vn;
            }
        } catch (Throwable ignored) {
        }
        setTitle("AGOV 云控" + verLabel);

        try {
            Shizuku.addRequestPermissionResultListener(shizukuListener);
        } catch (Throwable ignored) {
        }

        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(Color.parseColor("#0F1115"));

        // --- Compact top bar / 顶部精简状态栏 ---
        LinearLayout topBar = new LinearLayout(this);
        topBar.setOrientation(LinearLayout.HORIZONTAL);
        topBar.setGravity(Gravity.CENTER_VERTICAL);
        topBar.setBackgroundColor(Color.parseColor("#171A21"));
        topBar.setPadding(28, 22, 24, 22);

        statusBadge = new TextView(this);
        statusBadge.setText("● 检测中...");
        statusBadge.setTextColor(Color.parseColor("#8B95A7"));
        statusBadge.setTextSize(14f);
        statusBadge.setTypeface(null, Typeface.BOLD);
        LinearLayout.LayoutParams badgeLp = new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f);
        statusBadge.setLayoutParams(badgeLp);
        topBar.addView(statusBadge);

        togglePanelBtn = makeMiniBtn("激活选项", "#262B36");
        togglePanelBtn.setOnClickListener(v -> setPanelVisible(!panelExpanded));
        topBar.addView(togglePanelBtn);

        Button refreshBtn = makeMiniBtn("刷新", "#3B82F6");
        refreshBtn.setOnClickListener(v -> {
            refreshStateAndWeb();
            toast("已刷新状态");
        });
        topBar.addView(refreshBtn);

        root.addView(topBar);

        // --- Collapsible activation panel (shown automatically only when agent is not running) ---
        // --- 可折叠激活面板（仅在底座未启动时自动展开，已启动时自动收起） ---
        activatePanel = new LinearLayout(this);
        activatePanel.setOrientation(LinearLayout.VERTICAL);
        activatePanel.setBackgroundColor(Color.parseColor("#13161D"));
        activatePanel.setPadding(28, 20, 28, 20);
        activatePanel.setVisibility(View.GONE);

        activateHint = new TextView(this);
        activateHint.setTextColor(Color.parseColor("#CBD5E1"));
        activateHint.setTextSize(12.5f);
        activateHint.setText("支持：Root 自动激活 / 电脑插线自动激活 / 无线调试激活");
        activateHint.setPadding(0, 0, 0, 14);
        activatePanel.addView(activateHint);

        LinearLayout row1 = new LinearLayout(this);
        row1.setOrientation(LinearLayout.HORIZONTAL);
        Button startBtn = makeActionBtn("Root/Shizuku 启动", "#3B82F6");
        startBtn.setOnClickListener(v -> doStartScript());
        row1.addView(startBtn);

        Button devBtn = makeActionBtn("通知栏无线配对激活", "#10B981");
        devBtn.setOnClickListener(v -> startNotificationWirelessPairing());
        row1.addView(devBtn);
        activatePanel.addView(row1);

        LinearLayout row2 = new LinearLayout(this);
        row2.setOrientation(LinearLayout.HORIZONTAL);
        Button autoWirelessBtn = makeActionBtn("已配对无线静默激活", "#1E293B");
        autoWirelessBtn.setOnClickListener(v -> startAutoWirelessActivate());
        row2.addView(autoWirelessBtn);

        Button copyAdbBtn = makeActionBtn("复制电脑 ADB 命令", "#262B36");
        copyAdbBtn.setOnClickListener(v -> copyAdbActivateCmd());
        row2.addView(copyAdbBtn);

        Button shizukuBtn = makeActionBtn("Shizuku", "#262B36");
        shizukuBtn.setOnClickListener(v -> {
            if (!ActivationManager.requestShizukuPermission(REQ_SHIZUKU)) {
                toast("未检测到运行中的 Shizuku，推荐直接用「通知栏无线配对激活」");
            }
        });
        row2.addView(shizukuBtn);
        activatePanel.addView(row2);

        // Inline 6-digit pairing row (works cleanly in HyperOS/MIUI Freeform/Split-Screen when ROM blocks notification RemoteInput).
        // 内嵌 6 位配对码输入行（配合小米自由小窗/分屏使用，绕过澎湃OS屏蔽通知栏输入框的限制）。
        LinearLayout pairRow = new LinearLayout(this);
        pairRow.setOrientation(LinearLayout.HORIZONTAL);
        pairRow.setGravity(Gravity.CENTER_VERTICAL);
        pairRow.setPadding(6, 4, 6, 8);

        EditText codeInput = new EditText(this);
        codeInput.setHint("小窗/分屏直接填 6 位配对码");
        codeInput.setHintTextColor(Color.parseColor("#64748B"));
        codeInput.setTextColor(Color.WHITE);
        codeInput.setBackgroundColor(Color.parseColor("#0B0D12"));
        codeInput.setPadding(20, 14, 20, 14);
        codeInput.setTextSize(13.5f);
        codeInput.setSingleLine(true);
        codeInput.setInputType(InputType.TYPE_CLASS_NUMBER);
        codeInput.setFilters(new InputFilter[]{new InputFilter.LengthFilter(6)});
        LinearLayout.LayoutParams ciLp = new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f);
        ciLp.setMargins(0, 0, 12, 0);
        codeInput.setLayoutParams(ciLp);
        pairRow.addView(codeInput);

        Button pairNowBtn = makeMiniBtn("立即配对", "#10B981");
        pairNowBtn.setOnClickListener(v -> {
            String code = codeInput.getText().toString().trim();
            int port = WirelessPairingService.discoveredPort;
            String host = WirelessPairingService.discoveredHost;
            if (code.length() < 6) {
                toast("请输入 6 位配对码");
                return;
            }
            if (port <= 0) {
                toast("尚未发现配对端口，请先点「通知栏无线配对激活」并打开系统配对码弹窗");
                return;
            }
            statusBadge.setText("● 正在配对端口 " + port + "...");
            statusBadge.setTextColor(Color.parseColor("#60A5FA"));
            executor.execute(() -> {
                String res = AdbConnectionManager.pairAndLaunch(this, host, port, code);
                runOnUiThread(() -> toast("OK".equals(res) ? "✅ 无线配对激活成功！" : res));
                refreshStateAndWeb();
            });
        });
        pairRow.addView(pairNowBtn);
        activatePanel.addView(pairRow);

        logView = new TextView(this);
        logView.setBackgroundColor(Color.parseColor("#0B0D12"));
        logView.setTextColor(Color.parseColor("#94A3B8"));
        logView.setTextSize(10.5f);
        logView.setTypeface(Typeface.MONOSPACE);
        logView.setPadding(16, 12, 16, 12);
        logView.setMaxLines(6);
        logView.setVisibility(View.GONE);
        activatePanel.addView(logView);

        root.addView(activatePanel);

        // --- Embedded WebUI (takes remaining full screen, CORS-unblocked for 127.0.0.1:18821) ---
        // --- 主体内嵌云控配置页（占满剩余屏幕，放行 file:// 访问本机 127.0.0.1:18821） ---
        webView = new WebView(this);
        WebSettings ws = webView.getSettings();
        ws.setJavaScriptEnabled(true);
        ws.setDomStorageEnabled(true);
        ws.setAllowFileAccess(true);
        ws.setAllowFileAccessFromFileURLs(true);
        ws.setAllowUniversalAccessFromFileURLs(true);
        ws.setMixedContentMode(WebSettings.MIXED_CONTENT_ALWAYS_ALLOW);
        webView.setBackgroundColor(Color.parseColor("#0F1115"));
        webView.setWebViewClient(new WebViewClient());
        webView.addJavascriptInterface(new AgovBridge(), "AgovHost");
        LinearLayout.LayoutParams wvLp = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, 0, 1f);
        webView.setLayoutParams(wvLp);
        root.addView(webView);

        setContentView(root);

        // Zero-touch auto-activation on launch: Root/Shizuku first, else silent Wireless ADB if previously paired,
        // and force-restart the agent whenever this APK was freshly upgraded (lastUpdateTime changed).
        // 启动即零人工自动激活：优先 Root/Shizuku，其次若曾无线配对过则静默无线拉起；覆盖安装新 APK 时自动重启替换旧底座进程。
        executor.execute(() -> {
            long curUpdateTime = 0L;
            try {
                curUpdateTime = getPackageManager().getPackageInfo(getPackageName(), 0).lastUpdateTime;
            } catch (Throwable ignored) {
            }
            android.content.SharedPreferences verSp = getSharedPreferences("agov_host_ver", MODE_PRIVATE);
            boolean apkUpgraded = curUpdateTime > 0 && verSp.getLong("last_update_time", 0L) != curUpdateTime;

            boolean alive = ActivationManager.isAgentAlive();
            if (!alive || apkUpgraded) {
                ActivationManager.Mode m = ActivationManager.detectMode();
                if (m != ActivationManager.Mode.NONE) {
                    ActivationManager.startScriptDetailed(this);
                } else if (new File(getFilesDir(), "agov_adb_key.pk8").exists()) {
                    AdbConnectionManager.tryAutoConnectAndLaunch(this);
                }
            }
            if (ActivationManager.isAgentAlive()) {
                if (curUpdateTime > 0) {
                    verSp.edit().putLong("last_update_time", curUpdateTime).apply();
                }
                ApkChannelReader.syncPresetIfNeeded(this);
            }
            refreshStateAndWeb();
        });
    }

    private void setPanelVisible(boolean visible) {
        panelExpanded = visible;
        activatePanel.setVisibility(visible ? View.VISIBLE : View.GONE);
        togglePanelBtn.setText(visible ? "收起" : "激活选项");
    }

    private void refreshStateAndWeb() {
        executor.execute(() -> {
            boolean alive = ActivationManager.isAgentAlive();
            if (alive) {
                ApkChannelReader.applyPresetIfUnbound(this);
            }
            ActivationManager.Mode mode = ActivationManager.detectMode();
            boolean hasRootPage = alive && checkAgentRootPage();
            String logTail = ActivationManager.readLogTail(this, 8);
            runOnUiThread(() -> {
                if (alive) {
                    statusBadge.setText("● 底座运行中 (127.0.0.1:18821)");
                    statusBadge.setTextColor(Color.parseColor("#22C55E"));
                    setPanelVisible(false);
                } else {
                    String modeHint = mode == ActivationManager.Mode.ROOT ? "Root 已就绪，点一键启动"
                            : (mode == ActivationManager.Mode.SHIZUKU ? "Shizuku 已就绪，点一键启动"
                            : "无 Root：插电脑 USB 自动激活，或点「打开无线调试」在电脑端配对激活");
                    statusBadge.setText("○ 底座未启动");
                    statusBadge.setTextColor(Color.parseColor("#F59E0B"));
                    activateHint.setText(modeHint);
                    setPanelVisible(true);
                }
                if (alive) {
                    logView.setVisibility(View.GONE);
                } else if (logTail != null && !logTail.startsWith("(暂无")) {
                    logView.setText(logTail);
                    logView.setVisibility(View.VISIBLE);
                }
                String targetUrl = hasRootPage ? "http://127.0.0.1:18821/" : "file:///android_asset/webui/ui.html";
                webView.loadUrl(targetUrl);
            });
        });
    }

    private boolean checkAgentRootPage() {
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL("http://127.0.0.1:18821/").openConnection();
            conn.setConnectTimeout(500);
            conn.setReadTimeout(500);
            conn.setRequestMethod("GET");
            int code = conn.getResponseCode();
            return code >= 200 && code < 300;
        } catch (Throwable ignored) {
            return false;
        } finally {
            if (conn != null) conn.disconnect();
        }
    }

    private void doStartScript() {
        statusBadge.setText("● 正在启动底座...");
        statusBadge.setTextColor(Color.parseColor("#60A5FA"));
        executor.execute(() -> {
            ActivationManager.StartResult res = ActivationManager.startScriptDetailed(this);
            runOnUiThread(() -> {
                toast(res.message);
                if (res.logTail != null && !res.logTail.isEmpty()) {
                    logView.setText(res.logTail);
                    logView.setVisibility(View.VISIBLE);
                }
            });
            refreshStateAndWeb();
        });
    }

    private void startNotificationWirelessPairing() {
        if (Build.VERSION.SDK_INT < 30) {
            toast("当前系统低于 Android 11，无系统无线调试配对功能，请使用 Root 或电脑 USB 激活");
            return;
        }
        if (Build.VERSION.SDK_INT >= 33
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, REQ_NOTIF);
            toast("请先允许通知权限，以便在通知栏输入 6 位配对码");
            return;
        }
        Intent svc = new Intent(this, WirelessPairingService.class);
        svc.setAction(WirelessPairingService.ACTION_START_SEARCH);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            startForegroundService(svc);
        } else {
            startService(svc);
        }
        try {
            startActivity(new Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS));
            toast("请进入「无线调试 → 使用配对码配对」，在通知栏直接输入 6 位码（小米需原生通知样式）");
        } catch (Throwable e) {
            try {
                startActivity(new Intent(Settings.ACTION_SETTINGS));
            } catch (Throwable ignored) {
            }
            toast("请进入 系统设置 → 开发者选项 → 无线调试");
        }
    }

    private void startAutoWirelessActivate() {
        statusBadge.setText("● 正在尝试无线调试静默激活...");
        statusBadge.setTextColor(Color.parseColor("#60A5FA"));
        executor.execute(() -> {
            String res = AdbConnectionManager.tryAutoConnectAndLaunch(this);
            runOnUiThread(() -> {
                if ("OK".equals(res)) {
                    toast("无线调试静默激活成功！");
                } else {
                    toast(res);
                }
            });
            refreshStateAndWeb();
        });
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, String[] permissions, int[] grantResults) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == REQ_NOTIF && grantResults.length > 0
                && grantResults[0] == PackageManager.PERMISSION_GRANTED) {
            startNotificationWirelessPairing();
        }
    }

    private void copyAdbActivateCmd() {
        String nativeLibDir = getApplicationInfo().nativeLibraryDir;
        File bin = new File(nativeLibDir, "libagov_script.so");
        String cmd = "adb shell \"nohup env LD_LIBRARY_PATH=" + nativeLibDir
                + " " + bin.getAbsolutePath() + " >/data/local/tmp/agov-agent.log 2>&1 </dev/null &\"";
        ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm != null) {
            cm.setPrimaryClip(ClipData.newPlainText("AGOV ADB Activate", cmd));
            toast("已复制电脑 ADB 激活命令");
        }
    }

    private Button makeMiniBtn(String text, String bgHex) {
        Button b = new Button(this);
        b.setText(text);
        b.setAllCaps(false);
        b.setTextSize(12f);
        b.setTextColor(Color.WHITE);
        b.setBackgroundColor(Color.parseColor(bgHex));
        b.setPadding(22, 10, 22, 10);
        b.setMinimumHeight(0);
        b.setMinHeight(0);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.WRAP_CONTENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        lp.setMargins(12, 0, 0, 0);
        b.setLayoutParams(lp);
        return b;
    }

    private Button makeActionBtn(String text, String bgHex) {
        Button b = new Button(this);
        b.setText(text);
        b.setAllCaps(false);
        b.setTextSize(12.5f);
        b.setTextColor(Color.WHITE);
        b.setBackgroundColor(Color.parseColor(bgHex));
        b.setPadding(16, 16, 16, 16);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f);
        lp.setMargins(6, 0, 6, 12);
        b.setLayoutParams(lp);
        return b;
    }

    private void toast(String msg) {
        Toast.makeText(this, msg, Toast.LENGTH_SHORT).show();
    }

    @Override
    protected void onDestroy() {
        super.onDestroy();
        try {
            Shizuku.removeRequestPermissionResultListener(shizukuListener);
        } catch (Throwable ignored) {
        }
        executor.shutdownNow();
    }

    private final class AgovBridge {
        @JavascriptInterface
        public void refresh() {
            refreshStateAndWeb();
        }

        @JavascriptInterface
        public int apkctlPort() {
            return ApkCtlServer.PORT;
        }

        @JavascriptInterface
        public String presetJson() {
            String p = ApkChannelReader.readPresetJson(MainActivity.this);
            return p != null ? p : "";
        }
    }
}
