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

    // 一键预设:本地(adb reverse 隧道)/ 公网(frp 域名,https→wss)。
    //
    // 【这个框里只放一个地址】它是给人看的"我连哪儿",不是端点列表。
    // 曾经把两个端点用逗号拼进来(为了让切换两个方向都有目标),结果框里变成
    // `wss://frpc.api-y.cn/agent,ws://127.0.0.1:9091/agent` —— 用户看到的是一串乱码般的东西,
    // 完全不知道自己连的是哪个。**这是 UI 的事,不该拿实现细节去顶。**
    //
    // 兜底端点由 agent 自己管:它启动时会把回环端点并到列表末尾
    // (见 agent/main.go 那句 mergeEndpoints(..., defaultServer)),
    // 所以填了公网也照样能「切到 ADB」;而连过公网一次之后,公网地址会被
    // 持久化进 agent_endpoints.txt,切本地时同样有得退。
    private static final String LOCAL_SERVER = "ws://127.0.0.1:9091/agent";
    private static final String PUBLIC_SERVER = "wss://frpc.api-y.cn/agent";

    private EditText etServer, etToken, etDevice;
    private CheckBox cbKeep, cbAuto, cbPause;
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
        cbPause = findViewById(R.id.cbPause);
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
        cbPause.setChecked(Config.paused(this));

        // adb 带参配置走【Activity】而非后台 Service:MIUI 会剥离后台 Service 启动 intent 的 extras
        // (实测 am start-foreground-service --es server 不生效),但 Activity 的 extras 不被剥、还会唤起应用。
        //   adb shell am start -n com.autoagent/.MainActivity --es server ws://ip:9091/agent [--es token x] [--es deviceId y] [--ez start true]
        maybeApplyIntentConfig(getIntent());

        ((Button) findViewById(R.id.btnStart)).setOnClickListener(v -> start());

        // 「停止」从按钮改成勾选:用户要的是"保持停着",而按钮只能表达一次动作。
        // 勾上立刻停,取消立刻起 —— 不用再去点旁边的「启动」,否则这个勾选就成了
        // "只能停不能恢复"的半个开关。
        //
        // 【连点会卡死,这里有两道防线】真机上反复勾选会把界面卡住,两个原因叠在一起:
        //   1. 停止里的 pkill 要走 su 或 adb-tcp 连接,都是【阻塞】调用 ——
        //      原来直接在主线程上跑,一次就可能 ANR,连点必卡
        //   2. 连点会同时起好几轮启停,它们互相打架(这个在杀 agent、那个在拉 agent)
        // 所以:阻塞活儿全挪到子线程(见 toggleAsync),期间把勾选框禁掉,做完再放开。
        cbPause.setOnCheckedChangeListener((btn, on) -> {
            if (!btn.isPressed()) return; // 只响应人点的,setChecked 回填不算
            toggleAsync(on);
        });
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
            // 【不再往 token 里塞一个默认值】原来空 token 会被自动填成开发用的 "xx123",
            // 于是发出去的包在客户手上是这样的:点"切公网"→ 用一个错的卡去连 →
            // 服务端直接拒 → 界面上"点了没反应"。缺卡密就说缺卡密。
            if (etToken.getText().toString().trim().isEmpty()) {
                toast("先填卡密(Token):公网服务端要凭卡认人");
                return;
            }
            etServer.setText(PUBLIC_SERVER);
            toast("切公网中…");
            start();
        });
        ((Button) findViewById(R.id.btnLocal)).setOnClickListener(v -> {
            etServer.setText(LOCAL_SERVER);
            // 本地走的是 adb reverse 隧道:电脑那边没建隧道就必然连不上,
            // 而这件事手机上看不出来 —— 先把前提说清楚,别让人对着"连接中"猜。
            toast("切本地中…(需要电脑上 adb reverse tcp:9091)");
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
        saveCfg(); // 读 EditText,必须在主线程
        toast("启动中…");
        new Thread(() -> {
            startBlocking();
            ui.postDelayed(this::refresh, 2500);
        }, "autoagent-start").start();
    }

    /**
     * 启动的阻塞部分。【必须在子线程调用】—— ensureOverlay 可能走 su,
     * tryAuto 要跑 adb,两个都是阻塞的,留在主线程就是 ANR。
     */
    private void startBlocking() {
        // 【启动就等于取消那个闸】。不清的话闸还落着:服务一 onStartCommand 就自己
        // stopSelf,用户看到的是"点了启动没反应",而且完全猜不到是因为上面那个勾还勾着。
        // 启动这个动作本身已经表明了意图,不该再要求他多点一下。
        if (Config.paused(this)) {
            Config.setPaused(this, false);
            ui.post(() -> cbPause.setChecked(false));
        }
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
        });
    }

    /**
     * 勾选框的开关动作。【全部阻塞活儿都在子线程,期间勾选框禁用】。
     *
     * 原来这里是同步的 stop():pkill 走 su / adb-tcp,都是阻塞调用,直接跑在主线程上。
     * 单点一次就有 ANR 风险,连点几下必卡死 —— 而且并发的启停还会互相打架
     * (一个正在杀 agent,另一个正在拉 agent)。
     *
     * 禁用勾选框比加一个 busy 标志更好:标志只是把后续点击丢掉,用户看不出为什么没反应;
     * 禁用是【看得见】的,他知道要等一下。
     */
    private void toggleAsync(boolean pause) {
        // 取消勾选 = 要启动,得先有服务端地址。没地址就把勾退回去 ——
        // 不退的话界面显示"没停止"、实际什么也没起来,两边对不上。
        if (!pause && etServer.getText().toString().trim().isEmpty()) {
            toast("先填服务端地址");
            cbPause.setChecked(true);
            return;
        }
        if (!pause) saveCfg(); // 读 EditText,只能在主线程
        cbPause.setEnabled(false);
        toast(pause ? "正在停止…" : "正在启动…");
        new Thread(() -> {
            try {
                // 顺序要紧:先把闸落下,再去停。
                //
                // 反过来的话有个几秒的窗口 —— stopService 还没走完 onDestroy,看护
                // 恰好醒来读到 paused=false,于是又把 agent 拉起来一次,然后服务才真停。
                // 结果是"停了,但屏幕上多闪一次启动"。
                Config.setPaused(this, pause);
                if (pause) {
                    // 停止已经在上一行【落定】了 —— 闸写好之后 agent 自己 1 秒内会退。
                    // 这里剩下的都是瞬时操作:停服务、关悬浮窗。
                    AgentService.stopAll(this);
                    ui.post(() -> {
                        stopService(new Intent(this, OverlayService.class));
                        toast("已停止(1 秒内生效),不会再自动拉起");
                    });
                } else {
                    startBlocking();
                }
            } finally {
                // 【必须放 finally】中间任何一步抛异常,勾选框都不能一直灰着 ——
                // 那样用户就再也点不动它了,只能杀进程重开。
                ui.post(() -> {
                    cbPause.setEnabled(true);
                    refresh();
                });
            }
        }, "autoagent-toggle").start();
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
     * 为什么需要:APK 每次启动都会用 assets 里的 agent 覆盖 /data/local/tmp/autogov2,
     * 手动推上去的新版会被悄悄换回旧版,而两者日志长得一模一样 ——
     * 之前只能靠比对文件字节数才发现,排查一次要花不少时间。
     *
     * 版本号用【字节数】而不是 versionName:后者固定不变区分不了每次构建,
     * 而 agent 每次编译出来的大小几乎必然不同,天然就是指纹。
     */
    /**
     * 版本行:APK 打包时间 + 内核版本 + 是否已是最新。
     *
     * 内核版本来自 agent 写的心跳文件,不是 app 自己去槽里读的 ——
     * /data/local/tmp/autogov2 是 shell 私有目录,非 root 的 app 读不到。
     *
     * @param st     心跳状态(可能为 null:agent 没跑)
     * @param latest 服务端最新版本号(可能为空:没配服务端 / 网络不通)
     */
    private String versionLine(com.autoagent.activator.Assets.Status st, String latest) {
        String apkTime = "?";
        try {
            long t = getPackageManager().getPackageInfo(getPackageName(), 0).lastUpdateTime;
            apkTime = new java.text.SimpleDateFormat("MM-dd HH:mm", java.util.Locale.US)
                    .format(new java.util.Date(t));
        } catch (Exception ignored) {
        }
        StringBuilder sb = new StringBuilder("APK ").append(apkTime);

        String local = st != null ? st.kernel : "";
        if (local == null || local.isEmpty()) {
            // 没版本号有两种情况:agent 没跑;或者跑的是 APK 直接铺下去的内核(没经过热更新,
            // 槽里自然没有 version 文件)。后者不算异常,推一次更新就有了。
            sb.append("   ·   内核 未标版本");
            if (!latest.isEmpty()) sb.append("(服务端最新 ").append(latest).append(")");
        } else {
            sb.append("   ·   内核 ").append(local);
            if (st != null && st.slot != null && !st.slot.isEmpty()) sb.append("(槽 ").append(st.slot).append(")");
            if (latest.isEmpty()) {
                sb.append("   ·   最新版未知"); // 查不到就说查不到,不谎报"已是最新"
            } else if (com.autoagent.activator.KernelVersion.isLatest(local, latest)) {
                sb.append("   ✓ 已是最新");
            } else {
                sb.append("   ⬆ 有新版 ").append(latest);
            }
        }
        return sb.toString();
    }


    private void refresh() {
        new Thread(() -> {
            boolean root = Shell.hasRoot();
            // 运行态 + 连接端点:root 用 su pgrep + 读 agent.log;无 root 读 agent 写的状态文件(mtime 判活 + JSON 里的 up/server)
            boolean running, up;
            String ep;
            // 心跳状态无论有没有 root 都读一次:内核版本只在这里面(app 读不了 /data/local/tmp/autogov2)
            com.autoagent.activator.Assets.Status st = com.autoagent.activator.Assets.readStatus(this);
            if (root) {
                running = AgentLauncher.running(this);
                up = running;
                ep = running ? AgentLauncher.connectedEndpoint(this) : "";
            } else {
                running = st != null && st.alive;
                up = st != null && st.up;
                ep = st != null ? st.server : "";
            }
            // 服务端最新版本。查不到不影响其它状态显示(界面上会写"最新版未知")。
            String latest = com.autoagent.activator.KernelVersion.latestFromServer(
                    Config.server(this), Config.token(this), AgentDeployer.deviceAbi());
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
                    + "\n" + versionLine(st, latest);
            // 【"手动停的"和"没跑起来"必须分开写】。两者都是不在跑,但要做的事正好相反:
            // 前者是用户自己勾的,该显示成一个正常状态;后者是出问题了,要去查。
            // 都写成"未运行"的话,用户勾完停止再打开 App 会以为坏了,然后去反复点启动。
            boolean paused = Config.paused(this);
            String state = running ? "运行中" : (paused ? "已停止" : "未运行");

            String conn;
            if (paused && !running) conn = "已手动停止 —— 取消上面的勾选即可恢复";
            else if (!running) conn = "连接:未运行";
            else if (!up || ep.isEmpty()) conn = "连接:连接中…";
            else { String[] ci = connInfo(ep); conn = "连到 " + ci[0] + "  (" + ci[1] + ")"; }

            runOnUiThread(() -> {
                // 勾选框跟着实际状态回填:用户可能在别处(adb 带参、另一个入口)改过,
                // 也可能是上次勾完直接退出了 App。不回填的话打开看到的是个空勾,
                // 而内核确实停着 —— 界面和事实对不上。
                cbPause.setChecked(paused);
                tvPill.setText(state);
                dotAgent.setTextColor(running ? OK : OFF);
                tvAgent.setText(state);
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
