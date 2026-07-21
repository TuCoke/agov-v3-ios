package com.auto.go.common;

/**
 * 进程内共享的轻量运行时状态。
 */
public final class AppRuntimeState {

    private static volatile boolean bootStart;

    private AppRuntimeState() {
    }

    public static boolean isBootStart() {
        return bootStart;
    }

    public static void setBootStart(boolean value) {
        bootStart = value;
    }
}
