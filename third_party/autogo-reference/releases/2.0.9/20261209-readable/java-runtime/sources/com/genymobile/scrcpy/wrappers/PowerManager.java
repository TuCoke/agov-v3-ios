package com.genymobile.scrcpy.wrappers;

import android.os.Build;
import android.os.IInterface;
import com.genymobile.scrcpy.util.Ln;
import java.lang.reflect.Method;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class PowerManager {
    private Method isScreenOnMethod;
    private final IInterface manager;

    static PowerManager create() {
        return new PowerManager(ServiceManager.getService("power", "android.os.IPowerManager"));
    }

    private PowerManager(IInterface iInterface) {
        this.manager = iInterface;
    }

    private Method getIsScreenOnMethod() throws NoSuchMethodException {
        if (this.isScreenOnMethod == null) {
            if (Build.VERSION.SDK_INT >= 34) {
                this.isScreenOnMethod = this.manager.getClass().getMethod("isDisplayInteractive", Integer.TYPE);
            } else {
                this.isScreenOnMethod = this.manager.getClass().getMethod("isInteractive", new Class[0]);
            }
        }
        return this.isScreenOnMethod;
    }

    public boolean isScreenOn(int i) {
        try {
            Method isScreenOnMethod = getIsScreenOnMethod();
            if (Build.VERSION.SDK_INT >= 34) {
                return ((Boolean) isScreenOnMethod.invoke(this.manager, Integer.valueOf(i))).booleanValue();
            }
            return ((Boolean) isScreenOnMethod.invoke(this.manager, new Object[0])).booleanValue();
        } catch (ReflectiveOperationException e) {
            Ln.e("Could not invoke method", e);
            return false;
        }
    }
}
