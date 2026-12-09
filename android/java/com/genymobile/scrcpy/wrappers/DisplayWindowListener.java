package com.genymobile.scrcpy.wrappers;

import android.content.res.Configuration;
import android.graphics.Rect;
import android.view.IDisplayWindowListener;
import java.util.List;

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
