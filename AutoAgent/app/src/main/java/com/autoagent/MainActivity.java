package com.autoagent;

import android.app.Activity;
import android.app.NotificationManager;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.BatteryManager;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.PowerManager;
import android.provider.Settings;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.SeekBar;
import android.widget.TextView;
import android.widget.Toast;

import com.autoagent.overlay.OverlayService;

/** 配置 + 启停 + 状态。壳的门面(轻量美化:顶栏状态药丸 + 状态卡 + 圆角配置卡)。 */
public class MainActivity extends Activity {
    private static final int OK = 0xFF10B981, OFF = 0xFF9CA3AF, MUTED = 0xFF6B7280;

    private EditText etServer, etToken, etDevice;
    private CheckBox cbKeep, cbAuto;
    private TextView tvPill, dotAgent, tvAgent, tvMeta, tvConn;
    private LinearLayout permBox;

    private final Handler ui = new Handler(Looper.getMainLooper());
    private Runnable autoRefresh;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        setContentView(R.layout.activity_main);
        etServer = findViewById(R.id.etServer);
        etToken = findViewById(R.id.etToken);
        etDevice = findViewById(R.id.etDevice);
        cbKeep = findViewById(R.id.cbKeep);
        cbAuto = findViewById(R.id.cbAuto);
        tvPill = findViewById(R.id.tvPill);
        dotAgent = findViewById(R.id.dotAgent);
        tvAgent = findViewById(R.id.tvAgent);
        tvMeta = findViewById(R.id.tvMeta);
        tvConn = findViewById(R.id.tvConn);
        permBox = findViewById(R.id.permBox);

        etServer.setText(Config.server(this));
        etToken.setText(Config.token(this));
        etDevice.setText(Config.deviceId(this));
        cbKeep.setChecked(Config.keepAlive(this));
        cbAuto.setChecked(Config.autoStart(this));

        ((Button) findViewById(R.id.btnStart)).setOnClickListener(v -> start());
        ((Button) findViewById(R.id.btnStop)).setOnClickListener(v -> stop());
        ((Button) findViewById(R.id.btnOverlay)).setOnClickListener(v -> {
            ensureOverlay();
            startService(new Intent(this, OverlayService.class));
        });
        ((Button) findViewById(R.id.btnRefresh)).setOnClickListener(v -> refresh());
        ((Button) findViewById(R.id.btnActivate)).setOnClickListener(v -> activate());

        // 悬浮窗滑块:大小 / 字号 / 透明度(拖动即存 Config;悬浮窗每 1.5s 读 Config 近实时跟随)
        SeekBar sbSize = findViewById(R.id.sbSize);
        sbSize.setProgress(Config.overlaySizeProg(this));
        sbSize.setOnSeekBarChangeListener(new SimpleSeek() {
            @Override public void onProgressChanged(SeekBar s, int v, boolean u) { Config.setOverlaySizeProg(MainActivity.this, v); }
        });
        SeekBar sbFont = findViewById(R.id.sbFont);
        sbFont.setProgress(Config.overlayFontProg(this));
        sbFont.setOnSeekBarChangeListener(new SimpleSeek() {
            @Override public void onProgressChanged(SeekBar s, int v, boolean u) { Config.setOverlayFontProg(MainActivity.this, v); }
        });
        SeekBar sbAlpha = findViewById(R.id.sbAlpha);
        sbAlpha.setProgress(Config.overlayAlphaProg(this));
        sbAlpha.setOnSeekBarChangeListener(new SimpleSeek() {
            @Override public void onProgressChanged(SeekBar s, int v, boolean u) { Config.setOverlayAlphaProg(MainActivity.this, v); }
        });
    }

    /** SeekBar 监听骨架:只关心进度变化,省掉 start/stop 样板。 */
    private abstract static class SimpleSeek implements SeekBar.OnSeekBarChangeListener {
        @Override public void onStartTrackingTouch(SeekBar s) {}
        @Override public void onStopTrackingTouch(SeekBar s) {}
    }

    @Override
    protected void onResume() {
        super.onResume();
        // 每 3s 自动刷新状态(在前台时)
        autoRefresh = new Runnable() {
            @Override public void run() {
                refresh();
                ui.postDelayed(this, 3000);
            }
        };
        ui.post(autoRefresh);
    }

    @Override
    protected void onPause() {
        super.onPause();
        if (autoRefresh != null) ui.removeCallbacks(autoRefresh);
    }

    private void saveCfg() {
        Config.save(this,
                etServer.getText().toString(), etToken.getText().toString(),
                etDevice.getText().toString(), cbAuto.isChecked(), cbKeep.isChecked());
    }

    private void start() {
        if (etServer.getText().toString().trim().isEmpty()) { toast("先填服务端地址"); return; }
        saveCfg();
        ensureOverlay();
        AgentService.startSelf(this);
        startService(new Intent(this, OverlayService.class));
        toast("已启动(部署+拉起 agent)");
        ui.postDelayed(this::refresh, 2500);
    }

    private void stop() {
        AgentService.stopAll(this);
        stopService(new Intent(this, OverlayService.class));
        toast("已停止");
        ui.postDelayed(this::refresh, 1500);
    }

    /** 免电脑激活:先试 root / adb-tcp(非交互);不行且安卓11+ 则跳无线调试配对页。 */
    private void activate() {
        if (etServer.getText().toString().trim().isEmpty()) { toast("先填服务端地址"); return; }
        saveCfg();
        toast("激活中…(试 root / adb-tcp)");
        new Thread(() -> {
            String route = com.autoagent.activator.Activator.tryAuto(this, s -> ui.post(() -> toast(s)));
            if (route != null) {
                ui.post(() -> { toast("已激活(" + route + ")"); refresh(); });
                return;
            }
            if (com.autoagent.activator.Activator.wirelessSupported()) {
                ui.post(() -> startActivity(new Intent(this, com.autoagent.activator.PairingActivity.class)));
            } else {
                ui.post(() -> toast("免电脑激活不可用:需 root、或已开 adb-tcp、或安卓11+ 无线调试"));
            }
        }, "activate").start();
    }

    /** 悬浮窗权限:root 下 selfGrant 已授;没授就跳系统授权页(引导)。 */
    private void ensureOverlay() {
        if (Build.VERSION.SDK_INT >= 23 && !Settings.canDrawOverlays(this)) {
            try {
                startActivity(new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION,
                        Uri.parse("package:" + getPackageName())));
            } catch (Exception ignored) {}
        }
    }

    private int battery() {
        try {
            Intent bs = registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
            if (bs == null) return -1;
            int lvl = bs.getIntExtra(BatteryManager.EXTRA_LEVEL, -1);
            int scl = bs.getIntExtra(BatteryManager.EXTRA_SCALE, 100);
            return (lvl < 0 || scl <= 0) ? -1 : lvl * 100 / scl;
        } catch (Exception e) { return -1; }
    }

    /** 从端点 URL 提取 主机 + 连接方式(ADB/USB · LAN · 公网)。 */
    private String[] connInfo(String ep) {
        String h = ep;
        int s = h.indexOf("://"); if (s >= 0) h = h.substring(s + 3);
        int slash = h.indexOf('/'); if (slash >= 0) h = h.substring(0, slash);
        int colon = h.indexOf(':'); if (colon >= 0) h = h.substring(0, colon);
        String type;
        if (h.equals("127.0.0.1") || h.equalsIgnoreCase("localhost")) type = "ADB/USB";
        else if (h.startsWith("192.168.") || h.startsWith("10.") || h.startsWith("172.")) type = "LAN/WiFi";
        else type = "公网";
        return new String[]{h, type};
    }

    // ---- 权限检查 ----
    private boolean pOverlay() { return Build.VERSION.SDK_INT < 23 || Settings.canDrawOverlays(this); }
    private boolean pBattOpt() {
        if (Build.VERSION.SDK_INT < 23) return true;
        PowerManager pm = (PowerManager) getSystemService(POWER_SERVICE);
        return pm != null && pm.isIgnoringBatteryOptimizations(getPackageName());
    }
    private boolean pNotif() {
        try {
            NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
            return nm == null || nm.areNotificationsEnabled();
        } catch (Exception e) { return false; }
    }
    private boolean pAccessibility() {
        try {
            String s = Settings.Secure.getString(getContentResolver(), Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES);
            return s != null && s.contains(getPackageName());
        } catch (Exception e) { return false; }
    }
    private boolean pSecureSettings() {
        if (Build.VERSION.SDK_INT < 23) return true;
        return checkSelfPermission(android.Manifest.permission.WRITE_SECURE_SETTINGS) == PackageManager.PERMISSION_GRANTED;
    }

    private void addPerm(String name, boolean ok) {
        TextView t = new TextView(this);
        t.setText((ok ? "✓  " : "✗  ") + name);
        t.setTextColor(ok ? OK : OFF);
        t.setTextSize(14);
        int pad = (int) (4 * getResources().getDisplayMetrics().density);
        t.setPadding(0, pad, 0, pad);
        permBox.addView(t);
    }

    private void refresh() {
        new Thread(() -> {
            boolean root = Shell.hasRoot();
            // root 用 su pgrep;无 root 读 agent 心跳文件 mtime(免 adb、可靠,不再误报"未运行")
            boolean running = root ? AgentLauncher.running() : com.autoagent.activator.Assets.agentAlive(this);
            String ep = (running && root) ? AgentLauncher.connectedEndpoint() : "";
            int bat = battery();
            String abi = AgentDeployer.deviceAbi();
            // 权限(读系统状态,可在子线程)
            boolean pOverlay = pOverlay(), pBatt = pBattOpt(), pNotif = pNotif(), pSecure = pSecureSettings();
            int tcpPort = com.autoagent.activator.Activator.adbTcpPort();
            boolean wireless = com.autoagent.activator.Activator.wirelessSupported();

            String meta = "root " + (root ? "✓" : "✗") + "   ·   abi " + abi
                    + (bat >= 0 ? "   ·   电池 " + bat + "%" : "");
            String conn;
            if (!running) conn = "连接:未运行";
            else if (ep.isEmpty()) conn = "连接:连接中…";
            else { String[] ci = connInfo(ep); conn = "连到 " + ci[0] + "  (" + ci[1] + ")"; }

            runOnUiThread(() -> {
                tvPill.setText(running ? "运行中" : "未运行");
                dotAgent.setTextColor(running ? OK : OFF);
                tvAgent.setText(running ? "运行中" : "未运行");
                tvAgent.setTextColor(running ? OK : OFF);
                tvMeta.setText(meta);
                tvMeta.setTextColor(MUTED);
                tvConn.setText(conn);

                permBox.removeAllViews();
                addPerm("root (su)", root);
                addPerm("悬浮窗", pOverlay);
                addPerm("电池优化白名单", pBatt);
                addPerm("通知", pNotif);
                addPerm("写系统设置 (WRITE_SECURE_SETTINGS)", pSecure);
                addPerm(tcpPort > 0 ? ("adb-tcp 端口 :" + tcpPort + "(可免电脑直连)") : "adb-tcp 端口(未开)", tcpPort > 0);
                addPerm("无线调试可用 (安卓11+)", wireless);
            });
        }).start();
    }

    private void toast(String m) { Toast.makeText(this, m, Toast.LENGTH_SHORT).show(); }
}
