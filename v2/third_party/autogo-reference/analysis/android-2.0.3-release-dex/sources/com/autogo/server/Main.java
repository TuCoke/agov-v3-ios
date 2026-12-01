package com.autogo.server;

import android.os.Looper;
import com.autogo.GoJni;
import com.autogo.server.Utils.Utils;
import com.genymobile.scrcpy.Workarounds;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class Main {
    public static void main(String[] strArr) {
        Utils.setupExceptionHandler();
        Utils.initMainLooper();
        Workarounds.apply();
        System.load(System.getenv("APPRUNPATH") + ".so");
        GoJni.GoMain();
        Looper.loop();
    }
}
