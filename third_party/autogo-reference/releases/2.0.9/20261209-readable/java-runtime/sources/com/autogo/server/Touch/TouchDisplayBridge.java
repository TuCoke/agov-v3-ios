package com.autogo.server.Touch;

import android.view.InputDevice;
import com.genymobile.scrcpy.device.DisplayInfo;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.lang.reflect.Method;
import java.util.Iterator;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class TouchDisplayBridge {
    private static final Set<String> PORTS = ConcurrentHashMap.newKeySet();
    private static Method add;
    private static Method deviceDisplay;
    private static Object input;
    private static Method remove;
    private static boolean resolved;

    private TouchDisplayBridge() {
    }

    public static String info(int i) {
        if (i <= 0) {
            return null;
        }
        try {
            DisplayInfo displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(i);
            if (displayInfo != null && displayInfo.getUniqueId() != null && !displayInfo.getUniqueId().isEmpty()) {
                return displayInfo.getSize().getWidth() + "," + displayInfo.getSize().getHeight() + "," + displayInfo.getRotation() + "\n" + displayInfo.getUniqueId();
            }
        } catch (LinkageError | RuntimeException unused) {
        }
        return null;
    }

    private static synchronized boolean resolve() {
        Class<?> cls;
        if (resolved) {
            return add != null;
        }
        resolved = true;
        try {
            try {
                cls = Class.forName("android.hardware.input.InputManagerGlobal");
            } catch (LinkageError | ReflectiveOperationException | RuntimeException unused) {
                add = null;
            }
        } catch (ClassNotFoundException unused2) {
            cls = Class.forName("android.hardware.input.InputManager");
        }
        input = cls.getMethod("getInstance", new Class[0]).invoke(null, new Object[0]);
        String[] strArr = {"ByPort", ""};
        for (int i = 0; i < 2; i++) {
            String str = strArr[i];
            try {
                Method method = cls.getMethod("addUniqueIdAssociation" + str, String.class, String.class);
                Method method2 = cls.getMethod("removeUniqueIdAssociation" + str, String.class);
                deviceDisplay = InputDevice.class.getMethod("getAssociatedDisplayId", new Class[0]);
                add = method;
                remove = method2;
                break;
            } catch (NoSuchMethodException unused3) {
            }
        }
        if (add != null) {
            Runtime.getRuntime().addShutdownHook(new Thread(new Runnable() { // from class: com.autogo.server.Touch.TouchDisplayBridge$$ExternalSyntheticLambda0
                @Override // java.lang.Runnable
                public final void run() {
                    TouchDisplayBridge.lambda$resolve$0();
                }
            }, "autogo-touch-release"));
        }
        return add != null;
    }

    static /* synthetic */ void lambda$resolve$0() {
        Iterator<String> it = PORTS.iterator();
        while (it.hasNext()) {
            binding(it.next(), "", false);
        }
    }

    public static synchronized boolean binding(String str, String str2, boolean z) {
        if (!resolve() || str == null || !str.startsWith("autogo_touch_")) {
            return false;
        }
        try {
            if (z) {
                add.invoke(input, str, str2);
                PORTS.add(str);
            } else {
                remove.invoke(input, str);
                PORTS.remove(str);
            }
            return true;
        } catch (ReflectiveOperationException | RuntimeException unused) {
            return false;
        }
    }

    public static int deviceDisplay(String str) {
        if (!resolve()) {
            return -1;
        }
        try {
            for (int i : InputDevice.getDeviceIds()) {
                InputDevice device = InputDevice.getDevice(i);
                if (device != null && str.equals(device.getName())) {
                    return ((Integer) deviceDisplay.invoke(device, new Object[0])).intValue();
                }
            }
        } catch (ReflectiveOperationException | RuntimeException unused) {
        }
        return -1;
    }
}
