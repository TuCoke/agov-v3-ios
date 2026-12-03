package com.autogo.server.window;

import android.util.Log;
import android.view.WindowManager;
import java.lang.reflect.Field;

/** Request compositor exclusion for the SDK's diagnostic panels only. */
public final class WindowCapturePolicy {
    private WindowCapturePolicy() {}

    public static void excludeDiagnosticPanel(WindowManager.LayoutParams params) {
        try {
            Class<WindowManager.LayoutParams> type = WindowManager.LayoutParams.class;
            Field flags = type.getField("privateFlags");
            int exclude = type.getField("PRIVATE_FLAG_IS_ROUNDED_CORNERS_OVERLAY").getInt(null);
            flags.setInt(params, flags.getInt(params) | exclude);
        } catch (ReflectiveOperationException | SecurityException unavailable) {
            Log.w("AGOV-Overlay", "Capture exclusion unavailable", unavailable);
        }
    }
}
