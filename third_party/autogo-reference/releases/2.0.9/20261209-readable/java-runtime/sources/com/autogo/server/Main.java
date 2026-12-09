package com.autogo.server;

import android.os.Looper;
import com.autogo.GoJni;
import com.autogo.server.Utils.Utils;
import com.genymobile.scrcpy.Workarounds;
import java.lang.reflect.InvocationTargetException;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class Main {
    public static void main(String[] strArr) throws IllegalAccessException, ClassNotFoundException, IllegalArgumentException, InvocationTargetException {
        Utils.setupExceptionHandler();
        Utils.initMainLooper();
        Workarounds.apply();
        Runtime.getRuntime().addShutdownHook(new Thread(new Runnable() { // from class: com.autogo.server.Main$$ExternalSyntheticLambda0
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
