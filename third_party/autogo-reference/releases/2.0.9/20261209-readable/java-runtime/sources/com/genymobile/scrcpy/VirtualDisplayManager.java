package com.genymobile.scrcpy;

import android.hardware.display.VirtualDisplay;
import android.media.ImageReader;
import android.os.Build;
import android.os.Handler;
import android.os.HandlerThread;
import android.view.Surface;
import com.autogo.server.vdisplay.DisplayHandoff;
import com.genymobile.scrcpy.device.Device;
import com.genymobile.scrcpy.util.Ln;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Iterator;
import java.util.Map;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class VirtualDisplayManager {
    private static boolean stopping;
    private static final Map<Integer, DisplayHandoff> handoffs = new HashMap();
    private static final Map<Integer, VirtualDisplay> virtualDisplays = new HashMap();
    private static final Map<Integer, ImageReader> imageReaders = new HashMap();
    private static final Map<Integer, HandlerThread> backgroundThreads = new HashMap();

    public static synchronized boolean startApp(String str, int i) {
        boolean zStartApp;
        if (!stopping && virtualDisplays.containsKey(Integer.valueOf(i))) {
            DisplayHandoff displayHandoff = handoffs.get(Integer.valueOf(i));
            if (displayHandoff != null) {
                zStartApp = displayHandoff.launch(str);
            } else {
                zStartApp = Device.startApp(str, i, false);
            }
            return zStartApp;
        }
        return false;
    }

    public static synchronized void destroyAll() {
        stopping = true;
        Iterator it = new ArrayList(virtualDisplays.keySet()).iterator();
        while (it.hasNext()) {
            destroyVirtualDisplay(((Integer) it.next()).intValue());
        }
    }

    public static synchronized int createVirtualDisplay(int i, int i2, int i3) {
        HandlerThread handlerThread;
        ImageReader imageReaderNewInstance;
        VirtualDisplay virtualDisplayCreateVirtualDisplayLikeScrcpy;
        if (stopping || i <= 0 || i2 <= 0 || i3 <= 0 || i3 == Integer.MAX_VALUE) {
            return -1;
        }
        VirtualDisplay virtualDisplay = null;
        try {
            if (Build.VERSION.SDK_INT < 29) {
                Ln.e("Virtual display is not supported before Android 10");
                return -1;
            }
            handlerThread = new HandlerThread("ImageReaderThread");
            try {
                handlerThread.start();
                new Handler(handlerThread.getLooper());
                imageReaderNewInstance = ImageReader.newInstance(i, i2, 1, 2);
                try {
                    virtualDisplayCreateVirtualDisplayLikeScrcpy = createVirtualDisplayLikeScrcpy(imageReaderNewInstance.getSurface(), i, i2, i3);
                } catch (Exception e) {
                    e = e;
                }
            } catch (Exception e2) {
                e = e2;
                imageReaderNewInstance = null;
            }
            try {
                if (virtualDisplayCreateVirtualDisplayLikeScrcpy == null) {
                    Ln.e("Failed to create virtual display");
                    cleanupResources(null, imageReaderNewInstance, handlerThread);
                    return -1;
                }
                int displayId = virtualDisplayCreateVirtualDisplayLikeScrcpy.getDisplay().getDisplayId();
                Ln.i("Virtual display created with ID: " + displayId);
                try {
                    ServiceManager.getWindowManager().setDisplayImePolicy(displayId, 0);
                    Ln.i("Set IME policy to LOCAL for displayId: " + displayId);
                } catch (Exception e3) {
                    Ln.w("Failed to set IME policy: " + e3.getMessage());
                }
                virtualDisplays.put(Integer.valueOf(displayId), virtualDisplayCreateVirtualDisplayLikeScrcpy);
                imageReaders.put(Integer.valueOf(displayId), imageReaderNewInstance);
                backgroundThreads.put(Integer.valueOf(displayId), handlerThread);
                DisplayHandoff displayHandoffPrepare = DisplayHandoff.prepare(virtualDisplayCreateVirtualDisplayLikeScrcpy, i, i2, i3);
                if (displayHandoffPrepare != null) {
                    handoffs.put(Integer.valueOf(displayId), displayHandoffPrepare);
                }
                return displayId;
            } catch (Exception e4) {
                e = e4;
                virtualDisplay = virtualDisplayCreateVirtualDisplayLikeScrcpy;
                Ln.e("Error creating virtual display: " + e.getMessage(), e);
                cleanupResources(virtualDisplay, imageReaderNewInstance, handlerThread);
                return -1;
            }
        } catch (Exception e5) {
            e = e5;
            handlerThread = null;
            imageReaderNewInstance = null;
        }
    }

    public static synchronized void destroyVirtualDisplay(int i) {
        if (i > -1) {
            try {
                Map<Integer, VirtualDisplay> map = virtualDisplays;
                VirtualDisplay virtualDisplay = map.get(Integer.valueOf(i));
                Map<Integer, ImageReader> map2 = imageReaders;
                ImageReader imageReader = map2.get(Integer.valueOf(i));
                Map<Integer, HandlerThread> map3 = backgroundThreads;
                HandlerThread handlerThread = map3.get(Integer.valueOf(i));
                if (virtualDisplay == null) {
                    Ln.w("Virtual display with ID " + i + " not found");
                    return;
                }
                DisplayHandoff displayHandoffRemove = handoffs.remove(Integer.valueOf(i));
                if (displayHandoffRemove != null) {
                    displayHandoffRemove.release(virtualDisplay);
                    cleanupResources(null, imageReader, handlerThread);
                } else {
                    cleanupResources(virtualDisplay, imageReader, handlerThread);
                }
                map.remove(Integer.valueOf(i));
                map2.remove(Integer.valueOf(i));
                map3.remove(Integer.valueOf(i));
                Ln.i("Virtual display with ID " + i + " has been destroyed");
            } catch (Exception e) {
                Ln.e("Error destroying virtual display " + i + ": " + e.getMessage(), e);
            }
        }
    }

    private static void cleanupResources(VirtualDisplay virtualDisplay, ImageReader imageReader, HandlerThread handlerThread) {
        if (virtualDisplay != null) {
            try {
                virtualDisplay.release();
            } catch (Exception e) {
                Ln.w("Error during resource cleanup: " + e.getMessage());
                return;
            }
        }
        if (imageReader != null) {
            imageReader.close();
        }
        if (handlerThread != null) {
            handlerThread.quitSafely();
        }
    }

    private static VirtualDisplay createVirtualDisplayLikeScrcpy(Surface surface, int i, int i2, int i3) {
        int i4;
        try {
            if (Build.VERSION.SDK_INT >= 33) {
                i4 = Build.VERSION.SDK_INT >= 34 ? 64713 : 15561;
            } else {
                i4 = 201;
            }
            int i5 = i4;
            Ln.i("Creating virtual display with scrcpy flags: 0x" + Integer.toHexString(i5));
            VirtualDisplay virtualDisplayCreateNewVirtualDisplay = ServiceManager.getDisplayManager().createNewVirtualDisplay("autogo", i, i2, i3, surface, i5);
            if (virtualDisplayCreateNewVirtualDisplay != null) {
                Ln.i("New display: " + i + "x" + i2 + "/" + i3 + " (id=" + virtualDisplayCreateNewVirtualDisplay.getDisplay().getDisplayId() + ")");
            }
            return virtualDisplayCreateNewVirtualDisplay;
        } catch (Exception unused) {
            return null;
        }
    }
}
