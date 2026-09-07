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
        // 自动那两条(root / adb-tcp 已开)都不通 —— 只剩无线调试,而那必须用户参与:
        // 开发者选项里打开无线调试,再把配对码填进通知栏。
        if (manual) {
            if (Activator.wirelessSupported()) {
                lastMsg = "需要你开一次「无线调试」:开发者选项 → 无线调试,然后在通知栏填配对码";
                // 【失败必须说清是哪一步、为什么、接下来做什么】原来只把这句写进
                // 一个字段和通知栏,主界面从不读 —— 用户点完激活就再没得到任何反馈。
                // 【三种情况的原因完全不同,不能说同一句话】说错了会把人引去绕远路,
                // 而"配对过了却还提示我去配对"这件事真机上被用户当成 bug 报了回来。
                boolean wOn = Activator.wirelessOn(this);
                int port = Activator.adbTcpPort();
                String why;
                if (!canNotify()) {
                    // 【这条要排在最前面】配对码是填在通知里的,通知发不出来,
                    // 后面那些"去填配对码"的指引他一步都做不到(真机上就栽在这儿:
                    // MIUI 把新装应用的通知默认关成 importance=NONE)。
                    why = "Gomaton 的通知是关着的 —— 免电脑激活要把配对码填在通知里,"
                            + "没有它就没有填码的地方。\n\n"
                            + "回主界面再点一次「激活内核」,它会直接把你带到该打开的地方。";
                } else if (wOn) {
                    // 无线调试开着,端口也找到了,但连不上 = 我们的密钥没被这台手机认过。
                    //
                    // 【"第一次要配对"和"配对失效了"必须分开说】用户从来没配过,
                    // 却被告知"配对记录失效了",只会更懵 —— 真机上就是这么报回来的。
                    // 注意不能拿系统那份已配对列表当依据:里面那条可能是旧密钥留下的。
                    String head = Cfg.pairedOnce(this)
                            ? "「无线调试」是开着的,但连不上它 —— 配对记录失效了"
                              + "(手机换过 Wi-Fi、或者清过调试授权)。"
                            : "「无线调试」已经开了,还差最后一步:**配对一次**。"
                              + "\n(注意「允许调试」那个框不是配对 —— 配对要填 6 位数字的码。)";
                    why = head + "\n\n"
                            + "① 点下面的「开始配对」\n"
                            + "② 屏幕上会出现一个小键盘,同时自动跳到「无线调试」页\n"
                            + "③ 点「使用配对码配对设备」,把弹出来的 6 位数字点进那个小键盘 —— 就好了\n\n"
                            + "手机要连着 Wi-Fi(用数据流量时无线调试不工作)。只需要做这一次。";
                } else if (port > 0) {
                    // 端口是 5555 却连不上,几乎总是"弹过「允许USB调试」但没点允许"
                    why = "调试端口(" + port + ")是开着的,但连不上 —— "
                            + "通常是手机上弹过「要允许USB调试吗」而没点允许。\n\n"
                            + "① 如果现在屏幕上有那个框,点「允许」,再点一次「激活内核」;\n"
                            + "② 没有框的话,开一次「无线调试」也行:设置 → 开发者选项 → 无线调试,"
                            + "然后把系统给的配对码填进通知栏里 Gomaton 那条通知。";
                } else {
                    why = "这台手机没有 root、调试端口也没开,所以自动激活走不通。\n\n"
                            + "开一次「无线调试」就行:设置 → 开发者选项 → 无线调试(打开),"
                            + "然后回到通知栏,把系统给的配对码填进 Gomaton 那条通知里。\n\n"
                            + "只需要做这一次;之后重启手机再点一下「激活内核」即可。";
                }
                act.needsUser(why);
                // 只把通知发出去;【不自动跳设置页】—— 跳过去会把激活卡盖住,
                // 而用户在开发者选项那一屏并不知道要找哪个开关(真机上实测过)。
                com.gomaton.local.activator.WirelessPairing.guide(this);
            } else {
                lastMsg = "这台手机是安卓 10 或更早,没有无线调试 —— 需要用电脑激活一次(见说明)";
                act.needsUser("这台手机是安卓 10 或更早,系统里没有「无线调试」,"
                        + "所以只能借一次电脑:用数据线连上,在电脑上执行一次激活命令(见说明书)。\n\n"
                        + "同样只需要做这一次。");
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
        Notification n = b.setContentTitle("Gomaton 内核")
                .setContentText(text)
                .setSmallIcon(android.R.drawable.ic_menu_manage)
                .setContentIntent(open)
                .setOnlyAlertOnce(true)
                .setOngoing(true)
                .build();
        try {
            startForeground(NOTI, n);
        } catch (Exception e) {
            if (nm != null) nm.notify(NOTI, n);
        }
    }
}
