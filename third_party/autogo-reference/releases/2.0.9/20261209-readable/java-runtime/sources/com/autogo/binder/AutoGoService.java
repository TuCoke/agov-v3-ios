package com.autogo.binder;

import android.os.IBinder;
import com.autogo.binder.IAutoGoService;
import com.genymobile.scrcpy.VirtualDisplayManager;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class AutoGoService extends IAutoGoService.Stub {
    @Override // com.autogo.binder.IAutoGoService
    public int vdisplayCreate(int i, int i2, int i3) {
        return VirtualDisplayManager.createVirtualDisplay(i, i2, i3);
    }

    @Override // com.autogo.binder.IAutoGoService
    public void vdisplayDestroy(int i) {
        VirtualDisplayManager.destroyVirtualDisplay(i);
    }

    @Override // com.autogo.binder.IAutoGoService
    public boolean startApp(String str, int i) {
        return VirtualDisplayManager.startApp(str, i);
    }

    @Override // com.autogo.binder.IAutoGoService
    public String Version() {
        return "3.0-vdisplay";
    }

    public static IBinder getService() {
        return new AutoGoService();
    }
}
