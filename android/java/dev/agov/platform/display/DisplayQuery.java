package dev.agov.platform.display;

import java.lang.reflect.Method;

public final class DisplayQuery {
    // Query the system display service directly so existing displays are visible
    // even when a different session owns them. Never substitute display 0.
    public static int[] displayInfo(int id) throws ReflectiveOperationException {
        Class<?> managerClass = Class.forName("android.hardware.display.DisplayManagerGlobal");
        Object manager = managerClass.getMethod("getInstance").invoke(null);
        Method query = managerClass.getMethod("getDisplayInfo", int.class);
        Object info = query.invoke(manager, id);
        if (info == null) return null;
        Class<?> type = info.getClass();
        return new int[]{type.getField("logicalWidth").getInt(info),
                         type.getField("logicalHeight").getInt(info),
                         type.getField("logicalDensityDpi").getInt(info),
                         type.getField("rotation").getInt(info)};
    }
}
