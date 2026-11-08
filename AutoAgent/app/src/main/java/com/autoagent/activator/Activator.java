package com.autoagent.activator;

import android.content.Context;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.os.Build;

import com.autoagent.Config;
import com.topjohnwu.superuser.Shell;

import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

/**
 * 免电脑激活(对标 AutoGo privshell,用 libadb-android + libsu 自写):
 *   ① root(libsu):直接跑 start-agent.sh 起 agent。
 *   ② adb-tcp:service.adb.tcp.port 有值 → 内置 adb 连 127.0.0.1:port 跑脚本。
 *   ③ 无线调试(安卓11+):mDNS 找配对服务 → 用户输配对码 → pair → tcpip 5555 → 连 5555 跑脚本。
 * 三者都执行 Assets.prepare() 生成的 start-agent.sh(部署 + nohup 起我们的 agent)。
 */
public final class Activator {
    public interface Log {
        void log(String s);
    }

    private static void say(Log l, String s) {
        // 无论调用方给不给回调,都往 logcat 留一份。
        // AgentService 的看护是 tryAuto(c, null) —— 回调为 null 时,原来所有失败原因
        // (adb-tcp 连不上、需点允许调试、脚本无回应…)全部凭空消失,每 15s 重试一次
        // 却查无实据。激活失败是无 root 路径最常见的故障点,必须留痕。
        android.util.Log.i("AutoAgent", s);
        if (l != null) l.log(s);
    }

    /**
     * 非交互激活：无线调试(TLS) → root → adb-tcp。成功返回走了哪条路，全失败返回 null。
     *
     * 【顺序为什么是 TLS 第一】无 root 的机器上，配对过一次之后正路就是无线调试的 TLS 连接：
     * 不需要弹窗、不需要 5555。而 5555 是明文 adb 端口，adbd 要老式 RSA 认证，
     * 在我们这种"钥匙没被授权"的场景下必然被拒（真机日志：device asks for legacy RSA auth）。
     * 所以先把 TLS 试掉，不行再看 root，最后才退到 5555。
     */
    public static String tryAuto(Context c, Log log) {
        String script;
        say(log, "激活开始:无线调试(TLS) → root → adb-tcp(端口 " + adbTcpPort() + ")");
        try {
            script = Assets.prepare(c);
        } catch (Exception e) {
            say(log, "铺资源失败: " + e.getMessage());
            return null;
        }
        // ① 无线调试 TLS（配对过就能用，无需再扫码）
        try {
            AdbConnectionManager m = AdbConnectionManager.get(c);
            // 先轻量探一下（echo ok），避免为"没配对"的设备白扫一轮端口还去跑脚本
            String probe = m.execTls("echo ok");
            if (probe != null && probe.contains("ok")) {
                String out = m.execTls("sh " + script);
                if (out.contains("agent-started")) {
                    say(log, "已用无线调试(TLS)激活");
                    grantSecureSettingsQuiet(c, m, log);
                    return "tls";
                }
                say(log, "TLS 连上了但脚本无回应: " + out.trim());
            }
        } catch (Exception e) {
            say(log, "无线调试(TLS)未就绪: " + e.getMessage());
        }
        // ② root
        try {
            if (Shell.getShell().isRoot()) {
                Shell.cmd("sh " + script).exec();
                say(log, "已用 root 激活");
                return "root";
            }
        } catch (Throwable ignored) {
        }
        // ③ adb-tcp(端口已开，且钥匙已被授权)
        int port = adbTcpPort();
        if (port > 0) {
            try {
                String out = AdbConnectionManager.get(c).exec("127.0.0.1", port, "sh " + script);
                if (out.contains("agent-started")) {
                    say(log, "已用 adb-tcp(:" + port + ")激活");
                    return "adb-tcp";
                }
                say(log, "adb-tcp 连上但脚本无回应: " + out.trim());
            } catch (Exception e) {
                say(log, "adb-tcp 失败(首次需在弹窗点允许调试?): " + e.getMessage());
            }
        } else {
            say(log, "adb-tcp 端口未开(需 root/电脑开过,或走无线调试)");
        }
        return null;
    }

    /** agent 是否在跑:root 用 su pgrep;无 root 用内置 adb(adb-tcp)pgrep —— 解决无root误报"未运行"。
     *
     *  【判活的匹配模式全项目只有这一种写法:pgrep -x agent.bin】。
     *  按【进程名】精确匹配,不要按 cmdline 匹路径:
     *    - 匹全路径:老的启动脚本用 `cd /tmp; ./agent.bin`,cmdline 里是相对路径,永远落空
     *    - 匹 "agent.bin" 子串:会把看护它的那条 sh 也算进来(它的命令行里也有这个词)
     *  真机实测过这三种,只有 -x 是对的。stop() 用的 pkill -x 也是同一套。 */
    private static final String PGREP_AGENT = "pgrep -x agent.bin";

    public static boolean agentRunning(Context c) {
        try {
            if (Shell.getShell().isRoot()) {
                return !Shell.cmd(PGREP_AGENT).exec().getOut().isEmpty();
            }
        } catch (Throwable ignored) {
        }
        int port = adbTcpPort();
        if (port > 0) {
            try {
                return AdbConnectionManager.get(c).exec("127.0.0.1", port, PGREP_AGENT).trim().length() > 0;
            } catch (Exception ignored) {
            }
        }
        return false;
    }

    /** 无线调试是否可用(安卓11+ 且 ARM)。 */
    public static boolean wirelessSupported() {
        if (Build.VERSION.SDK_INT < 30) return false;
        for (String a : Build.SUPPORTED_ABIS) if (a != null && a.startsWith("arm")) return true;
        return false;
    }

    /** service.adb.tcp.port(有值=adb-tcp 可直连)。 */
    public static int adbTcpPort() {
        String v = getprop("service.adb.tcp.port").trim();
        if (v.isEmpty()) v = getprop("persist.adb.tcp.port").trim();
        try {
            return Integer.parseInt(v);
        } catch (NumberFormatException e) {
            return 0;
        }
    }

    private static String getprop(String k) {
        try {
            Process p = new ProcessBuilder("getprop", k).redirectErrorStream(true).start();
            byte[] b = new byte[64];
            int n = p.getInputStream().read(b);
            p.waitFor();
            return n > 0 ? new String(b, 0, n) : "";
        } catch (Exception e) {
            return "";
        }
    }

    // ---- 无线调试配对(由 WirelessPairing 通知 + WirelessPairingReceiver 驱动)----

    /** mDNS 找 _adb-tls-pairing._tcp,返回 "host:port",超时/失败返回 null。 */
    public static String discoverPairing(Context c, long timeoutMs) {
        return discover(c, "_adb-tls-pairing._tcp", timeoutMs);
    }

    /** mDNS 找 _adb-tls-connect._tcp(配对成功后 adb 的 TLS 连接端口)。 */
    public static String discoverConnect(Context c, long timeoutMs) {
        return discover(c, "_adb-tls-connect._tcp", timeoutMs);
    }

    private static String discover(Context c, final String type, long timeoutMs) {
        final NsdManager nsd = (NsdManager) c.getSystemService(Context.NSD_SERVICE);
        if (nsd == null) return null;
        final CountDownLatch latch = new CountDownLatch(1);
        final String[] result = new String[1];
        final NsdManager.DiscoveryListener[] dl = new NsdManager.DiscoveryListener[1];
        dl[0] = new NsdManager.DiscoveryListener() {
            public void onStartDiscoveryFailed(String t, int e) { latch.countDown(); }
            public void onStopDiscoveryFailed(String t, int e) {}
            public void onDiscoveryStarted(String t) {}
            public void onDiscoveryStopped(String t) {}
            public void onServiceLost(NsdServiceInfo s) {}
            public void onServiceFound(NsdServiceInfo s) {
                nsd.resolveService(s, new NsdManager.ResolveListener() {
                    public void onResolveFailed(NsdServiceInfo s, int e) {}
                    public void onServiceResolved(NsdServiceInfo s) {
                        if (s.getHost() != null && result[0] == null) {
                            result[0] = s.getHost().getHostAddress() + ":" + s.getPort();
                            latch.countDown();
                        }
                    }
                });
            }
        };
        try {
            nsd.discoverServices(type, NsdManager.PROTOCOL_DNS_SD, dl[0]);
            latch.await(timeoutMs, TimeUnit.MILLISECONDS);
        } catch (Exception ignored) {
        } finally {
            try { nsd.stopServiceDiscovery(dl[0]); } catch (Exception ignored) {}
        }
        return result[0];
    }

    /** 通知 RemoteInput 收到配对码后调用:自己 mDNS 找配对服务(此刻系统配对框开着、服务在广播),再配对+激活。 */
    public static boolean wirelessPairAndActivate(Context c, String code, Log log) {
        return wirelessPairAndActivate(c, code, null, log);
    }

    /**
     * 带端口版本：hostPort 是我们从配对框上读到的 "IP:端口"。
     *
     * 【为什么优先用它】mDNS 发现要等 8 秒，而且不少网络/ROM 上组播被拦；
     * 配对框本身就把 IP:端口 明明白白写在屏上，直接用最稳、也最快。
     * hostPort 为空时才退回 mDNS。
     */
    public static boolean wirelessPairAndActivate(Context c, String code, String hostPort, Log log) {
        String hp = hostPort;
        if (hp == null || hp.isEmpty()) {
            hp = discoverPairing(c, 8000);
        }
        if (hp == null) {
            say(log, "没找到配对服务——请先在无线调试里点『使用配对码配对设备』");
            return false;
        }
        String[] a = hp.split(":");
        try {
            return wirelessActivate(c, a[0], Integer.parseInt(a[1]), code, log);
        } catch (Exception e) {
            say(log, "配对失败: " + e.getMessage());
            return false;
        }
    }

    /**
     * 配对 + 起 agent。
     *
     * 【流程改过一次，原因写在下面】原来是"配对 → mDNS 找连接端口 → tcpip:5555 → 连 5555 跑脚本"。
     * 真机上这条链断在第二步：这台机器 mDNS 8 秒都等不到 `_adb-tls-connect`，于是回退去连 5555，
     * 而 5555 是【明文 adb 端口】，adbd 在那条路上要老式 RSA 认证，直接回
     *   "device asks for legacy RSA auth (not a wireless-debugging port?)"。
     *
     * 现在的顺序：配对成功 → 直接扫本机端口找"会说 ADB TLS"的那个 → 用 TLS 连接跑脚本。
     * 5555 只作为兜底（有些机器 root 过、或用户自己开过 tcpip）。
     */
    public static boolean wirelessActivate(Context c, String pairHost, int pairPort, String code, Log log) {
        try {
            String script = Assets.prepare(c);
            AdbConnectionManager m = AdbConnectionManager.get(c);
            say(log, "配对中…(" + pairHost + ":" + pairPort + ")");
            String pairErr = m.pairError(pairHost, pairPort, code);
            if (pairErr != null) {
                say(log, "配对失败: " + pairErr);
                return false;
            }
            say(log, "配对成功，找无线调试的连接端口…");

            // ① 正路：TLS 连接（端口靠扫描找，不靠 mDNS）
            String out = null;
            try {
                out = m.execTls("sh " + script);
            } catch (Exception e) {
                say(log, "TLS 连接失败: " + e.getMessage());
            }
            boolean ok = out != null && out.contains("agent-started");

            if (!ok) {
                // ② 兜底：5555（只在 mDNS 能发现连接端口时才有意义）
                say(log, "TLS 没成，退回 5555 试试…");
                String conn = discoverConnect(c, 6000);
                if (conn != null) {
                    String[] hp = conn.split(":");
                    m.tcpip(hp[0], Integer.parseInt(hp[1]), 5555);
                    for (int i = 0; i < 12; i++) {
                        try {
                            if (m.exec("127.0.0.1", 5555, "echo ok").contains("ok")) break;
                        } catch (Exception ignored) {}
                        Thread.sleep(500);
                    }
                    try {
                        out = m.exec("127.0.0.1", 5555, "sh " + script);
                        ok = out.contains("agent-started");
                    } catch (Exception e) {
                        say(log, "5555 也失败: " + e.getMessage());
                    }
                } else {
                    say(log, "没找到连接端口");
                }
            }

            say(log, ok ? "已用无线调试激活（TLS）" : ("脚本无回应: " + (out == null ? "无输出" : out.trim())));

            if (ok) {
                // 配对成功这一刻顺手做掉的两件事（见 grantSecureSettings 的注释）
                grantSecureSettings(c, m, log);
            }
            return ok;
        } catch (Exception e) {
            say(log, "无线激活失败: " + e.getMessage());
            return false;
        }
    }

    /**
     * 用 shell 身份授予自己 WRITE_SECURE_SETTINGS。
     *
     * 不这么做的后果（真机验证过）：配对成功、agent 正常跑，但手机一重启，系统把无线调试
     * 关掉，App 没有权限再打开它 → 连不上 → 用户以为"又坏了"。
     */
    private static void grantSecureSettings(Context c, AdbConnectionManager m, Log log) {
        String pkg = c.getPackageName();
        // 走 TLS（走 5555 的话在没被授权的机器上必被拒，见 wirelessActivate 的注释）
        try {
            String out = m.execTls(
                    "pm grant " + pkg + " android.permission.WRITE_SECURE_SETTINGS");
            if (out == null || out.trim().isEmpty()) {
                say(log, "已授予写系统设置权限（重启后可自动开无线调试）");
            } else {
                say(log, "授予写系统设置权限: " + out.trim());
            }
        } catch (Exception e) {
            say(log, "授予写系统设置权限失败（不影响本次激活）: " + e.getMessage());
        }
        // 顺便把"停止内核"的闸抬起来：能激活说明用户就是要它跑
        try { Config.setPaused(c, false); } catch (Throwable ignored) {}
    }

    /** 激活成功后顺手补授权：失败只记日志，不影响 agent 已经跑起来这个事实。 */
    private static void grantSecureSettingsQuiet(Context c, AdbConnectionManager m, Log log) {
        grantSecureSettings(c, m, log);
    }

    private Activator() {}
}
