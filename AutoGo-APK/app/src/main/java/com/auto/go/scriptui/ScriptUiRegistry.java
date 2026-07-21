package com.auto.go.scriptui;

import android.view.ViewGroup;

import java.lang.ref.WeakReference;

/**
 * 保存当前脚本 UI 宿主 Activity 和根容器的弱引用，供 JS 执行时查询。
 */
public final class ScriptUiRegistry {

    private static final Object LOCK = new Object();

    private static WeakReference<ScriptUiActivity> activityRef = new WeakReference<>(null);
    private static WeakReference<ViewGroup> rootRef = new WeakReference<>(null);

    private ScriptUiRegistry() {
    }

    static void attach(ScriptUiActivity activity, ViewGroup root) {
        synchronized (LOCK) {
            activityRef = new WeakReference<>(activity);
            rootRef = new WeakReference<>(root);
            LOCK.notifyAll();
        }
    }

    static void detach(ScriptUiActivity activity) {
        synchronized (LOCK) {
            ScriptUiActivity current = activityRef.get();
            if (current == activity) {
                activityRef = new WeakReference<>(null);
                rootRef = new WeakReference<>(null);
            }
            LOCK.notifyAll();
        }
    }

    public static ScriptUiActivity getActivity() {
        synchronized (LOCK) {
            return activityRef.get();
        }
    }

    public static ViewGroup getRoot() {
        synchronized (LOCK) {
            return rootRef.get();
        }
    }

    public static boolean isReady() {
        synchronized (LOCK) {
            return isReadyLocked();
        }
    }

    public static boolean awaitReady(long timeoutMs) {
        synchronized (LOCK) {
            if (isReadyLocked()) {
                return true;
            }

            long deadline = timeoutMs > 0 ? System.currentTimeMillis() + timeoutMs : 0L;
            while (!isReadyLocked()) {
                long waitMillis = 0L;
                if (timeoutMs > 0) {
                    waitMillis = deadline - System.currentTimeMillis();
                    if (waitMillis <= 0L) {
                        break;
                    }
                }
                try {
                    LOCK.wait(waitMillis > 0L ? waitMillis : 0L);
                } catch (InterruptedException e) {
                    Thread.currentThread().interrupt();
                    break;
                }
            }
            return isReadyLocked();
        }
    }

    public static void finishCurrentActivity() {
        ScriptUiActivity activity = getActivity();
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(activity::finish);
    }

    private static boolean isReadyLocked() {
        return activityRef.get() != null && rootRef.get() != null;
    }
}
