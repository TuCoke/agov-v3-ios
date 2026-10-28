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
        // 【第一句就得是"把这条展开"】真机上这条通知是折叠的,而 action(那个输入框)
        // 只有展开后才出现 —— 用户看到的是"通知栏里没有输入框",然后就卡住了。
        post(c, "1) 开发者选项 →「无线调试」保持打开\n"
                + "2) 点「使用配对码配对设备」,记下那 6 位数字\n"
                + "3) 回到 Gomaton(或展开这条通知点「填配对码」),把码填进去", false);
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
                .setContentTitle("填配对码")
                .setContentText(text)
                .setStyle(new Notification.BigTextStyle().bigText(text))
                // 【不能设 ongoing】怀疑 MIUI 对"常驻通知"不给内联回复框 —— 之前这条
                // 通知带 FLAG_ONGOING(dumpsys 里的 flags=0x2),点「填码并激活」只把
                // 广播发了过来、RemoteInput 内容是空的。去掉常驻标志再看。
                .setOngoing(false)
                .setAutoCancel(done);
        // 内联填码:唯一不打断系统配对框的入口(下拉通知栏不会让 Settings onStop)。
        if (!done) b.addAction(inlineCodeAction(c));
        nm.notify(NID, b.build());
    }

    /** 点这个动作 = 打开我们自己的填码框。 */
    public static final String EXTRA_ASK_CODE = "ask_pairing_code";

    /**
     * 填码入口。**点了之后打开我们自己的输入框,不再用通知栏的内联回复。**
     *
     * 【为什么放弃 RemoteInput】2026-09-26 真机(小米 12S Pro / HyperOS)实测:
     * 点「填码并激活」之后,广播确实送到了我们的 receiver,但 RemoteInput 带过来的
     * 内容是**空的** —— 通知里当场显示"配对码为空"。这个 ROM 的通知栏压根没渲染
     * 那个内联输入框,把 action 当成普通按钮,一点就直接把 intent 发出去了。
     * 用户看到的就是"没有能输入的地方"。
     * (PendingIntent 的 FLAG_MUTABLE 是对的,不是那个坑;是 ROM 不支持。)
     *
     * 换成拉起自己的 Activity:按钮 MIUI 是正常渲染的,输入框由我们自己画,不看 ROM 脸色。
     */
    public static Notification.Action codeAction(Context c) {
        Intent open = new Intent(c, com.gomaton.local.MainActivity.class)
                .putExtra(EXTRA_ASK_CODE, true)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        int flags = PendingIntent.FLAG_UPDATE_CURRENT
                | (Build.VERSION.SDK_INT >= 23 ? PendingIntent.FLAG_IMMUTABLE : 0);
        PendingIntent pi = PendingIntent.getActivity(c, 7, open, flags);
        return new Notification.Action.Builder(
                Icon.createWithResource(c, android.R.drawable.ic_menu_send), "填配对码", pi)
                .build();
    }

    /**
     * 内联填码的动作(RemoteInput)。**这是唯一能在不打断系统配对框的情况下填码的入口** ——
     * 下拉通知栏不会让 Settings 走 onStop,而打开我们自己的 Activity 会,配对会话当场作废
     * (真机实测:离开配对框约一分钟后,那个配对端口 TCP 直接拒连,7ms 就失败)。
     *
     * 【PendingIntent 必须 MUTABLE】安卓 12 起不可变的收不到 RemoteInput 结果。
     */
    public static Notification.Action inlineCodeAction(Context c) {
        RemoteInput ri = new RemoteInput.Builder(KEY_CODE).setLabel("在这里填 6 位配对码").build();
        Intent submit = new Intent(c, WirelessPairingReceiver.class).setAction(ACTION_SUBMIT);
        int flags = PendingIntent.FLAG_UPDATE_CURRENT
                | (Build.VERSION.SDK_INT >= 31 ? PendingIntent.FLAG_MUTABLE : 0);
        PendingIntent pi = PendingIntent.getBroadcast(c, 9, submit, flags);
        return new Notification.Action.Builder(
                Icon.createWithResource(c, android.R.drawable.ic_menu_send), "填码并激活", pi)
                .addRemoteInput(ri).build();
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
