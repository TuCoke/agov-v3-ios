package com.autoagent;

import android.content.Context;
import android.provider.Settings;
import android.util.Log;

/**
 * 无线调试的自动开关。
 *
 * 【为什么需要它】安卓自己会在「重启手机」「断开 Wi-Fi」时把无线调试关掉（系统行为，
 * 不是我们的问题）。关掉之后连不上，agent 就起不来 —— 表现是"重启一次就失联，得人再去点一次"。
 *
 * 唯一允许我们替用户打开它的办法，是拿到 WRITE_SECURE_SETTINGS（系统级权限）：
 *   · 配对成功那一刻我们用 shell 身份 `pm grant <自己的包> …` 自授（见 Activator）；
 *   · 有了它，开机时就能直接写 Settings.Global.ADB_WIFI_ENABLED = 1；
 *   · 没有它（还没配对过 / 被撤销）就什么都不做，只记一行日志，不反复弹提示打扰用户。
 *
 * 只开不关：不碰 USB 调试、不碰开发者选项，也不在用户手工关掉后强行打开 ——
 * 那是用户的决定，我们不能替他改回去。
 */
public final class WirelessDebugging {

    private static final String TAG = "AutoAgentWifi";

    /**
     * 键名用字面量，不用 Settings.Global.ADB_WIFI_ENABLED。
     *
     * 那个常量是 @hide 的（编译期找不到符号，实测报"找不到符号 ADB_WIFI_ENABLED"），
     * 但键名本身是稳定契约 —— 系统设置里就是 "adb_wifi_enabled"。
     */
    private static final String KEY = "adb_wifi_enabled";

    private WirelessDebugging() {}

    /** 当前是否已打开（读得到就是打开）。 */
    public static boolean isOn(Context c) {
        return setting(c) == 1;
    }

    /**
     * 尝试打开无线调试。
     *
     * @return true 表示写成功（不代表已经连上，只是开关拨到了 1）
     */
    public static boolean ensureOn(Context c) {
        if (isOn(c)) return true;
        try {
            Settings.Global.putInt(c.getContentResolver(), KEY, 1);
            Log.i(TAG, "已打开无线调试");
            return true;
        } catch (Throwable t) {
            // 没有 WRITE_SECURE_SETTINGS：正常情况（还没配对过），不去打扰用户
            Log.i(TAG, "打不开无线调试（还没有系统级写设置权限）: " + t.getClass().getSimpleName());
            return false;
        }
    }

    private static int setting(Context c) {
        try {
            return Settings.Global.getInt(c.getContentResolver(), KEY, 0);
        } catch (Throwable t) {
            return 0;
        }
    }
}
