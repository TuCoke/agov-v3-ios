package com.genymobile.scrcpy.video;

import android.view.Surface;
import com.genymobile.scrcpy.device.ConfigurationException;
import com.genymobile.scrcpy.device.Size;
import java.io.IOException;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public abstract class SurfaceCapture {
    private CaptureListener listener;

    public interface CaptureListener {
        void onInvalidated();
    }

    public abstract Size getSize();

    protected abstract void init() throws IOException, ConfigurationException;

    public boolean isClosed() {
        return false;
    }

    public void prepare() throws IOException, ConfigurationException {
    }

    public abstract void release();

    public abstract void requestInvalidate();

    public abstract boolean setMaxSize(int i);

    public abstract void start(Surface surface) throws IOException;

    public void stop() {
    }

    protected void invalidate() {
        this.listener.onInvalidated();
    }

    public final void init(CaptureListener captureListener) throws IOException, ConfigurationException {
        this.listener = captureListener;
        init();
    }
}
