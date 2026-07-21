package com.auto.go;

import android.inputmethodservice.InputMethodService;
import android.util.Log;
import android.view.View;
import android.view.inputmethod.InputConnection;

/**
 * 一个极薄的输入法宿主，不提供真实键盘 UI。
 * 后续脚本只需要拿到当前激活的输入连接，对编辑框做自动输入即可。
 */
public class IME extends InputMethodService {
    private static final String TAG = "AutoGoIME";

    private static volatile IME activeInstance;

    public static IME getActiveInstance() {
        return activeInstance;
    }

    @Override
    public void onCreate() {
        super.onCreate();
        activeInstance = this;
    }

    @Override
    public void onDestroy() {
        if (activeInstance == this) {
            activeInstance = null;
        }
        super.onDestroy();
    }

    @Override
    public View onCreateInputView() {
        // 不显示任何键盘 UI，只保留输入法服务能力。
        return null;
    }

    @Override
    public View onCreateCandidatesView() {
        return null;
    }

    @Override
    public boolean onEvaluateFullscreenMode() {
        return false;
    }

    @Override
    public boolean onShowInputRequested(int flags, boolean configChange) {
        // 允许系统激活这个 IME，但不主动弹出全屏/候选栏 UI。
        return true;
    }

    public boolean commitText(String text) {
        InputConnection inputConnection = getCurrentInputConnection();
        if (inputConnection == null) {
            Log.w(TAG, "commitText ignored: no active InputConnection");
            return false;
        }
        return inputConnection.commitText(text == null ? "" : text, 1);
    }

    public boolean setComposingText(String text) {
        InputConnection inputConnection = getCurrentInputConnection();
        if (inputConnection == null) {
            Log.w(TAG, "setComposingText ignored: no active InputConnection");
            return false;
        }
        return inputConnection.setComposingText(text == null ? "" : text, 1);
    }

    public boolean finishComposingText() {
        InputConnection inputConnection = getCurrentInputConnection();
        if (inputConnection == null) {
            Log.w(TAG, "finishComposingText ignored: no active InputConnection");
            return false;
        }
        return inputConnection.finishComposingText();
    }

    public boolean deleteSurroundingText(int beforeLength, int afterLength) {
        InputConnection inputConnection = getCurrentInputConnection();
        if (inputConnection == null) {
            Log.w(TAG, "deleteSurroundingText ignored: no active InputConnection");
            return false;
        }
        return inputConnection.deleteSurroundingText(
                Math.max(beforeLength, 0),
                Math.max(afterLength, 0)
        );
    }

    public boolean sendEnter() {
        InputConnection inputConnection = getCurrentInputConnection();
        if (inputConnection == null) {
            Log.w(TAG, "sendEnter ignored: no active InputConnection");
            return false;
        }
        return inputConnection.commitText("\n", 1);
    }

    public void hideIme() {
        requestHideSelf(0);
    }
}
