package dev.agov.server;

import android.os.Looper;
import dev.agov.GoJni;
import dev.agov.server.Utils.Utils;
import com.genymobile.scrcpy.Workarounds;
import java.lang.reflect.InvocationTargetException;

public class Main {
    public static void main(String[] strArr) throws IllegalAccessException, ClassNotFoundException, IllegalArgumentException, InvocationTargetException {
        Utils.setupExceptionHandler();
        Utils.initMainLooper();
        Workarounds.apply();
        Runtime.getRuntime().addShutdownHook(new Thread(new Runnable() { // from class: dev.agov.server.Main$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                Utils.vdisplayDestroyAll();
            }
        }, "vdisplay-shutdown"));
        System.load(System.getenv("APPRUNPATH") + ".so");
        GoJni.GoMain();
        Looper.loop();
    }
}
