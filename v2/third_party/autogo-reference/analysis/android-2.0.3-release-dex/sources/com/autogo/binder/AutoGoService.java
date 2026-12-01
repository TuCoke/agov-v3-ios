package com.autogo.binder;

import android.os.Handler;
import android.os.IBinder;
import com.autogo.binder.IAutoGoService;
import com.autogo.server.Utils.OverlayUI;
import com.genymobile.scrcpy.VirtualDisplayManager;
import com.genymobile.scrcpy.device.Device;
import com.genymobile.scrcpy.wrappers.ServiceManager;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class AutoGoService extends IAutoGoService.Stub {
    private static Handler mainHandler;

    @Override // com.autogo.binder.IAutoGoService
    public void showToast(String str, int i, int i2, int i3) {
        OverlayUI.showToast(str, i, i2, i3);
    }

    @Override // com.autogo.binder.IAutoGoService
    public String getClipboardText() {
        try {
            return ServiceManager.getClipboardManager().getText().toString();
        } catch (Throwable th) {
            th.printStackTrace();
            return "";
        }
    }

    @Override // com.autogo.binder.IAutoGoService
    public boolean setClipboardText(String str) {
        try {
            ServiceManager.getClipboardManager().setText(str);
            return getClipboardText().equals(str);
        } catch (Throwable th) {
            th.printStackTrace();
            return false;
        }
    }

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
        return Device.startApp(str, i, false);
    }

    @Override // com.autogo.binder.IAutoGoService
    public String Version() {
        return "1.0";
    }

    public static IBinder getService() {
        return new AutoGoService();
    }
}
