package com.auto.go.scriptui;

import android.content.Context;
import android.content.Intent;
import android.os.Handler;
import android.os.Looper;
import android.view.ViewGroup;

/**
 * 提供给 JS 调用的极薄脚本 UI 控制器。
 * 负责打开/关闭空页面，并暴露当前 Activity/root 给脚本层。
 */
public final class ScriptUiController {

    private static final long DEFAULT_READY_TIMEOUT_MS = 5000L;

    private final Context appContext;
    private final Handler mainHandler = new Handler(Looper.getMainLooper());

    public ScriptUiController(Context context) {
        this.appContext = context.getApplicationContext();
    }

    public boolean open() {
        return openAndWait(DEFAULT_READY_TIMEOUT_MS);
    }

    public boolean openAndWait(long timeoutMs) {
        if (isReady()) {
            launchActivity();
            return true;
        }

        if (Looper.myLooper() == Looper.getMainLooper()) {
            launchActivity();
            // 主线程上无法同步阻塞等待 Activity 就绪，否则会卡住生命周期回调。
            return isReady();
        }

        launchActivity();
        return awaitReady(timeoutMs);
    }

    public boolean awaitReady(long timeoutMs) {
        long waitMillis = timeoutMs > 0 ? timeoutMs : DEFAULT_READY_TIMEOUT_MS;
        return ScriptUiRegistry.awaitReady(waitMillis);
    }

    public boolean isReady() {
        return ScriptUiRegistry.isReady();
    }

    public ScriptUiActivity getActivity() {
        return ScriptUiRegistry.getActivity();
    }

    public Context getContext() {
        return ScriptUiRegistry.getActivity();
    }

    public ViewGroup getRoot() {
        return ScriptUiRegistry.getRoot();
    }

    public void runOnUiThread(Runnable runnable) {
        ScriptUiActivity activity = ScriptUiRegistry.getActivity();
        if (activity == null || runnable == null) {
            return;
        }
        activity.runOnUiThread(runnable);
    }

    public void clear() {
        ScriptUiActivity activity = ScriptUiRegistry.getActivity();
        ViewGroup root = ScriptUiRegistry.getRoot();
        if (activity == null || root == null) {
            return;
        }
        activity.runOnUiThread(root::removeAllViews);
    }

    public void close() {
        ScriptUiRegistry.finishCurrentActivity();
    }

    private void launchActivity() {
        Runnable action = () -> {
            Intent intent = new Intent(appContext, ScriptUiActivity.class);
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK
                    | Intent.FLAG_ACTIVITY_SINGLE_TOP
                    | Intent.FLAG_ACTIVITY_CLEAR_TOP);
            appContext.startActivity(intent);
        };

        if (Looper.myLooper() == Looper.getMainLooper()) {
            action.run();
        } else {
            mainHandler.post(action);
        }
    }
}
