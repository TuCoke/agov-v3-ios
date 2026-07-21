package com.auto.go.common.system;

import android.content.Context;
import android.os.Handler;
import android.os.Looper;
import android.widget.Toast;

public final class ToastDisplayer {

    private ToastDisplayer() {
    }

    public static void show(Context context, String message) {
        if (context == null || message == null) {
            return;
        }
        new Handler(Looper.getMainLooper()).post(() -> {
            try {
                Toast.makeText(context.getApplicationContext(), message, Toast.LENGTH_SHORT).show();
            } catch (Exception ignored) {
            }
        });
    }
}
