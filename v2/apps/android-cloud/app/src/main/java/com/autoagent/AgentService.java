package com.autoagent;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.os.IBinder;
import android.os.PowerManager;

/**
 * 前台常驻服务:壳的"发动机舱"。
 *  - 起来先(有 root 时)自授权 + 把 agent 部署到 /data/local/tmp/autogov2;
 *  - 以 root 拉起 agent.bin;
 *  - 后台循环看护:agent 死了就重拉。
 * 所有 su 调用都在后台线程,不卡主线程。
 */
public class AgentService extends Service {
    static final String CH = "autoagent";
    static final int NID = 1;
    private volatile boolean stopped = false;
    private Thread worker;
    private PowerManager.WakeLock wakeLock;

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        applyConfigExtras(intent);   // 允许 adb 带参激活,免进 App 手点

        // 【第一道闸:用户勾了"停止内核"就直接不干活】。
        //
        // 这里是 START_STICKY 的落点 —— 前台服务被系统(MIUI 尤其积极)回收之后,
        // 系统会自己把它重建并再走一遍 onStartCommand。不在这儿拦的话,用户明明停过,
        // 过一会儿服务自己回来、看护循环跟着回来、agent 也回来了,而界面上什么都没发生。
        // stopSelf 之后系统不会再重建(START_STICKY 只对"被杀"负责,不对"自己停"负责)。
        if (Config.paused(getApplicationContext())) {
            stopForeground(true);
            stopSelf();
            return START_NOT_STICKY;
        }

        startForeground(NID, notif("运行中"));
        if (worker == null) {
            worker = new Thread(this::run, "autoagent-worker");
            worker.start();
        }
        return START_STICKY;
    }

    /**
     * 允许通过 adb 直接带参激活(无需进 App 手点):
     *   adb shell am start-foreground-service -n com.autoagent/.AgentService \
     *     --es server ws://127.0.0.1:9091/agent [--es token xx] [--es deviceId emu] \
     *     [--ez autoStart true] [--ez keepAlive true]
     * 只要带了 server 就写入配置(其余缺省沿用已存的)。配置经 App 自身 SharedPreferences 写入,
     * SELinux 标签天然正确——避开"root 直写 shared_prefs/xml 在 MIUI 读不到"的坑。
     */
    private void applyConfigExtras(Intent intent) {
        if (intent == null || !intent.hasExtra("server")) return;
        Context c = getApplicationContext();
        boolean autoStart = intent.hasExtra("autoStart") ? intent.getBooleanExtra("autoStart", true) : Config.autoStart(c);
        boolean keepAlive = intent.hasExtra("keepAlive") ? intent.getBooleanExtra("keepAlive", true) : Config.keepAlive(c);
        Config.save(c,
                str(intent, "server", Config.server(c)),
                str(intent, "token", Config.token(c)),
                str(intent, "deviceId", Config.deviceId(c)),
                autoStart, keepAlive);
    }

    private static String str(Intent i, String k, String dft) {
        String v = i.getStringExtra(k);
        return (v == null || v.isEmpty()) ? dft : v;
    }

    /**
     * CPU 唤醒锁。agent 侧走的是 /sys/power/wake_lock —— 内核节点,只有 root 写得进去,
     * 无 root 机上必然失败(日志里那条 "拿唤醒锁失败: permission denied" 就是它)。
     * 这里用标准的 PARTIAL_WAKE_LOCK 顶上:WAKE_LOCK 是普通权限(manifest 早已声明),
     * 前台服务持锁合法且不会被回收;CPU 不休眠是【全局】的,对 shell 身份跑的 agent 一样有效。
     * 只在用户开了"息屏保活"时才拿 —— 常醒费电,不能默认。
     */
    private void acquireWakeLock(Context c) {
        if (wakeLock != null || !Config.keepAlive(c)) return;
        try {
            PowerManager pm = (PowerManager) getSystemService(POWER_SERVICE);
            if (pm == null) return;
            PowerManager.WakeLock wl = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "AutoAgent::keepalive");
            wl.setReferenceCounted(false);
            wl.acquire();
            wakeLock = wl;
        } catch (Exception ignored) {
        }
    }

    private void releaseWakeLock() {
        try { if (wakeLock != null && wakeLock.isHeld()) wakeLock.release(); } catch (Exception ignored) {}
        wakeLock = null;
    }

    private void run() {
        Context c = getApplicationContext();
        acquireWakeLock(c);
        if (Shell.hasRoot()) {
            // root:自授权 + 部署 + 起 + 15s 看护(全自动,零点击)
            Shell.selfGrant(getPackageName());
            AgentDeployer.deploy(c);
            AgentLauncher.start(c);
            while (!stopped) {
                try { Thread.sleep(15000); } catch (InterruptedException e) { break; }
                if (bailOnPause(c)) return;
                if (!stopped && !AgentLauncher.running(c)) AgentLauncher.start(c);
            }
        } else {
            // 无 root:前台服务当【保活锚点】(app uid,常驻抗杀)+ 心跳看护(对标 AutoGo,并更强)。
            // 自动激活(adb-tcp 零点击);之后每 15s 读 agent 心跳文件判活,停了就重拉。
            // 全新机(adb-tcp 没开)tryAuto 返回 null → 需用户点一次"无线配对"(安卓强制,仅首次)。
            com.autoagent.activator.Activator.tryAuto(c, null);
            while (!stopped) {
                try { Thread.sleep(15000); } catch (InterruptedException e) { break; }
                if (bailOnPause(c)) return;
                if (!stopped && !com.autoagent.activator.Assets.agentAlive(c)) {
                    com.autoagent.activator.Activator.tryAuto(c, null); // 心跳停=agent 死了 → 重拉
                }
            }
        }
    }

    /**
     * 【第二道闸:看护循环每轮都重读一次这个标志】。
     *
     * 不能只在 onStartCommand 判一次:用户是在服务【已经跑着】的时候去勾选的,
     * 那一刻这个循环正卡在 sleep(15000) 里。只判一次的话,勾完还要等它下一轮
     * 把 agent 再拉起来一次,用户看到的是"勾了还是被拉起来了"。
     *
     * 直接 return 而不是 break:后面没有收尾逻辑,而 return 更明确 ——
     * 这个 worker 的活到此为止,再想跑就得重新起服务。
     */
    private boolean bailOnPause(Context c) {
        if (!Config.paused(c)) return false;
        AgentLauncher.stop(c);   // 把可能还活着的 agent 一起收掉
        releaseWakeLock();       // 停着还常醒纯属费电
        stopForeground(true);
        stopSelf();
        return true;
    }

    @Override public void onDestroy() {
        stopped = true;
        releaseWakeLock();
        if (worker != null) worker.interrupt();
        super.onDestroy();
    }
    @Override public IBinder onBind(Intent intent) { return null; }

    private Notification notif(String text) {
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel ch = new NotificationChannel(CH, "AutoAgent", NotificationManager.IMPORTANCE_LOW);
            getSystemService(NotificationManager.class).createNotificationChannel(ch);
            return new Notification.Builder(this, CH)
                    .setContentTitle("AutoAgent").setContentText(text)
                    .setSmallIcon(android.R.drawable.stat_notify_sync).build();
        }
        return new Notification.Builder(this)
                .setContentTitle("AutoAgent").setContentText(text)
                .setSmallIcon(android.R.drawable.stat_notify_sync).build();
    }

    public static void startSelf(Context c) {
        Intent i = new Intent(c, AgentService.class);
        if (Build.VERSION.SDK_INT >= 26) c.startForegroundService(i); else c.startService(i);
    }

    public static void stopAll(Context c) {
        AgentLauncher.stop(c);
        c.stopService(new Intent(c, AgentService.class));
    }
}
