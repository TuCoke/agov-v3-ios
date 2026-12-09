package com.genymobile.scrcpy.wrappers;

import android.content.Context;
import android.hardware.display.VirtualDisplay;
import android.os.Handler;
import android.view.Display;
import android.view.Surface;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.device.DisplayInfo;
import com.genymobile.scrcpy.device.Size;
import com.genymobile.scrcpy.util.Command;
import com.genymobile.scrcpy.util.Ln;
import java.lang.reflect.Constructor;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class DisplayManager {
    public static final long EVENT_FLAG_DISPLAY_CHANGED = 4;
    private Method createVirtualDisplayMethod;
    private Method getDisplayInfoMethod;
    private final Object manager;
    private Method requestDisplayPowerMethod;

    public interface DisplayListener {
        void onDisplayChanged(int i);
    }

    public static final class DisplayListenerHandle {
        private final Object displayListenerProxy;

        private DisplayListenerHandle(Object obj) {
            this.displayListenerProxy = obj;
        }
    }

    static DisplayManager create() {
        try {
            return new DisplayManager(Class.forName("android.hardware.display.DisplayManagerGlobal").getDeclaredMethod("getInstance", new Class[0]).invoke(null, new Object[0]));
        } catch (ReflectiveOperationException e) {
            throw new AssertionError(e);
        }
    }

    private DisplayManager(Object obj) {
        this.manager = obj;
    }

    public static DisplayInfo parseDisplayInfo(String str, int i) throws NumberFormatException {
        Matcher matcher = Pattern.compile("^    mOverrideDisplayInfo=DisplayInfo\\{\".*?, displayId " + i + ".*?(, FLAG_.*)?, real ([0-9]+) x ([0-9]+).*?, rotation ([0-9]+).*?, density ([0-9]+).*?, layerStack ([0-9]+)", 8).matcher(str);
        if (!matcher.find()) {
            return null;
        }
        int displayFlags = parseDisplayFlags(matcher.group(1));
        int i2 = Integer.parseInt(matcher.group(2));
        int i3 = Integer.parseInt(matcher.group(3));
        return new DisplayInfo(i, new Size(i2, i3), Integer.parseInt(matcher.group(4)), Integer.parseInt(matcher.group(6)), displayFlags, Integer.parseInt(matcher.group(5)), null);
    }

    private static DisplayInfo getDisplayInfoFromDumpsysDisplay(int i) {
        try {
            return parseDisplayInfo(Command.execReadOutput("dumpsys", "display"), i);
        } catch (Exception e) {
            Ln.e("Could not get display info from \"dumpsys display\" output", e);
            return null;
        }
    }

    private static int parseDisplayFlags(String str) {
        int i = 0;
        if (str == null) {
            return 0;
        }
        Matcher matcher = Pattern.compile("FLAG_[A-Z_]+").matcher(str);
        while (matcher.find()) {
            try {
                i |= Display.class.getDeclaredField(matcher.group()).getInt(null);
            } catch (ReflectiveOperationException unused) {
            }
        }
        return i;
    }

    private synchronized Method getGetDisplayInfoMethod() throws NoSuchMethodException {
        if (this.getDisplayInfoMethod == null) {
            this.getDisplayInfoMethod = this.manager.getClass().getMethod("getDisplayInfo", Integer.TYPE);
        }
        return this.getDisplayInfoMethod;
    }

    public DisplayInfo getDisplayInfo(int i) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        try {
            Object objInvoke = getGetDisplayInfoMethod().invoke(this.manager, Integer.valueOf(i));
            if (objInvoke == null) {
                return getDisplayInfoFromDumpsysDisplay(i);
            }
            Class<?> cls = objInvoke.getClass();
            int i2 = cls.getDeclaredField("logicalWidth").getInt(objInvoke);
            int i3 = cls.getDeclaredField("logicalHeight").getInt(objInvoke);
            return new DisplayInfo(i, new Size(i2, i3), cls.getDeclaredField("rotation").getInt(objInvoke), cls.getDeclaredField("layerStack").getInt(objInvoke), cls.getDeclaredField("flags").getInt(objInvoke), cls.getDeclaredField("logicalDensityDpi").getInt(objInvoke), (String) cls.getDeclaredField("uniqueId").get(objInvoke));
        } catch (ReflectiveOperationException e) {
            throw new AssertionError(e);
        }
    }

    public int[] getDisplayIds() {
        try {
            return (int[]) this.manager.getClass().getMethod("getDisplayIds", new Class[0]).invoke(this.manager, new Object[0]);
        } catch (ReflectiveOperationException e) {
            throw new AssertionError(e);
        }
    }

    private Method getCreateVirtualDisplayMethod() throws NoSuchMethodException {
        if (this.createVirtualDisplayMethod == null) {
            this.createVirtualDisplayMethod = android.hardware.display.DisplayManager.class.getMethod("createVirtualDisplay", String.class, Integer.TYPE, Integer.TYPE, Integer.TYPE, Surface.class);
        }
        return this.createVirtualDisplayMethod;
    }

    public VirtualDisplay createVirtualDisplay(String str, int i, int i2, int i3, Surface surface) throws Exception {
        return (VirtualDisplay) getCreateVirtualDisplayMethod().invoke(null, str, Integer.valueOf(i), Integer.valueOf(i2), Integer.valueOf(i3), surface);
    }

    public VirtualDisplay createNewVirtualDisplay(String str, int i, int i2, int i3, Surface surface, int i4) throws Exception {
        Constructor declaredConstructor = android.hardware.display.DisplayManager.class.getDeclaredConstructor(Context.class);
        declaredConstructor.setAccessible(true);
        return ((android.hardware.display.DisplayManager) declaredConstructor.newInstance(FakeContext.get())).createVirtualDisplay(str, i, i2, i3, surface, i4);
    }

    private Method getRequestDisplayPowerMethod() throws NoSuchMethodException {
        if (this.requestDisplayPowerMethod == null) {
            this.requestDisplayPowerMethod = this.manager.getClass().getMethod("requestDisplayPower", Integer.TYPE, Boolean.TYPE);
        }
        return this.requestDisplayPowerMethod;
    }

    public boolean requestDisplayPower(int i, boolean z) {
        try {
            return ((Boolean) getRequestDisplayPowerMethod().invoke(this.manager, Integer.valueOf(i), Boolean.valueOf(z))).booleanValue();
        } catch (ReflectiveOperationException e) {
            Ln.e("Could not invoke method", e);
            return false;
        }
    }

    public DisplayListenerHandle registerDisplayListener(final DisplayListener displayListener, Handler handler) throws IllegalAccessException, ClassNotFoundException, IllegalArgumentException, InvocationTargetException {
        try {
            Class<?> cls = Class.forName("android.hardware.display.DisplayManager$DisplayListener");
            Object objNewProxyInstance = Proxy.newProxyInstance(ClassLoader.getSystemClassLoader(), new Class[]{cls}, new InvocationHandler() { // from class: com.genymobile.scrcpy.wrappers.DisplayManager$$ExternalSyntheticLambda0
                @Override // java.lang.reflect.InvocationHandler
                public final Object invoke(Object obj, Method method, Object[] objArr) {
                    return DisplayManager.lambda$registerDisplayListener$0(displayListener, obj, method, objArr);
                }
            });
            try {
                try {
                    this.manager.getClass().getMethod("registerDisplayListener", cls, Handler.class, Long.TYPE, String.class).invoke(this.manager, objNewProxyInstance, handler, 4L, FakeContext.PACKAGE_NAME);
                } catch (NoSuchMethodException unused) {
                    this.manager.getClass().getMethod("registerDisplayListener", cls, Handler.class, Long.TYPE).invoke(this.manager, objNewProxyInstance, handler, 4L);
                }
            } catch (NoSuchMethodException unused2) {
                this.manager.getClass().getMethod("registerDisplayListener", cls, Handler.class).invoke(this.manager, objNewProxyInstance, handler);
            }
            return new DisplayListenerHandle(objNewProxyInstance);
        } catch (Exception e) {
            Ln.e("Could not register display listener", e);
            return null;
        }
    }

    static /* synthetic */ Object lambda$registerDisplayListener$0(DisplayListener displayListener, Object obj, Method method, Object[] objArr) throws Throwable {
        if ("onDisplayChanged".equals(method.getName())) {
            displayListener.onDisplayChanged(((Integer) objArr[0]).intValue());
        }
        if ("toString".equals(method.getName())) {
            return "DisplayListener";
        }
        return null;
    }

    public void unregisterDisplayListener(DisplayListenerHandle displayListenerHandle) throws IllegalAccessException, ClassNotFoundException, IllegalArgumentException, InvocationTargetException {
        try {
            this.manager.getClass().getMethod("unregisterDisplayListener", Class.forName("android.hardware.display.DisplayManager$DisplayListener")).invoke(this.manager, displayListenerHandle.displayListenerProxy);
        } catch (Exception e) {
            Ln.e("Could not unregister display listener", e);
        }
    }
}
