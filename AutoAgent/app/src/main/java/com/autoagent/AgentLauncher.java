package com.autoagent;

import android.content.Context;

/** 用 root 起/停 agent.bin,查状态、读日志。启动参数从 Config 拼。 */
public class AgentLauncher {
    static final String TMP = AgentDeployer.TMP;

    /** 启动:先杀旧的,再 nohup 起(带 -server/-token/-id/-keepalive)。 */
    public static void start(Context c) {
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
        Shell.su("pkill -x agent.bin; i=0; while pgrep -x agent.bin >/dev/null 2>&1 && [ $i -lt 30 ]; do sleep 0.1; i=$((i+1)); done");
        String cmd = "LD_LIBRARY_PATH=" + TMP + " nohup " + TMP + "/agent.bin " + args
                + " >" + TMP + "/agent.log 2>&1 &";
        Shell.su(cmd);
    }

    public static void stop(Context c) { Shell.su("pkill -x agent.bin"); }

    /** agent 进程在不在(按 comm 名精确匹配,见 start() 注释)。 */
    public static boolean running() {
        String out = Shell.su("pgrep -x agent.bin");
        return out != null && out.trim().length() > 0;
    }

    public static String tailLog(int lines) {
        return Shell.su("tail -n " + lines + " " + TMP + "/agent.log");
    }

    /** 从 agent.log 解析当前实际连到的端点 URL;未连接返回 ""。 */
    public static String connectedEndpoint() {
        String log = tailLog(120);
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
