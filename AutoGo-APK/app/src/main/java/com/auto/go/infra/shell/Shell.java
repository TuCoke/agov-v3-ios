package com.auto.go.infra.shell;

import com.song.privshell.PrivShellManager;

public class Shell {

    public static String exec(String cmd) {
        return exec(cmd, false);
    }

    public static String exec(String cmd, boolean filterInfo) {
        try {
            return filterInfo ? PrivShellManager.execErrorOnly(cmd) : PrivShellManager.exec(cmd);
        } catch (Exception ignored) {
        }
        return "";
    }
}
