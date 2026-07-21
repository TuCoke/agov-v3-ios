package com.auto.go.entry;

import android.app.ActivityManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.util.Log;

import com.auto.go.MainActivity;
import com.auto.go.overlay.FloatingBallService;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.List;

public class BootReceiver extends BroadcastReceiver {

    private static final String TAG = "AutoGo_BootReceiver";

    @Override
    public void onReceive(Context context, Intent intent) {
        Log.i(TAG, "Boot completed");

        java.io.File bootFlag = new java.io.File(context.getExternalFilesDir(null), "_boot");
        if (!bootFlag.exists()) {
            Log.i(TAG, "No _boot flag, skip auto start");
            return;
        }

        if (isMainActivityRunning(context) || isServiceRunning(context)) {
            Log.i(TAG, "MainActivity or FloatingBallService already running, skip");
            return;
        }

        // 广播里不走 AAR/libsu；先起 su 进程，再向 shell 标准输入写入 am start（等同进入 su 终端后执行）
        if (tryLaunchMainActivityViaSu(context)) {
            return;
        }

        Log.i(TAG, "No su; skip auto start on boot (ADB TCP not used here)");
    }

    /**
     * 启动 su 进入 root shell，再通过 stdin 发送 {@code am start} 与 {@code exit}，不用 {@code su -c} 单条。
     */
    private static boolean tryLaunchMainActivityViaSu(Context context) {
        String pkg = context.getPackageName();
        String component = pkg + "/" + MainActivity.class.getName();
        String line = "am start -n " + component + " --ei run 1";
        if (runSuTerminalThenExec(line)) {
            Log.i(TAG, "MainActivity launched via su (stdin shell)");
            return true;
        }
        return false;
    }

    /** 启动 {@code su}，向 root shell 标准输入写入一行命令再 {@code exit}。 */
    private static boolean runSuTerminalThenExec(String shellLine) {
        Process p = null;
        byte[] script = (shellLine + "\nexit\n").getBytes(StandardCharsets.UTF_8);
        try {
            ProcessBuilder pb = new ProcessBuilder("su");
            pb.redirectErrorStream(true);
            p = pb.start();
            try (OutputStream os = p.getOutputStream()) {
                os.write(script);
                os.flush();
            }
            try (InputStream in = p.getInputStream()) {
                byte[] buf = new byte[4096];
                while (in.read(buf) != -1) {
                    // 排空，避免管道塞满
                }
            }
            return p.waitFor() == 0;
        } catch (IOException | InterruptedException e) {
            Log.d(TAG, "runSuTerminalThenExec failed: " + e.getMessage());
            if (e instanceof InterruptedException) {
                Thread.currentThread().interrupt();
            }
            return false;
        } finally {
            if (p != null) {
                p.destroy();
            }
        }
    }

    private static boolean isMainActivityRunning(Context context) {
        ActivityManager activityManager = (ActivityManager) context.getSystemService(Context.ACTIVITY_SERVICE);
        if (activityManager == null) {
            return false;
        }

        List<ActivityManager.RunningTaskInfo> tasks = activityManager.getRunningTasks(Integer.MAX_VALUE);
        for (ActivityManager.RunningTaskInfo task : tasks) {
            if (task.topActivity != null && task.topActivity.getClassName().equals(MainActivity.class.getName())) {
                return true;
            }
        }
        return false;
    }

    private static boolean isServiceRunning(Context context) {
        ActivityManager activityManager = (ActivityManager) context.getSystemService(Context.ACTIVITY_SERVICE);
        if (activityManager == null) {
            return false;
        }

        List<ActivityManager.RunningServiceInfo> services = activityManager.getRunningServices(Integer.MAX_VALUE);
        for (ActivityManager.RunningServiceInfo service : services) {
            if (FloatingBallService.class.getName().equals(service.service.getClassName())) {
                return true;
            }
        }
        return false;
    }
}
