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

    // 一键预设:本地(adb reverse 隧道)/ 公网(frp 域名,https→wss)
    private static final String LOCAL_SERVER = "ws://127.0.0.1:9091/agent";
    private static final String PUBLIC_SERVER = "wss://frpc.api-y.cn/agent";
    private static final String PUBLIC_TOKEN = "xx123";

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

        // adb 带参配置走【Activity】而非后台 Service:MIUI 会剥离后台 Service 启动 intent 的 extras
        // (实测 am start-foreground-service --es server 不生效),但 Activity 的 extras 不被剥、还会唤起应用。
        //   adb shell am start -n com.autoagent/.MainActivity --es server ws://ip:9091/agent [--es token x] [--es deviceId y] [--ez start true]
        maybeApplyIntentConfig(getIntent());

        ((Button) findViewById(R.id.btnStart)).setOnClickListener(v -> start());
        ((Button) findViewById(R.id.btnStop)).setOnClickListener(v -> stop());
        // 悬浮窗按钮是开关:原来只 start 不 stop,开了就再也关不掉
        //(唯一能关它的是「停止」,但那会把 agent 一起停掉)。
        ((Button) findViewById(R.id.btnOverlay)).setOnClickListener(v -> {
            if (OverlayService.running) {
                stopService(new Intent(this, OverlayService.class));
                toast("悬浮窗已关闭");
                ui.postDelayed(this::refreshOverlayBtn, 300);
                return;
            }
            // 授权可能要走 su(阻塞),放子线程;起服务回主线程
            new Thread(() -> {
                ensureOverlay();
                ui.post(() -> {
                    startService(new Intent(this, OverlayService.class));
                    // 起完等一下再看:服务可能因为没权限而 onCreate 里就自己停了,
                    // 那种情况以前完全无声无息,现在把失败原因显式告诉用户。
                    ui.postDelayed(() -> {
                        refreshOverlayBtn();
                        if (OverlayService.running) {
                            toast("悬浮窗已开启(拖到底部 ✕ 可关闭)");
                        } else {
                            toast(OverlayService.lastError.isEmpty()
                                    ? "悬浮窗启动失败" : OverlayService.lastError);
                        }
                    }, 700);
                });
            }).start();
        });
        refreshOverlayBtn();
        ((Button) findViewById(R.id.btnRefresh)).setOnClickListener(v -> refresh());
        ((Button) findViewById(R.id.btnActivate)).setOnClickListener(v -> activate());

        // 一键切服务端:公网(自动填 frp 域名 + token)/ 本地(回环,配 adb reverse)
        //
        // 切换【必须重起 agent】。只 saveCfg 的话,跑着的 agent 还连着旧地址,
        // 界面却已经弹出"已切公网" —— 用户反复点也切不过去,还查不出原因。
        // start() 会保存配置 + 重新激活(脚本先 pkill 旧 agent 再用新配置起),并如实回报结果。
        ((Button) findViewById(R.id.btnPublic)).setOnClickListener(v -> {
            etServer.setText(PUBLIC_SERVER);
            if (etToken.getText().toString().trim().isEmpty()) etToken.setText(PUBLIC_TOKEN);
            toast("切公网中…");
            start();
        });
        ((Button) findViewById(R.id.btnLocal)).setOnClickListener(v -> {
            etServer.setText(LOCAL_SERVER);
            toast("切本地中…");
            start();
        });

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

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        maybeApplyIntentConfig(intent);
    }

    /** adb 带参配置(Activity extras 在 MIUI 上可靠):有 server 就写入 Config + 回填输入框;带 start=true 则直接启动。 */
    private void maybeApplyIntentConfig(Intent it) {
        if (it == null || !it.hasExtra("server")) return;
        String server = strExtra(it, "server", Config.server(this));
        String token = strExtra(it, "token", Config.token(this));
        String dev = strExtra(it, "deviceId", Config.deviceId(this));
        boolean auto = it.hasExtra("autoStart") ? it.getBooleanExtra("autoStart", true) : cbAuto.isChecked();
        boolean keep = it.hasExtra("keepAlive") ? it.getBooleanExtra("keepAlive", true) : cbKeep.isChecked();
        Config.save(this, server, token, dev, auto, keep);
        etServer.setText(server);
        etToken.setText(token);
        etDevice.setText(dev);
        cbAuto.setChecked(auto);
        cbKeep.setChecked(keep);
        toast("已配置: " + server);
        if (it.getBooleanExtra("start", false)) start();
    }

    private static String strExtra(Intent i, String k, String dft) {
        String v = i.getStringExtra(k);
        return (v == null || v.isEmpty()) ? dft : v;
    }

    private void saveCfg() {
        Config.save(this,
                etServer.getText().toString(), etToken.getText().toString(),
                etDevice.getText().toString(), cbAuto.isChecked(), cbKeep.isChecked());
    }

    private void start() {
        if (etServer.getText().toString().trim().isEmpty()) { toast("先填服务端地址"); return; }
        saveCfg();
        toast("启动中…");
        // ensureOverlay 可能走 su(阻塞),不能留在主线程,否则有 ANR 风险
        new Thread(() -> {
            ensureOverlay();
            // 必须显式重新激活,不能只 startSelf。
            //
            // 服务若已在跑,onStartCommand 里 worker != null → run() 不会再执行 →
            // tryAuto 不会被调用 → agent 继续用【旧参数】跑着,而界面已经弹了"已启动"。
            // 改服务器地址后切不过去就是这么来的:配置存下了,agent 却从没重启过。
            // tryAuto 内部的脚本会先 pkill 旧 agent,再用当前 Config 起新的。
            String route = com.autoagent.activator.Activator.tryAuto(this, null);
            ui.post(() -> {
                AgentService.startSelf(this);
                startService(new Intent(this, OverlayService.class));
                if (route != null) {
                    toast("已启动(" + route + ")");
                } else {
                    // 没有可用通道就如实说 —— 以前这里无条件报成功,用户无从知道配置压根没生效
                    toast("启动失败:没有 root,也没有可用的 adb 通道。请先点「激活」");
                }
                ui.postDelayed(this::refresh, 2500);
            });
        }).start();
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
                // 通知 RemoteInput 配对(对标 AutoGo/Shizuku):独立 Activity 会被系统配对框遮挡,故走通知栏内联填码。
                // 填码入口在通知栏,所以必须先有通知权限;没有就先申请+引导,别急着发(否则首条通知被丢)。
                ui.post(() -> {
                    if (!notifEnabled()) {
                        ensureNotifPerm();
                        toast("填码入口在通知栏——请先允许本应用通知,再点一次「无线配对」");
                        return;
                    }
                    com.autoagent.activator.WirelessPairing.start(this);
                    toast("已发配对通知:开无线调试→点『使用配对码配对设备』→下拉通知填码");
                });
            } else {
                ui.post(() -> toast("免电脑激活不可用:需 root、或已开 adb-tcp、或安卓11+ 无线调试"));
            }
        }, "activate").start();
    }

    /** 本应用通知是否开着(MIUI 默认可能关;A13+ 还需 POST_NOTIFICATIONS)。 */
    private boolean notifEnabled() {
        try {
            NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
            return nm != null && nm.areNotificationsEnabled();
        } catch (Exception e) {
            return true;
        }
    }

    /** 安卓13+ 通知需运行时授权;没授就请求(否则无线配对的通知发不出来,填码入口就没了)。 */
    private void ensureNotifPerm() {
        if (Build.VERSION.SDK_INT >= 33
                && checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            try {
                requestPermissions(new String[]{android.Manifest.permission.POST_NOTIFICATIONS}, 1001);
            } catch (Exception ignored) {
            }
        }
    }

    /** 按钮文案跟随悬浮窗开关状态 —— 悬浮窗也可能是被拖到 ✕ 关掉的,App 这边要同步。 */
    private void refreshOverlayBtn() {
        Button b = findViewById(R.id.btnOverlay);
        if (b != null) b.setText(OverlayService.running ? "关闭悬浮窗" : "悬浮窗");
    }

    /**
     * 悬浮窗权限。注意可能阻塞(su),别在主线程调。
     *
     * 有 root 就直接用 appops 授:MIUI 这类 ROM 把 SYSTEM_ALERT_WINDOW 默认设成 ignore,
     * 而 Settings.canDrawOverlays() 仍可能返回 true —— 只靠系统 API 判断会漏,
     * 结果是跳不出授权页、悬浮窗也起不来(真机上踩过)。
     */
    private void ensureOverlay() {
        if (Shell.hasRoot()) {
            Shell.su("appops set " + getPackageName() + " SYSTEM_ALERT_WINDOW allow");
            return;
        }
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

    /**
     * 版本行:让"设备上跑的到底是不是最新那个 agent"一眼可见。
     *
     * 为什么需要:APK 每次启动都会用 assets 里的 agent 覆盖 /data/local/tmp,
     * 手动推上去的新版会被悄悄换回旧版,而两者日志长得一模一样 ——
     * 之前只能靠比对文件字节数才发现,排查一次要花不少时间。
     *
     * 版本号用【字节数】而不是 versionName:后者固定不变区分不了每次构建,
     * 而 agent 每次编译出来的大小几乎必然不同,天然就是指纹。
     */
    private String versionLine() {
        String apkTime = "?";
        try {
            long t = getPackageManager().getPackageInfo(getPackageName(), 0).lastUpdateTime;
            apkTime = new java.text.SimpleDateFormat("MM-dd HH:mm", java.util.Locale.US)
                    .format(new java.util.Date(t));
        } catch (Exception ignored) {
        }
        long inApk = assetAgentSize(), onDev = runningAgentSize();
        StringBuilder sb = new StringBuilder("APK ").append(apkTime);
        if (onDev <= 0) {
            sb.append("   ·   agent 版本未知");
            if (inApk > 0) sb.append("(包内 ").append(inApk).append(")");
        } else {
            sb.append("   ·   agent ").append(onDev);
            if (inApk > 0 && inApk != onDev) {
                sb.append(" ⚠ 包内 ").append(inApk).append(",点「启动」重新部署");
            } else if (inApk > 0) {
                sb.append(" ✓");
            }
        }
        return sb.toString();
    }

    /** APK 内置 agent.bin 的字节数。assets 里的 .so/.bin 是不压缩存的,可直接取长度。 */
    private long assetAgentSize() {
        try (android.content.res.AssetFileDescriptor fd =
                     getAssets().openFd(AgentDeployer.assetAbi(this) + "/agent.bin")) {
            return fd.getLength();
        } catch (Exception e) {
            return -1;
        }
    }

    /**
     * 从 agent 日志里取它自报的构建指纹(agent 启动时会打 "[build] 本体 N 字节")。
     *
     * 两条部署路径的日志落点不同,都要覆盖:
     *   无 root(Activator/Assets)→ 写到 app 外部私有目录,直接可读;
     *   root  (AgentLauncher)     → 写到 /data/local/tmp,app 无权读,得借 su。
     * 只读前者的话,root 机上永远显示"版本未知"(真机上踩过)。
     */
    private long runningAgentSize() {
        java.io.File ext = getExternalFilesDir(null);
        if (ext != null) {
            long v = parseBuildSize(tailOf(new java.io.File(ext, "agent.log")));
            if (v > 0) return v;
        }
        // 注意:本方法只在 refresh() 的子线程里调,su 不会卡主线程
        return parseBuildSize(Shell.su("grep -a '\\[build\\]' " + AgentDeployer.TMP + "/agent.log | tail -1"));
    }

    /** 取日志文本里最后一次自报的字节数;取不到返回 -1。 */
    private long parseBuildSize(String s) {
        if (s == null || s.isEmpty()) return -1;
        java.util.regex.Matcher m = java.util.regex.Pattern
                .compile("\\[build\\] 本体 (\\d+) 字节").matcher(s);
        long v = -1;
        while (m.find()) v = Long.parseLong(m.group(1)); // 取最后一次启动的
        return v;
    }

    /** 读文件尾部 16KB —— 日志会长到几 MB,整读会拖慢刷新。 */
    private String tailOf(java.io.File f) {
        if (f == null || !f.exists()) return "";
        try (java.io.RandomAccessFile raf = new java.io.RandomAccessFile(f, "r")) {
            long len = raf.length();
            long from = Math.max(0, len - 16 * 1024);
            raf.seek(from);
            byte[] buf = new byte[(int) (len - from)];
            raf.readFully(buf);
            return new String(buf, "UTF-8");
        } catch (Exception e) {
            return "";
        }
    }

    private void refresh() {
        new Thread(() -> {
            boolean root = Shell.hasRoot();
            // 运行态 + 连接端点:root 用 su pgrep + 读 agent.log;无 root 读 agent 写的状态文件(mtime 判活 + JSON 里的 up/server)
            boolean running, up;
            String ep;
            if (root) {
                running = AgentLauncher.running(this);
                up = running;
                ep = running ? AgentLauncher.connectedEndpoint(this) : "";
            } else {
                com.autoagent.activator.Assets.Status st = com.autoagent.activator.Assets.readStatus(this);
                running = st != null && st.alive;
                up = st != null && st.up;
                ep = st != null ? st.server : "";
            }
            // 注:不再"自动回填 + 覆盖 Config"——配置以用户显式设置为准(对标 AutoGo 的 server.txt 显式配置)。
            // 之前那样每 3s 用当前连上的端点覆盖 Config,会把用户填的公网地址冲成回环/LAN。连接端点只在下方"连到 X"行展示。
            int bat = battery();
            String abi = AgentDeployer.deviceAbi();
            // 权限(读系统状态,可在子线程)
            boolean pOverlay = pOverlay(), pBatt = pBattOpt(), pNotif = pNotif(), pSecure = pSecureSettings();
            int tcpPort = com.autoagent.activator.Activator.adbTcpPort();
            boolean wireless = com.autoagent.activator.Activator.wirelessSupported();

            String meta = "root " + (root ? "✓" : "✗") + "   ·   abi " + abi
                    + (bat >= 0 ? "   ·   电池 " + bat + "%" : "")
                    + "\n" + versionLine();
            String conn;
            if (!running) conn = "连接:未运行";
            else if (!up || ep.isEmpty()) conn = "连接:连接中…";
            else { String[] ci = connInfo(ep); conn = "连到 " + ci[0] + "  (" + ci[1] + ")"; }

            runOnUiThread(() -> {
                tvPill.setText(running ? "运行中" : "未运行");
                dotAgent.setTextColor(running ? OK : OFF);
                tvAgent.setText(running ? "运行中" : "未运行");
                tvAgent.setTextColor(running ? OK : OFF);
                tvMeta.setText(meta);
                tvMeta.setTextColor(MUTED);
                tvConn.setText(conn);

                refreshOverlayBtn();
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
