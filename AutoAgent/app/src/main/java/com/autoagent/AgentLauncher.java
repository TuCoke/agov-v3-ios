package com.autoagent;

import android.content.Context;

import com.autoagent.activator.Activator;
import com.autoagent.activator.AdbConnectionManager;

/**
 * 起/停 agent.bin,查状态、读日志。启动参数从 Config 拼。
 *
 * 特权命令走 root → adb-tcp 降级链(priv),和 Activator 保持一致。
 * 早先这里只有 Shell.su:无 root 机器上 su() 会【静默返回空串】,于是
 * 改完服务器地址点"启动"什么都没发生,agent 还跑着旧参数,界面却显示成功 ——
 * 无 root 的小米 14 切不到公网就是这么来的,排查时毫无线索可循。
 */
public class AgentLauncher {
    static final String TMP = AgentDeployer.TMP;

    /**
     * 跑一条特权命令:先试 root,再试 adb-tcp(免 root 通道)。
     * 返回 null 表示两条路都不通 —— 调用方必须据此报错,不能当作成功。
     */
    static String priv(Context c, String cmd) {
        if (Shell.hasRoot()) {
            return Shell.su(cmd);
        }
        int port = Activator.adbTcpPort();
        if (port > 0) {
            try {
                return AdbConnectionManager.get(c).exec("127.0.0.1", port, cmd);
            } catch (Exception ignored) {
            }
        }
        return null;
    }

    /**
     * 启动:先杀旧的,再 nohup 起(带 -server/-token/-id/-keepalive)。
     * 返回 false = 没有可用的特权通道(既无 root 也没开 adb-tcp),配置【没有】生效。
     */
    public static boolean start(Context c) {
        StringBuilder args = new StringBuilder("-server ").append(shq(Config.server(c)));
        String token = Config.token(c);
        String id = Config.deviceId(c);
        if (!token.isEmpty()) args.append(" -token ").append(shq(token));
        if (!id.isEmpty())    args.append(" -id ").append(shq(id));
        if (Config.keepAlive(c)) args.append(" -keepalive");

        // 按进程名(comm)精确匹配,不能用 -f:su -c "pkill -f agent.bin" 这条命令行
        // 本身含 "agent.bin",-f 会命中/杀掉自己那条 su,pgrep -f 则永远误报存活。
        // 杀完必须【等旧进程真正退出】再起新的:agent 有单例锁(抢抽象 socket @autogov1-agent),
        // 旧进程没死透锁还占着,新进程会撞 EADDRINUSE 立即退出 → 新配置不生效 / 看护抖动。
        // 轮询 pgrep 最多 ~3s(sleep 0.1 * 30;toybox 支持小数秒)。
        if (priv(c, "pkill -x agent.bin; i=0; while pgrep -x agent.bin >/dev/null 2>&1 && [ $i -lt 30 ]; do sleep 0.1; i=$((i+1)); done") == null) {
            return false; // 没有特权通道,别装作启动了
        }
        // setsid:经 adb-tcp 起的进程属于那次 adb 会话的进程组,会话一断整组被杀
        // (免 root 路径踩过,表现为"启动了几秒就没")。root 路径带上也无害。
        String cmd = "setsid sh -c 'LD_LIBRARY_PATH=" + TMP + " exec " + TMP + "/agent.bin " + args
                + " >" + TMP + "/agent.log 2>&1' >/dev/null 2>&1 &";
        return priv(c, cmd) != null;
    }

    public static void stop(Context c) { priv(c, "pkill -x agent.bin"); }

    /** agent 进程在不在。无 root 时走 adb-tcp,否则会一律误报"未运行"。 */
    public static boolean running(Context c) {
        // 【匹进程名,不能匹全路径】。
        //
        // 原来写的是 pgrep -f <全路径>,而 agent 是用 `cd /data/local/tmp; ./agent.bin`
        // 起来的 —— cmdline 里是【相对路径】"./agent.bin ...",全路径永远匹不上,
        // 于是内核明明在跑,壳上一直显示"未运行"。真机实测:
        //   pgrep -f /data/local/tmp/agent.bin -> 空
        //   pgrep -f agent.bin                 -> 两个 pid(把看护的 sh 也算进来了)
        //   pgrep -x agent.bin                 -> 一个,就是它
        // 和下面 stop() 用的 pkill -x 也就一致了。
        String out = priv(c, "pgrep -x agent.bin");
        return out != null && out.trim().length() > 0;
    }

    public static String tailLog(Context c, int lines) {
        String out = priv(c, "tail -n " + lines + " " + TMP + "/agent.log");
        return out == null ? "" : out;
    }

    /** 从 agent.log 解析当前实际连到的端点 URL;未连接返回 ""。 */
    public static String connectedEndpoint(Context c) {
        String log = tailLog(c, 120);
        if (log == null || log.isEmpty()) return "";
        String[] ls = log.split("\n");
        int reg = -1;
        for (int i = ls.length - 1; i >= 0; i--) {
            if (ls[i].contains("已连接并注册")) { reg = i; break; }
        }
        if (reg < 0) return "";
        // 注册之后又掉线/连不上 → 当前不是连着的
        for (int i = ls.length - 1; i > reg; i--) {
            if (ls[i].contains("掉线") || ls[i].contains("连不上")) return "";
        }
        String key = "尝试端点:";
        for (int i = reg; i >= 0; i--) {
            int p = ls[i].indexOf(key);
            if (p >= 0) return ls[i].substring(p + key.length()).trim();
        }
        return "";
    }

    /** 用单引号包裹,防止地址/token 里的特殊字符被 shell 解释。 */
    static String shq(String s) {
        return "'" + s.replace("'", "'\\''") + "'";
    }
}
