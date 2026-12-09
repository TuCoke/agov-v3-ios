package com.autogo.server.window;

import android.view.View;
import android.view.WindowManager;
import com.autogo.server.overlay.NativeOverlays;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.WeakHashMap;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class WindowLayers {
    private static final int BAND = 16777216;
    public static final int CONSOLE = 1;
    public static final int HUD = 2;
    public static final int PREVIEW = 0;
    private static final WeakHashMap<View, Integer> ROLES = new WeakHashMap<>();

    private WindowLayers() {
    }

    public static synchronized void mark(View view, int i) {
        if (i < 0 || i > 2) {
            throw new IllegalArgumentException("Unknown window role");
        }
        ROLES.put(view, Integer.valueOf(i));
    }

    public static synchronized int priority(Object obj) {
        Integer num;
        num = ROLES.get(obj);
        return num == null ? 0 : num.intValue();
    }

    private static synchronized boolean managed(Object obj) {
        return ROLES.containsKey(obj);
    }

    public static int layer(int i, int i2, int i3) {
        long j = i + (i2 * 16777216) + i3;
        if (i2 < 0 || i2 > 2 || i3 < 0 || i3 >= BAND || j > 2147483647L) {
            throw new IllegalStateException("Window layer range exhausted");
        }
        return (int) j;
    }

    public static WindowManager wrapLegacy(final WindowManager windowManager) {
        return (WindowManager) Proxy.newProxyInstance(WindowManager.class.getClassLoader(), new Class[]{WindowManager.class}, new InvocationHandler() { // from class: com.autogo.server.window.WindowLayers$$ExternalSyntheticLambda0
            @Override // java.lang.reflect.InvocationHandler
            public final Object invoke(Object obj, Method method, Object[] objArr) {
                return WindowLayers.lambda$wrapLegacy$0(windowManager, obj, method, objArr);
            }
        });
    }

    static /* synthetic */ Object lambda$wrapLegacy$0(WindowManager windowManager, Object obj, Method method, Object[] objArr) throws Throwable {
        String name = method.getName();
        if ("equals".equals(name)) {
            return Boolean.valueOf(obj == objArr[0]);
        }
        if ("hashCode".equals(name)) {
            return Integer.valueOf(System.identityHashCode(obj));
        }
        if ("toString".equals(name)) {
            return "AutoGoOrderedWindowManager";
        }
        try {
            Object objInvoke = method.invoke(windowManager, objArr);
            if ("addView".equals(name) && objArr != null && managed(objArr[0])) {
                NativeOverlays.onLegacyWindowAdded(priority(objArr[0]));
            }
            return objInvoke;
        } catch (InvocationTargetException e) {
            throw e.getCause();
        }
    }
}
