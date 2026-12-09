package com.genymobile.scrcpy.util;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class SettingsException extends Exception {
    private static String createMessage(String str, String str2, String str3, String str4) {
        return "Could not access settings: " + str + " " + str2 + " " + str3 + (str4 != null ? " " + str4 : "");
    }

    public SettingsException(String str, String str2, String str3, String str4, Throwable th) {
        super(createMessage(str, str2, str3, str4), th);
    }
}
