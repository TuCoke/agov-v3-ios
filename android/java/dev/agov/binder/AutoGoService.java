package dev.agov.binder;

import android.os.IBinder;
import dev.agov.binder.IAutoGoService;
import com.genymobile.scrcpy.VirtualDisplayManager;

public class AutoGoService extends IAutoGoService.Stub {
    @Override // dev.agov.binder.IAutoGoService
    public int vdisplayCreate(int i, int i2, int i3) {
        return VirtualDisplayManager.createVirtualDisplay(i, i2, i3);
    }

    @Override // dev.agov.binder.IAutoGoService
    public void vdisplayDestroy(int i) {
        VirtualDisplayManager.destroyVirtualDisplay(i);
    }

    @Override // dev.agov.binder.IAutoGoService
    public boolean startApp(String str, int i) {
        return VirtualDisplayManager.startApp(str, i);
    }

    @Override // dev.agov.binder.IAutoGoService
    public String Version() {
        return "3.0-vdisplay";
    }

    public static IBinder getService() {
        return new AutoGoService();
    }
}
