package com.genymobile.scrcpy.wrappers;

import android.content.ClipData;
import android.content.ClipboardManager;
import com.genymobile.scrcpy.FakeContext;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public final class ClipboardManager {
    private final android.content.ClipboardManager manager;

    static ClipboardManager create() {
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
