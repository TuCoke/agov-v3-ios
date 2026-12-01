package com.autogo;

import android.content.res.Resources;
import android.graphics.Bitmap;
import android.media.ImageReader;
import com.autogo.server.Main;
import com.autogo.server.ScreenShot.ScreenShot;
import com.autogo.server.Touch.Touch;
import com.autogo.server.Utils.OverlayUI;
import com.autogo.server.Utils.Utils;
import com.genymobile.scrcpy.AudioDataCallback;
import com.genymobile.scrcpy.AudioServer;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.H264DataCallback;
import com.genymobile.scrcpy.H264Server;
import com.genymobile.scrcpy.device.Device;
import com.genymobile.scrcpy.device.DisplayInfo;
import com.genymobile.scrcpy.device.Size;
import com.genymobile.scrcpy.wrappers.DisplayManager;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import dalvik.system.PathClassLoader;
import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.util.List;

/* Reconstructed from the AutoGo 2.0.3 Android release DEX. */
public class GoJni {
    private static boolean atmInitialized = false;
    private static int atmMode;
    private static Object cachedAtm;
    private static Method cachedGetAllRootTaskInfos;
    private static Method cachedGetPackageName;
    private static Method cachedGetRootTaskInfo;
    private static Field cachedTopActivityField;
    public static Object rhinoInstance;
    public static Method rhinoMethod;

    public static native void AlertCallback(int i);

    public static native void FloatwinPatch();

    public static native void GoMain();

    public static native void ProcessAudioStream(byte[] bArr, long j, boolean z);

    public static native void ProcessBitmap(int i, Bitmap bitmap);

    public static native void ProcessH264Stream(int i, byte[] bArr);

    public static native void ProcessImageReader(int i, ImageReader imageReader);

    public static void toast(String str, int i, int i2, int i3) {
        Utils.toast(str, i, i2, i3);
    }

    public static void alert(String str, String str2, String str3, String str4) {
        OverlayUI.showAlert(str, str2, str3, str4, new OverlayUI.AlertCallback() { // from class: com.autogo.GoJni.1
            @Override // com.autogo.server.Utils.OverlayUI.AlertCallback
            public void onButton1Click() {
                GoJni.AlertCallback(0);
            }

            @Override // com.autogo.server.Utils.OverlayUI.AlertCallback
            public void onButton2Click() {
                GoJni.AlertCallback(1);
            }
        });
    }

    public static void rhinoInit(String str) {
        try {
            Class clsLoadClass = new PathClassLoader(str, Main.class.getClassLoader()).loadClass("com.rhino.EvalEngine");
            rhinoInstance = clsLoadClass.newInstance();
            rhinoMethod = clsLoadClass.getMethod("eval", String.class, String.class);
        } catch (Exception e) {
            Utils.panic(e.toString());
        }
    }

    public static String rhinoEval(String str, String str2) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        try {
            Object objInvoke = rhinoMethod.invoke(rhinoInstance, str, str2);
            if (objInvoke == null) {
                return "";
            }
            return objInvoke.toString();
        } catch (Exception e) {
            Utils.panic(e.toString());
            return "";
        }
    }

    public static int[] deviceGetDisplayInfo(int i) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        DisplayInfo displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(i);
        Size size = displayInfo.getSize();
        return new int[]{size.getWidth(), size.getHeight(), displayInfo.getDpi(), displayInfo.getRotation()};
    }

    public static int[] getScreenRealWidthForJNI(int i) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        int dimensionPixelSize;
        DisplayInfo displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(i);
        Size size = displayInfo.getSize();
        int width = size.getWidth();
        int height = size.getHeight();
        try {
            Resources system = Resources.getSystem();
            int identifier = system.getIdentifier("navigation_bar_height", "dimen", "android");
            dimensionPixelSize = identifier > 0 ? system.getDimensionPixelSize(identifier) : 0;
        } catch (Exception unused) {
            dimensionPixelSize = (int) (Resources.getSystem().getDisplayMetrics().density * 48.0f);
        }
        return new int[]{width, height - dimensionPixelSize, displayInfo.getDpi(), displayInfo.getRotation()};
    }

    public static void deviceSetDisplayPower(int i) {
        Device.setDisplayPower(0, i == 1);
    }

    public static void imagesInit() {
        new Thread(new Runnable() { // from class: com.autogo.GoJni$$ExternalSyntheticLambda1
            @Override // java.lang.Runnable
            public final void run() {
                ScreenShot.init();
            }
        }).start();
    }

    public static void setProcessState(int i) {
        ScreenShot.setImageCallbackState(i == 1);
    }

    public static void motionTouchDown(int i, int i2, int i3, int i4) {
        Touch.down(i, i2, i3, i4);
    }

    public static void motionTouchMove(int i, int i2, int i3, int i4) {
        Touch.move(i, i2, i3, i4);
    }

    public static void motionTouchUp(int i, int i2, int i3, int i4) {
        Touch.up(i, i2, i3, i4);
    }

    public static void motionSwipe(int i, int i2, int i3, int i4, int i5, int i6, int i7) throws InterruptedException {
        Touch.swipe(i, i2, i3, i4, i5, i6, i7);
    }

    public static void motionSwipe2(int i, int i2, int i3, int i4, int i5, int i6, int i7) throws InterruptedException {
        Touch.swipeWithBezier(i, i2, i3, i4, i5, i6, i7);
    }

    public static void motionKeyAction(int i, int i2) {
        Touch.keyCode(i, i2);
    }

    public static void motionKeyActionDown(int i, int i2) {
        Touch.keyCodeDown(i, i2);
    }

    public static void motionKeyActionUp(int i, int i2) {
        Touch.keyCodeUp(i, i2);
    }

    public static String imeGetClipText() {
        return Utils.imeGetClipText();
    }

    public static synchronized boolean imeSetClipText(String str) {
        return Utils.imeSetClipText(str);
    }

    public static synchronized int vdisplayCreate(int i, int i2, int i3) {
        return Utils.vdisplayCreate(i, i2, i3);
    }

    public static synchronized void vdisplayDestroy(int i) {
        Utils.vdisplayDestroy(i);
    }

    public static String vdisplayGetList() {
        DisplayManager displayManager = ServiceManager.getDisplayManager();
        if (displayManager == null) {
            return "";
        }
        StringBuilder sb = new StringBuilder();
        for (int i : displayManager.getDisplayIds()) {
            if (i > 0) {
                try {
                    String uniqueId = displayManager.getDisplayInfo(i).getUniqueId();
                    if (uniqueId != null && uniqueId.contains("autogo")) {
                        String topPackageOnDisplay = getTopPackageOnDisplay(i);
                        if (topPackageOnDisplay == null) {
                            topPackageOnDisplay = "";
                        }
                        sb.append(i).append(":").append(topPackageOnDisplay).append("\n");
                    }
                } catch (Exception unused) {
                }
            }
        }
        return sb.toString();
    }

    private static void initAtmCache() {
        if (atmInitialized) return;
        atmInitialized = true;
        try {
            cachedAtm = Class.forName("android.app.ActivityTaskManager")
                    .getDeclaredMethod("getService").invoke(null);
            if (cachedAtm == null) return;
            Class<?> type = cachedAtm.getClass();
            try {
                cachedGetRootTaskInfo = type.getMethod("getRootTaskInfoOnDisplay", int.class, int.class);
                atmMode = 1;
            } catch (NoSuchMethodException firstUnavailable) {
                try {
                    cachedGetAllRootTaskInfos = type.getMethod("getAllRootTaskInfosOnDisplay", int.class);
                    atmMode = 2;
                } catch (NoSuchMethodException secondUnavailable) {
                    // Older systems can lack both query methods.
                }
            }
        } catch (Exception e) {
            System.out.println("initAtmCache error: " + e.getMessage());
        }
    }

    private static String getTopPackageOnDisplay(int displayId) {
        initAtmCache();
        if (cachedAtm == null || atmMode == 0) return null;
        try {
            Object task = null;
            if (atmMode == 1) {
                task = cachedGetRootTaskInfo.invoke(cachedAtm, displayId, 0);
            } else if (atmMode == 2) {
                Object result = cachedGetAllRootTaskInfos.invoke(cachedAtm, displayId);
                if (result instanceof List && !((List<?>) result).isEmpty()) {
                    task = ((List<?>) result).get(0);
                }
            }
            if (task == null) return null;
            if (cachedTopActivityField == null) {
                cachedTopActivityField = task.getClass().getField("topActivity");
            }
            Object activity = cachedTopActivityField.get(task);
            if (activity == null) return null;
            if (cachedGetPackageName == null) {
                cachedGetPackageName = activity.getClass().getMethod("getPackageName");
            }
            return (String) cachedGetPackageName.invoke(activity);
        } catch (Exception unavailable) {
            return null;
        }
    }

    public static synchronized boolean appLaunch(String str, int i) {
        return Utils.startApp(str, i);
    }

    public static synchronized byte[] appGetIcon(String str) {
        return Device.getAppIconBytes(FakeContext.get().getPackageManager(), str);
    }

    public static synchronized String[][] appGetList(boolean z) {
        return Device.getAppListInfo(z);
    }

    public static String shell(String str) throws InterruptedException, IOException {
        try {
            ProcessBuilder processBuilder = new ProcessBuilder("sh", "-c", str);
            processBuilder.redirectErrorStream(true);
            Process processStart = processBuilder.start();
            StringBuilder sb = new StringBuilder();
            BufferedReader bufferedReader = new BufferedReader(new InputStreamReader(processStart.getInputStream()));
            while (true) {
                try {
                    String line = bufferedReader.readLine();
                    if (line != null) {
                        sb.append(line).append("\n");
                    } else {
                        bufferedReader.close();
                        processStart.waitFor();
                        return sb.toString().replaceAll("\\R$", "");
                    }
                } finally {
                }
            }
        } catch (IOException | InterruptedException e) {
            return e.toString();
        }
    }

    public static void setEncoderParams(int i, int i2, int i3) {
        H264Server.setEncoderParams(i, i2, i3);
    }

    public static void startEncoding(int i) {
        H264Server.startEncoding(new H264DataCallback() { // from class: com.autogo.GoJni$$ExternalSyntheticLambda2
            @Override // com.genymobile.scrcpy.H264DataCallback
            public final void onH264Data(int i2, byte[] bArr) {
                GoJni.ProcessH264Stream(i2, bArr);
            }
        }, i);
    }

    public static void stopEncoding(int i) {
        H264Server.stopEncoding(i);
    }

    public static void startAudioEncoding() throws Throwable {
        AudioServer.startEncoding(new AudioDataCallback() { // from class: com.autogo.GoJni$$ExternalSyntheticLambda0
            @Override // com.genymobile.scrcpy.AudioDataCallback
            public final void onAudioData(byte[] bArr, long j, boolean z) {
                GoJni.ProcessAudioStream(bArr, j, z);
            }
        });
    }

    public static void stopAudioEncoding() {
        AudioServer.stopEncoding();
    }

    public static String[][] getNotification() {
        return Utils.getNotification();
    }

    public static void loadLib(String str) {
        System.load(str);
    }
}
