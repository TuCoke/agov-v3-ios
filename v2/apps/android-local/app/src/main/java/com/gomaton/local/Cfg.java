package com.gomaton.local;

import android.content.Context;
import android.content.SharedPreferences;

/**
 * 本地配置。模型的接口地址/Key/模型名全都只写在这台手机的私有目录里 ——
 * 脱机版的定位就是"手机直连模型厂商",我们这边没有任何服务端参与,
 * 所以也没有"从后台下发配置"这条路,配置必须在 App 里自己填。
 */
public final class Cfg {
    private static final String FILE = "gomaton";

    private static SharedPreferences sp(Context c) {
        return c.getSharedPreferences(FILE, Context.MODE_PRIVATE);
    }

    // ---- 模型 ----
    public static String base(Context c)  { return sp(c).getString("base", ""); }
    public static String key(Context c)   { return sp(c).getString("key", ""); }
    public static String model(Context c) { return sp(c).getString("model", ""); }

    public static void saveModel(Context c, String base, String key, String model) {
        sp(c).edit().putString("base", base.trim())
                .putString("key", key.trim())
                .putString("model", model.trim()).apply();
    }

    /** 三项齐了才算配好 —— 缺一个都跑不起来,不如在首页就标成"未配置"。 */
    public static boolean modelReady(Context c) {
        return !base(c).isEmpty() && !key(c).isEmpty() && !model(c).isEmpty();
    }

    // ---- 执行 ----
    public static int maxSteps(Context c)  { return sp(c).getInt("maxSteps", 15); }
    public static void setMaxSteps(Context c, int n) { sp(c).edit().putInt("maxSteps", n).apply(); }

    public static boolean autoOverlay(Context c) { return sp(c).getBoolean("autoOverlay", true); }
    public static void setAutoOverlay(Context c, boolean b) { sp(c).edit().putBoolean("autoOverlay", b).apply(); }

    // ---- 悬浮窗 ----

    /**
     * 悬浮窗开着没有。【这是持久开关,不是"任务期间临时弹一下"】——
     * 用户开了就该一直在,退出 App 也在,直到他自己关掉。
     */
    public static boolean overlayOn(Context c) { return sp(c).getBoolean("overlayOn", false); }
    public static void setOverlayOn(Context c, boolean b) { sp(c).edit().putBoolean("overlayOn", b).apply(); }

    /**
     * 条的不透明度 0~100。默认 94。
     *
     * 【为什么这里要偏实,而不是像原来的大面板那样偏透】安卓的悬浮窗拿不到系统级毛玻璃
     * (blurBehind 要 API 31 + 额外开关),半透明的深色条压在【白底 App】上,底下的字会
     * 直接穿到条里来,两组字叠在一起谁都读不了 —— 真机上一眼就看出来了。
     * 而单行条本来只占 ~6% 屏幕,它不需要"透视":要看被操作的界面,眼睛看的是条以外那 94%。
     * 滑块仍然放开到 35%,想要"能透一点"的人自己调。
     */
    public static int overlayAlpha(Context c) { return sp(c).getInt("overlayAlpha", 94); }
    public static void setOverlayAlpha(Context c, int v) { sp(c).edit().putInt("overlayAlpha", v).apply(); }

    /**
     * 悬浮窗字号 80~140(%)。小屏想多看几步就调小,老花眼调大。
     *
     * 【默认 115 不是 100】100% 那档在真机上被反馈"胶囊有点小,不好点击"。
     * 与其只调基准值,不如把默认档位抬一格 —— 嫌大的人还能自己调回去。
     */
    public static int overlayFont(Context c) { return sp(c).getInt("overlayFont", 115); }
    public static void setOverlayFont(Context c, int v) { sp(c).edit().putInt("overlayFont", v).apply(); }

    /**
     * 悬浮窗上次被拖到哪(没存过就用默认位置:底部正中)。
     *
     * 【必须记住】用户把它拖开一定是因为它挡住了什么,下次不该又挡回原处。
     *
     * 【存的是"相对底部居中的偏移",不是绝对坐标】
     *   x:相对屏幕中线的水平偏移(右正、左负,所以 -1 是合法值,
     *      "没存过"只能用 Integer.MIN_VALUE 表示)
     *   y:离屏幕底边的距离(往上为正)
     *
     * 【key 特意换成 ovX2/ovY2】v5 之前存的是左上角绝对坐标 —— 同一个数在两套语义下
     * 含义完全不同,沿用旧 key 会让升级上来的用户看到胶囊跑到屏幕外面去。
     * 换 key = 老用户回到默认的底部居中,干净利落。
     */
    public static int overlayX(Context c) { return sp(c).getInt("ovX2", Integer.MIN_VALUE); }
    public static int overlayY(Context c) { return sp(c).getInt("ovY2", -1); }
    public static void setOverlayPos(Context c, int x, int y) {
        sp(c).edit().putInt("ovX2", x).putInt("ovY2", y).apply();
    }

    /** 悬浮窗是缩着的吗。缩小态顶替了原来那颗悬浮球。 */
    public static boolean overlayMini(Context c) { return sp(c).getBoolean("ovMini", false); }
    public static void setOverlayMini(Context c, boolean b) { sp(c).edit().putBoolean("ovMini", b).apply(); }

    /**
     * 用户按过「全部停止」吗。【这是持久闸,必须落盘】——
     * 少了它,看护 15 秒后就把内核又拉起来,用户看到的是"我明明停了它自己又活了"
     * (云控版在这个坑上栽过:三处拉起来源只掐掉了一处)。
     */
    public static boolean stopped(Context c) { return sp(c).getBoolean("stopped", false); }
    public static void setStopped(Context c, boolean b) { sp(c).edit().putBoolean("stopped", b).apply(); }

    /**
     * 无线调试配对成功过没有。
     *
     * 【为什么要记这一笔】"第一次用要配一次"和"以前配过、现在失效了"是两件事,
     * 说错了用户会一头雾水:他从来没配过,界面却告诉他"配对记录失效了"。
     * 系统那份已配对列表我们读不到(而且里面那条可能是旧密钥留下的,不能当依据)。
     */
    public static boolean pairedOnce(Context c) { return sp(c).getBoolean("pairedOnce", false); }
    public static void setPairedOnce(Context c, boolean b) { sp(c).edit().putBoolean("pairedOnce", b).apply(); }

    /**
     * 本地 API 的口令 —— 第一次用的时候随机生成一个,之后一直用它。
     *
     * 【为什么要有】内核的本地 API 只绑回环,挡住了局域网,却挡不住同一台手机上的
     * 其它 App —— 它们也能连 127.0.0.1。拉起内核时把这个口令传给它(-apitoken),
     * 双方都有、别人没有。存我们自己的私有目录,别的应用读不到。
     */
    public static String apiToken(Context c) {
        String t = sp(c).getString("apiToken", "");
        if (t.isEmpty()) {
            t = java.util.UUID.randomUUID().toString().replace("-", "");
            sp(c).edit().putString("apiToken", t).apply();
        }
        return t;
    }

    /** 在本 App 内也显示提示条(默认否:自家界面已经有完整执行卡,再浮一条只是挡自己)。 */
    public static boolean overlayInApp(Context c) { return sp(c).getBoolean("overlayInApp", false); }
    public static void setOverlayInApp(Context c, boolean b) { sp(c).edit().putBoolean("overlayInApp", b).apply(); }

    /**
     * 服务商模板。手机上手打接口地址和模型名是整个上手流程里最劝退的一步,
     * 选一下就填好,用户只需要粘 Key。
     *
     * 地址一律填到 /v1 那一层(OpenAI 兼容规范),内核拼 /chat/completions。
     */
    public static final String[][] VENDORS = {
            // 名字, base_url, 默认模型名
            {"智谱 AutoGLM", "https://open.bigmodel.cn/api/paas/v4", "autoglm-phone"},
            {"智谱 GLM-V",   "https://open.bigmodel.cn/api/paas/v4", "glm-4.6v"},
            {"阿里通义",     "https://dashscope.aliyuncs.com/compatible-mode/v1", "qwen3-vl-plus"},
            {"硅基流动",     "https://api.siliconflow.cn/v1", "Qwen/Qwen2.5-VL-72B-Instruct"},
            {"自定义",       "", ""},
    };

    private Cfg() {}
}
