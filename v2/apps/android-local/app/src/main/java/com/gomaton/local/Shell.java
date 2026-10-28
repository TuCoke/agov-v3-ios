package com.gomaton.local;

import java.io.BufferedReader;
import java.io.BufferedWriter;
import java.io.InputStreamReader;
import java.io.OutputStreamWriter;

/**
 * 特权执行:优先 root。
 *
 * 关键:所有 root 命令走【一个常驻 su 会话】。
 * 之前每条命令都 new 一个 `su -c cmd`,Magisk 每个新 su 进程都弹一次
 * "已授予超级用户权限" toast —— 悬浮窗每 1.5s tail、看护每 15s pgrep,
 * 结果 toast 疯狂刷屏。常驻会话只在首次授权一次,之后命令走同一进程的
 * stdin/stdout,无重复 toast,也更快(省去反复 fork su/加载 selinux 上下文)。
 *
 * su() 加了 synchronized:悬浮窗刷新线程和看护线程共用这一个会话,串行化避免串流。
 */
public class Shell {
    private static Process suProc;
    private static BufferedWriter in;
    private static BufferedReader out;
    private static int seq = 0;

    /** 确保常驻 su 会话在(死了就重建)。返回 false = 没 root。 */
    private static synchronized boolean ensureSu() {
        if (suProc != null) {
            try { suProc.exitValue(); suProc = null; }              // 已退出 -> 重建
            catch (IllegalThreadStateException stillAlive) { return true; }
        }
        try {
            // 交互式 root shell(不带 -c),命令后续从 stdin 喂
            suProc = new ProcessBuilder("su").redirectErrorStream(true).start();
            in  = new BufferedWriter(new OutputStreamWriter(suProc.getOutputStream()));
            out = new BufferedReader(new InputStreamReader(suProc.getInputStream()));
            return true;
        } catch (Exception e) {
            suProc = null;
            return false;
        }
    }

    /** 在常驻 root 会话里跑一条命令,返回其 stdout(已并入 stderr)。 */
    public static synchronized String su(String cmd) {
        if (!ensureSu()) return "";                                 // 没 root
        String marker = "__AA_DONE_" + (++seq) + "__";              // 每条命令唯一结束标记
        StringBuilder sb = new StringBuilder();
        try {
            in.write(cmd + "\n");
            in.write("echo " + marker + "\n");                      // 命令跑完打印标记
            in.flush();
            String line;
            while ((line = out.readLine()) != null) {
                if (line.contains(marker)) break;                   // 读到标记 = 本条结束
                sb.append(line).append('\n');
            }
        } catch (Exception e) {
            suProc = null;                                          // 出错重置,下次重建
        }
        return sb.toString();
    }

    /** 普通 shell(非 root),一次性执行,少用。 */
    public static String sh(String cmd) { return execOnce(new String[]{"sh", "-c", cmd}); }

    /** 有没有 root(su 会话里 id 能拿到 uid=0)。 */
    public static boolean hasRoot() {
        String o = su("id");
        return o != null && o.contains("uid=0");
    }

    private static String execOnce(String[] argv) {
        StringBuilder sb = new StringBuilder();
        try {
            ProcessBuilder pb = new ProcessBuilder(argv);
            pb.redirectErrorStream(true);
            Process p = pb.start();
            BufferedReader r = new BufferedReader(new InputStreamReader(p.getInputStream()));
            String line;
            while ((line = r.readLine()) != null) sb.append(line).append('\n');
            p.waitFor();
        } catch (Exception e) {
            sb.append("ERR: ").append(e.getMessage());
        }
        return sb.toString();
    }

    /** 拿到 root 后给自己授权(悬浮窗/后台白名单等),全程免用户手点。走同一常驻会话。 */
    public static void selfGrant(String pkg) {
        su("appops set " + pkg + " SYSTEM_ALERT_WINDOW allow");
        su("dumpsys deviceidle whitelist +" + pkg);
        su("cmd deviceidle whitelist +" + pkg);
        su("appops set " + pkg + " RUN_IN_BACKGROUND allow");
        su("appops set " + pkg + " RUN_ANY_IN_BACKGROUND allow");
        su("am set-standby-bucket " + pkg + " active");

        // WRITE_SECURE_SETTINGS:改 screen_off_timeout 等系统设置要它(息屏保活会用)。
        // 这是 signature|privileged 级权限,普通安装授不到,只能 root 下 pm grant。
        su("pm grant " + pkg + " android.permission.WRITE_SECURE_SETTINGS");

        // adb-tcp:无 root 时 Activator 靠它连 127.0.0.1:port 部署 agent —— 是兜底通道,
        // 平时开着,哪天 Magisk 掉授权或换到无 root 机器就不至于完全没路。
        //
        // 只在【尚未开启】时才动它:已经开着的机器(比如雷电默认 5555)直接跳过,
        // 免得白白重启一次 adbd。
        if (adbTcpPort().isEmpty()) {
            su("setprop persist.adb.tcp.port 5555");
            // 属性改了还得重启 adbd 才会真的监听。这一步会把正在用的 USB adb 打断几秒
            // (之后自动重连;雷电上曾出现重启后 offline 上不来)。所以:
            //   ① 放后台 + 延时 3s —— 给当前正在进行的 adb 操作(推包、安装)留出收尾时间;
            //   ② 整条挂后台,不阻塞 selfGrant 后面的部署流程。
            su("(sleep 3; stop adbd; start adbd) >/dev/null 2>&1 &");
        }
    }

    /** 当前 adb-tcp 端口(service/persist 任一有值即算已开);没开返回空串。 */
    private static String adbTcpPort() {
        String v = su("getprop service.adb.tcp.port").trim();
        if (v.isEmpty()) v = su("getprop persist.adb.tcp.port").trim();
        return v;
    }
}
