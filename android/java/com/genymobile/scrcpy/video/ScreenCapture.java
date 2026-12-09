package com.genymobile.scrcpy.video;

import android.graphics.Rect;
import android.hardware.display.VirtualDisplay;
import android.os.Build;
import android.os.IBinder;
import android.view.Surface;
import com.genymobile.scrcpy.device.ConfigurationException;
import com.genymobile.scrcpy.device.DisplayInfo;
import com.genymobile.scrcpy.device.Orientation;
import com.genymobile.scrcpy.device.Size;
import com.genymobile.scrcpy.opengl.AffineOpenGLFilter;
import com.genymobile.scrcpy.opengl.OpenGLRunner;
import com.genymobile.scrcpy.util.AffineMatrix;
import com.genymobile.scrcpy.util.Ln;
import com.genymobile.scrcpy.video.DisplaySizeMonitor;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import com.genymobile.scrcpy.wrappers.SurfaceControl;
import java.io.IOException;
import java.lang.reflect.InvocationTargetException;

public class ScreenCapture extends SurfaceCapture {
    static final /* synthetic */ boolean $assertionsDisabled = false;
    private IBinder display;
    private final int displayId;
    private DisplayInfo displayInfo;
    private OpenGLRunner glRunner;
    private int maxSize;
    private AffineMatrix transform;
    private Size videoSize;
    private VirtualDisplay virtualDisplay;
    private final DisplaySizeMonitor displaySizeMonitor = new DisplaySizeMonitor();
    private Orientation.Lock captureOrientationLock = Orientation.Lock.Unlocked;
    private Orientation captureOrientation = Orientation.Orient0;
    private final float angle = 0.0f;
    private final Rect crop = new Rect();

    public ScreenCapture(int i, int i2) {
        this.displayId = i;
        this.maxSize = i2;
    }

    private static IBinder createDisplay() throws Exception {
        return SurfaceControl.createDisplay("scrcpy", Build.VERSION.SDK_INT < 30 || (Build.VERSION.SDK_INT == 30 && !"S".equals(Build.VERSION.CODENAME)));
    }

    private static void setDisplaySurface(IBinder iBinder, Surface surface, Rect rect, Rect rect2, int i) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        SurfaceControl.openTransaction();
        try {
            SurfaceControl.setDisplaySurface(iBinder, surface);
            SurfaceControl.setDisplayProjection(iBinder, 0, rect, rect2);
            SurfaceControl.setDisplayLayerStack(iBinder, i);
        } finally {
            SurfaceControl.closeTransaction();
        }
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public void init() {
        this.displaySizeMonitor.start(this.displayId, new DisplaySizeMonitor.Listener() {
            @Override // com.genymobile.scrcpy.video.DisplaySizeMonitor.Listener
            public final void onDisplaySizeChanged() {
                ScreenCapture.this.invalidate();
            }
        });
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public void prepare() throws ConfigurationException {
        DisplayInfo displayInfo;
        try {
            displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(this.displayId);
        } catch (Exception e) {
            throw new ConfigurationException("Could not get display info: " + e.getMessage());
        }
        this.displayInfo = displayInfo;
        if (displayInfo == null) {
            throw new ConfigurationException("Unknown display id: " + this.displayId);
        }
        if ((displayInfo.getFlags() & 1) == 0) {
            Ln.w("Display doesn't have FLAG_SUPPORTS_PROTECTED_BUFFERS flag, mirroring can be restricted");
        }
        Size size = this.displayInfo.getSize();
        this.displaySizeMonitor.setSessionDisplaySize(size);
        if (this.captureOrientationLock == Orientation.Lock.LockedInitial) {
            this.captureOrientationLock = Orientation.Lock.LockedValue;
            this.captureOrientation = Orientation.fromRotation(this.displayInfo.getRotation());
        }
        VideoFilter videoFilter = new VideoFilter(size);
        Rect rect = this.crop;
        if (rect != null && !rect.isEmpty()) {
            videoFilter.addCrop(this.crop, this.displayInfo.getRotation() % 2 != 0);
        }
        videoFilter.addOrientation(this.displayInfo.getRotation(), this.captureOrientationLock != Orientation.Lock.Unlocked, this.captureOrientation);
        videoFilter.addAngle(this.angle);
        this.transform = videoFilter.getInverseTransform();
        this.videoSize = videoFilter.getOutputSize().limit(this.maxSize).round8();
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public void start(Surface surface) throws IOException {
        Size size;
        IBinder iBinder = this.display;
        if (iBinder != null) {
            try {
                SurfaceControl.destroyDisplay(iBinder);
            } catch (Exception e) {
                Ln.w("destroyDisplay failed: " + e.getMessage());
            }
            this.display = null;
        }
        VirtualDisplay virtualDisplay = this.virtualDisplay;
        if (virtualDisplay != null) {
            virtualDisplay.release();
            this.virtualDisplay = null;
        }
        if (this.transform != null) {
            size = this.displayInfo.getSize();
            OpenGLRunner openGLRunner = new OpenGLRunner(new AffineOpenGLFilter(this.transform));
            this.glRunner = openGLRunner;
            try {
                surface = openGLRunner.start(size, this.videoSize, surface);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                throw new IOException("OpenGLRunner interrupted", e);
            }
        } else {
            size = this.videoSize;
        }
        try {
            this.virtualDisplay = ServiceManager.getDisplayManager().createVirtualDisplay("scrcpy", size.getWidth(), size.getHeight(), this.displayId, surface);
        } catch (Exception e) {
            try {
                this.display = createDisplay();
                Size size2 = this.displayInfo.getSize();
                setDisplaySurface(this.display, surface, size2.toRect(), size.toRect(), this.displayInfo.getLayerStack());
            } catch (Exception e2) {
                Ln.e("Could not create display using DisplayManager", e);
                Ln.e("Could not create display using SurfaceControl", e2);
                throw new AssertionError("Could not create display");
            }
        }
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public void stop() {
        OpenGLRunner openGLRunner = this.glRunner;
        if (openGLRunner != null) {
            try {
                openGLRunner.stopAndRelease();
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
            }
            this.glRunner = null;
        }
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public void release() {
        this.displaySizeMonitor.stopAndRelease();
        IBinder iBinder = this.display;
        if (iBinder != null) {
            try {
                SurfaceControl.destroyDisplay(iBinder);
            } catch (Exception e) {
                Ln.w("destroyDisplay failed: " + e.getMessage());
            }
            this.display = null;
        }
        VirtualDisplay virtualDisplay = this.virtualDisplay;
        if (virtualDisplay != null) {
            virtualDisplay.release();
            this.virtualDisplay = null;
        }
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public Size getSize() {
        return this.videoSize;
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public boolean setMaxSize(int i) {
        this.maxSize = i;
        return true;
    }

    @Override // com.genymobile.scrcpy.video.SurfaceCapture
    public void requestInvalidate() {
        invalidate();
    }
}
