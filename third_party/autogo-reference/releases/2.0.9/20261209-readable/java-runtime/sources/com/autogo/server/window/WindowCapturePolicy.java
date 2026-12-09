package com.autogo.server.window;

import android.os.Build;
import android.util.Log;
import android.view.WindowManager;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class WindowCapturePolicy {
    private WindowCapturePolicy() {
    }

    static boolean eligible(int i, String[] strArr) {
        if (i < 28 || i >= 34 || strArr == null || strArr.length == 0) {
            return false;
        }
        return "x86".equals(strArr[0]) || "x86_64".equals(strArr[0]);
    }

    static boolean legacyEligible(int i, String[] strArr) {
        if (i != 25 || strArr == null || strArr.length == 0) {
            return false;
        }
        return "x86".equals(strArr[0]) || "x86_64".equals(strArr[0]);
    }

    public static boolean usesLegacyOwnedSurfaces() {
        return legacyEligible(Build.VERSION.SDK_INT, Build.SUPPORTED_ABIS);
    }

    public static WindowManager wrap(final WindowManager windowManager) throws IllegalAccessException, NoSuchFieldException, IllegalArgumentException {
        if (usesLegacyOwnedSurfaces() && windowManager.getDefaultDisplay().getDisplayId() == 0) {
            return wrapLegacyOwnedSurfaces(windowManager);
        }
        if (!eligible(Build.VERSION.SDK_INT, Build.SUPPORTED_ABIS)) {
            return windowManager;
        }
        try {
            final Field field = WindowManager.LayoutParams.class.getField("privateFlags");
            final int i = WindowManager.LayoutParams.class.getField("PRIVATE_FLAG_IS_ROUNDED_CORNERS_OVERLAY").getInt(null);
            return (WindowManager) Proxy.newProxyInstance(WindowManager.class.getClassLoader(), new Class[]{WindowManager.class}, new InvocationHandler() { // from class: com.autogo.server.window.WindowCapturePolicy$$ExternalSyntheticLambda1
                @Override // java.lang.reflect.InvocationHandler
                public final Object invoke(Object obj, Method method, Object[] objArr) {
                    return WindowCapturePolicy.lambda$wrap$0(field, i, windowManager, obj, method, objArr);
                }
            });
        } catch (ReflectiveOperationException e) {
            Log.w("AutoGoCapturePolicy", "Window capture exclusion is unavailable", e);
            return windowManager;
        }
    }

    static /* synthetic */ Object lambda$wrap$0(Field field, int i, WindowManager windowManager, Object obj, Method method, Object[] objArr) throws Throwable {
        String name = method.getName();
        if ("equals".equals(name)) {
            return Boolean.valueOf(obj == objArr[0]);
        }
        if ("hashCode".equals(name)) {
            return Integer.valueOf(System.identityHashCode(obj));
        }
        if ("toString".equals(name)) {
            return "AutoGoCaptureWindowManager";
        }
        if (("addView".equals(name) || "updateViewLayout".equals(name)) && objArr != null && objArr.length > 1) {
            Object obj2 = objArr[1];
            if (obj2 instanceof WindowManager.LayoutParams) {
                WindowManager.LayoutParams layoutParams = (WindowManager.LayoutParams) obj2;
                if (layoutParams.type >= 2000 && layoutParams.type <= 2999) {
                    WindowManager.LayoutParams layoutParams2 = new WindowManager.LayoutParams();
                    layoutParams2.copyFrom(layoutParams);
                    field.setInt(layoutParams2, i | field.getInt(layoutParams2));
                    objArr = (Object[]) objArr.clone();
                    objArr[1] = layoutParams2;
                }
            }
        }
        try {
            return method.invoke(windowManager, objArr);
        } catch (InvocationTargetException e) {
            throw e.getCause();
        }
    }

    private static WindowManager wrapLegacyOwnedSurfaces(final WindowManager windowManager) {
        LegacyOwnedSurfaces.install();
        return (WindowManager) Proxy.newProxyInstance(WindowManager.class.getClassLoader(), new Class[]{WindowManager.class}, new InvocationHandler() { // from class: com.autogo.server.window.WindowCapturePolicy$$ExternalSyntheticLambda0
            @Override // java.lang.reflect.InvocationHandler
            public final Object invoke(Object obj, Method method, Object[] objArr) {
                return WindowCapturePolicy.lambda$wrapLegacyOwnedSurfaces$1(windowManager, obj, method, objArr);
            }
        });
    }

    static /* synthetic */ Object lambda$wrapLegacyOwnedSurfaces$1(WindowManager windowManager, Object obj, Method method, Object[] objArr) throws Throwable {
        String name = method.getName();
        if ("equals".equals(name)) {
            return Boolean.valueOf(obj == objArr[0]);
        }
        if ("hashCode".equals(name)) {
            return Integer.valueOf(System.identityHashCode(obj));
        }
        if ("toString".equals(name)) {
            return "Legacy7LayerBandWindowManager";
        }
        if (("addView".equals(name) || "updateViewLayout".equals(name)) && objArr != null && objArr.length > 1) {
            Object obj2 = objArr[1];
            if (obj2 instanceof WindowManager.LayoutParams) {
                WindowManager.LayoutParams layoutParams = (WindowManager.LayoutParams) obj2;
                if (layoutParams.type >= 2000 && layoutParams.type <= 2999) {
                    WindowManager.LayoutParams layoutParams2 = new WindowManager.LayoutParams();
                    layoutParams2.copyFrom(layoutParams);
                    layoutParams2.setTitle(LegacyOwnedSurfaces.title(objArr[0], layoutParams.getTitle()));
                    layoutParams2.type = 2018;
                    LegacyOwnedSurfaces.track(objArr[0], windowManager, layoutParams2);
                    objArr = (Object[]) objArr.clone();
                    objArr[1] = layoutParams2;
                }
            }
        }
        try {
            Object objInvoke = method.invoke(windowManager, objArr);
            if (("removeView".equals(name) || "removeViewImmediate".equals(name)) && objArr != null) {
                LegacyOwnedSurfaces.untrack(objArr[0]);
            }
            return objInvoke;
        } catch (InvocationTargetException e) {
            throw e.getCause();
        }
    }
}
