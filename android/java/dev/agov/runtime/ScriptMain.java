package dev.agov.runtime;

import android.os.Looper;


public final class ScriptMain {
    private static native void runScript();

    public static void main(String[] args) {
        if (args.length != 1) throw new IllegalArgumentException("expected script library path");
        Looper.prepareMainLooper();
        com.autogov.utils.Utils.prepareScriptRuntime();
        System.load(args[0]);

        Thread script = new Thread(() -> {
            runScript();
            System.exit(0);
        }, "agov-script");
        script.start();
        Looper.loop();
    }
}
