package com.gomaton.local.activator;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.RemoteInput;
import android.content.Context;
import android.content.Intent;
import android.graphics.drawable.Icon;
import android.os.Build;

/**
 * 无线调试免电脑配对——通知 RemoteInput 方案(对标 AutoGo privshell 的 WirelessDebugFlowController /
 * Shizuku 同款)。为什么不用独立 Activity:系统「与设备配对」框是最顶层窗口,普通 Activity 顶不上去,
 * 用户没法在配对会话存活时填码。改用【通知栏 RemoteInput】——下拉通知栏能浮在系统框之上,直接内联填码。
 *
 * 流程:start() 打开无线调试设置 + 发一条带输入框的通知 → 用户点「使用配对码配对设备」看到 6 位码 →
 * 下拉通知输入该码 → WirelessPairingReceiver 收到 → mDNS 找配对服务 + libadb 配对 + tcpip + 起 agent。
 */
public final class WirelessPairing {
    public static final String CHANNEL = "gomaton_pairing";
    public static final int NID = 42;
    public static final String ACTION_SUBMIT = "com.gomaton.local.action.SUBMIT_PAIRING_CODE";
    public static final String KEY_CODE = "pairing_code";

    /** 开无线调试设置 + 发配对通知。 */
    /**
     * 只发那条能填配对码的通知,【不跳设置页】。
     *
     * 【为什么把跳转拆出来】原来这里二话不说就把用户扔进开发者选项 —— 那一屏几十个开关,
     * 他并不知道要找哪一个,而解释这件事的激活卡还被这个页面盖住了(真机上实测)。
     * 现在通知先发好(随时能填码),要不要跳过去由他在激活卡上点。
     */
    public static void guide(Context c) {
        post(c, "1) 打开「无线调试」\n2) 点「使用配对码配对设备」,看弹出的 6 位码\n3) 下拉本通知,把码填到下面输入框", false);
    }

    /** 发通知 + 直接跳设置页(用户在激活卡上点了「去打开无线调试」时用)。 */
    public static void start(Context c) {
        openWirelessDebugSettings(c);
        guide(c);
    }

    /** 发/更新配对通知。done=true 时去掉输入框、可滑掉。 */
    public static void post(Context c, String text, boolean done) {
        NotificationManager nm = (NotificationManager) c.getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm == null) return;
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel ch = new NotificationChannel(CHANNEL, "免电脑激活", NotificationManager.IMPORTANCE_HIGH);
            nm.createNotificationChannel(ch);
        }
        Notification.Builder b = (Build.VERSION.SDK_INT >= 26)
                ? new Notification.Builder(c, CHANNEL) : new Notification.Builder(c);
        b.setSmallIcon(android.R.drawable.stat_sys_download)
                .setContentTitle("免电脑激活(无线调试)")
                .setContentText(text)
                .setStyle(new Notification.BigTextStyle().bigText(text))
                .setOngoing(!done)
                .setAutoCancel(done);
        if (!done) {
            RemoteInput ri = new RemoteInput.Builder(KEY_CODE).setLabel("输入 6 位配对码").build();
            Intent submit = new Intent(c, WirelessPairingReceiver.class).setAction(ACTION_SUBMIT);
            int flags = PendingIntent.FLAG_UPDATE_CURRENT
                    | (Build.VERSION.SDK_INT >= 31 ? PendingIntent.FLAG_MUTABLE : 0);
            PendingIntent pi = PendingIntent.getBroadcast(c, 0, submit, flags);
            Notification.Action act = new Notification.Action.Builder(
                    Icon.createWithResource(c, android.R.drawable.ic_menu_send), "填码并激活", pi)
                    .addRemoteInput(ri).build();
            b.addAction(act);
        }
        nm.notify(NID, b.build());
    }

    /** 打开系统无线调试设置页(MIUI 上可能只到「开发者选项」总页,需手动滚到无线调试)。 */
    public static void openWirelessDebugSettings(Context c) {
        try {
            Intent i = new Intent("android.settings.APPLICATION_DEVELOPMENT_SETTINGS");
            i.putExtra(":settings:fragment_args_key", "toggle_adb_wireless");
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            c.startActivity(i);
        } catch (Exception ignored) {
        }
    }

    private WirelessPairing() {}
}
