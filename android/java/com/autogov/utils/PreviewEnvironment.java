package com.autogov.utils;

import android.app.Application;
import android.content.Context;
import android.content.ContextWrapper;
import android.graphics.Typeface;
import android.os.Build;
import android.os.Process;
import android.util.Log;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.util.Map;

/** Framework initialization shared by standalone preview entry points. */
final class PreviewEnvironment {
    private PreviewEnvironment() {}

    static Context initialize() throws ReflectiveOperationException {
        initializeSharedMemory();
        if (Build.VERSION.SDK_INT >= 36 && (Process.myUid() == 0 || Process.myUid() == 2000)) {
            try {
                Class<?> zygote = Class.forName("com.android.internal.os.ZygoteInitExtImpl");
                zygote.getMethod("hookPreloadSharedLibraries").invoke(
                    zygote.getConstructor(Object.class).newInstance((Object) null));
            } catch (ClassNotFoundException | NoSuchMethodException ignored) {
                // Only some ROMs provide this hook.
            } catch (ReflectiveOperationException | LinkageError e) {
                Log.w("AGOV", "Could not preload OEM UI libraries", e);
            }
        }
        Context shell = Utils.ctx();
        if (shell == null) throw new IllegalStateException("Preview shell context unavailable");
        try {
            Class<?> at = Class.forName("android.app.ActivityThread");
            Object thread = at.getMethod("currentActivityThread").invoke(null);
            Field initial = at.getDeclaredField("mInitialApplication");
            initial.setAccessible(true);
            if (initial.get(thread) == null) {
                Application application = new Application();
                Field base = ContextWrapper.class.getDeclaredField("mBase");
                base.setAccessible(true);
                base.set(application, shell);
                initial.set(thread, application);
            }
        } catch (ReflectiveOperationException | RuntimeException e) {
            Log.w("AGOV", "Could not attach shell application", e);
        }
        if (!hasSystemTypefaces()) {
            try {
                Method load = Typeface.class.getDeclaredMethod("loadPreinstalledSystemFontMap");
                load.setAccessible(true);
                load.invoke(null);
            } catch (ReflectiveOperationException | RuntimeException e) {
                Log.d("AGOV", "Trying legacy system fonts", e);
            }
            if (!hasSystemTypefaces()) loadLegacySystemFontMap();
            if (!hasSystemTypefaces()) throw new IllegalStateException("System fonts unavailable");
        }
        return shell;
    }

    private static void initializeSharedMemory() throws ReflectiveOperationException {
        if (Build.VERSION.SDK_INT < 37) return;
        Class<?> memory;
        try {
            memory = Class.forName("com.android.internal.os.ApplicationSharedMemory");
        } catch (ClassNotFoundException ignored) {
            return;
        }
        synchronized (memory) {
            try {
                memory.getMethod("getInstance").invoke(null);
            } catch (InvocationTargetException e) {
                if (!(e.getCause() instanceof IllegalStateException)) throw e;
                Object instance = memory.getMethod("create").invoke(null);
                try {
                    memory.getMethod("setInstance", memory).invoke(null, instance);
                    memory.getMethod("closeFileDescriptor").invoke(instance);
                } catch (ReflectiveOperationException | RuntimeException failed) {
                    try { ((AutoCloseable) instance).close(); }
                    catch (Exception closeError) { failed.addSuppressed(closeError); }
                    throw failed;
                }
            }
        }
    }

    private static void loadLegacySystemFontMap() throws SecurityException, ReflectiveOperationException, IllegalArgumentException {
        Class<?> cls = Class.forName("android.graphics.fonts.SystemFonts");
        Class<?> cls2 = Class.forName("android.text.FontConfig");
        Method declaredMethod = cls.getDeclaredMethod("getSystemPreinstalledFontConfigFromLegacyXml", new Class[0]);
        declaredMethod.setAccessible(true);
        Object objInvoke = declaredMethod.invoke(null, new Object[0]);
        Method declaredMethod2 = cls.getDeclaredMethod("buildSystemFallback", cls2);
        declaredMethod2.setAccessible(true);
        Object objInvoke2 = declaredMethod2.invoke(null, objInvoke);
        Method declaredMethod3 = cls.getDeclaredMethod("buildSystemTypefaces", cls2, Map.class);
        declaredMethod3.setAccessible(true);
        Map map = (Map) declaredMethod3.invoke(null, objInvoke, objInvoke2);
        if (map == null || map.get("sans-serif") == null) {
            throw new IllegalStateException("Legacy system font configuration has no sans-serif family");
        }
        Method declaredMethod4 = Typeface.class.getDeclaredMethod("setSystemFontMap", Map.class);
        declaredMethod4.setAccessible(true);
        declaredMethod4.invoke(null, map);
    }

    private static boolean hasSystemTypefaces() {
        if (Typeface.DEFAULT == null || Typeface.DEFAULT_BOLD == null || Typeface.SANS_SERIF == null || Typeface.SERIF == null || Typeface.MONOSPACE == null) {
            return false;
        }
        for (int i = 0; i <= 3; i++) {
            try {
                if (Typeface.defaultFromStyle(i) == null) {
                    return false;
                }
            } catch (RuntimeException unused) {
                return false;
            }
        }
        return true;
    }

}
