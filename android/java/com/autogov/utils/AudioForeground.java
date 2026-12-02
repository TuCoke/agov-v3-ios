package com.autogov.utils;

import android.app.ActivityManager;
import android.app.KeyguardManager;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.os.Process;
import java.util.UUID;

/** Android 11 requires foreground state to open the system-output recorder. */
final class AudioForeground implements AutoCloseable {
    private final ActivityManager manager;
    private final String id = UUID.randomUUID().toString();
    private final ComponentName activity = new ComponentName("com.android.shell", "com.android.shell.HeapDumpActivity");

    private AudioForeground(ActivityManager manager) { this.manager = manager; }

    static AudioForeground open() {
        // Only bring up the shell's own activity when the script already runs as shell.
        if (Process.myUid() != 2000) return null;
        Context context = Utils.ctx();
        if (context == null) return null;
        KeyguardManager keyguard = context.getSystemService(KeyguardManager.class);
        if (keyguard != null && keyguard.isDeviceLocked())
            throw new IllegalStateException("Unlock the device to start Android 11 system audio");
        ActivityManager manager = context.getSystemService(ActivityManager.class);
        if (manager == null) return null;
        AudioForeground foreground = new AudioForeground(manager);
        Intent intent = new Intent(Intent.ACTION_MAIN).setComponent(foreground.activity)
                .addCategory(Intent.CATEGORY_LAUNCHER)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_MULTIPLE_TASK);
        intent.setIdentifier(foreground.id);
        context.startActivity(intent);
        return foreground;
    }

    @Override public void close() {
        try {
            for (ActivityManager.AppTask task : manager.getAppTasks()) {
                Intent intent = task.getTaskInfo().baseIntent;
                if (intent != null && activity.equals(intent.getComponent()) && id.equals(intent.getIdentifier())) {
                    task.finishAndRemoveTask();
                    break;
                }
            }
        } catch (RuntimeException unavailable) {
            android.util.Log.w("AGOV", "Could not close the Android 11 capture activity", unavailable);
        }
    }
}
