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
     * 【闸文件】—— 存在 = 用户勾了「停止内核」,谁都不许把 agent 拉起来。
     *
     * 【为什么是文件,而不是 SharedPreferences】
     * 拉起 agent 的一共三方,前两方读得到 SharedPreferences,第三方读不到:
     *
     *   1. AgentService 的 15 秒看护   —— APK 自己,读 Config ✓
     *   2. BootReceiver 开机自启        —— APK 自己,读 Config ✓
     *   3. 装机器种下的 sh 看护循环     —— 【shell 身份的进程】,读不了 APK 私有的
     *      shared_prefs,它根本不知道你勾了停止
     *
     * 第三方就是"勾了停止内核却还在线"的真凶:它 setsid 过、PPID=1,和 APK 毫无关系。
     * 真机实测:`pkill -x agent.bin` 杀掉 agent 之后 4 秒,新的 agent.bin 就带着
     * PPID=看护循环回来了 —— 因为 pkill -x 按【进程名】精确匹配,杀得掉 agent.bin,
     * 杀不掉那条名字叫 sh 的循环。
     *
     * 【为什么不干脆杀掉那个循环】守护是要留的。杀了之后 agent 被系统回收(非 root
     * 机器上 LMK 会静默杀掉重 App 期间的 agent)就再也没人拉它了,而 APK 自己那套
     * 15 秒看护只在 APK 活着时有效。所以正确做法是让守护【看得见这个闸】,
     * 停的时候它空转,恢复的时候它自己继续 —— 守护全程不下岗。
     *
     * 路径选 APK 的 external files 目录:APK 写得了,shell 读得了(/sdcard 全局可读),
     * 而且心跳文件 agent.alive 本来就在这儿,两个放一块儿好找。
     */
    static final String PAUSE_FILE = "/sdcard/Android/data/com.autoagent/files/agent.paused";

    // 这里曾经有一个 KILL_LEGACY_WATCHDOG(pkill 掉不认闸的老守护循环)。
    // 删掉了 —— agent 现在自己认闸,启动时先查、看到就立刻退,老循环再怎么拉也是白拉。
    // 留着它反而有害:它是 pkill -f,而 pkill -f 会匹配到执行它的那个 shell 自己
    // (这个项目在 `pkill -f agent.bin` 上踩过一次),多一个不必要的自杀风险。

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

    /**
     * 停 agent。【真正管用的是闸,不是这里的 pkill】。
     *
     * 闸已经由 Config.setPaused 写好了(写的是 APK 自己的目录,一定成功),
     * agent 每 5 秒看一眼、看到就自己退出。所以这个方法只是"顺手快一点":
     * 有特权通道就立刻杀掉、省掉那最多 5 秒;没有通道也完全无所谓。
     *
     * 【为什么不再等、不再检查】。上一版是「pkill → 睡 3.5 秒 → 还活着就杀守护」,
     * 两个毛病:
     *   · 慢 —— 界面卡 5~10 秒(pkill 走 su/adb-tcp 本身就是往返,通道不通还要等超时)
     *   · 会说谎 —— 非 root 且 adb-tcp 没开时 priv() 返回 null:pkill 压根没执行,
     *     而判活用的 pgrep 同样执行不了、也返回 null,于是判定"已经停了",
     *     界面报「已停止」而 agent 一直跑着。这就是"勾了停止有时候不停"的真凶。
     * 现在停止不依赖任何通道,这两个毛病一起没了。
     *
     * 【也不再杀守护循环】。守护是要留的(非 root 机器上 agent 会被 LMK 静默回收)。
     * 升级前装的老循环不认闸、会每 2 秒拉一次 —— 但拉起来的新 agent 启动时先查闸、
     * 立刻就退,设备照样是停的,只是多一点进程开销。重装一次就换成认闸的循环了。
     */
    public static void stop(Context c) {
        // 【这里【什么都不做】,是有意的】。
        //
        // 闸已经由 Config.setPaused 写好(写的是 APK 自己的目录,一定成功),
        // agent 每秒查一次、查到就自己退 —— 停止这件事在写完闸的那一刻就已经确定了。
        //
        // 这里曾经有一句"尽力而为的 pkill",想让它停得更快一点。撤掉了,因为那点收益
        // 完全抵不过代价:pkill 要走 su 或 adb-tcp,是【阻塞】调用,通道不通时还要等
        // 连接超时 —— 用户点完停止,勾选框灰着不动好几秒,反而比等 agent 自己退还慢。
        // 而它换来的只是"立刻停"和"1 秒内停"的差别。
        //
        // 顺带治掉的老毛病:priv() 没通道时返回 null,而判活的 pgrep 同样返回 null,
        // 于是代码判定"已经停了"、界面报「已停止」,agent 却一直跑着。现在不依赖它,
        // 也就不会再说这种谎。
    }

    /** agent 进程在不在。无 root 时走 adb-tcp,否则会一律误报"未运行"。 */
    public static boolean running(Context c) {
        // 【匹进程名,不能匹全路径】。
        //
        // 原来写的是 pgrep -f <全路径>,而 agent 是用 `cd /data/local/tmp/autogov2; ./agent.bin`
        // 起来的 —— cmdline 里是【相对路径】"./agent.bin ...",全路径永远匹不上,
        // 于是内核明明在跑,壳上一直显示"未运行"。真机实测:
        //   pgrep -f /data/local/tmp/autogov2/agent.bin -> 空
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
