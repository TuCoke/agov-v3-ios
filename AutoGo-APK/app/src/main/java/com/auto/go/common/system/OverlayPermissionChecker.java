package com.auto.go.common.system;

import android.content.Context;
import android.graphics.PixelFormat;
import android.os.Build;
import android.provider.Settings;
import android.view.Gravity;
import android.view.View;
import android.view.WindowManager;

public final class OverlayPermissionChecker {

    private OverlayPermissionChecker() {
    }

    public static boolean canDrawOverlaysCompat(Context context) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.M) {
            return true;
        }
        if (Settings.canDrawOverlays(context)) {
            return true;
        }
        return canAttachOverlayWindow(context);
    }

    private static boolean canAttachOverlayWindow(Context context) {
        WindowManager wm = (WindowManager) context.getSystemService(Context.WINDOW_SERVICE);
        if (wm == null) {
            return false;
        }

        View probeView = new View(context);
        WindowManager.LayoutParams params = new WindowManager.LayoutParams(
                1,
                1,
                Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                        ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                        : WindowManager.LayoutParams.TYPE_PHONE,
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                        | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE
                        | WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL
                        | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
                PixelFormat.TRANSLUCENT);
        params.gravity = Gravity.START | Gravity.TOP;

        try {
            wm.addView(probeView, params);
            wm.removeViewImmediate(probeView);
            return true;
        } catch (Throwable ignored) {
            try {
                if (probeView.getParent() != null) {
                    wm.removeViewImmediate(probeView);
                }
            } catch (Throwable ignoredAgain) {
            }
            return false;
        }
    }
}
