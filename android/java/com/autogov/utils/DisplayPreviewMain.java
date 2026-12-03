package com.autogov.utils;

import android.content.Context;
import android.hardware.display.DisplayManager;
import android.os.Build;
import android.os.Looper;
import android.view.Display;
import android.view.WindowManager;
import com.autogo.server.vdisplay.DisplayPreview;

public final class DisplayPreviewMain {
    public static void main(String[] args) throws Exception {
        Looper.prepareMainLooper();
        Context shell = Utils.ctx();
        Class.forName("com.genymobile.scrcpy.Workarounds").getMethod("apply").invoke(null);
        Context pkg = shell.createPackageContext("com.android.shell", 0);
        DisplayManager manager = (DisplayManager) pkg.getSystemService(Context.DISPLAY_SERVICE);
        Context ctx = pkg.createDisplayContext(manager.getDisplay(Display.DEFAULT_DISPLAY));
        if (Build.VERSION.SDK_INT >= 30) ctx = ctx.createWindowContext(WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY, null);
        new DisplayPreview(ctx, Integer.parseInt(args[0])).start();
        Looper.loop();
    }
}
