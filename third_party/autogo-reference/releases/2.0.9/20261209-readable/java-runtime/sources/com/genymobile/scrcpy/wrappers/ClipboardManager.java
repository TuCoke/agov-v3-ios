package com.genymobile.scrcpy.wrappers;

import android.content.ClipData;
import android.content.ClipboardManager;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import com.genymobile.scrcpy.FakeContext;
import java.util.concurrent.Callable;
import java.util.concurrent.FutureTask;
import java.util.concurrent.TimeUnit;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class ClipboardManager {
    private static HandlerThread clipboardThread;
    private final android.content.ClipboardManager manager;

    static synchronized ClipboardManager create() {
        if (Looper.myLooper() == null) {
            if (clipboardThread == null) {
                HandlerThread handlerThread = new HandlerThread("autogo-clipboard");
                clipboardThread = handlerThread;
                handlerThread.start();
            }
            FutureTask futureTask = new FutureTask(new Callable() { // from class: com.genymobile.scrcpy.wrappers.ClipboardManager$$ExternalSyntheticLambda0
                @Override // java.util.concurrent.Callable
                public final Object call() {
                    return ClipboardManager.createOnLooper();
                }
            });
            if (!new Handler(clipboardThread.getLooper()).post(futureTask)) {
                throw new IllegalStateException("Clipboard initialization worker stopped");
            }
            try {
                return (ClipboardManager) futureTask.get(5L, TimeUnit.SECONDS);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                throw new IllegalStateException("Clipboard initialization interrupted", e);
            } catch (Exception e2) {
                throw new IllegalStateException("Clipboard initialization failed", e2);
            }
        }
        return createOnLooper();
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static ClipboardManager createOnLooper() {
        android.content.ClipboardManager clipboardManager = (android.content.ClipboardManager) FakeContext.get().getSystemService("clipboard");
        if (clipboardManager == null) {
            return null;
        }
        return new ClipboardManager(clipboardManager);
    }

    private ClipboardManager(android.content.ClipboardManager clipboardManager) {
        this.manager = clipboardManager;
    }

    public CharSequence getText() {
        ClipData primaryClip = this.manager.getPrimaryClip();
        if (primaryClip == null || primaryClip.getItemCount() == 0) {
            return null;
        }
        return primaryClip.getItemAt(0).getText();
    }

    public boolean setText(CharSequence charSequence) {
        this.manager.setPrimaryClip(ClipData.newPlainText(null, charSequence));
        return true;
    }

    public void addPrimaryClipChangedListener(ClipboardManager.OnPrimaryClipChangedListener onPrimaryClipChangedListener) {
        this.manager.addPrimaryClipChangedListener(onPrimaryClipChangedListener);
    }
}
