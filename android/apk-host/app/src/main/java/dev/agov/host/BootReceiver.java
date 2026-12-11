package dev.agov.host;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/**
 * Auto-starts the cloud agent on device boot when Root privilege is available (zero human interaction).
 * 开机自启广播接收器：有 Root 权限的手机开机后自动拉起云控底座并按 APK 预置配置自动连上服务，全程无需人工操作。
 */
public final class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context context, Intent intent) {
        if (intent == null) return;
        String action = intent.getAction();
        if (!Intent.ACTION_BOOT_COMPLETED.equals(action)
                && !"android.intent.action.QUICKBOOT_POWERON".equals(action)) {
            return;
        }
        final Context appCtx = context.getApplicationContext();
        final PendingResult pending = goAsync();
        new Thread(() -> {
            try {
                if (!ActivationManager.isAgentAlive()) {
                    ActivationManager.Mode mode = ActivationManager.detectMode();
                    if (mode == ActivationManager.Mode.ROOT || mode == ActivationManager.Mode.SHIZUKU) {
                        ActivationManager.startScriptDetailed(appCtx);
                    }
                }
                if (ActivationManager.isAgentAlive()) {
                    ApkChannelReader.syncPresetIfNeeded(appCtx);
                }
            } catch (Throwable ignored) {
            } finally {
                pending.finish();
            }
        }).start();
    }
}
