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

    /** 悬浮窗日志窗尺寸滑块(0-100 → 屏幕比例);默认 46。 */
    public static int overlaySizeProg(Context c){ return p(c).getInt("ovSize", 46); }
    public static void setOverlaySizeProg(Context c, int v){ p(c).edit().putInt("ovSize", v).apply(); }
    /** 悬浮窗日志字号滑块(0-11 → 7-18sp);默认 2(=9sp)。 */
    public static int overlayFontProg(Context c){ return p(c).getInt("ovFont", 2); }
    public static void setOverlayFontProg(Context c, int v){ p(c).edit().putInt("ovFont", v).apply(); }
    /** 悬浮窗日志背景不透明度滑块(0-100 → alpha 0x30-0xF0);默认 50(半透明)。 */
    public static int overlayAlphaProg(Context c){ return p(c).getInt("ovAlpha", 50); }
    public static void setOverlayAlphaProg(Context c, int v){ p(c).edit().putInt("ovAlpha", v).apply(); }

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
