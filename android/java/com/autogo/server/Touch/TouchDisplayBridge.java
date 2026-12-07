package com.autogo.server.Touch;

import android.view.InputDevice;
import java.lang.reflect.Method;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

/** AutoGo 2.0.9 TouchDisplayBridge, recovered from its runtime classes.dex.
 * Display queries use the framework directly in our app_process bridge.
 * Unsupported hidden APIs and permission denials deliberately disable uinput.
 */
public final class TouchDisplayBridge {
    private static final Set<String> PORTS = ConcurrentHashMap.newKeySet();
    private static Method add, remove, deviceDisplay;
    private static Object input;
    private static boolean resolved;

    private TouchDisplayBridge() {}

    public static String info(int id) {
        if (id <= 0) return null;
        try {
            Class<?> dm = Class.forName("android.hardware.display.DisplayManagerGlobal");
            Object manager = dm.getMethod("getInstance").invoke(null);
            Object display = dm.getMethod("getDisplayInfo", int.class).invoke(manager, id);
            if (display == null) return null;
            Class<?> type = display.getClass();
            String uid = (String) type.getField("uniqueId").get(display);
            int w = type.getField("logicalWidth").getInt(display);
            int h = type.getField("logicalHeight").getInt(display);
            int rotation = type.getField("rotation").getInt(display);
            if (uid == null || uid.isEmpty() || w <= 0 || h <= 0 || rotation < 0 || rotation > 3) return null;
            return w + "," + h + "," + rotation + "\n" + uid;
        } catch (ReflectiveOperationException | LinkageError | RuntimeException unavailable) {
            return null;
        }
    }

    private static synchronized boolean resolve() {
        if (resolved) return add != null;
        resolved = true;
        try {
            Class<?> type;
            try { type = Class.forName("android.hardware.input.InputManagerGlobal"); }
            catch (ClassNotFoundException older) { type = Class.forName("android.hardware.input.InputManager"); }
            input = type.getMethod("getInstance").invoke(null);
            for (String suffix : new String[] {"ByPort", ""}) {
                try {
                    Method a = type.getMethod("addUniqueIdAssociation" + suffix, String.class, String.class);
                    Method r = type.getMethod("removeUniqueIdAssociation" + suffix, String.class);
                    deviceDisplay = InputDevice.class.getMethod("getAssociatedDisplayId");
                    add = a; remove = r;
                    break;
                } catch (NoSuchMethodException older) { /* Try the previous framework name. */ }
            }
            if (add != null) Runtime.getRuntime().addShutdownHook(new Thread(() -> {
                for (String port : PORTS) binding(port, "", false);
            }, "agov-touch-release"));
        } catch (ReflectiveOperationException | LinkageError | RuntimeException unavailable) {
            add = null;
        }
        return add != null;
    }

    public static synchronized boolean binding(String port, String uid, boolean attach) {
        if (port == null || !port.startsWith("autogo_touch_") || !resolve()) return false;
        try {
            if (attach) { add.invoke(input, port, uid); PORTS.add(port); }
            else { remove.invoke(input, port); PORTS.remove(port); }
            return true;
        } catch (ReflectiveOperationException | RuntimeException denied) { return false; }
    }

    public static int deviceDisplay(String name) {
        if (name == null || !resolve()) return -1;
        try {
            for (int id : InputDevice.getDeviceIds()) {
                InputDevice device = InputDevice.getDevice(id);
                if (device != null && name.equals(device.getName())) return ((Integer) deviceDisplay.invoke(device)).intValue();
            }
        } catch (ReflectiveOperationException | RuntimeException unavailable) { /* Not ready. */ }
        return -1;
    }
}
