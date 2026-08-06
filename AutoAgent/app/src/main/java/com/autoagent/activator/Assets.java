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
 * 再写一个 start-agent.sh —— 由 adb shell(shell 身份)执行:cp 到 /data/local/tmp + 起 agent。
 * (对标 AutoGo AssetRuntime 的 shell 可见路径思路;我们跑的是自己的 agent,不是 shell.dex。)
 */
public final class Assets {
    static final String[] LIBS = {"libc++_shared.so", "libopencv_java4.so", "libyolo.so", "libppocr.so"};
    // 新 agent 链了 -lppocr,运行时必须有 libppocr.so;OCR 模型按 agent 预期名(ocr_det/ocr_rec)铺到 /data/local/tmp。
    static final String[] MODELS = {"yolov8n.bin", "yolov8n.param",
            "ocr_det.bin", "ocr_det.param", "ocr_rec.bin", "ocr_rec.param"};

    private static String abi() {
        for (String a : Build.SUPPORTED_ABIS) {
            if (a.equals("arm64-v8a") || a.equals("x86")) return a;
            if (a.equals("x86_64")) return "x86";
        }
        return Build.SUPPORTED_ABIS[0];
    }

    /** 铺资源 + 生成 start-agent.sh,返回 shell 可见的脚本路径。 */
    public static String prepare(Context c) throws Exception {
        File ext = c.getExternalFilesDir(null);
        if (ext == null) throw new IllegalStateException("外部私有目录不可用");
        String abi = abi();
        copy(c, abi + "/agent.bin", new File(ext, "agent.bin"));
        for (String l : LIBS) copy(c, abi + "/" + l, new File(ext, l));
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
        StringBuilder sh = new StringBuilder();
        sh.append("#!/system/bin/sh\n");
        sh.append("D=/data/local/tmp\n");
        sh.append("S=").append(vis).append("\n");
        sh.append("[ -f $S/agent.bin ] || S=").append(extPath).append("\n"); // 兜底用绝对路径
        sh.append("cp -f $S/agent.bin $D/agent.bin\n");
        for (String l : LIBS) sh.append("cp -f $S/").append(l).append(" $D/").append(l).append("\n");
        for (String m : MODELS) sh.append("cp -f $S/").append(m).append(" $D/").append(m).append("\n");
        sh.append("[ -f $S/utils.dex ] && cp -f $S/utils.dex $D/utils.dex\n");
        sh.append("chmod 755 $D/agent.bin\n");
        sh.append("pkill -f agent.bin 2>/dev/null\n");
        // 顺手清掉可能残留的 utils 桥(app_process):正常情况桥随 agent 退出(stdin EOF 后 System.exit),
        // 但硬崩/异常可能留孤儿占着 UiAutomation 连接,导致新桥连不上、控件树/滚动失效——这里兜底清一次。
        sh.append("pkill -f com.autogov.utils.Utils 2>/dev/null\n");
        // 关键:重定向放在 setsid/nohup 最外层(不是内层 sh -c),让 agent 的 fd0/1/2 全脱离 adb 管道 ——
        // 否则 agent 的 stdout 还挂在 adb exec 管道上,PC adb 会挂起、libadb 一断连就把 agent 杀掉。
        // setsid 新建会话逃离 adb 会话的 cgroup 清理;exec 让 agent 直接替换 sh。
        // 日志写到【外部私有目录】而不是 /data/local/tmp:后者 app 读不了(shell 私有),
        // 悬浮窗只能靠 su tail —— 无 root 就永远是空白。写到这里 app 可直接读,
        // 并在 /data/local/tmp 留一个软链接,adb 调试时老路径照样能看。
        sh.append("if command -v setsid >/dev/null 2>&1; then\n");
        sh.append("  setsid sh -c \"LD_LIBRARY_PATH=$D exec $D/agent.bin ").append(args)
          .append("\" </dev/null >$S/agent.log 2>&1 &\n");
        sh.append("else\n");
        sh.append("  LD_LIBRARY_PATH=$D nohup $D/agent.bin ").append(args)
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
            int i = txt.indexOf("\"server\":\"");
            if (i >= 0) {
                int j = txt.indexOf('"', i + 10);
                if (j > i) s.server = txt.substring(i + 10, j);
            }
        } catch (Exception ignored) {
            // 老格式(纯时间戳)只判活,up/server 留空
        }
        return s;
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
