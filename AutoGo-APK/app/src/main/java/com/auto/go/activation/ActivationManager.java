package com.auto.go.activation;

import android.app.Activity;
import android.content.Context;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.provider.Settings;
import android.util.Log;

import com.auto.go.common.ThreadUtils;
import com.auto.go.common.files.ApkHashUtils;
import com.auto.go.common.files.AssetCopier;
import com.auto.go.common.system.OverlayPermissionChecker;
import com.auto.go.common.system.ToastDisplayer;
import com.auto.go.script.ScriptConstants;
import com.song.privshell.PrivShellManager;

import java.io.File;
import java.io.IOException;

/**
 * 激活管理器
 * 负责应用激活、权限设置、资源部署等
 */
public class ActivationManager {
    private static final String TAG = "AutoGoActivation";
    private static final int ACTIVATION_WAIT_MS = 1000;


    private final Context context;
    private final ActivationCallback callback;
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private boolean wirelessDebugTriggered = false;
    private volatile boolean activated = false;
    private volatile int waitingAttempts = 0;
    private boolean waitingToastStarted = false;
    private Runnable waitingToastRunnable;

    public interface ActivationCallback {
        void onActivationSuccess();
        void onActivationWaiting(int attempts);
        void onNeedOverlayPermission();
        void onShowWirelessDebugButton();
    }

    public ActivationManager(Context context, ActivationCallback callback) {
        this.context = context;
        this.callback = callback;
    }

    /**
     * 开始激活流程（在子线程调用）
     */
    public void startActivation() {
        File extPath = context.getExternalFilesDir(null);
        String pkgName = context.getPackageName();
        String apkMd5 = ApkHashUtils.getApkMd5(context);
        String abi = Build.SUPPORTED_ABIS[0];
        int attempts = 0;

        while (true) {
            if (PrivShellManager.getPermissionStatus() != PrivShellManager.STATUS_UNAVAILABLE) {
                Log.d(TAG, "shell permission acquired, attempts=" + attempts);
                activated = true;
                stopWaitingToast();
                setupPermissions(pkgName);
                deployResources(extPath, pkgName, apkMd5, abi);

                boolean overlayAllowed = OverlayPermissionChecker.canDrawOverlaysCompat(context);
                Log.d(TAG, "post-activation overlay check: allowed=" + overlayAllowed
                        + ", settingsCanDraw=" + (Build.VERSION.SDK_INT < Build.VERSION_CODES.M
                        || Settings.canDrawOverlays(context)));
                if (!overlayAllowed) {
                    callback.onNeedOverlayPermission();
                } else {
                    callback.onActivationSuccess();
                }
                return;
            }

            ThreadUtils.sleep(ACTIVATION_WAIT_MS);
            attempts++;
            waitingAttempts = attempts;

            if (attempts == 1) {
                startWaitingToast();
            }

            PrivShellManager.requestPermissionByRoot(context);
            if (PrivShellManager.getPermissionStatus() != PrivShellManager.STATUS_UNAVAILABLE) {
                continue;
            }

            PrivShellManager.requestPermissionByAdbTcp(context);
            if (PrivShellManager.getPermissionStatus() != PrivShellManager.STATUS_UNAVAILABLE) {
                continue;
            }

            if (attempts == 3 && !wirelessDebugTriggered) {
                wirelessDebugTriggered = true;
                callback.onShowWirelessDebugButton();
            }
        }
    }

    private void startWaitingToast() {
        if (waitingToastStarted) {
            Log.d(TAG, "startWaitingToast skipped: already started");
            return;
        }
        waitingToastStarted = true;
        Log.d(TAG, "startWaitingToast started");
        waitingToastRunnable = new Runnable() {
            @Override
            public void run() {
                if (!activated) {
                    Log.d(TAG, "waiting toast tick, attempts=" + waitingAttempts);
                    ToastDisplayer.show(context, "等待激活");
                    mainHandler.postDelayed(this, 4000);
                }
            }
        };
        mainHandler.post(waitingToastRunnable);
    }

    private void stopWaitingToast() {
        waitingToastStarted = false;
        Log.d(TAG, "stopWaitingToast");
        if (waitingToastRunnable != null) {
            mainHandler.removeCallbacks(waitingToastRunnable);
        }
    }

    /**
     * 启动无线调试流程（需要在 UI 线程调用）
     */
    public void startWirelessDebug(Activity activity) {
        PrivShellManager.requestPermissionByWirelessDebug(activity);
    }

    private void setupPermissions(String pkgName) {
        String exec = PrivShellManager.exec("whoami").trim();
        if (exec.isEmpty()) return;

        PrivShellManager.exec("appops set " + pkgName + " SYSTEM_ALERT_WINDOW allow");
        PrivShellManager.exec("dumpsys deviceidle whitelist +" + pkgName);
        PrivShellManager.exec("appops set " + pkgName + " RUN_ANY_IN_BACKGROUND allow");
        PrivShellManager.exec("appops set " + pkgName + " RUN_IN_BACKGROUND allow");
        PrivShellManager.exec("appops set " + pkgName + " WRITE_SETTINGS allow");
        PrivShellManager.exec("am set-standby-bucket " + pkgName + " active");
        PrivShellManager.exec("pm grant " + pkgName + " android.permission.WRITE_SECURE_SETTINGS");
        PrivShellManager.exec("appops set " + pkgName + " AUTO_REVOKE_PERMISSIONS_IF_UNUSED ignore");
        PrivShellManager.exec("cmd deviceidle whitelist +" + pkgName);

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            PrivShellManager.exec("pm grant " + pkgName + " android.permission.POST_NOTIFICATIONS");
        }
    }

    private void deployResources(File extPath, String pkgName, String apkMd5, String abi) {
        String appDir = ScriptConstants.APP_DIR_PREFIX + pkgName;

        if (!new File(extPath, apkMd5).exists()) {
            PrivShellManager.exec("rm -rf " + appDir + "/" + ScriptConstants.SCRIPT_BINARY);

            File deployPath = extPath;
            boolean useDownloadPath = PrivShellManager.exec("ls " + extPath).contains("Permission denied");

            if (useDownloadPath) {
                deployPath = new File("/sdcard/Download/" + pkgName);
                PrivShellManager.exec("rm -rf " + deployPath + "/*");
                AssetCopier.copyToDownloads(context, ScriptConstants.SHELL_DEX);
                AssetCopier.copyToDownloads(context, ScriptConstants.RUN_SCRIPT);
                AssetCopier.copyToDownloads(context, abi);
                AssetCopier.copyToDownloads(context, ScriptConstants.ASSETS_DIR);
            } else {
                PrivShellManager.exec("rm -rf " + extPath + "/*");
                AssetCopier.copyToExternalStorage(context, ScriptConstants.SHELL_DEX);
                AssetCopier.copyToExternalStorage(context, ScriptConstants.RUN_SCRIPT);
                AssetCopier.copyToExternalStorage(context, abi);
                AssetCopier.copyToExternalStorage(context, ScriptConstants.ASSETS_DIR);

                if (abi.equals("x86_64") && !new File(extPath + "/" + abi + "/" + ScriptConstants.SCRIPT_BINARY).exists()) {
                    AssetCopier.copyToExternalStorage(context, "x86");
                    abi = "x86";
                }
            }

            String cmd = "mkdir " + appDir + ";" +
                    "mkdir " + appDir + "/" + ScriptConstants.ASSETS_DIR + ";" +
                    "cp -rf " + deployPath + "/" + abi + "/* " + appDir + "/;" +
                    "cp -rf " + deployPath + "/" + ScriptConstants.ASSETS_DIR + "/* " + appDir + "/" + ScriptConstants.ASSETS_DIR + "/;" +
                    "chmod -R 755 " + appDir + ";" +
                    "chmod -R 755 " + appDir + "/" + ScriptConstants.ASSETS_DIR + ";" +
                    "chown -R shell:shell " + appDir;
            PrivShellManager.exec(cmd);

            if (useDownloadPath) {
                PrivShellManager.exec("rm -rf " + deployPath);
            }

            try {
                new File(extPath, apkMd5).createNewFile();
            } catch (IOException e) {
                PrivShellManager.exec("touch " + extPath + "/" + apkMd5);
            }
        }
    }
}
