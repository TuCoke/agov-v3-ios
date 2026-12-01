package com.autogo.binder;

import android.os.IBinder;
import android.os.Looper;
import com.autogo.server.Utils.Utils;
import com.genymobile.scrcpy.Workarounds;
import java.lang.reflect.InvocationTargetException;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class Main {
    public static void main(String[] strArr) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        Utils.initMainLooper();
        Workarounds.apply();
        addService(strArr[0], AutoGoService.getService());
        Looper.loop();
    }

    private static boolean addService(String str, IBinder iBinder) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        try {
            Class.forName("android.os.ServiceManager").getMethod("addService", String.class, IBinder.class).invoke(null, str, iBinder);
            return true;
        } catch (Exception e) {
            e.printStackTrace();
            return false;
        }
    }
}
