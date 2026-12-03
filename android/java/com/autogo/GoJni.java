package com.autogo;

import android.content.ComponentName;
import java.lang.reflect.Method;
import java.util.List;

public final class GoJni {
    private GoJni() {}

    public static String getTopPackageOnDisplay(int displayId) {
        try {
            Object service = Class.forName("android.app.ActivityTaskManager").getMethod("getService").invoke(null);
            Class<?> api = Class.forName("android.app.IActivityTaskManager");
            Object info;
            try {
                Method method = api.getMethod("getRootTaskInfoOnDisplay", int.class, int.class);
                info = method.invoke(service, displayId, 0);
            } catch (NoSuchMethodException alternate) {
                List<?> roots = (List<?>) api.getMethod("getAllRootTaskInfosOnDisplay", int.class).invoke(service, displayId);
                info = roots == null || roots.isEmpty() ? null : roots.get(0);
            }
            if (info == null) return null;
            ComponentName top = (ComponentName) info.getClass().getField("topActivity").get(info);
            return top == null ? null : top.getPackageName();
        } catch (ReflectiveOperationException | RuntimeException unavailable) {
            return null;
        }
    }
}
