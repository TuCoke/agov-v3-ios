package dev.agov.host;

import android.content.Context;
import android.content.pm.PackageManager;
import com.topjohnwu.superuser.Shell;
import rikka.shizuku.Shizuku;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;

/**
 * Manages script activation via Root (libsu), Shizuku, or Wireless ADB shell.
 */
public final class ActivationManager {
    private static volatile Process activeProcess;

    public enum Mode {
        ROOT, SHIZUKU, NONE
    }

    public static Mode detectMode() {
        if (Boolean.TRUE.equals(Shell.isAppGrantedRoot()) || Shell.getShell().isRoot()) {
            return Mode.ROOT;
        }
        try {
            if (Shizuku.pingBinder() && Shizuku.checkSelfPermission() == PackageManager.PERMISSION_GRANTED) {
                return Mode.SHIZUKU;
            }
        } catch (Throwable ignored) {
        }
        return Mode.NONE;
    }

    public static synchronized boolean startScript(Context ctx) {
        stopScript();
        String nativeLibDir = ctx.getApplicationInfo().nativeLibraryDir;
        File bin = new File(nativeLibDir, "libagov_script.so");
        if (!bin.exists()) return false;

        File resDir = new File(ctx.getFilesDir(), "resources");
        extractAssetIfPresent(ctx, "agov.rc", new File(resDir, "agov.rc"));

        String cmd = "LD_LIBRARY_PATH=" + shellQuote(nativeLibDir)
                + " AGOV_RES=" + shellQuote(resDir.getAbsolutePath())
                + " AGOV_APKCTL_PORT=" + ApkCtlServer.PORT
                + " " + shellQuote(bin.getAbsolutePath());

        Mode mode = detectMode();
        if (mode == Mode.ROOT) {
            Shell.cmd(cmd).submit();
            return true;
        }
        try {
            activeProcess = new ProcessBuilder("sh", "-c", cmd).redirectErrorStream(true).start();
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    public static synchronized void stopScript() {
        if (activeProcess != null) {
            activeProcess.destroy();
            activeProcess = null;
        }
        if (detectMode() == Mode.ROOT) {
            Shell.cmd("pkill -f libagov_script.so || true").submit();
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
