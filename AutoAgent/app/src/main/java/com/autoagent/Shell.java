package com.autoagent;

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

    /** 拿到 root 后给自己授权(悬浮窗/后台白名单/无障碍等),全程免用户手点。走同一常驻会话。 */
    public static void selfGrant(String pkg) {
        su("appops set " + pkg + " SYSTEM_ALERT_WINDOW allow");
        su("dumpsys deviceidle whitelist +" + pkg);
        su("cmd deviceidle whitelist +" + pkg);
        su("appops set " + pkg + " RUN_IN_BACKGROUND allow");
        su("appops set " + pkg + " RUN_ANY_IN_BACKGROUND allow");
        su("am set-standby-bucket " + pkg + " active");
        enableA11y(pkg);
    }

    /**
     * root 下自动开启本 app 的无障碍服务,免用户去「设置→无障碍」手点。
     * 做法:把本服务组件追加进 secure 设置 enabled_accessibility_services(保留已有的其它服务)+ 打开总开关。
     * root 有 WRITE_SECURE_SETTINGS,可直接写(免 root 时这条会被系统拒,需手动开)。
     */
    public static void enableA11y(String pkg) {
        String svc = pkg + "/" + pkg + ".A11yService";
        String cur = su("settings get secure enabled_accessibility_services");
        cur = (cur == null) ? "" : cur.trim();
        if (cur.equals("null")) cur = "";
        if (!cur.contains(svc)) {
            String val = cur.isEmpty() ? svc : cur + ":" + svc;
            su("settings put secure enabled_accessibility_services " + val);
        }
        su("settings put secure accessibility_enabled 1");
    }
}
