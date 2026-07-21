package com.autoagent;

import android.content.Context;
import android.content.SharedPreferences;

/** 配置存取(SharedPreferences):服务端地址、token、设备名、是否自启。 */
public class Config {
    private static final String PREF = "autoagent";

    private static SharedPreferences p(Context c) {
        return c.getSharedPreferences(PREF, Context.MODE_PRIVATE);
    }

    public static String server(Context c)   { return p(c).getString("server", ""); }
    public static String token(Context c)     { return p(c).getString("token", ""); }
    public static String deviceId(Context c)  { return p(c).getString("deviceId", ""); }
    public static boolean autoStart(Context c){ return p(c).getBoolean("autoStart", true); }
    public static boolean keepAlive(Context c){ return p(c).getBoolean("keepAlive", true); }

    /** 悬浮窗日志窗尺寸档位:0 小 / 1 中 / 2 大(长按悬浮球循环)。 */
    public static int overlaySize(Context c){ return p(c).getInt("overlaySize", 1); }
    public static void setOverlaySize(Context c, int v){ p(c).edit().putInt("overlaySize", v).apply(); }

    public static void save(Context c, String server, String token, String deviceId,
                            boolean autoStart, boolean keepAlive) {
        p(c).edit()
            .putString("server", server.trim())
            .putString("token", token.trim())
            .putString("deviceId", deviceId.trim())
            .putBoolean("autoStart", autoStart)
            .putBoolean("keepAlive", keepAlive)
            .apply();
    }
}
