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

    /**
     * 上次生成启动脚本时用的服务端地址。用来判断"用户是不是换了服务端"——
     * 换了就把上一个服务端学到的 LAN 端点缓存(agent_endpoints.txt)作废,
     * 免得从本地切公网后 agent 还往旧服务端的内网地址上回落(见 Assets.prepare)。
     * 只在【真的变了】时清:同地址的每次看护重拉不该误删,否则破坏"重启直连 LAN"。
     */
    public static String lastServer(Context c) { return p(c).getString("lastServer", ""); }
    public static void setLastServer(Context c, String s) { p(c).edit().putString("lastServer", s.trim()).apply(); }

    /**
     * 用户按下的"闸":勾上之后【谁都不许再把内核拉起来】,直到用户自己取消。
     *
     * 【为什么需要一个持久标志,而不是一个"停止"按钮】
     * 原来的「停止」只做了两件事:pkill agent + stopService。可拉起 agent 的地方有三处,
     * 它只掐掉了一处:
     *   1. AgentService 的 15 秒看护循环 —— stopService 能停,但
     *   2. START_STICKY —— 系统(尤其 MIUI)回收前台服务后会自己把它重建,onStartCommand
     *      一跑 worker 又起来了,看护循环回来,agent 跟着回来
     *   3. BootReceiver —— 重启手机后 autoStart 直接把服务拉起来
     * 于是用户的体感是"点了停止,过一会儿它又自己活了",而且完全看不出是谁拉的。
     *
     * 所以停止这件事必须是【一个存下来的状态】,不是一次动作:上面三处每次要拉起之前
     * 都先看这个标志。这也正是它做成勾选框而不是按钮的原因 —— 按钮表达动作,
     * 勾选框表达状态,而用户要的本来就是"保持停着"。
     *
     * 默认 false:装完就该能跑,不能让新用户对着一个默认停着的内核发愁。
     *
     * 【为什么还要看闸文件,而不是只看这个开关】停止内核有两条来路:
     * 手机上勾这个框,和【控制台远程下发】。远程那条只会写闸文件 ——
     * 它够不着 APK 的 SharedPreferences,也不该够得着。
     *
     * 只看开关的后果真机实测过:远程停了之后 agent 确实退出了,可 APK 的 15 秒看护
     * 完全不知情,每 15 秒把它拉起来一次;agent 一启动看到闸又立刻自退。
     * 表面上"停住了",实际是每 15 秒一次启动-退出的空转 —— 白耗电、日志刷满,
     * 而且从控制台看这台设备就是"怎么点都停不干净"。
     *
     * 取【并集】:任意一路说停就是停。两路各自恢复各自的(勾选框取消 / 控制台唤醒),
     * 互不覆盖。
     */
    public static boolean paused(Context c) {
        if (p(c).getBoolean("paused", false)) return true;
        try {
            java.io.File dir = c.getExternalFilesDir(null);
            return dir != null && new java.io.File(dir, PAUSE_FILE_NAME).exists();
        } catch (Exception e) {
            return false; // 读不到外部目录时按"没停"处理:宁可多跑,不要莫名其妙停着
        }
    }

    /**
     * 落闸 / 抬闸。【要写两处】。
     *
     * SharedPreferences 给 APK 自己看(AgentService 看护、BootReceiver);
     * 同时在 external files 目录放一个空文件给【装机器种下的 sh 看护循环】看 ——
     * 那个循环是 shell 身份的进程,读不了 APK 私有的 shared_prefs,它压根不知道
     * 你勾了停止。这正是"勾了停止内核却还在线"的真凶:真机实测,pkill 掉 agent
     * 之后 4 秒它就被那个循环拉回来了。
     *
     * 【为什么不干脆把循环杀掉】守护是要留的:非 root 机器上 agent 会被 LMK 静默回收,
     * 没人拉它就彻底掉线。让守护看得见闸,停的时候它空转、恢复的时候自己继续,
     * 守护全程不下岗。
     *
     * 文件放 external files 目录:APK 写得了,shell 读得了(/sdcard 全局可读),
     * 而且心跳文件 agent.alive 本来就在这儿,两个放一块儿好找。
     * 写失败不抛异常 —— 那只会让"停止"这个动作整个失败,而 SharedPreferences
     * 那一半其实已经生效了。
     */
    public static void setPaused(Context c, boolean v) {
        p(c).edit().putBoolean("paused", v).apply();
        try {
            java.io.File dir = c.getExternalFilesDir(null);
            if (dir == null) return;
            java.io.File f = new java.io.File(dir, PAUSE_FILE_NAME);
            java.io.File local = new java.io.File(dir, PAUSE_LOCAL_NAME);
            if (v) {
                dir.mkdirs();
                new java.io.FileOutputStream(f).close(); // 空文件,存在与否就是全部语义
                new java.io.FileOutputStream(local).close();
            } else {
                f.delete();
                local.delete();
            }
        } catch (Exception ignored) {
        }
    }

    /** 闸文件名。看护循环里那句 `[ -f …/agent.paused ]` 认的就是它,两边改要一起改。 */
    public static final String PAUSE_FILE_NAME = "agent.paused";

    /**
     * 「这一闸是人在手机上亲手落的」的标记。
     *
     * 【为什么要多一个文件】服务端现在支持远程唤醒:停机期间守护循环每 60 秒问一次
     * 服务端"能起了吗"。可是你在【手机上】勾停止,服务端并不知道 —— 它库里记的还是
     * "没停",于是一分钟后就回一句"能起",把你刚亲手停掉的机器又拉起来了。
     *
     * 有这个标记,守护看到就干脆不问。语义很清楚:【谁停的,谁才能起】——
     * 手机上勾的,回手机上取消;控制台停的,控制台唤醒。
     *
     * 装机脚本会把它和闸文件一起删掉:重装本身就是"要它跑"的意思。
     */
    public static final String PAUSE_LOCAL_NAME = "agent.paused.local";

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

    // ---- 新界面用的单字段写入 ----
    //
    // 【为什么不直接让 Activity 改 SharedPreferences】配置的读写规则(trim、默认值、
    // 哪些项会影响 agent 启动参数)集中在这里一处,散到各个 Activity 里以后必然漂移。
    public static void setServer(Context c, String v)   { p(c).edit().putString("server", v == null ? "" : v.trim()).apply(); }
    public static void setToken(Context c, String v)    { p(c).edit().putString("token", v == null ? "" : v.trim()).apply(); }
    public static void setDeviceId(Context c, String v) { p(c).edit().putString("deviceId", v == null ? "" : v.trim()).apply(); }
    public static void setAutoStart(Context c, boolean v) { p(c).edit().putBoolean("autoStart", v).apply(); }
    public static void setKeepAlive(Context c, boolean v) { p(c).edit().putBoolean("keepAlive", v).apply(); }

    /** 登录后缓存的账号信息，只用于界面显示；权限判断永远在服务端。 */
    public static String accountName(Context c) { return p(c).getString("accountName", ""); }
    public static String accountRole(Context c) { return p(c).getString("accountRole", ""); }
    public static void setAccount(Context c, String name, String role) {
        p(c).edit()
            .putString("accountName", name == null ? "" : name)
            .putString("accountRole", role == null ? "" : role)
            .apply();
    }

    /** 最近一次读到的内核版本（界面展示用，来源 /data/local/tmp/agent.bin.ver）。 */
    public static String kernelVersion(Context c) { return p(c).getString("kernelVersion", ""); }
    public static void setKernelVersion(Context c, String v) {
        p(c).edit().putString("kernelVersion", v == null ? "" : v.trim()).apply();
    }
}
