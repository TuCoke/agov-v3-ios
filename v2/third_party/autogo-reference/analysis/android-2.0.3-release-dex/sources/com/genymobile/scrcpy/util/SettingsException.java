package com.genymobile.scrcpy.util;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class SettingsException extends Exception {
    private static String createMessage(String str, String str2, String str3, String str4) {
        return "Could not access settings: " + str + " " + str2 + " " + str3 + (str4 != null ? " " + str4 : "");
    }

    public SettingsException(String str, String str2, String str3, String str4, Throwable th) {
        super(createMessage(str, str2, str3, str4), th);
    }
}
