package com.autogov.launcher;

import android.content.Context;

/**
 * Go 与 Java 的 JNI 入口（对标 AutoGo 的 com.autogo.GoJni）。
 *
 * libAutoGo.so（Go，buildmode=c-shared）由本类加载；Go 通过 cgo 调本类静态方法，
 * 拿到 Android 框架能力（截图/注入/Toast/剪贴板/启动应用…），不再走 dex 桥进程。
 */
public final class GoJni {
    static {
        System.loadLibrary("AutoGo");
    }

    private static Context appContext;
    private static android.app.UiAutomation ua;
    private static android.os.HandlerThread uaThread;

    /** 由 Go 导出：启动 Go 运行时（MainActivity 调用）。 */
    public static native void goStart();

    public static void setContext(Context c) {
        appContext = (c == null) ? null : c.getApplicationContext();
    }

    public static Context context() { return appContext; }

    /** 应用私有目录（Go 侧截图/落盘用）。 */
    public static String filesDir() {
        if (appContext == null) return "/data/local/tmp";
        return appContext.getFilesDir().getAbsolutePath();
    }

    /** Go 往 logcat 打日志（tag=AutoGoGo）。 */
    public static void logFromGo(String msg) {
        android.util.Log.i("AutoGoGo", msg == null ? "null" : msg);
    }

    /** 往返验证：Go 传两个数，Java 返回和。 */
    public static int add(int a, int b) { return a + b; }

    /** Toast（主线程）。 */
    public static void toast(final String msg) {
        if (appContext == null) return;
        new android.os.Handler(android.os.Looper.getMainLooper()).post(new Runnable() {
            @Override public void run() {
                android.widget.Toast.makeText(appContext, msg, android.widget.Toast.LENGTH_SHORT).show();
            }
        });
    }

    // ---- UiAutomation（截图 / 注入），与 core.h 里 AutoGo 的做法一致 ----

    private static synchronized android.app.UiAutomation ua() {
        if (ua != null) return ua;
        try {
            uaThread = new android.os.HandlerThread("gojni-ua");
            uaThread.setDaemon(true);
            uaThread.start();
            Class<?> iconn = Class.forName("android.app.IUiAutomationConnection");
            Object conn = Class.forName("android.app.UiAutomationConnection")
                    .getDeclaredConstructor().newInstance();
            java.lang.reflect.Constructor<android.app.UiAutomation> ctor =
                    android.app.UiAutomation.class.getDeclaredConstructor(android.os.Looper.class, iconn);
            ctor.setAccessible(true);
            android.app.UiAutomation u = ctor.newInstance(uaThread.getLooper(), conn);
            try {
                android.app.UiAutomation.class.getMethod("connect").invoke(u);
            } catch (NoSuchMethodException e) {
                android.app.UiAutomation.class.getMethod("connect", int.class).invoke(u, 0);
            }
            ua = u;
            return ua;
        } catch (Throwable e) {
            android.util.Log.i("AutoGoGo", "UiAutomation connect fail: " + e);
            return null;
        }
    }

    /** 截屏到 PNG 文件，返回字节数（-1 失败）。 */
    public static long screenshot(String path) {
        try {
            AutomationService svc = AutomationService.get();
            if (svc != null) {
                android.graphics.Bitmap b = svc.screenshot();
                if (b != null) {
                    java.io.FileOutputStream fos = new java.io.FileOutputStream(path);
                    b.compress(android.graphics.Bitmap.CompressFormat.PNG, 100, fos);
                    fos.close();
                    long n = new java.io.File(path).length();
                    b.recycle();
                    return n;
                }
            }
            android.app.UiAutomation u = ua();
            if (u == null) return -1;
            android.graphics.Bitmap b = u.takeScreenshot();
            if (b == null) return -1;
            java.io.FileOutputStream fos = new java.io.FileOutputStream(path);
            b.compress(android.graphics.Bitmap.CompressFormat.PNG, 100, fos);
            fos.close();
            long n = new java.io.File(path).length();
            b.recycle();
            return n;
        } catch (Throwable e) {
            android.util.Log.i("AutoGoGo", "screenshot fail: " + e);
            return -1;
        }
    }

    /** 注入一次点击，成功返回 true。 */
    public static boolean tap(int x, int y) {
        try {
            AutomationService svc = AutomationService.get();
            if (svc != null && svc.tap(x, y)) return true;
            android.app.UiAutomation u = ua();
            if (u == null) return false;
            long t = android.os.SystemClock.uptimeMillis();
            android.view.MotionEvent down = android.view.MotionEvent.obtain(t, t,
                    android.view.MotionEvent.ACTION_DOWN, x, y, 0);
            android.view.MotionEvent up = android.view.MotionEvent.obtain(t, t + 60,
                    android.view.MotionEvent.ACTION_UP, x, y, 0);
            boolean ok = u.injectInputEvent(down, true) & u.injectInputEvent(up, true);
            down.recycle();
            up.recycle();
            return ok;
        } catch (Throwable e) {
            android.util.Log.i("AutoGoGo", "tap fail: " + e);
            return false;
        }
    }

    /** 读剪贴板（前台应用才可读，Android 10+ 限制）。 */
    public static String clipboardGet() {
        if (appContext == null) return "";
        android.content.ClipboardManager cm =
                (android.content.ClipboardManager) appContext.getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm == null || cm.getPrimaryClip() == null || cm.getPrimaryClip().getItemCount() == 0) return "";
        CharSequence cs = cm.getPrimaryClip().getItemAt(0).coerceToText(appContext);
        return cs == null ? "" : cs.toString();
    }

    public static void clipboardSet(String s) {
        if (appContext == null) return;
        android.content.ClipboardManager cm =
                (android.content.ClipboardManager) appContext.getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm != null) cm.setPrimaryClip(android.content.ClipData.newPlainText("autogov", s));
    }

    /** 启动应用（按包名）。 */
    public static boolean launchApp(String pkg) {
        if (appContext == null) return false;
        android.content.Intent i = appContext.getPackageManager().getLaunchIntentForPackage(pkg);
        if (i == null) return false;
        i.addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK);
        try {
            appContext.startActivity(i);
            return true;
        } catch (Throwable e) {
            return false;
        }
    }
    // ---- Rhino（他的引擎；在 APK 进程里跑，和 core.h 的 rhinoInit/rhinoEval 对齐）----
    private static org.mozilla.javascript.Context jsCx;
    private static org.mozilla.javascript.Scriptable jsScope;

    public static synchronized void rhinoInit() {
        if (jsScope != null) return;
        org.mozilla.javascript.Context cx = org.mozilla.javascript.Context.enter();
        try {
            cx.setOptimizationLevel(-1);
            cx.setLanguageVersion(org.mozilla.javascript.Context.VERSION_ES6);
            org.mozilla.javascript.tools.shell.Global global =
                    new org.mozilla.javascript.tools.shell.Global(cx);
            org.mozilla.javascript.Scriptable scope = cx.newObject(global);
            scope.setPrototype(global);
            scope.setParentScope(null);
            org.mozilla.javascript.ScriptableObject.putProperty(scope, "context",
                    org.mozilla.javascript.Context.javaToJS(appContext, scope));
            jsScope = scope;
        } finally {
            org.mozilla.javascript.Context.exit();
        }
    }

    public static String rhinoEval(String js) {
        rhinoInit();
        org.mozilla.javascript.Context cx = org.mozilla.javascript.Context.enter();
        try {
            cx.setOptimizationLevel(-1);
            Object r = cx.evaluateString(jsScope, js, "gojni-js", 1, null);
            return org.mozilla.javascript.Context.toString(r);
        } catch (Throwable e) {
            return "err " + e;
        } finally {
            org.mozilla.javascript.Context.exit();
        }
    }

    /** 在指定 display 上启动应用（displayId=0 即主屏）。 */
    public static boolean appLaunch(String pkg, int displayId) {
        if (appContext == null) return false;
        android.content.Intent i = appContext.getPackageManager().getLaunchIntentForPackage(pkg);
        if (i == null) return false;
        i.addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK);
        if (displayId > 0 && android.os.Build.VERSION.SDK_INT >= 26) {
            android.app.ActivityOptions o = android.app.ActivityOptions.makeBasic();
            o.setLaunchDisplayId(displayId);
            appContext.startActivity(i, o.toBundle());
            return true;
        }
        appContext.startActivity(i);
        return true;
    }
    /** 等待无障碍服务连上（最多 ms 毫秒），返回是否就绪。 */
    public static boolean waitService(int ms) {
        long deadline = android.os.SystemClock.uptimeMillis() + Math.max(ms, 0);
        while (android.os.SystemClock.uptimeMillis() < deadline) {
            if (AutomationService.get() != null) return true;
            try { Thread.sleep(50); } catch (InterruptedException ignored) {}
        }
        return AutomationService.get() != null;
    }}
