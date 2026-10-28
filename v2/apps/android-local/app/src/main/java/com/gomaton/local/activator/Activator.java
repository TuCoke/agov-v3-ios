package com.gomaton.local.activator;

import android.content.Context;
import com.gomaton.local.Activation;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.os.Build;
import android.util.Log;

import com.gomaton.local.Shell;

import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

/**
 * 免电脑激活 —— 三级阶梯,从最省事的往下试。
 *
 * ① **root**:有 su 就直接跑脚本。全自动,体验最好(模拟器、刷机党)。
 * ② **adb-tcp 已开**:`service.adb.tcp.port` 有值(部分定制 ROM/盒子/模拟器默认开,
 *    或者用户以前用电脑执行过一次 `adb tcpip`)→ 用内置 adb 连回环就能拿到 shell。
 * ③ **无线调试**(安卓 11+):**这是没有电脑的用户唯一的路**。分两种:
 *    · 已经配对过 → mDNS 现找 `_adb-tls-connect._tcp` 的端口(每次开关都会变),直连跑脚本
 *    · 没配过 → 让用户在「无线调试」页拿 6 位配对码,填进通知栏那条通知的内联输入框
 *    ⚠️ 配对端口(`_adb-tls-pairing._tcp`)是**一次性**的,配完就关,不能拿它跑命令 ——
 *       原来的实现就栽在这儿,而且它还假设能开出一个固定的 5555 来用(`adb tcpip` 时代的老路)。
 *
 * 【为什么必须拿到 shell】内核要注入点击、读控件树,普通应用权限做不到。
 * 而一台没有电脑的手机想拿 shell,除了 root 就只有无线调试这一条 —— Shizuku 也一样。
 *
 * 安卓 10 及以下没有无线调试:那类机器没电脑走不通,只能借电脑跑一次(见 README)。
 */
public final class Activator {

    private static final String TAG = "Gomaton";

    public interface Log2 { void log(String s); }

    private static void say(Log2 l, String s) {
        // 【无论有没有回调都往 logcat 留一份】激活失败是这条链上最常见的故障点,
        // 而看护那边调用时回调是 null —— 少了这句,所有失败原因就凭空消失了,
        // 表现是"每 15 秒重试一次却查无实据"。
        android.util.Log.i(TAG, s);
        if (l != null) l.log(s);
    }

    /**
     * 非交互激活:先 root,再 adb-tcp。成功返回用的哪条路,失败返回 null(要走无线调试)。
     */
    public static String tryAuto(Context c, String apiToken, Log2 log) {
        String script;
        try {
            script = Deploy.prepare(c, apiToken);
        } catch (Exception e) {
            say(log, "铺资源失败: " + e.getMessage());
            // 铺不出去是【我们自己的问题】(空间不够/包里没这个架构),
            // 不能让它掉进"去开无线调试"那条建议里 —— 那会把用户引到完全无关的地方。
            Activation.get().fail("内核资源没能铺出去:" + e.getMessage()
                    + "\n\n常见原因:手机存储空间不足(需要约 100MB),"
                    + "或者这个安装包里没有适合本机的架构。");
            return null;
        }
        say(log, "激活开始:Shizuku → root → adb-tcp(端口 " + adbTcpPort() + ")");
        Activation.get().step("正在把内核拉起来…", 72);

        // ⓪ Shizuku —— 没有电脑时的唯一路子,也是最省事的一条。
        //
        // 【为什么把它放在最前面】用户在 Shizuku 里已经授过权了,这里就是零操作:
        // 绑一个跑在 shell 身份下的小服务,把同一份脚本交给它跑完就行。
        // 我们自己那套"配对码"已经不要了 —— 安卓 11+ 不借电脑就只有这一条(见 Shz 的注释)。
        if (com.gomaton.local.shizuku.Shz.running()
                && com.gomaton.local.shizuku.Shz.granted()) {
            try {
                Activation.get().step("用 Shizuku 拉起内核…", 80);
                String out = com.gomaton.local.shizuku.Shz.exec("sh " + script);
                if (waitKernel(c, 15)) {
                    say(log, "已用 Shizuku 激活");
                    return "shizuku";
                }
                say(log, "Shizuku 跑了脚本但内核没起来: " + brief(out));
            } catch (Throwable e) {
                say(log, "Shizuku 激活失败: " + e.getMessage());
            }
        }

        // ① root
        try {
            if (Shell.hasRoot()) {
                Activation.get().step("用 root 拉起内核…", 78);
                Shell.su("sh " + script);
                if (waitKernel(c, 12)) {
                    say(log, "已用 root 激活");
                    return "root";
                }
                say(log, "root 跑了脚本但内核没起来,看 kernel.log");
            }
        } catch (Throwable ignored) {
        }

        // ② adb-tcp 端口已开
        int port = adbTcpPort();
        if (port > 0) {
            try {
                Activation.get().step("用调试端口拉起内核…", 85);
                String out = AdbConnectionManager.get(c).exec("127.0.0.1", port, "sh " + script);
                if (waitKernel(c, 15)) {
                    say(log, "已用 adb-tcp(:" + port + ")激活");
                    return "adb";
                }
                say(log, "adb-tcp 跑了脚本但内核没起来: " + brief(out));
            } catch (Exception e) {
                // 第一次连会在手机上弹"允许USB调试吗" —— 用户点了允许之后再点一次激活就好。
                say(log, "adb-tcp 连接失败(手机上如果弹了「允许USB调试」,点允许后再试): " + e.getMessage());
            }
        }

        // ③ 无线调试【已经配对过】——直接连它的动态端口,不用再输配对码。
        //
        // 【这一档原来根本没有,而它正是"我明明配对过了却还是起不来"的原因】
        // 配对是一次性的:配完之后我们的密钥就在系统的已配对列表里了(设置里能看到
        // "已配对的设备 → Gomaton")。但点「激活内核」走的这个 tryAuto 只看 root 和
        // 固定端口 5555,从来不去找无线调试自己那个端口 —— 于是永远失败,
        // 还继续提示用户"去配对",而他早就配过了。
        //
        // 无线调试的端口每次开关都会变,所以每次都得用 mDNS 现找。
        // 【开关没开就自己开】拿到 WRITE_SECURE_SETTINGS 之后这一步不用麻烦用户 ——
        // 不然每次重启都要他自己翻到开发者选项里去拨一下,而他根本记不住在哪。
        if (wirelessSupported() && !wirelessOn(c)) {
            String why = turnWirelessOn(c);
            say(log, why == null ? "已自己打开「无线调试」" : ("没能自己打开无线调试:" + why));
        }

        if (wirelessSupported() && wirelessOn(c)) {
            try {
                Activation.get().step("用无线调试拉起内核…", 88);
                String out = execOverWireless(c, AdbConnectionManager.get(c), "sh " + script, log);
                if (out != null) {
                    if (waitKernel(c, 15)) {
                        say(log, "已用无线调试激活(已配对,免输码)");
                        com.gomaton.local.Cfg.setPairedOnce(c, true);   // 能直连说明配对是有效的
                        selfGrantAfterActivate(AdbConnectionManager.get(c), c, log);
                        return "wireless";
                    }
                    say(log, "无线调试跑了脚本但内核没起来: " + brief(out));
                }
            } catch (Throwable e) {
                say(log, "无线调试激活失败: " + e);
            }
        }
        return null;
    }

    /**
     * 无线调试开着吗。
     *
     * 【为什么要先查这个】没开的时候 mDNS 会白等 8 秒才返回 null,而激活流程里
     * 这 8 秒是干等 —— 用户看着进度条卡在 88% 不动。查一下开关就能直接跳过。
     */
    public static boolean wirelessOn(Context c) {
        try {
            return android.provider.Settings.Global.getInt(
                    c.getContentResolver(), "adb_wifi_enabled", 0) == 1;
        } catch (Throwable e) {
            return false;   // 读不到就当没开,让它走"要用户配对"那条路
        }
    }

    /** 安卓 11+ 才有无线调试。 */
    public static boolean wirelessSupported() {
        return Build.VERSION.SDK_INT >= 30;
    }

    /**
     * 正在"录屏读码 + 自动配对"中。
     *
     * 【看护必须让路】这两条线会同时去铺资源、跑同一个脚本、抢同一个 adb 连接。
     * 真机日志里就出现过:自动配对这边刚配好、看护那边的 adb-tcp 线同时在跑,
     * 结果一条报"跑了脚本但内核没起来"(其实是等超时),另一条报"连不上端口",
     * 而内核几秒后好端端地起来了 —— 两句假错误,全是自己踩自己。
     */
    private static final java.util.concurrent.atomic.AtomicBoolean autoPairing =
            new java.util.concurrent.atomic.AtomicBoolean(false);

    public static boolean isAutoPairing() { return autoPairing.get(); }
    public static void setAutoPairing(boolean b) { autoPairing.set(b); }

    /** 有没有「改系统设置」权限 —— 第一次激活成功时由那条 shell 用 pm grant 授的。 */
    public static boolean canWriteSecure(Context c) {
        try {
            return c.checkSelfPermission(android.Manifest.permission.WRITE_SECURE_SETTINGS)
                    == android.content.pm.PackageManager.PERMISSION_GRANTED;
        } catch (Throwable e) {
            return false;
        }
    }

    /**
     * 让手机自己把「无线调试」打开。成功(或本来就开着)返回 null,否则返回说得清的原因。
     *
     * 【这一步省掉的是什么】无线调试重启就关。没有它,用户每次开机都得自己摸进
     * 设置 → 开发者选项 → 无线调试 拨一下 —— 那个位置连我们自己都要找两下。
     * 有了 WRITE_SECURE_SETTINGS 之后这一项就是普通的 Global 设置,写进去即可。
     *
     * 【注意:这不能省掉"第一次配对"】配对码是系统用来确认"这把密钥的主人就坐在
     * 手机前面"的唯一手段,没有任何 API 能让 App 自己把自己的密钥塞进已授权列表 ——
     * Shizuku 也一样。这里省掉的只是"每次都要手动去拨那个开关"。
     */
    public static String turnWirelessOn(Context c) {
        if (!wirelessSupported()) return "这台手机是安卓 10 或更早,系统里没有「无线调试」";
        if (wirelessOn(c)) return null;
        if (!canWriteSecure(c)) return "还没拿到「改系统设置」权限(第一次激活成功后才会有)";
        try {
            android.provider.Settings.Global.putInt(c.getContentResolver(), "adb_wifi_enabled", 1);
        } catch (Throwable e) {
            return "系统不让改这一项:" + e;
        }
        // 【必须读回来确认】写不进去时有的 ROM 不抛异常,只是默默不生效 ——
        // 不确认的话我们会以为开好了,然后去等一个永远不会出现的 mDNS 服务。
        // adbd 起 TLS 服务要一两秒,所以给到 4 秒。
        for (int i = 0; i < 20; i++) {
            if (wirelessOn(c)) return null;
            try { Thread.sleep(200); } catch (InterruptedException e) { break; }
        }
        return "写进去了但没生效 —— 这个 ROM 拦了";
    }

    /** 当前 adb-tcp 端口(service/persist 任一有值即算已开);没开返回 0。 */
    public static int adbTcpPort() {
        String v = getprop("service.adb.tcp.port");
        if (v.isEmpty()) v = getprop("persist.adb.tcp.port");
        try {
            return Integer.parseInt(v.trim());
        } catch (Exception e) {
            return 0;
        }
    }

    private static String getprop(String k) {
        try {
            Process p = new ProcessBuilder("getprop", k).redirectErrorStream(true).start();
            byte[] b = new byte[64];
            int n = p.getInputStream().read(b);
            p.waitFor();
            return n > 0 ? new String(b, 0, n).trim() : "";
        } catch (Exception e) {
            return "";
        }
    }

    /**
     * 无线调试:配对 + 开 tcpip:5555 + 跑脚本。
     *
     * host/port 由 mDNS 发现(系统把配对服务播成 _adb-tls-pairing._tcp),
     * code 是用户从「使用配对码配对设备」那个框里看到的六位数。
     */
    public static boolean wirelessPairAndActivate(Context c, String code, Log2 log) {
        // 先现找(用户还停在配对框上时能找到),找不到就用蹲守时记下来的那个。
        // 【这一步是这条路能不能走通的关键】见 watchPairing 的注释:离开那一屏之后
        // 广播就停了,但端口还在听 —— 只现找的话必然报"没发现配对服务"。
        String hp = discover(c, "_adb-tls-pairing._tcp", 4000);
        if (hp == null) {
            hp = pairedEndpoint();
            if (hp != null) say(log, "用刚才记下的配对端口: " + hp);
        }
        if (hp == null) {
            say(log, "没发现配对服务 —— 请先在「无线调试」里点一次「使用配对码配对设备」,"
                    + "让那个 6 位码的框出现过(出现的那一下我们才能记住端口)。");
            return false;
        }
        String[] a = hp.split(":");
        return wirelessActivate(c, a[0], Integer.parseInt(a[1]), code, log);
    }

    public static boolean wirelessActivate(Context c, String host, int port, String code, Log2 log) {
        String script;
        try {
            script = Deploy.prepare(c, com.gomaton.local.Cfg.apiToken(c));
        } catch (Exception e) {
            say(log, "铺资源失败: " + e.getMessage());
            return false;
        }
        try {
            AdbConnectionManager m = AdbConnectionManager.get(c);
            say(log, "正在配对 " + host + ":" + port + " …");

            // 【配对结果必须看】原来这里把返回值扔了,配对失败也照样往下走,
            // 最后报的错和真实原因(码输错了/码过期了)完全无关。
            if (!m.pairCode(host, port, code)) {
                // 【把真实原因带出来】不带的话这句套话会把"码错了"和"库/协议层出问题"
                // 混成一件事 —— 真机上排查时最坑的就是这个。
                String why = AdbConnectionManager.lastPairError();
                say(log, "配对没成功" + (why.isEmpty() ? "" : "(" + why + ")")
                        + " —— 如果码是对的,就重新点一次「使用配对码配对设备」拿个新码。");
                return false;
            }
            say(log, "配对成功,正在找调试端口…");

            String out = execOverWireless(c, m, "sh " + script, log);
            if (out == null) return false;
            if (waitKernel(c, 15)) {
                say(log, "已用无线调试激活");
                com.gomaton.local.Cfg.setPairedOnce(c, true);
                selfGrantAfterActivate(m, c, log);
                return true;
            }
            say(log, "脚本跑了但内核没起来: " + brief(out));
            return false;
        } catch (Exception e) {
            say(log, "配对/激活失败: " + e.getMessage());
            return false;
        }
    }

    /**
     * 在无线调试的【连接端口】上执行一条命令。返回 null = 没连上(原因已经 say 出去了)。
     *
     * 【这里原来是错的,而且正是"配对了也起不来内核"的根子】
     * 无线调试有两个 mDNS 服务、两个端口:
     *   _adb-tls-pairing._tcp  ← 配对用,一次性,配对完那个通道就关了
     *   _adb-tls-connect._tcp  ← 真正跑命令用的,端口每次开关无线调试都会变
     * 原来的代码配对完直接拿【配对端口】去发 tcpip / 跑脚本,必然失败;
     * 而且它还假设能开出一个固定的 5555 来用 —— 那是 `adb tcpip` 时代的老路子。
     */
    private static String execOverWireless(Context c, AdbConnectionManager m, String cmd, Log2 log) {
        String cp = discover(c, "_adb-tls-connect._tcp", 8000);
        if (cp == null) {
            say(log, "没找到无线调试的端口 —— 「无线调试」开关要保持开着,"
                    + "而且手机得连在 Wi-Fi 上(数据流量不行)。关一次再打开通常就好。");
            return null;
        }
        String[] b = cp.split(":");
        int cport = Integer.parseInt(b[1]);
        say(log, "正在通过 " + b[0] + ":" + cport + " 拉起内核…");
        try {
            String out = m.exec(b[0], cport, cmd);
            // 顺手开一个稳定的 5555:密钥已经授权过,以后重启手机点一下激活就能直连,
            // 不用再配对。【放在后面做】它成不成都不影响这一次。
            m.tcpip(b[0], cport, 5555);
            return out;
        } catch (Exception e) {
            // 【别把 adbd 的原文甩给用户】它回的是一句英文 "ADB pairing is required."——
            // 真机上这句直接显示在通知栏里,用户既看不懂,也不知道下一步该干嘛。
            // 这个错其实是好消息:无线调试开着、端口也找到了,只差配对那一次。
            String msg = String.valueOf(e.getMessage());
            if (msg.toLowerCase().contains("pairing")) {
                say(log, "无线调试开着,但还没和本机配对过 —— "
                        + "下拉通知栏,展开 Gomaton 的通知,在「填码并激活」里填一次 6 位码(只需一次)。");
            } else {
                say(log, "连不上无线调试端口(" + msg + ")。"
                        + "\n如果手机上弹了「要允许调试吗」,点允许后再试一次。");
            }
            return null;
        }
    }

    /**
     * 激活成功后,借这条 shell 给自己授 WRITE_SECURE_SETTINGS。
     *
     * 【这一步决定"重启后要不要再来一遍"】拿到这个权限,App 以后就能自己
     * `settings put global adb_wifi_enabled 1` 打开无线调试、用已授权的密钥直连、
     * 把内核拉起来 —— 用户零操作。拿不到就只能每次重启让他手动开一次开关。
     *
     * WRITE_SECURE_SETTINGS 的保护级别带 development 标志,所以 shell 身份的
     * `pm grant` 授得动,不需要 root(市面上一堆调系统设置的 App 就是这么干的)。
     * ⚠️ 但 MIUI/HyperOS 有可能拦 —— 这条尚未在真机上验过。
     */
    private static void selfGrantAfterActivate(AdbConnectionManager m, Context c, Log2 log) {
        try {
            String out = m.exec("127.0.0.1", 5555,
                    "pm grant " + c.getPackageName() + " android.permission.WRITE_SECURE_SETTINGS");
            say(log, out.trim().isEmpty()
                    ? "已拿到「改系统设置」权限 —— 以后重启能自动恢复"
                    : ("自授权限没成功(重启后需要手动开一次无线调试): " + brief(out)));
        } catch (Exception e) {
            say(log, "自授权限失败(重启后需手动开无线调试): " + e.getMessage());
        }
    }

    /** 等内核的本地 API 起来。脚本跑完 ≠ 内核活了(so 加载失败会当场崩)。 */
    private static boolean waitKernel(Context c, int tries) {
        for (int i = 0; i < tries; i++) {
            if (com.gomaton.local.Kernel.alive()) return true;
            try {
                Thread.sleep(700);
            } catch (InterruptedException e) {
                return false;
            }
        }
        return false;
    }

    private static String brief(String s) {
        if (s == null) return "";
        s = s.trim().replace('\n', ' ');
        return s.length() > 200 ? s.substring(0, 200) + "…" : s;
    }

    // ---- 配对端口的"蹲守" ----
    //
    // 【为什么要蹲守,而不是用时再找】2026-09-26 真机(小米 12S Pro / HyperOS)实测出来的:
    //   · 系统那个「与设备配对」框一开,adbd 就开一个配对端口并用 mDNS 广播出来;
    //   · 用户一旦离开那一屏(去别的 App 填码),**广播就停了** —— 这时候再 discover 必然
    //     返回 null,报"没发现配对服务",看起来像配对失效了;
    //   · 但那个 TCP 端口**还在听**(按 HOME 之后从电脑 telnet 过去照样通,实测)。
    // 所以:在用户去看码之前就开始蹲,抓到就把 host:port 记下来;等他回来填码时直接用
    // 记下来的那个,不再依赖当时还有没有广播。

    private static volatile String pairEndpoint;
    private static NsdManager.DiscoveryListener pairWatch;
    private static NsdManager pairNsd;

    /** 返回蹲到的配对端口("host:port"),没蹲到返回 null。 */
    public static String pairedEndpoint() { return pairEndpoint; }

    /** 开始蹲配对端口。用户点「开始配对」时调,跳设置页之前。 */
    public static synchronized void watchPairing(Context c) {
        stopWatchPairing();
        pairEndpoint = null;
        final NsdManager nsd = (NsdManager) c.getSystemService(Context.NSD_SERVICE);
        if (nsd == null) return;
        pairNsd = nsd;
        pairWatch = new NsdManager.DiscoveryListener() {
            @Override public void onStartDiscoveryFailed(String s, int i) {}
            @Override public void onStopDiscoveryFailed(String s, int i) {}
            @Override public void onDiscoveryStarted(String s) {}
            @Override public void onDiscoveryStopped(String s) {}
            @Override public void onServiceLost(NsdServiceInfo s) {}
            @Override public void onServiceFound(NsdServiceInfo s) {
                nsd.resolveService(s, new NsdManager.ResolveListener() {
                    @Override public void onResolveFailed(NsdServiceInfo i, int e) {}
                    @Override public void onServiceResolved(NsdServiceInfo i) {
                        pairEndpoint = i.getHost().getHostAddress() + ":" + i.getPort();
                        Log.i(TAG, "蹲到配对端口: " + pairEndpoint);
                    }
                });
            }
        };
        try {
            nsd.discoverServices("_adb-tls-pairing._tcp", NsdManager.PROTOCOL_DNS_SD, pairWatch);
            Log.i(TAG, "开始蹲配对端口");
        } catch (Throwable e) {
            Log.w(TAG, "蹲配对端口失败: " + e);
            pairWatch = null;
        }
    }

    public static synchronized void stopWatchPairing() {
        if (pairNsd != null && pairWatch != null) {
            try { pairNsd.stopServiceDiscovery(pairWatch); } catch (Throwable ignored) {}
        }
        pairWatch = null;
    }

    // ---- mDNS 发现 ----

    private static String discover(Context c, final String type, long timeoutMs) {
        final NsdManager nsd = (NsdManager) c.getSystemService(Context.NSD_SERVICE);
        if (nsd == null) return null;
        final String[] found = new String[1];
        final CountDownLatch latch = new CountDownLatch(1);
        final NsdManager.DiscoveryListener[] dl = new NsdManager.DiscoveryListener[1];
        dl[0] = new NsdManager.DiscoveryListener() {
            @Override public void onStartDiscoveryFailed(String s, int i) { latch.countDown(); }
            @Override public void onStopDiscoveryFailed(String s, int i) {}
            @Override public void onDiscoveryStarted(String s) {}
            @Override public void onDiscoveryStopped(String s) {}
            @Override public void onServiceLost(NsdServiceInfo s) {}
            @Override public void onServiceFound(NsdServiceInfo s) {
                nsd.resolveService(s, new NsdManager.ResolveListener() {
                    @Override public void onResolveFailed(NsdServiceInfo i, int e) {}
                    @Override public void onServiceResolved(NsdServiceInfo i) {
                        found[0] = i.getHost().getHostAddress() + ":" + i.getPort();
                        latch.countDown();
                    }
                });
            }
        };
        try {
            nsd.discoverServices(type, NsdManager.PROTOCOL_DNS_SD, dl[0]);
            latch.await(timeoutMs, TimeUnit.MILLISECONDS);
        } catch (Exception e) {
            Log.w(TAG, "mDNS 失败: " + e);
        } finally {
            try { nsd.stopServiceDiscovery(dl[0]); } catch (Exception ignored) {}
        }
        return found[0];
    }

    private Activator() {}
}
