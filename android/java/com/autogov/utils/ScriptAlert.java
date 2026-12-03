package com.autogov.utils;

import android.view.View;
import android.view.Gravity;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;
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

    private static volatile Context window;
    static Context overlayContext(Context base) { return prepareWindow(base) ? window : null; }
    static synchronized boolean prepareWindow(Context context) {
        if (window != null) return true;
        if (context == null) return false;
        if (android.os.Process.myUid() == 2000) {
            try { context = context.createPackageContext("com.android.shell", 0); }
            catch (android.content.pm.PackageManager.NameNotFoundException missing) { return false; }
        }
        if (Build.VERSION.SDK_INT >= 30) {
            android.hardware.display.DisplayManager dm = context.getSystemService(android.hardware.display.DisplayManager.class);
            android.view.Display display = dm.getDisplay(android.view.Display.DEFAULT_DISPLAY);
            if (display == null) return false;
            context = context.createDisplayContext(display).createWindowContext(WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY, null);
        }
        // app_process does not receive the font map normally supplied when an app binds.
        if (Build.VERSION.SDK_INT >= 31 && android.graphics.Typeface.DEFAULT == null) {
            try {
                android.graphics.Typeface.class.getMethod("loadPreinstalledSystemFontMap").invoke(null);
            } catch (ReflectiveOperationException unavailable) {
                android.util.Log.w("AGOV-ScriptAlert", "System font initialization failed", unavailable);
                return false;
            }
        }
        window = context;
        return true;
    }
    private static final ConcurrentHashMap<Long, View> dialogs = new ConcurrentHashMap<>();
    static boolean complete(long id, int value) {
        AtomicInteger result = results.get(id);
        if ((value!=0 && value!=1) || result==null || !result.compareAndSet(PENDING,value)) return false;
        UiThread.handler.post(() -> removeWindow(id));
        return true;
    }
    static boolean toast(Context context, String message, int x, int y, int duration) {
        if (context == null || duration < -1) return false;
        final Context overlay = window != null ? window : context;
        java.util.concurrent.FutureTask<Boolean> show = new java.util.concurrent.FutureTask<>(() -> {
            WindowManager wm = (WindowManager) overlay.getSystemService(Context.WINDOW_SERVICE);
            if (wm == null) return false;
            android.widget.TextView text = new android.widget.TextView(overlay);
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
        if (window == null && !prepareWindow(context)) return "err window context";
        long id = next.incrementAndGet();
        AtomicInteger result = new AtomicInteger(PENDING);
        results.put(id, result);
        boolean posted = UiThread.handler.post(() -> {
            try {
                if (result.get() != PENDING) return;
                Context overlay = window;
                LinearLayout panel = new LinearLayout(overlay);
                panel.setOrientation(LinearLayout.VERTICAL);
                int pad = Math.round(16 * overlay.getResources().getDisplayMetrics().density);
                panel.setPadding(pad,pad,pad,pad);
                panel.setBackgroundColor(android.graphics.Color.WHITE);
                for (String value : new String[]{title,message}) {
                    TextView text = new TextView(overlay);
                    text.setTextColor(android.graphics.Color.BLACK);
                    text.setText(value);
                    panel.addView(text);
                }
                LinearLayout buttons = new LinearLayout(overlay);
                buttons.setGravity(Gravity.END);
                String[] labels = {first,second};
                for (int i=0; i<labels.length; i++) {
                    if (labels[i].isEmpty()) continue;
                    final int index=i;
                    Button button = new Button(overlay);
                    button.setText(labels[i]);
                    button.setOnClickListener(v -> complete(id,index));
                    buttons.addView(button);
                }
                panel.addView(buttons);
                panel.setFocusableInTouchMode(true);
                panel.setOnKeyListener((v,key,event) -> {
                    if(key != android.view.KeyEvent.KEYCODE_BACK) return false;
                    if(event.getAction()==android.view.KeyEvent.ACTION_UP) {
                        result.compareAndSet(PENDING,-1);
                        removeWindow(id);
                    }
                    return true;
                });
                int width = Math.min(overlay.getResources().getDisplayMetrics().widthPixels - pad*2,pad*22);
                WindowManager.LayoutParams layout = new WindowManager.LayoutParams(width,-2,
                    WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY,0,android.graphics.PixelFormat.TRANSLUCENT);
                layout.gravity=Gravity.CENTER;
                layout.setTitle(title);
                layout.packageName=overlay.getPackageName();
                overlay.getSystemService(WindowManager.class).addView(panel,layout);
                dialogs.put(id,panel);
                panel.requestFocus();
            } catch (RuntimeException unavailable) { android.util.Log.w("AGOV-ScriptAlert", "Cannot display dialog", unavailable); result.compareAndSet(PENDING,-1); }
        });
        if (!posted) { results.remove(id); return "err UI thread unavailable"; }
        return "ok " + id;
    }

    private static void removeWindow(long id) {
        View panel=dialogs.remove(id);
        if(panel!=null && panel.isAttachedToWindow()) panel.getContext().getSystemService(WindowManager.class).removeViewImmediate(panel);
    }

    static String poll(long id) {
        AtomicInteger result = results.get(id);
        if (result == null) return "err unknown dialog";
        int value = result.get();
        if (value != PENDING) results.remove(id, result);
        return "ok " + value;
    }
}
