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

    /** 非交互激活:先 root,再 adb-tcp。成功返回路径名,失败返回 null(需走无线调试)。 */
    public static String tryAuto(Context c, Log log) {
        String script;
        say(log, "激活开始:root → adb-tcp(端口 " + adbTcpPort() + ")");
        try {
            script = Assets.prepare(c);
        } catch (Exception e) {
            say(log, "铺资源失败: " + e.getMessage());
            return null;
        }
        // ① root
        try {
            if (Shell.getShell().isRoot()) {
                Shell.cmd("sh " + script).exec();
                say(log, "已用 root 激活");
                return "root";
            }
        } catch (Throwable ignored) {
        }
        // ② adb-tcp(端口已开)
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
        String hp = discoverPairing(c, 8000);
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

    /** 配对 + 开 tcpip:5555 + 连 5555 跑脚本起 agent。host/port = 配对服务;code = 配对码。 */
    public static boolean wirelessActivate(Context c, String pairHost, int pairPort, String code, Log log) {
        try {
            String script = Assets.prepare(c);
            AdbConnectionManager m = AdbConnectionManager.get(c);
            say(log, "配对中…");
            if (!m.pairCode(pairHost, pairPort, code)) {
                say(log, "配对失败(码错/超时?)");
                return false;
            }
            say(log, "配对成功,找连接端口…");
            String conn = discoverConnect(c, 10000);
            if (conn == null) {
                say(log, "没找到连接端口");
                return false;
            }
            String[] hp = conn.split(":");
            m.tcpip(hp[0], Integer.parseInt(hp[1]), 5555); // 开稳定 tcp:5555
            // 等 5555 就绪
            for (int i = 0; i < 20; i++) {
                try {
                    if (AdbConnectionManager.get(c).exec("127.0.0.1", 5555, "echo ok").contains("ok")) break;
                } catch (Exception ignored) {}
                Thread.sleep(500);
            }
            String out = m.exec("127.0.0.1", 5555, "sh " + script);
            boolean ok = out.contains("agent-started");
            say(log, ok ? "已用无线调试激活(tcp:5555)" : ("脚本无回应: " + out.trim()));
            return ok;
        } catch (Exception e) {
            say(log, "无线激活失败: " + e.getMessage());
            return false;
        }
    }

    private Activator() {}
}
