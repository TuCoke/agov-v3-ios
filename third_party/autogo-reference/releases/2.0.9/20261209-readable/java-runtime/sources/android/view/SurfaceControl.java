package android.view;

import android.graphics.Bitmap;
import android.graphics.ColorSpace;
import android.graphics.GraphicBuffer;
import android.graphics.Rect;
import android.os.IBinder;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class SurfaceControl {

    public static class ScreenshotHardwareBuffer {
        public Bitmap asBitmap() {
            return null;
        }
    }

    public static ScreenshotHardwareBuffer captureDisplay(DisplayCaptureArgs displayCaptureArgs) {
        return null;
    }

    public static void closeTransaction() {
    }

    public static IBinder createDisplay(String str, boolean z) {
        return null;
    }

    public static void destroyDisplay(IBinder iBinder) {
    }

    public static IBinder getBuiltInDisplay(int i) {
        return null;
    }

    public static IBinder getInternalDisplayToken() {
        return null;
    }

    public static native Bitmap nativeScreenshot(IBinder iBinder, Rect rect, int i, int i2, int i3, int i4, boolean z, boolean z2, int i5);

    public static void openTransaction() {
    }

    public static Bitmap screenshot(int i, int i2) {
        return null;
    }

    public static Bitmap screenshot(Rect rect, int i, int i2, int i3) {
        return null;
    }

    public static void screenshot(IBinder iBinder, Surface surface) {
    }

    public static ScreenshotGraphicBuffer screenshotToBufferWithSecureLayersUnsafe(IBinder iBinder, Rect rect, int i, int i2, boolean z, int i3) {
        return null;
    }

    public static void setDisplayLayerStack(IBinder iBinder, int i) {
    }

    public static void setDisplayPowerMode(IBinder iBinder, int i) {
    }

    public static void setDisplayProjection(IBinder iBinder, int i, Rect rect, Rect rect2) {
    }

    public static void setDisplaySurface(IBinder iBinder, Surface surface) {
    }

    public static class ScreenshotGraphicBuffer {
        private final ColorSpace mColorSpace;
        private final boolean mContainsSecureLayers;
        private final GraphicBuffer mGraphicBuffer;

        public ScreenshotGraphicBuffer(GraphicBuffer graphicBuffer, ColorSpace colorSpace, boolean z) {
            this.mGraphicBuffer = graphicBuffer;
            this.mColorSpace = colorSpace;
            this.mContainsSecureLayers = z;
        }

        private static ScreenshotGraphicBuffer createFromNative(int i, int i2, int i3, int i4, long j, int i5, boolean z) {
            return new ScreenshotGraphicBuffer(GraphicBuffer.createFromExisting(i, i2, i3, i4, j), ColorSpace.get(ColorSpace.Named.values()[i5]), z);
        }

        public ColorSpace getColorSpace() {
            return this.mColorSpace;
        }

        public GraphicBuffer getGraphicBuffer() {
            return this.mGraphicBuffer;
        }

        public boolean containsSecureLayers() {
            return this.mContainsSecureLayers;
        }
    }

    private static abstract class CaptureArgs {

        static abstract class Builder<T extends Builder<T>> {
            public Builder setAllowProtected(boolean z) {
                return null;
            }

            public Builder setCaptureSecureLayers(boolean z) {
                return null;
            }

            Builder() {
            }
        }

        private CaptureArgs() {
        }
    }

    public static class DisplayCaptureArgs extends CaptureArgs {

        public static class Builder extends CaptureArgs.Builder<Builder> {
            public DisplayCaptureArgs build() {
                return null;
            }

            public Builder setSize(int i, int i2) {
                return null;
            }

            public Builder setUseIdentityTransform(boolean z) {
                return null;
            }

            @Override // android.view.SurfaceControl.CaptureArgs.Builder
            public /* bridge */ /* synthetic */ CaptureArgs.Builder setAllowProtected(boolean z) {
                return super.setAllowProtected(z);
            }

            @Override // android.view.SurfaceControl.CaptureArgs.Builder
            public /* bridge */ /* synthetic */ CaptureArgs.Builder setCaptureSecureLayers(boolean z) {
                return super.setCaptureSecureLayers(z);
            }

            public Builder(IBinder iBinder) {
            }
        }

        public DisplayCaptureArgs() {
            super();
        }
    }
}
