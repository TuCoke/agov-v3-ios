package com.autogo.binder;

import android.os.IBinder;
import android.os.Looper;
import android.os.Process;
import com.autogo.server.Utils.Utils;
import com.genymobile.scrcpy.VirtualDisplayManager;
import com.genymobile.scrcpy.Workarounds;
import java.io.File;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class Main {
    public static void main(final String[] strArr) {
        if (Process.myUid() != 2000 || strArr.length != 2) {
            throw new IllegalArgumentException("Expected shell UID, service name and owned DEX path");
        }
        Runtime.getRuntime().addShutdownHook(new Thread(new Runnable() { // from class: com.autogo.binder.Main$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                VirtualDisplayManager.destroyAll();
            }
        }, "vdisplay-shutdown"));
        Thread thread = new Thread(new Runnable() { // from class: com.autogo.binder.Main$$ExternalSyntheticLambda1
            @Override // java.lang.Runnable
            public final void run() {
                Main.lambda$main$0(strArr);
            }
        }, "virtual-display-owner");
        thread.setDaemon(true);
        thread.start();
        try {
            Utils.initMainLooper();
            Workarounds.apply();
            Class.forName("android.os.ServiceManager").getMethod("addService", String.class, IBinder.class).invoke(null, strArr[0], AutoGoService.getService());
            Looper.loop();
        } catch (Throwable th) {
            th.printStackTrace();
            VirtualDisplayManager.destroyAll();
            cleanupDex(strArr[1]);
            System.exit(1);
        }
    }

    static /* synthetic */ void lambda$main$0(String[] strArr) {
        do {
        } while (System.in.read() != -1);
        VirtualDisplayManager.destroyAll();
        cleanupDex(strArr[1]);
        System.exit(0);
    }

    private static void cleanupDex(String str) {
        File file = new File(str);
        file.delete();
        File parentFile = file.getParentFile();
        if (parentFile != null) {
            parentFile.delete();
        }
    }
}
