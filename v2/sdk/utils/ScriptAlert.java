package com.autogov.utils;

import android.app.AlertDialog;
import android.content.Context;
import android.os.Build;
import android.os.Handler;
import android.os.HandlerThread;
import android.view.WindowManager;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicLong;

// Each script polls its own result while the bridge keeps servicing other commands.
final class ScriptAlert {
    private static final AtomicLong next = new AtomicLong();
    private static final int PENDING = -2;
    private static final ConcurrentHashMap<Long, AtomicInteger> results = new ConcurrentHashMap<>();

    // The standalone bridge's main thread serves the socket instead of pumping UI events.
    private static class UiThread {
        static final Handler handler = create();
        private static Handler create() {
            HandlerThread thread = new HandlerThread("agov-script-alert");
            thread.start();
            return new Handler(thread.getLooper());
        }
    }

    static boolean toast(Context context, String message, int x, int y, int duration) {
        if (context == null || duration < -1) return false;
        java.util.concurrent.FutureTask<Boolean> show = new java.util.concurrent.FutureTask<>(() -> {
            WindowManager wm = (WindowManager) context.getSystemService(Context.WINDOW_SERVICE);
            if (wm == null) return false;
            android.widget.TextView text = new android.widget.TextView(context);
            float density = context.getResources().getDisplayMetrics().density;
            int pad = Math.round(10*density);
            text.setPadding(pad, pad/2, pad, pad/2);
            text.setTextColor(android.graphics.Color.WHITE);
            android.graphics.drawable.GradientDrawable bg = new android.graphics.drawable.GradientDrawable();
            bg.setColor(0xe6303030); bg.setCornerRadius(pad); text.setBackground(bg); text.setText(message);
            WindowManager.LayoutParams layout = new WindowManager.LayoutParams(-2,-2,
                Build.VERSION.SDK_INT >= 26 ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY : WindowManager.LayoutParams.TYPE_SYSTEM_ALERT,
                WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE | WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE,
                android.graphics.PixelFormat.TRANSLUCENT);
            layout.packageName=context.getPackageName();
            layout.setTitle("AGOV Toast");
            layout.gravity=(x<0 ? android.view.Gravity.CENTER_HORIZONTAL : android.view.Gravity.LEFT)
                | (y<0 ? android.view.Gravity.BOTTOM : android.view.Gravity.TOP);
            layout.x=Math.max(0,x); layout.y=y<0 ? Math.round(64*density) : y;
            wm.addView(text,layout);
            UiThread.handler.postDelayed(() -> { if(text.isAttachedToWindow()) wm.removeViewImmediate(text); },duration<0 ? 2000 : duration);
            return true;
        });
        if(!UiThread.handler.post(show)) return false;
        try { return show.get(1,java.util.concurrent.TimeUnit.SECONDS); }
        catch(Exception e) { show.cancel(false); return false; }
    }

    static String open(Context context, String title, String message, String first, String second) {
        if (context == null || (first.isEmpty() && second.isEmpty())) return "err unavailable";
        long id = next.incrementAndGet();
        AtomicInteger result = new AtomicInteger(PENDING);
        results.put(id, result);
        boolean posted = UiThread.handler.post(() -> {
            try {
                AlertDialog.Builder builder = new AlertDialog.Builder(context, android.R.style.Theme_Material_Dialog_Alert);
                builder.setTitle(title).setMessage(message);
                if (!first.isEmpty()) builder.setNegativeButton(first, (dialog, which) -> result.set(0));
                if (!second.isEmpty()) builder.setPositiveButton(second, (dialog, which) -> result.set(1));
                AlertDialog dialog = builder.create();
                dialog.setOnDismissListener(ignored -> result.compareAndSet(PENDING, -1));
                dialog.getWindow().setType(Build.VERSION.SDK_INT >= 26
                        ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY : WindowManager.LayoutParams.TYPE_SYSTEM_ALERT);
                dialog.getWindow().getAttributes().packageName=context.getPackageName();
                dialog.show();
            } catch (RuntimeException unavailable) { android.util.Log.w("AGOV-ScriptAlert", "Cannot display dialog", unavailable); result.set(-1); }
        });
        if (!posted) { results.remove(id); return "err UI thread unavailable"; }
        return "ok " + id;
    }

    static String poll(long id) {
        AtomicInteger result = results.get(id);
        if (result == null) return "err unknown dialog";
        int value = result.get();
        if (value != PENDING) results.remove(id, result);
        return "ok " + value;
    }
}
