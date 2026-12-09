package com.autogo.server.ScreenShot;

import android.graphics.Bitmap;
import android.graphics.Matrix;
import android.graphics.Rect;
import android.hardware.display.VirtualDisplay;
import android.media.ImageReader;
import android.os.Build;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.IBinder;
import android.view.Surface;
import android.view.SurfaceControl;
import com.autogo.GoJni;
import com.autogo.server.Utils.Utils;
import com.autogo.server.window.LegacyOwnedSurfaces;
import com.autogo.server.window.WindowCapturePolicy;
import com.genymobile.scrcpy.device.DisplayInfo;
import com.genymobile.scrcpy.wrappers.DisplayManager;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.lang.reflect.InvocationTargetException;
import java.util.concurrent.CountDownLatch;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class ScreenShot {
    public static final String DISPLAY_NAME = "AutoGoScreenCapture";
    private static final boolean ENABLE_AUTO_REBUILD;
    private static volatile boolean captureRestartRequested;
    private static IBinder display;
    private static Handler handler;
    private static ImageReader imageReader;
    private static Handler mainHandler;
    private static VirtualDisplay virtualDisplay;
    private static final DisplayManager dm = ServiceManager.getDisplayManager();
    private static final Object lock = new Object();
    private static int lastWidth = 0;
    private static int lastHeight = 0;
    private static long lastImageTime = 0;

    static {
        ENABLE_AUTO_REBUILD = Build.MODEL.contains("SM-F926") || Build.MODEL.contains("SM-F916");
    }

    public static void init() throws IllegalAccessException, InterruptedException, IllegalArgumentException, InvocationTargetException {
        int i;
        int width;
        int height;
        if (Build.VERSION.SDK_INT >= 28 || Build.SUPPORTED_ABIS[0].equals("arm64-v8a")) {
            mainHandler = Utils.getMainHandler();
            HandlerThread handlerThread = new HandlerThread("ImageReaderThread");
            handlerThread.start();
            handler = new Handler(handlerThread.getLooper());
            while (true) {
                DisplayInfo displayInfo = dm.getDisplayInfo(0);
                int width2 = displayInfo.getSize().getWidth();
                int height2 = displayInfo.getSize().getHeight();
                if (captureRestartRequested || width2 != lastWidth || height2 != lastHeight) {
                    synchronized (lock) {
                        captureRestartRequested = false;
                        lastWidth = width2;
                        lastHeight = height2;
                        recreateVirtualDisplay(width2, height2);
                    }
                }
                if (ENABLE_AUTO_REBUILD && lastImageTime > 0 && System.currentTimeMillis() - lastImageTime > 5000) {
                    synchronized (lock) {
                        int i2 = lastWidth;
                        if (i2 > 0 && (i = lastHeight) > 0) {
                            recreateVirtualDisplay(i2, i);
                            lastImageTime = System.currentTimeMillis();
                        }
                    }
                }
                sleep(200L);
            }
        } else {
            while (true) {
                DisplayInfo displayInfo2 = dm.getDisplayInfo(0);
                int rotation = displayInfo2.getRotation();
                if (rotation != 0) {
                    width = displayInfo2.getSize().getHeight();
                    height = displayInfo2.getSize().getWidth();
                } else {
                    width = displayInfo2.getSize().getWidth();
                    height = displayInfo2.getSize().getHeight();
                }
                Bitmap bitmapCaptureLegacyBitmap = captureLegacyBitmap(width, height);
                if (bitmapCaptureLegacyBitmap != null) {
                    if (rotation != 0) {
                        bitmapCaptureLegacyBitmap = bitmapRotate(bitmapCaptureLegacyBitmap, 360 - (rotation * 90));
                    }
                    GoJni.ProcessBitmap(0, bitmapCaptureLegacyBitmap);
                }
                sleep(30L);
            }
        }
    }

    public static void processImage(ImageReader imageReader2, int i) {
        lastImageTime = System.currentTimeMillis();
        if (i == 0) {
            synchronized (lock) {
                if (imageReader2 == imageReader) {
                    GoJni.ProcessImageReader(i, imageReader2);
                }
            }
            return;
        }
        try {
            GoJni.ProcessImageReader(i, imageReader2);
        } catch (Throwable unused) {
        }
    }

    public static void restartCapture() {
        captureRestartRequested = true;
    }

    private static void recreateVirtualDisplay(final int i, final int i2) throws InterruptedException {
        if (imageReader != null) {
            GoJni.ReleaseCaptureFrame(0);
            imageReader.close();
        }
        VirtualDisplay virtualDisplay2 = virtualDisplay;
        if (virtualDisplay2 != null) {
            virtualDisplay2.release();
            virtualDisplay = null;
        }
        IBinder iBinder = display;
        if (iBinder != null) {
            SurfaceControl.destroyDisplay(iBinder);
            display = null;
        }
        final RuntimeException[] runtimeExceptionArr = new RuntimeException[1];
        final CountDownLatch countDownLatch = new CountDownLatch(1);
        mainHandler.post(new Runnable() { // from class: com.autogo.server.ScreenShot.ScreenShot$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                ScreenShot.lambda$recreateVirtualDisplay$1(i, i2, runtimeExceptionArr, countDownLatch);
            }
        });
        try {
            countDownLatch.await();
        } catch (InterruptedException e) {
            if (Build.VERSION.SDK_INT >= 34) {
                Thread.currentThread().interrupt();
                throw new IllegalStateException("Interrupted waiting for capture display creation", e);
            }
        }
        RuntimeException runtimeException = runtimeExceptionArr[0];
        if (runtimeException != null) {
            throw runtimeException;
        }
    }

    static /* synthetic */ void lambda$recreateVirtualDisplay$1(int i, int i2, RuntimeException[] runtimeExceptionArr, CountDownLatch countDownLatch) {
        VirtualDisplay virtualDisplay2;
        try {
            ImageReader imageReaderNewInstance = ImageReader.newInstance(i, i2, 1, 3);
            imageReader = imageReaderNewInstance;
            imageReaderNewInstance.setOnImageAvailableListener(new ImageReader.OnImageAvailableListener() { // from class: com.autogo.server.ScreenShot.ScreenShot$$ExternalSyntheticLambda1
                @Override // android.media.ImageReader.OnImageAvailableListener
                public final void onImageAvailable(ImageReader imageReader2) {
                    ScreenShot.processImage(imageReader2, 0);
                }
            }, handler);
            if (Build.VERSION.SDK_INT >= 34) {
                try {
                    virtualDisplay2 = (VirtualDisplay) Class.forName("android.hardware.display.DisplayManager").getMethod("createVirtualDisplay", String.class, Integer.TYPE, Integer.TYPE, Integer.TYPE, Surface.class).invoke(null, DISPLAY_NAME, Integer.valueOf(i), Integer.valueOf(i2), 0, imageReader.getSurface());
                    virtualDisplay = virtualDisplay2;
                } catch (Exception e) {
                    imageReader.close();
                    imageReader = null;
                    runtimeExceptionArr[0] = new IllegalStateException("Could not create the isolated Android14+ capture display", e);
                }
                if (virtualDisplay2 != null) {
                    return;
                } else {
                    throw new IllegalStateException("DisplayManager returned no capture display");
                }
            }
            try {
                try {
                    IBinder iBinderCreateDisplay = SurfaceControl.createDisplay(DISPLAY_NAME, false);
                    display = iBinderCreateDisplay;
                    setDisplaySurface(iBinderCreateDisplay, imageReader.getSurface(), new Rect(0, 0, i, i2), new Rect(0, 0, i, i2), 0);
                } catch (Throwable unused) {
                }
            } catch (Throwable unused2) {
                virtualDisplay = (VirtualDisplay) Class.forName("android.hardware.display.DisplayManager").getMethod("createVirtualDisplay", String.class, Integer.TYPE, Integer.TYPE, Integer.TYPE, Surface.class).invoke(null, DISPLAY_NAME, Integer.valueOf(i), Integer.valueOf(i2), 0, imageReader.getSurface());
            }
        } finally {
            countDownLatch.countDown();
        }
    }

    private static void setDisplaySurface(IBinder iBinder, Surface surface, Rect rect, Rect rect2, int i) {
        SurfaceControl.openTransaction();
        try {
            SurfaceControl.setDisplaySurface(iBinder, surface);
            SurfaceControl.setDisplayProjection(iBinder, 0, rect, rect2);
            SurfaceControl.setDisplayLayerStack(iBinder, i);
        } finally {
            SurfaceControl.closeTransaction();
        }
    }

    private static void sleep(long j) throws InterruptedException {
        try {
            Thread.sleep(j);
        } catch (InterruptedException unused) {
        }
    }

    private static Bitmap bitmapRotate(Bitmap bitmap, float f) {
        try {
            Matrix matrix = new Matrix();
            matrix.postRotate(f);
            Bitmap bitmapCreateBitmap = Bitmap.createBitmap(bitmap, 0, 0, bitmap.getWidth(), bitmap.getHeight(), matrix, true);
            bitmap.recycle();
            return bitmapCreateBitmap;
        } catch (Throwable unused) {
            return bitmap;
        }
    }

    private static Bitmap captureLegacyBitmap(int i, int i2) {
        if (WindowCapturePolicy.usesLegacyOwnedSurfaces()) {
            return LegacyOwnedSurfaces.capture(i, i2);
        }
        return SurfaceControl.screenshot(i, i2);
    }
}
