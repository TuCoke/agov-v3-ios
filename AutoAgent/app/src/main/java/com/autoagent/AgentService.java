package com.autoagent;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.os.IBinder;

/**
 * 前台常驻服务:壳的"发动机舱"。
 *  - 起来先(有 root 时)自授权 + 把 agent 部署到 /data/local/tmp;
 *  - 以 root 拉起 agent.bin;
 *  - 后台循环看护:agent 死了就重拉。
 * 所有 su 调用都在后台线程,不卡主线程。
 */
public class AgentService extends Service {
    static final String CH = "autoagent";
    static final int NID = 1;
    private volatile boolean stopped = false;
    private Thread worker;

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        startForeground(NID, notif("运行中"));
        if (worker == null) {
            worker = new Thread(this::run, "autoagent-worker");
            worker.start();
        }
        return START_STICKY;
    }

    private void run() {
        Context c = getApplicationContext();
        if (Shell.hasRoot()) {
            Shell.selfGrant(getPackageName());
            AgentDeployer.deploy(c);
        }
        AgentLauncher.start(c);
        // 看护:每 15s 检查,死了重拉
        while (!stopped) {
            try { Thread.sleep(15000); } catch (InterruptedException e) { break; }
            if (!stopped && !AgentLauncher.running()) {
                AgentLauncher.start(c);
            }
        }
    }

    @Override public void onDestroy() { stopped = true; if (worker != null) worker.interrupt(); super.onDestroy(); }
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
