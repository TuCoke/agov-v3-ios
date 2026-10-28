package com.gomaton.local;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.os.IBinder;
import android.util.Log;

import com.gomaton.local.activator.Activator;

/**
 * 内核看护 —— 负责"把内核弄起来,并让它一直活着"。
 *
 * 【为什么必须是个前台服务】用户点了激活就会切走(去被操作的 App、或者直接锁屏)。
 * Activity 一走,普通线程随时被系统收掉;而内核被 LMK 杀掉之后没人重拉,
 * 用户看到的就是"用了一会儿突然不动了",还完全不知道该怎么恢复。
 *
 * 【为什么内核会需要重拉】它是 shell 身份的独立进程,系统内存紧张时照样杀它
 * (真机上撞过:重 App 前台 + 反复 OCR 的内存峰值把它悄悄杀掉,没有 panic、没有日志)。
 */
public class KernelService extends Service {

    private static final String TAG = "Gomaton";
    private static final String CH = "gomaton_kernel";
    private static final int NOTI = 3;

    /** 立刻激活一次(界面上点「激活内核」)。 */
    public static final String ACT_ACTIVATE = "activate";
    /** 全部停止:停任务 + 停内核 + 关悬浮窗 + 落闸(界面上点「全部停止」)。 */
    public static final String ACT_STOP_ALL = "stopall";

    public static volatile boolean RUNNING = false;
    /** 最后一次激活尝试说了什么 —— 界面直接显示它,别让用户对着"失败"猜原因。 */
    public static volatile String lastMsg = "";

    private Thread watchdog;
    /** 「无线调试」开关的监听(见 watchWirelessSwitch)。 */
    private android.database.ContentObserver wifiDbgWatch;
    private volatile boolean stop = false;
    /**
     * 正在激活中。【必须有】看护每 15 秒也会调 activate,而手点激活同时在跑 ——
     * 两条线一起进 root 分支时,第二条会卡在 su 的锁上等第一条(真机日志里
     * "Long monitor contention ... Shell.su ... for 30.418s"),表现是点了没反应。
     */
    private final java.util.concurrent.atomic.AtomicBoolean activating =
            new java.util.concurrent.atomic.AtomicBoolean(false);

    public static void start(Context c, boolean activateNow) {
        Intent i = new Intent(c, KernelService.class);
        if (activateNow) i.putExtra("act", ACT_ACTIVATE);
        try {
            c.startService(i);
        } catch (Exception e) {
            Log.w(TAG, "起看护失败: " + e);
        }
    }

    /**
     * 全部停止 —— 用户"不想它再动了"时的总闸。
     *
     * 【为什么要一次做四件事】少做任何一件,用户的体感都是"没停干净":
     *   ① 停任务 —— 不再决策、不再点屏幕
     *   ② 停内核 —— 否则它还在后台占着 UiAutomation 槽位,别的自动化也用不了
     *   ③ 关悬浮窗 —— 屏幕上不留任何东西
     *   ④ 落闸 —— 【最关键】不落闸的话看护 15 秒后又把内核拉起来,
     *      用户看到的是"我明明停了它自己又活了"(云控版就栽在这里)
     */
    public static void stopAll(Context c) {
        Cfg.setStopped(c, true);
        Intent i = new Intent(c, KernelService.class).putExtra("act", ACT_STOP_ALL);
        try {
            c.startService(i);
        } catch (Exception e) {
            // 服务起不来也要把该停的停掉 —— 闸已经落了,剩下这两件在这儿补上。
            Runner.get().stop();
            new Thread(Kernel::shutdown).start();
        }
        c.stopService(new Intent(c, com.gomaton.local.overlay.OverlayService.class));
        Cfg.setOverlayOn(c, false);
    }

    @Override
    public void onCreate() {
        super.onCreate();
        RUNNING = true;
        Kernel.setToken(Cfg.apiToken(this)); // 和内核用同一个口令(拉起时传给它)
        notify("正在检查内核…");
        startWatchdog();
        watchWirelessSwitch();
    }

    /**
     * 盯住「无线调试」那个开关 —— 一打开就自己连上去。
     *
     * 【为什么必须盯】用户去开发者选项里把无线调试拨开之后,现在还得自己切回我们这边
     * 再点一次「激活内核」;而他刚在设置里折腾完,根本不知道还要回来点一下,
     * 于是卡在"我明明开了啊"。盯住这个开关,体感才是"把无线调试打开就好了"。
     *
     * 【盯的是设置项不是广播】系统没有"无线调试开了"这种广播,adb_wifi_enabled 这个
     * Global 设置是唯一能监听到的信号。
     */
    private void watchWirelessSwitch() {
        if (!Activator.wirelessSupported()) return;
        wifiDbgWatch = new android.database.ContentObserver(
                new android.os.Handler(android.os.Looper.getMainLooper())) {
            @Override public void onChange(boolean selfChange) {
                if (!Activator.wirelessOn(KernelService.this)) return;   // 是关掉的那一次,不管
                if (Kernel.alive()) return;                              // 已经跑着了
                if (Cfg.stopped(KernelService.this)) return;             // 用户按过「全部停止」,别自己复活
                if (activating.get()) return;                            // 已经有一条在激活
                Log.i(TAG, "「无线调试」刚被打开 —— 自动连上去");
                // 【走非 manual】这是自动触发的,不该在用户脸上弹进度卡;
                // 成了他会看到通知变成"内核运行中",没成也不打扰。
                new Thread(() -> activate(false), "gomaton-wifidbg").start();
            }
        };
        try {
            getContentResolver().registerContentObserver(
                    android.provider.Settings.Global.getUriFor("adb_wifi_enabled"),
                    false, wifiDbgWatch);
        } catch (Throwable e) {
            Log.w(TAG, "盯无线调试开关失败: " + e);
        }
    }

    @Override
    public int onStartCommand(Intent i, int flags, int startId) {
        String act = i == null ? null : i.getStringExtra("act");

        // 【系统重投的 Intent 不算"用户手点的"】服务被杀后重启时,系统(尤其是 MIUI)
        // 会把最后那条 startService 的 Intent 再送一遍 —— 于是用户什么都没点,屏幕上
        // 却冒出一张激活进度卡(真机上实测:重装 APK 之后就出现了)。
        // 手点走 manual 那条(有进度卡),重投的当成看护的自动重试(静默)。
        boolean replay = (flags & (START_FLAG_RETRY | START_FLAG_REDELIVERY)) != 0;

        if (ACT_ACTIVATE.equals(act)) {
            Cfg.setStopped(this, false); // 明确要它跑起来,清掉停止闸
            new Thread(() -> activate(!replay), "gomaton-activate").start();
        } else if (ACT_STOP_ALL.equals(act)) {
            new Thread(() -> {
                Runner.get().stop();
                Kernel.shutdown();
                lastMsg = "已全部停止";
                notify("已停止 —— 点「激活内核」可以再开");
                stopSelf(); // 看护自己也退场,否则它 15 秒后又去拉内核
            }, "gomaton-stopall").start();
        }
        return START_STICKY;
    }

    @Override
    public void onDestroy() {
        RUNNING = false;
        stop = true;
        if (watchdog != null) watchdog.interrupt();
        if (wifiDbgWatch != null) {
            try { getContentResolver().unregisterContentObserver(wifiDbgWatch); } catch (Throwable ignored) {}
        }
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent i) { return null; }

    /**
     * 看护循环。
     *
     * 【间隔 15 秒,不是 1 秒】激活一次要铺 40MB 资源 + 起进程,失败重试太密只会
     * 把手机烤热、把日志刷满,而失败的原因(没 root、没开无线调试)不会因为多试几次就变。
     */
    private void startWatchdog() {
        watchdog = new Thread(() -> {
            while (!stop) {
                try {
                    if (Cfg.stopped(this)) {
                        // 用户按过「全部停止」:什么都不做,连探活都不必 ——
                        // 探活本身无害,但"停了还在动"这件事连日志都不该有。
                        Thread.sleep(15000);
                        continue;
                    }
                    if (Kernel.alive()) {
                        notify("内核运行中");
                    } else if (Activator.isAutoPairing()) {
                        // 正在录屏读码 + 自动配对 —— 让路,别两条线抢同一个 adb 连接
                        // (见 Activator.autoPairing 的注释:互相踩会报出两句假错误)。
                        notify("正在读取配对码…");
                    } else {
                        notify("内核未运行 —— 正在尝试拉起");
                        activate(false);
                    }
                    Thread.sleep(15000);
                } catch (InterruptedException e) {
                    return;
                } catch (Exception e) {
                    Log.w(TAG, "看护异常: " + e);
                }
            }
        }, "gomaton-watchdog");
        watchdog.setDaemon(true);
        watchdog.start();
    }

    /**
     * 激活一次。
     *
     * @param manual 是不是用户手点的。手点的才在失败时提示"去开无线调试"——
     *               看护自动重试时弹这个只会变成骚扰。
     */
    private void activate(boolean manual) {
        if (Kernel.alive()) {
            lastMsg = "内核已在运行";
            if (manual) Activation.get().already();
            return;
        }
        // 同一时刻只允许一条激活在跑(见 activating 的注释)
        if (!activating.compareAndSet(false, true)) {
            Log.i(TAG, "已有激活在进行,跳过这一次");
            return;
        }
        try {
            doActivate(manual);
        } finally {
            activating.set(false);
        }
    }

    private void doActivate(boolean manual) {
        // 【只有手点的才把进展显示在界面上】看护自动重试时也走这里,那时候用户可能正在
        // 用别的 App —— 突然冒出一张进度卡是骚扰。
        Activation act = Activation.get();
        if (manual) act.begin();

        String way = Activator.tryAuto(this, Cfg.apiToken(this), s -> lastMsg = s);
        if (way != null) {
            lastMsg = "已激活(" + way + ")";
            if (manual) act.ok(way);
            notify("内核运行中");
            return;
        }
        // 资源就没铺出去(空间不足 / 包里没这个架构)—— 原因已经在那儿报了,
        // 别再盖上一句"去开无线调试",那会把用户引到完全无关的地方。
        if (manual && act.state() == Activation.State.FAILED) {
            notify(lastMsg);
            return;
        }
        // 自动那几条都不通 —— 只剩"用户参与一次"这条路。
        //
        // 【那一次配对码躲不掉,能选的只是在哪儿输】安卓 11+ 不借电脑拿 shell,系统只留了
        // "无线调试 + 一次六位配对码"。真机日志印证过:我们自己的密钥去连无线调试端口,
        // adbd 直接回 "ADB pairing is required"。
        //
        // 【主推我们自己的小键盘,不是 Shizuku】Shizuku 是让用户把码填进**通知栏**的内联
        // 输入框,而 MIUI/HyperOS 上那条路是断的(新装应用通知默认 importance=NONE,
        // 通知还默认折叠;真机上实测填不进去)。我们的 PairPad 是个悬浮小键盘,和系统那个
        // 配对码框同屏,看着数字点就完了,全程不碰通知栏。
        // Shizuku 仍然留着当捷径:它要是已经跑起来了,点一下"允许"就完事,比配对还省。
        if (manual) {
            int port = Activator.adbTcpPort();
            String why;
            if (com.gomaton.local.shizuku.Shz.why(this) == null) {
                // Shizuku 明明是通的却还没起来 —— 那是脚本/内核的问题,
                // 别把用户往"去授权"上引,他已经授过了,再引一次只会让他怀疑自己。
                why = "Shizuku 是通的,但内核没能起来。\n\n" + lastMsg
                        + "\n\n多半是存储空间不够(需要约 100MB),或者这个安装包里没有适合本机的架构。";
                lastMsg = "内核没能起来";
            } else if (com.gomaton.local.shizuku.Shz.running()) {
                why = "最快的一步:在 Shizuku 里允许 Gomaton。\n\n"
                        + "点下面的「向 Shizuku 要权限」,在弹出的框里点「允许」就好。\n"
                        + "如果之前点过拒绝,那个框不会再弹 —— 打开 Shizuku → 已授权应用 → 把 Gomaton 打开。";
                lastMsg = "差一步:在 Shizuku 里允许 Gomaton";
            } else if (!canNotify()) {
                // 【这条必须排在配对前面】码是填在通知里的。通知发不出来,
                // 后面那些"下拉通知填码"的指引他一步都做不到 —— 而 MIUI/HyperOS
                // 正是把新装应用的通知默认关成 importance=NONE。
                why = "Gomaton 的通知是关着的 —— 而配对码只能填在通知里"
                        + "(系统的配对码框会把悬浮窗藏掉,所以填码没有别的地方)。\n\n"
                        + "点下面的按钮把通知打开,再回来点「激活内核」。";
                lastMsg = "通知是关的 —— 配对码没地方填";
            } else if (Activator.wirelessSupported()) {
                String head = Cfg.pairedOnce(this)
                        ? "「无线调试」连不上了 —— 配对记录失效了(手机换过 Wi-Fi、或者清过调试授权)。"
                        : "还差最后一步:**配对一次**。\n"
                          + "(「允许调试」那个框不是配对 —— 配对要填 6 位数字的码。)";
                why = head + "\n\n"
                        + "① 点下面的「开始配对」(会跳到「无线调试」页,并发一条能填码的通知)\n"
                        + "② 在那一页点「使用配对码配对设备」,记下弹出来的 6 位数字\n"
                        + "③ 下拉通知栏,展开 Gomaton 那条通知,点「填码并激活」,把码填进去\n\n"
                        + "手机要连着 Wi-Fi(用数据流量时无线调试不工作)。只需要做这一次。";
                lastMsg = "还差一次配对:点「开始配对」,码填进通知栏那条通知";
            } else {
                why = "这台手机是安卓 10 或更早,系统里没有「无线调试」,"
                        + "所以只能借一次电脑:用数据线连上,在电脑上执行一次激活命令(见说明书)。\n\n"
                        + "同样只需要做这一次。";
                lastMsg = "安卓 10 或更早 —— 需要用电脑激活一次";
            }
            if (port > 0) {
                why += "\n\n(顺带:调试端口 " + port + " 是开着的但连不上 —— "
                        + "手机上如果有「允许USB调试」的框,点允许后再试一次。)";
            }
            act.needsUser(why);
            // 【把那条能填码的通知发出去】用户可能压根不回 App,直接就去设置里拿码了 ——
            // 通知得先在那儿等着,他一下拉就能填。
            // (这一句之前被我连同旧的引导文案一起删掉了,结果新包里根本没有可填码的通知。)
            if (canNotify() && Activator.wirelessSupported()) {
                com.gomaton.local.activator.WirelessPairing.guide(this);
            }
        }
        notify(lastMsg);
    }

    /** 通知能不能发。没有它,填配对码那条路直接断掉(配对码就填在通知里)。 */
    private boolean canNotify() {
        // 问"能不能发"而不是"权限给了没" —— MIUI 会把新装应用的通知整体关成
        // importance=NONE,那时权限是 granted 但一条也发不出去(真机实测)。
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        return nm != null && nm.areNotificationsEnabled();
    }

    private void notify(String text) {
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O && nm != null) {
            NotificationChannel ch = new NotificationChannel(CH, "内核看护", NotificationManager.IMPORTANCE_LOW);
            ch.setShowBadge(false);
            nm.createNotificationChannel(ch);
        }
        int flag = Build.VERSION.SDK_INT >= 23 ? PendingIntent.FLAG_IMMUTABLE : 0;
        PendingIntent open = PendingIntent.getActivity(this, 0,
                new Intent(this, MainActivity.class), flag);
        Notification.Builder b = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? new Notification.Builder(this, CH) : new Notification.Builder(this);
        b.setContentTitle("Gomaton 内核")
                .setContentText(text)
                .setStyle(new Notification.BigTextStyle().bigText(text))
                .setSmallIcon(android.R.drawable.ic_menu_manage)
                .setContentIntent(open)
                .setOnlyAlertOnce(true)
                .setOngoing(true);
        // 还没激活、而且这台机器能走无线调试时,把"填配对码"的入口也挂在这条上。
        // 【为什么重复挂】真机上我们同时有三条通知,被 HyperOS 收成一组、条条折叠,
        // 用户展开哪一条是随机的 —— 只挂在专门那条上,他很可能永远找不到输入框。
        if (!Kernel.alive() && Activator.wirelessSupported() && canNotify()) {
            try {
                b.addAction(com.gomaton.local.activator.WirelessPairing.codeAction(this));
            } catch (Throwable ignored) {
            }
        }
        Notification n = b.build();
        try {
            startForeground(NOTI, n);
        } catch (Exception e) {
            if (nm != null) nm.notify(NOTI, n);
        }
    }
}
