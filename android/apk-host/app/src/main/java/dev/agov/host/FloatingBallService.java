package dev.agov.host;

import android.app.Service;
import android.content.Intent;
import android.graphics.PixelFormat;
import android.os.Build;
import android.os.IBinder;
import android.view.Gravity;
import android.view.WindowManager;
import android.widget.Button;
import android.widget.LinearLayout;

/**
 * Floating control ball providing cooperative Pause/Resume and Stop controls.
 */
public final class FloatingBallService extends Service {
    private WindowManager wm;
    private LinearLayout root;

    @Override
    public void onCreate() {
        super.onCreate();
        wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        root = new LinearLayout(this);
        root.setOrientation(LinearLayout.HORIZONTAL);

        Button pauseBtn = new Button(this);
        pauseBtn.setText("Pause");
        pauseBtn.setOnClickListener(v -> {
            boolean next = !ApkCtlServer.get().isPaused();
            ApkCtlServer.get().setPaused(next);
            pauseBtn.setText(next ? "Resume" : "Pause");
        });

        Button stopBtn = new Button(this);
        stopBtn.setText("Stop");
        stopBtn.setOnClickListener(v -> {
            ActivationManager.stopScript();
            stopSelf();
        });

        root.addView(pauseBtn);
        root.addView(stopBtn);

        int type = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                : WindowManager.LayoutParams.TYPE_PHONE;
        WindowManager.LayoutParams lp = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT,
                WindowManager.LayoutParams.WRAP_CONTENT,
                type,
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE,
                PixelFormat.TRANSLUCENT);
        lp.gravity = Gravity.TOP | Gravity.END;
        lp.x = 24;
        lp.y = 180;
        try {
            wm.addView(root, lp);
        } catch (Exception ignored) {
        }
    }

    @Override
    public void onDestroy() {
        if (wm != null && root != null) {
            try {
                wm.removeView(root);
            } catch (Exception ignored) {
            }
        }
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }
}
