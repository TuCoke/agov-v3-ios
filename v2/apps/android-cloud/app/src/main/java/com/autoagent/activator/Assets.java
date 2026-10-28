package com.autoagent.activator;

import android.content.Context;
import android.os.Build;

import com.autoagent.Config;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;

/**
 * 免电脑激活用:把 agent.bin + native 库 + 模型 + utils.dex 从 APK assets 铺到
 * 【外部私有目录】/sdcard/Android/data/<pkg>/files/(app 能写、shell 能读),
 * 再写一个 start-agent.sh —— 由 adb shell(shell 身份)执行:cp 到 /data/local/tmp/autogov2 + 起 agent。
 * (对标 AutoGo AssetRuntime 的 shell 可见路径思路;我们跑的是自己的 agent,不是 shell.dex。)
 */
public final class Assets {
    static final String[] LIBS = {"libc++_shared.so", "libopencv_java4.so", "libyolo.so", "libppocr.so"};
    // 新 agent 链了 -lppocr,运行时必须有 libppocr.so;OCR 模型按 agent 预期名(ocr_det/ocr_rec)铺到 /data/local/tmp/autogov2。
    static final String[] MODELS = {"yolov8n.bin", "yolov8n.param",
            "ocr_det.bin", "ocr_det.param", "ocr_rec.bin", "ocr_rec.param"};

    /** APK 的 versionCode,当作"assets 里那套内核"的版本号。
     *  取不到时返回 0 —— 0 和任何真实版本都不相等,退化成"每次都铺",
     *  即老行为,不会因为读不到版本号而漏铺文件。 */
    private static long apkVersion(Context c) {
        try {
            android.content.pm.PackageInfo pi =
                    c.getPackageManager().getPackageInfo(c.getPackageName(), 0);
            return Build.VERSION.SDK_INT >= 28 ? pi.getLongVersionCode() : pi.versionCode;
        } catch (Exception e) {
            return 0;
        }
    }

    /** 用哪套资产。和 root 部署那条路共用同一个判断(AgentDeployer.assetAbi):
     *  按设备自报的 SUPPORTED_ABIS 顺序挑第一个 assets 里真有的,不写架构白名单。
     *  原来这儿是另写一份"arm64/x86,x86_64 折成 x86"的表 —— 两份表迟早对不上,
     *  而对不上的表现是免 root 那条路和 root 那条路铺出不同架构的内核。 */
    private static String abi(Context c) {
        return com.autoagent.AgentDeployer.assetAbi(c);
    }

    /** 铺资源 + 生成 start-agent.sh,返回 shell 可见的脚本路径。 */
    public static String prepare(Context c) throws Exception {
        File ext = c.getExternalFilesDir(null);
        if (ext == null) throw new IllegalStateException("外部私有目录不可用");
        String abi = abi(c);
        // 【先说清楚缺什么】。assets 里没有这台机器能用的架构(典型:arm64-only 的发布包
        // 被装到了 x86 模拟器上),原来是在下面 copy 时抛一个光秃秃的 FileNotFoundException,
        // 日志里看不出是"包里没这个架构"还是"文件坏了"。
        if (!has(c, abi + "/agent.bin")) {
            throw new IllegalStateException("这个 APK 里没有 " + abi + " 的内核(设备支持 "
                    + java.util.Arrays.toString(Build.SUPPORTED_ABIS)
                    + ")—— 发布包只带真机架构,模拟器请用 debug 包或电脑装机");
        }
        copy(c, abi + "/agent.bin", new File(ext, "agent.bin"));
        // 源 asset 名多带一个 .bin:AGP 对 .so 后缀强制不压缩(实测 22MB 的 libopencv 原样打进包),
        // 存成 libX.so.bin 躲开这个特判就能压掉(~40%)。落地文件名仍是真 libX.so,设备加载不变。
        // 见 sync-assets.bat / build.gradle 注释,以及 AgentDeployer 同款处理。
        for (String l : LIBS) copy(c, abi + "/" + l + ".bin", new File(ext, l));
        for (String m : MODELS) copy(c, "models/" + m, new File(ext, m));
        if (has(c, "utils.dex")) copy(c, "utils.dex", new File(ext, "utils.dex"));

        String server = Config.server(c), token = Config.token(c), id = Config.deviceId(c);
        String args = "-server '" + server + "'";
        if (!token.isEmpty()) args += " -token '" + token + "'";
        if (!id.isEmpty()) args += " -id '" + id + "'";
        if (Config.keepAlive(c)) args += " -keepalive";

        String extPath = ext.getAbsolutePath();          // 如 /storage/emulated/0/Android/data/<pkg>/files
        args += " -heartbeat '" + extPath + "/agent.alive'"; // agent 定时写它,APK 壳读 mtime 判活(免 adb)
        String vis = "/sdcard/Android/data/" + c.getPackageName() + "/files"; // shell 侧惯用路径

        // 【换了服务端 → 作废上一个服务端学到的 LAN 端点缓存】。
        // agent 连上后会把服务端上报的局域网地址持久化进 agent_endpoints.txt(和 agent.alive
        // 同目录),重启没插 USB 也能直连 LAN(B 方案)。但这份缓存【属于当时那个服务端】:
        // 从本地切到公网后,那些 192.168.x/10.x 就成了把 agent 往回拽的死地址 ——
        // 公网稍一抖动就回落到它们、连回本地,表现为"从 APK 切公网一直切不过去"。
        // 用户显式换地址时清掉,让新 agent 只从新服务端重新学。只在地址【真的变了】时清:
        // 否则每次看护重拉都误删,反而破坏"重启直连 LAN"。
        if (!server.equals(Config.lastServer(c))) {
            new File(ext, "agent_endpoints.txt").delete();
            Config.setLastServer(c, server);
        }

        StringBuilder sh = new StringBuilder();
        sh.append("#!/system/bin/sh\n");
        sh.append("D=/data/local/tmp/autogov2\n");
        sh.append("S=").append(vis).append("\n");
        sh.append("[ -f $S/agent.bin ] || S=").append(extPath).append("\n"); // 兜底用绝对路径

        // ---- A/B 双槽 ----
        //
        // 内核(agent.bin + so + 模型)住在 slot_a / slot_b 两个目录里,active 文件记着当前用哪个。
        //
        // 为什么不是"就地替换文件":内核是【一组】文件,agent.bin 和三个 so 的 ABI 必须配套。
        // 单个文件的 rename 是原子的,但四个文件挨个换【整体不是原子的】—— 中途断网或被杀,
        // 设备就停在"新 bin + 旧 so"上,启动直接段错误。更要命的是崩了就连不上服务端,
        // 连推回滚指令的通道都没有。
        //
        // 双槽把"换一组文件"变成"改一个指针":热更新往备槽写,写完校验通过才改 active,
        // 这一步只写几个字节、天然原子。失败就是 active 没变,旧槽原封不动照常跑。
        //
        // 壳这边只在【APK 版本变化时】把 assets 里的内核铺进当前槽 ——
        // 早先是每次启动无条件 cp -f 覆盖,真机上实测过后果:手动推的新 agent.bin
        // 被 APK 用内嵌的旧版盖回来,更新活不过一次重启。
        long apkVer = apkVersion(c);
        sh.append("AV=").append(apkVer).append("\n");
        sh.append("SLOT=$(cat $D/active 2>/dev/null)\n");
        sh.append("[ \"$SLOT\" = \"a\" ] || [ \"$SLOT\" = \"b\" ] || SLOT=a\n"); // active 缺失/损坏 → 回到 a
        sh.append("K=$D/slot_$SLOT\n");
        sh.append("mkdir -p $K\n");
        sh.append("LV=$(cat $K/kernel.apkver 2>/dev/null || echo 0)\n");
        sh.append("if [ \"$LV\" != \"$AV\" ]; then\n");
        sh.append("  cp -f $S/agent.bin $K/agent.bin\n");
        for (String l : LIBS) sh.append("  cp -f $S/").append(l).append(" $K/").append(l).append("\n");
        for (String m : MODELS) sh.append("  cp -f $S/").append(m).append(" $K/").append(m).append("\n");
        sh.append("  echo $AV > $K/kernel.apkver\n");
        sh.append("fi\n");
        // 首次安装或被清理过:上面因版本相同跳过了,但文件其实不在,这里补一次兜底。
        sh.append("[ -f $K/agent.bin ] || cp -f $S/agent.bin $K/agent.bin\n");
        for (String l : LIBS) sh.append("[ -f $K/").append(l).append(" ] || cp -f $S/").append(l).append(" $K/").append(l).append("\n");
        for (String m : MODELS) sh.append("[ -f $K/").append(m).append(" ] || cp -f $S/").append(m).append(" $K/").append(m).append("\n");
        sh.append("echo $SLOT > $D/active\n"); // 落定当前槽(首次安装时把默认值写下来)
        // utils.dex 每次都铺:它是随 APK 走的桥,和内核版本无关,而且很小,不进槽
        sh.append("[ -f $S/utils.dex ] && cp -f $S/utils.dex $D/utils.dex\n");
        sh.append("chmod 755 $K/agent.bin\n");
        // -x 按进程名精确匹配。全项目统一这一种写法(见 Activator.PGREP_AGENT):
        // -f 匹 cmdline 会把看护它的 sh、乃至这条脚本自己都算进去。
        sh.append("pkill -x agent.bin 2>/dev/null\n");
        // 【必须等旧 agent 真正退出,再起新的】。pkill 只发信号就返回,旧进程没死透时
        // 它仍占着单例锁(抽象 socket @autogov1-agent);新 agent 一起来就撞 EADDRINUSE、
        // 立刻以退出码 3 自退 —— 结果是"点了切换,新地址的 agent 起不来,旧的照常连着旧服务端"。
        // 这正是"从 APK 切公网一直切不过去"的主因(竞态,故时好时坏)。轮询最多 ~3s
        // (sleep 0.1 * 30;toybox 支持小数秒),和 AgentLauncher.start() 用的是同一套。
        sh.append("i=0; while pgrep -x agent.bin >/dev/null 2>&1 && [ $i -lt 30 ]; do sleep 0.1; i=$((i+1)); done\n");
        // 等满还活着(卡死/不响应 SIGTERM)就强杀 —— 保证起来的一定是新的,不被单例锁挡在门外。
        // 仍用 -x(按进程名精确匹配):脚本自身是 sh 不是 agent.bin,不会误杀自己(-f 才会)。
        sh.append("pkill -9 -x agent.bin 2>/dev/null\n");
        // 顺手清掉可能残留的 utils 桥(app_process):正常情况桥随 agent 退出(stdin EOF 后 System.exit),
        // 但硬崩/异常可能留孤儿占着 UiAutomation 连接,导致新桥连不上、控件树/滚动失效——这里兜底清一次。
        sh.append("pkill -f com.autogov.utils.Utils 2>/dev/null\n");
        // 关键:重定向放在 setsid/nohup 最外层(不是内层 sh -c),让 agent 的 fd0/1/2 全脱离 adb 管道 ——
        // 否则 agent 的 stdout 还挂在 adb exec 管道上,PC adb 会挂起、libadb 一断连就把 agent 杀掉。
        // setsid 新建会话逃离 adb 会话的 cgroup 清理;exec 让 agent 直接替换 sh。
        // 日志写到【外部私有目录】而不是 /data/local/tmp/autogov2:后者 app 读不了(shell 私有),
        // 悬浮窗只能靠 su tail —— 无 root 就永远是空白。写到这里 app 可直接读,
        // 并在 /data/local/tmp/autogov2 留一个软链接,adb 调试时老路径照样能看。
        //
        // LD_LIBRARY_PATH 必须和 agent.bin 指向【同一个槽】。写成两处很容易漏改一处,
        // 后果是新 bin 去加载旧槽的 so —— 符号对不上直接段错误,而现象很迷惑:
        // "切换明明成功了却崩了"。所以这里统一用 $K,别把路径拆开写。
        sh.append("if command -v setsid >/dev/null 2>&1; then\n");
        sh.append("  setsid sh -c \"LD_LIBRARY_PATH=$K exec $K/agent.bin ").append(args)
          .append("\" </dev/null >$S/agent.log 2>&1 &\n");
        sh.append("else\n");
        sh.append("  LD_LIBRARY_PATH=$K nohup $K/agent.bin ").append(args)
          .append(" </dev/null >$S/agent.log 2>&1 &\n");
        sh.append("fi\n");
        sh.append("ln -sf $S/agent.log $D/agent.log 2>/dev/null\n");
        sh.append("sleep 1\n");
        sh.append("echo agent-started\n");
        // 注:不设 persist.adb.tcp.port ——实测在雷电上会触发 adbd 重启、把 adb 传输搞断(重启后 offline
        // 上不来),风险大且设备相关不可靠。无 root 的"重启后自动续上"这条走不通(AutoGo 无 root 也不自启),
        // 无 root 重启后需重激活;root 重启走 BootReceiver+su 正常自启。

        File script = new File(ext, "start-agent.sh");
        try (FileOutputStream o = new FileOutputStream(script)) {
            o.write(sh.toString().getBytes("UTF-8"));
        }
        return vis + "/start-agent.sh";
    }

    /** agent 是否活着:读 agent 定时写的心跳文件 mtime(免 adb、可靠)。20s 内更新过=活。 */
    public static boolean agentAlive(Context c) {
        File ext = c.getExternalFilesDir(null);
        if (ext == null) return false;
        File hb = new File(ext, "agent.alive");
        return hb.exists() && (System.currentTimeMillis() - hb.lastModified() < 20000);
    }

    /** agent 运行状态:mtime 判活 + 解析心跳文件 JSON 里的 up(是否连上服务端)/server(连到的端点)。 */
    public static final class Status {
        public boolean alive;      // 进程活着(心跳新鲜)
        public boolean up;         // 已连上服务端
        public String server = ""; // 连到的端点 ws://.../agent
        // 内核版本 + 当前槽。由 agent 写进心跳,而不是 app 自己去读 ——
        // /data/local/tmp/autogov2 是 shell 私有目录,非 root 的 app 根本读不到那里的 version 文件。
        public String kernel = "";
        public String slot = "";
    }

    /** 读 agent 心跳/状态文件。文件缺或超 20s 未更新返回 null(=未运行)。 */
    public static Status readStatus(Context c) {
        File ext = c.getExternalFilesDir(null);
        if (ext == null) return null;
        File hb = new File(ext, "agent.alive");
        if (!hb.exists() || System.currentTimeMillis() - hb.lastModified() >= 20000) return null;
        Status s = new Status();
        s.alive = true;
        try {
            byte[] b = new byte[(int) Math.min(hb.length(), 4096)];
            try (java.io.FileInputStream in = new java.io.FileInputStream(hb)) { in.read(b); }
            String txt = new String(b, "UTF-8");
            s.up = txt.contains("\"up\":true");
            s.server = jsonStr(txt, "server");
            s.kernel = jsonStr(txt, "kernel");
            s.slot = jsonStr(txt, "slot");
        } catch (Exception ignored) {
            // 老格式(纯时间戳)只判活,其余留空 —— 刚更新过的设备可能还在写老格式
        }
        return s;
    }

    /** 从心跳 JSON 里取一个字符串字段。
     *  没引第三方 JSON 库:心跳是我们自己写的、格式固定,为这点东西加依赖不值当。 */
    private static String jsonStr(String txt, String key) {
        String pat = "\"" + key + "\":\"";
        int i = txt.indexOf(pat);
        if (i < 0) return "";
        int j = txt.indexOf('"', i + pat.length());
        return j > i ? txt.substring(i + pat.length(), j) : "";
    }

    static boolean has(Context c, String path) {
        try (InputStream is = c.getAssets().open(path)) { return true; }
        catch (Exception e) { return false; }
    }

    static void copy(Context c, String assetPath, File out) throws Exception {
        try (InputStream is = c.getAssets().open(assetPath);
             FileOutputStream os = new FileOutputStream(out)) {
            byte[] buf = new byte[65536];
            int n;
            while ((n = is.read(buf)) > 0) os.write(buf, 0, n);
        }
    }
}
