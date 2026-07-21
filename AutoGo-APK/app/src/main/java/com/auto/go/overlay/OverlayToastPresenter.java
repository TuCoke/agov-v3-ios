package com.auto.go.overlay;

import android.content.Context;
import android.graphics.PixelFormat;
import android.os.Build;
import android.os.Handler;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.View;
import android.view.WindowManager;
import android.widget.TextView;

import com.auto.go.R;

public class OverlayToastPresenter {

    private static final int DEFAULT_DURATION_MS = 2000;
    private static final int DEFAULT_BOTTOM_OFFSET_DP = 80;

    private final Context context;
    private final Handler handler;
    private final WindowManager windowManager;

    private View floatingToastView;
    private Runnable dismissRunnable;

    public OverlayToastPresenter(Context context, Handler handler) {
        this.context = context;
        this.handler = handler;
        this.windowManager = (WindowManager) context.getSystemService(Context.WINDOW_SERVICE);
    }

    public void show(String message, int durationMillis) {
        show(message, -1, -1, durationMillis);
    }

    public void show(String message, int x, int y, int durationMillis) {
        handler.post(() -> {
            dismissCurrentToast();
            WindowManager.LayoutParams params = new WindowManager.LayoutParams(
                    WindowManager.LayoutParams.WRAP_CONTENT,
                    WindowManager.LayoutParams.WRAP_CONTENT,
                    Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                            ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                            : WindowManager.LayoutParams.TYPE_PHONE,
                    WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                            | WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL
                            | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN
                            | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE,
                    PixelFormat.TRANSLUCENT
            );

            View floatView = LayoutInflater.from(context).inflate(R.layout.custom_toast_view, null);
            TextView tvToast = floatView.findViewById(R.id.tvToast);
            tvToast.setText(message);
            floatView.measure(
                    View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
                    View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED)
            );

            int resolvedDuration = durationMillis < 0 ? DEFAULT_DURATION_MS : durationMillis;
            int toastWidth = floatView.getMeasuredWidth();
            int toastHeight = floatView.getMeasuredHeight();
            int screenWidth = context.getResources().getDisplayMetrics().widthPixels;
            int screenHeight = context.getResources().getDisplayMetrics().heightPixels;

            params.gravity = Gravity.TOP | Gravity.START;
            params.x = x < 0 ? Math.max((screenWidth - toastWidth) / 2, 0) : Math.max(x, 0);
            int defaultY = Math.max(screenHeight - toastHeight - dp(DEFAULT_BOTTOM_OFFSET_DP), 0);
            params.y = y < 0 ? defaultY : Math.max(y, 0);

            floatingToastView = floatView;
            windowManager.addView(floatView, params);

            dismissRunnable = this::dismissCurrentToast;
            handler.postDelayed(dismissRunnable, resolvedDuration);
        });
    }

    private void dismissCurrentToast() {
        if (dismissRunnable != null) {
            handler.removeCallbacks(dismissRunnable);
            dismissRunnable = null;
        }
        if (floatingToastView != null && floatingToastView.getParent() != null) {
            windowManager.removeView(floatingToastView);
        }
        floatingToastView = null;
    }

    private int dp(int value) {
        return Math.round(value * context.getResources().getDisplayMetrics().density);
    }
}
