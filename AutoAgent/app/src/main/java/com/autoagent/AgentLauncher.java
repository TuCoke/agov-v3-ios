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
        Shell.su("pkill -x agent.bin");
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

    /** 用单引号包裹,防止地址/token 里的特殊字符被 shell 解释。 */
    static String shq(String s) {
        return "'" + s.replace("'", "'\\''") + "'";
    }
}
