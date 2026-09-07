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
        say(log, "激活开始:root → adb-tcp(端口 " + adbTcpPort() + ")");
        Activation.get().step("正在把内核拉起来…", 72);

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
        String hp = discover(c, "_adb-tls-pairing._tcp", 8000);
        if (hp == null) {
            say(log, "没发现配对服务 —— 请确认「无线调试」开着,并停在「使用配对码配对设备」那个页面");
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
                say(log, "配对没成功 —— 配对码输错了,或者那个框已经关掉、码过期了。"
                        + "重新点一次「使用配对码配对设备」,拿到新码再填。");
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
            say(log, "连不上无线调试端口: " + e.getMessage()
                    + "\n如果手机上弹了「要允许调试吗」,点允许后再试一次。");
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
