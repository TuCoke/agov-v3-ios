package dev.agov.binder;

import android.os.IBinder;
import android.os.Looper;
import android.os.Process;
import dev.agov.server.Utils.Utils;
import com.genymobile.scrcpy.VirtualDisplayManager;
import com.genymobile.scrcpy.Workarounds;
import java.io.File;

public class Main {
    public static void main(final String[] strArr) {
        if (Process.myUid() != 2000 || strArr.length != 2) {
            throw new IllegalArgumentException("Expected shell UID, service name and owned DEX path");
        }
        Runtime.getRuntime().addShutdownHook(new Thread(new Runnable() { // from class: dev.agov.binder.Main$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                VirtualDisplayManager.destroyAll();
            }
        }, "vdisplay-shutdown"));
        Thread thread = new Thread(new Runnable() { // from class: dev.agov.binder.Main$$ExternalSyntheticLambda1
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
        try {
            while (System.in.read() != -1) {
            }
        } catch (Throwable unused) {
        }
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
