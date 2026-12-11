package dev.agov.host;

import android.content.Context;
import android.content.pm.PackageManager;
import com.topjohnwu.superuser.Shell;
import rikka.shizuku.Shizuku;
import java.io.BufferedReader;
import java.io.File;
import java.io.FileOutputStream;
import java.io.FileReader;
import java.io.InputStream;
import java.lang.reflect.Method;
import java.net.HttpURLConnection;
import java.net.URL;

/**
 * Manages agent activation via Root (libsu), Shizuku, or normal app process.
 * 管理云控底座的激活与启停：支持 Root (libsu)、Shizuku (Shell 权限) 及普通模式，并提供健康检查与日志读取。
 */
public final class ActivationManager {
    private static volatile Process activeProcess;

    public enum Mode {
        ROOT, SHIZUKU, NONE
    }

    public static final class StartResult {
        public final boolean ok;
        public final Mode mode;
        public final String message;
        public final String logTail;

        public StartResult(boolean ok, Mode mode, String message, String logTail) {
            this.ok = ok;
            this.mode = mode;
            this.message = message;
            this.logTail = logTail;
        }
    }

    public static boolean isShizukuAvailable() {
        try {
            return Shizuku.pingBinder();
        } catch (Throwable ignored) {
            return false;
        }
    }

    public static boolean isShizukuGranted() {
        try {
            return Shizuku.pingBinder()
                    && Shizuku.checkSelfPermission() == PackageManager.PERMISSION_GRANTED;
        } catch (Throwable ignored) {
            return false;
        }
    }

    public static boolean requestShizukuPermission(int requestCode) {
        try {
            if (!Shizuku.pingBinder()) {
                return false;
            }
            if (Shizuku.checkSelfPermission() == PackageManager.PERMISSION_GRANTED) {
                return true;
            }
            Shizuku.requestPermission(requestCode);
            return true;
        } catch (Throwable ignored) {
            return false;
        }
    }

    /**
     * Detects current privilege mode. Must be called off the UI thread.
     * 检测当前可用权限模式（Root / Shizuku / NONE），必须在后台线程调用。
     */
    public static Mode detectMode() {
        try {
            if (Boolean.TRUE.equals(Shell.isAppGrantedRoot())) {
                return Mode.ROOT;
            }
            if (Shell.getShell().isRoot()) {
                return Mode.ROOT;
            }
        } catch (Throwable ignored) {
        }
        if (isShizukuGranted()) {
            return Mode.SHIZUKU;
        }
        return Mode.NONE;
    }

    public static File getLogFile(Context ctx) {
        return new File(ctx.getFilesDir(), "agent.log");
    }

    public static boolean isAgentAlive() {
        return checkHttpOk("http://127.0.0.1:18821/v1/status")
                && checkHttpOk("http://127.0.0.1:18821/v1/cloud/status");
    }

    private static boolean checkHttpOk(String rawUrl) {
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL(rawUrl).openConnection();
            conn.setConnectTimeout(600);
            conn.setReadTimeout(800);
            conn.setRequestMethod("GET");
            int code = conn.getResponseCode();
            return code >= 200 && code < 300;
        } catch (Throwable ignored) {
            return false;
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
    }

    public static synchronized boolean startScript(Context ctx) {
        return startScriptDetailed(ctx).ok;
    }

    /**
     * Starts libagov_script.so detached in the background and waits up to 3s for HTTP health check.
     * 以后台守护方式拉起 libagov_script.so，并轮询 127.0.0.1:18821/v1/status 验证是否真正启动成功。
     */
    public static synchronized StartResult startScriptDetailed(Context ctx) {
        stopScript();

        String nativeLibDir = ctx.getApplicationInfo().nativeLibraryDir;
        File bin = new File(nativeLibDir, "libagov_script.so");
        if (!bin.exists()) {
            return new StartResult(false, Mode.NONE,
                    "未找到底座二进制: " + bin.getAbsolutePath(), "");
        }

        File resDir = new File(ctx.getFilesDir(), "resources");
        resDir.mkdirs();
        extractAssetIfPresent(ctx, "agov.rc", new File(resDir, "agov.rc"));
        ApkChannelReader.seedConfigFileIfAbsent(ctx, resDir);

        File logFile = getLogFile(ctx);
        try {
            if (logFile.exists()) {
                logFile.delete();
            }
        } catch (Throwable ignored) {
        }

        String innerCmd = "LD_LIBRARY_PATH=" + shellQuote(nativeLibDir)
                + " AGOV_RES=" + shellQuote(resDir.getAbsolutePath())
                + " AGOV_APKCTL_PORT=" + ApkCtlServer.PORT
                + " " + shellQuote(bin.getAbsolutePath());
        String detachedCmd = "nohup sh -c " + shellQuote(innerCmd)
                + " > " + shellQuote(logFile.getAbsolutePath()) + " 2>&1 </dev/null &";

        Mode mode = detectMode();
        try {
            if (mode == Mode.ROOT) {
                // Use detached nohup so libsu's shared root shell never blocks on the long-running HTTP server.
                // 必须使用 nohup 后台脱离启动，避免阻塞 libsu 共享 Root Shell 队列。
                Shell.cmd(detachedCmd).exec();
            } else if (mode == Mode.SHIZUKU) {
                if (!execViaShizuku(detachedCmd)) {
                    return new StartResult(false, mode, "Shizuku 启动底座失败", readLogTail(ctx, 20));
                }
            } else {
                ProcessBuilder pb = new ProcessBuilder("sh", "-c", innerCmd);
                pb.redirectErrorStream(true);
                pb.redirectOutput(logFile);
                activeProcess = pb.start();
            }
        } catch (Throwable e) {
            return new StartResult(false, mode, "拉起进程异常: " + e.getMessage(), readLogTail(ctx, 20));
        }

        // Poll /v1/status up to 3.5s to verify the agent HTTP server is actually listening.
        // 最多轮询 3.5 秒确认底座 HTTP 服务已就绪。
        for (int i = 0; i < 12; i++) {
            if (isAgentAlive()) {
                ApkChannelReader.syncPresetIfNeeded(ctx);
                String modeDesc = mode == Mode.ROOT ? "Root 完整权限"
                        : (mode == Mode.SHIZUKU ? "Shizuku Shell 权限" : "普通模式（仅状态/配置，投屏需 Root 或 Shizuku）");
                return new StartResult(true, mode, "启动成功 [" + modeDesc + "]", readLogTail(ctx, 20));
            }
            try {
                Thread.sleep(300);
            } catch (InterruptedException ignored) {
                break;
            }
        }

        return new StartResult(false, mode,
                "进程已拉起但 127.0.0.1:18821 未响应（权限=" + mode + "），请查看下方日志",
                readLogTail(ctx, 30));
    }

    private static boolean execViaShizuku(String shellCmd) {
        try {
            Method newProcess = Shizuku.class.getDeclaredMethod(
                    "newProcess", String[].class, String[].class, String.class);
            newProcess.setAccessible(true);
            Object proc = newProcess.invoke(null,
                    new String[]{"sh", "-c", shellCmd}, null, null);
            if (proc instanceof Process) {
                ((Process) proc).waitFor();
                return true;
            }
        } catch (Throwable ignored) {
        }
        return false;
    }

    public static synchronized void stopScript() {
        if (activeProcess != null) {
            try {
                activeProcess.destroy();
            } catch (Throwable ignored) {
            }
            activeProcess = null;
        }
        Mode mode = detectMode();
        if (mode == Mode.ROOT) {
            try {
                // Kill dev.agov.server.Main + libagov_script.so + legacy agov-agent using bracketed regex (never self-kills).
                // 使用字符类正则同时清理真正的服务进程 dev.agov.server.Main、壳进程 libagov_script.so 与遗留 agov-agent。
                Shell.cmd("pkill -9 -f '[d]ev.agov.server.Main' 2>/dev/null || true; pkill -9 -f '[l]ibagov_script.so' 2>/dev/null || true; pkill -9 -f '[a]gov-agent' 2>/dev/null || true").exec();
            } catch (Throwable ignored) {
            }
        } else if (mode == Mode.SHIZUKU) {
            execViaShizuku("pkill -9 -f '[d]ev.agov.server.Main' 2>/dev/null || true; pkill -9 -f '[l]ibagov_script.so' 2>/dev/null || true; pkill -9 -f '[a]gov-agent' 2>/dev/null || true");
        }
    }

    public static String readLogTail(Context ctx, int maxLines) {
        File logFile = getLogFile(ctx);
        if (!logFile.exists()) {
            return "(暂无运行日志)";
        }
        try (BufferedReader br = new BufferedReader(new FileReader(logFile))) {
            java.util.ArrayDeque<String> lines = new java.util.ArrayDeque<>();
            String line;
            while ((line = br.readLine()) != null) {
                lines.addLast(line);
                if (lines.size() > maxLines) {
                    lines.removeFirst();
                }
            }
            StringBuilder sb = new StringBuilder();
            for (String l : lines) {
                sb.append(l).append('\n');
            }
            return sb.length() == 0 ? "(日志为空)" : sb.toString().trim();
        } catch (Throwable e) {
            return "(读取日志失败: " + e.getMessage() + ")";
        }
    }

    private static void extractAssetIfPresent(Context ctx, String asset, File dest) {
        try (InputStream in = ctx.getAssets().open(asset)) {
            File parent = dest.getParentFile();
            if (parent != null) parent.mkdirs();
            try (FileOutputStream out = new FileOutputStream(dest)) {
                byte[] buf = new byte[8192];
                int n;
                while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
            }
        } catch (Exception ignored) {
        }
    }

    private static String shellQuote(String s) {
        return "'" + s.replace("'", "'\"'\"'") + "'";
    }
}
