package com.genymobile.scrcpy.wrappers;

import android.content.res.Configuration;
import android.graphics.Rect;
import android.view.IDisplayWindowListener;
import java.util.List;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class DisplayWindowListener extends IDisplayWindowListener.Stub {
    @Override // android.view.IDisplayWindowListener
    public void onDisplayAdded(int i) {
    }

    public void onDisplayConfigurationChanged(int i, Configuration configuration) {
    }

    @Override // android.view.IDisplayWindowListener
    public void onDisplayRemoved(int i) {
    }

    @Override // android.view.IDisplayWindowListener
    public void onFixedRotationFinished(int i) {
    }

    @Override // android.view.IDisplayWindowListener
    public void onFixedRotationStarted(int i, int i2) {
    }

    @Override // android.view.IDisplayWindowListener
    public void onKeepClearAreasChanged(int i, List<Rect> list, List<Rect> list2) {
    }
}
