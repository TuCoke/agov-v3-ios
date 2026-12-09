package com.autogo;

import android.content.res.Resources;
import android.graphics.Bitmap;
import android.media.ImageReader;
import android.util.Log;
import com.autogo.server.Main;
import com.autogo.server.ScreenShot.ScreenShot;
import com.autogo.server.Touch.Touch;
import com.autogo.server.Touch.TouchDisplayBridge;
import com.autogo.server.Utils.OverlayUI;
import com.autogo.server.Utils.Utils;
import com.autogo.server.Utils.VirtualDisplayServiceClient;
import com.autogo.server.ime.KeyTextInput;
import com.autogo.server.overlay.NativeOverlays;
import com.autogo.server.vdisplay.NativePreview;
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

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class GoJni {
    private static boolean atmInitialized = false;
    private static int atmMode;
    private static Object cachedAtm;
    private static Method cachedGetAllRootTaskInfos;
    private static Method cachedGetPackageName;
    private static Method cachedGetRootTaskInfo;
    private static Field cachedTopActivityField;
    public static Object rhinoInstance;
    public static volatile Method rhinoMethod;

    public static native void AlertCallback(int i);

    public static native void GoMain();

    public static native void ProcessAudioStream(byte[] bArr, long j, boolean z);

    public static native void ProcessBitmap(int i, Bitmap bitmap);

    public static native void ProcessH264Stream(int i, byte[] bArr);

    public static native void ProcessImageReader(int i, ImageReader imageReader);

    public static native void ReleaseCaptureFrame(int i);

    public static native void VdisplayPreviewEvent(int i, int i2, int i3, int i4);

    public static native boolean startVirtualDisplayService(String str, String str2);

    public static native void stopVirtualDisplayService();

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

    public static void rhinoInit(String str) throws IllegalAccessException, NoSuchMethodException, InstantiationException, SecurityException, IllegalArgumentException, InvocationTargetException {
        try {
            Class clsLoadClass = new PathClassLoader(str, Main.class.getClassLoader()).loadClass("com.rhino.EvalEngine");
            Object objNewInstance = clsLoadClass.getDeclaredConstructor(new Class[0]).newInstance(new Object[0]);
            Method method = clsLoadClass.getMethod("eval", String.class, String.class);
            rhinoInstance = objNewInstance;
            rhinoMethod = method;
        } catch (Exception | LinkageError e) {
            Utils.panic("Rhino initialization failed:\n" + Log.getStackTraceString(e));
        }
    }

    public static String rhinoEval(String str, String str2) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        try {
            Method method = rhinoMethod;
            if (method == null) {
                Utils.panic("Rhino is not initialized; cannot evaluate JavaScript");
                return "";
            }
            Object objInvoke = method.invoke(rhinoInstance, str, str2);
            if (objInvoke == null) {
                return "";
            }
            return objInvoke.toString();
        } catch (Exception e) {
            Utils.panic(e.toString());
            return "";
        }
    }

    public static String touchDisplayInfo(int i) {
        return TouchDisplayBridge.info(i);
    }

    public static boolean touchDisplayBinding(String str, String str2, boolean z) {
        return TouchDisplayBridge.binding(str, str2, z);
    }

    public static int touchDeviceDisplay(String str) {
        return TouchDisplayBridge.deviceDisplay(str);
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
            public final void run() throws IllegalAccessException, InterruptedException, IllegalArgumentException, InvocationTargetException {
                ScreenShot.init();
            }
        }).start();
    }

    public static void restartScreenCapture() {
        ScreenShot.restartCapture();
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

    public static int imeInputTextByKeys(String str, int i) {
        return KeyTextInput.input(str, i);
    }

    public static synchronized boolean imeSetClipText(String str) {
        return Utils.imeSetClipText(str);
    }

    public static int nativeOverlay(int i, int i2, int i3, String str) {
        return NativeOverlays.command(i, i2, i3, str);
    }

    public static boolean vdisplayPreview(int i, int i2, int i3, int i4, String str) {
        if (i2 == 6 || Utils.hasVirtualDisplay(i)) {
            return NativePreview.control(i, i2, i3, i4, str);
        }
        return false;
    }

    public static void vdisplayPrepare() {
        VirtualDisplayServiceClient.prepare();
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

    private static void initAtmCache() throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        if (atmInitialized) {
            return;
        }
        atmInitialized = true;
        try {
            Object objInvoke = Class.forName("android.app.ActivityTaskManager").getDeclaredMethod("getService", new Class[0]).invoke(null, new Object[0]);
            cachedAtm = objInvoke;
            if (objInvoke == null) {
                return;
            }
            try {
                try {
                    cachedGetRootTaskInfo = objInvoke.getClass().getMethod("getRootTaskInfoOnDisplay", Integer.TYPE, Integer.TYPE);
                    atmMode = 1;
                } catch (NoSuchMethodException unused) {
                }
            } catch (NoSuchMethodException unused2) {
                cachedGetAllRootTaskInfos = cachedAtm.getClass().getMethod("getAllRootTaskInfosOnDisplay", Integer.TYPE);
                atmMode = 2;
            }
        } catch (Exception e) {
            System.out.println("initAtmCache error: " + e.getMessage());
        }
    }

    /* JADX WARN: Removed duplicated region for block: B:17:0x0047  */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    private static java.lang.String getTopPackageOnDisplay(int r5) throws java.lang.IllegalAccessException, java.lang.IllegalArgumentException, java.lang.reflect.InvocationTargetException {
        /*
            initAtmCache()
            java.lang.Object r0 = com.autogo.GoJni.cachedAtm
            r1 = 0
            if (r0 == 0) goto L7f
            int r2 = com.autogo.GoJni.atmMode
            if (r2 != 0) goto Le
            goto L7f
        Le:
            r3 = 1
            r4 = 0
            if (r2 != r3) goto L25
            java.lang.reflect.Method r2 = com.autogo.GoJni.cachedGetRootTaskInfo     // Catch: java.lang.Exception -> L7f
            java.lang.Integer r5 = java.lang.Integer.valueOf(r5)     // Catch: java.lang.Exception -> L7f
            java.lang.Integer r3 = java.lang.Integer.valueOf(r4)     // Catch: java.lang.Exception -> L7f
            java.lang.Object[] r5 = new java.lang.Object[]{r5, r3}     // Catch: java.lang.Exception -> L7f
            java.lang.Object r5 = r2.invoke(r0, r5)     // Catch: java.lang.Exception -> L7f
            goto L48
        L25:
            r3 = 2
            if (r2 != r3) goto L47
            java.lang.reflect.Method r2 = com.autogo.GoJni.cachedGetAllRootTaskInfos     // Catch: java.lang.Exception -> L7f
            java.lang.Integer r5 = java.lang.Integer.valueOf(r5)     // Catch: java.lang.Exception -> L7f
            java.lang.Object[] r5 = new java.lang.Object[]{r5}     // Catch: java.lang.Exception -> L7f
            java.lang.Object r5 = r2.invoke(r0, r5)     // Catch: java.lang.Exception -> L7f
            boolean r0 = r5 instanceof java.util.List     // Catch: java.lang.Exception -> L7f
            if (r0 == 0) goto L47
            java.util.List r5 = (java.util.List) r5     // Catch: java.lang.Exception -> L7f
            boolean r0 = r5.isEmpty()     // Catch: java.lang.Exception -> L7f
            if (r0 != 0) goto L47
            java.lang.Object r5 = r5.get(r4)     // Catch: java.lang.Exception -> L7f
            goto L48
        L47:
            r5 = r1
        L48:
            if (r5 == 0) goto L7f
            java.lang.reflect.Field r0 = com.autogo.GoJni.cachedTopActivityField     // Catch: java.lang.Exception -> L7f
            if (r0 != 0) goto L5a
            java.lang.Class r0 = r5.getClass()     // Catch: java.lang.Exception -> L7f
            java.lang.String r2 = "topActivity"
            java.lang.reflect.Field r0 = r0.getField(r2)     // Catch: java.lang.Exception -> L7f
            com.autogo.GoJni.cachedTopActivityField = r0     // Catch: java.lang.Exception -> L7f
        L5a:
            java.lang.reflect.Field r0 = com.autogo.GoJni.cachedTopActivityField     // Catch: java.lang.Exception -> L7f
            java.lang.Object r5 = r0.get(r5)     // Catch: java.lang.Exception -> L7f
            if (r5 == 0) goto L7f
            java.lang.reflect.Method r0 = com.autogo.GoJni.cachedGetPackageName     // Catch: java.lang.Exception -> L7f
            if (r0 != 0) goto L74
            java.lang.Class r0 = r5.getClass()     // Catch: java.lang.Exception -> L7f
            java.lang.String r2 = "getPackageName"
            java.lang.Class[] r3 = new java.lang.Class[r4]     // Catch: java.lang.Exception -> L7f
            java.lang.reflect.Method r0 = r0.getMethod(r2, r3)     // Catch: java.lang.Exception -> L7f
            com.autogo.GoJni.cachedGetPackageName = r0     // Catch: java.lang.Exception -> L7f
        L74:
            java.lang.reflect.Method r0 = com.autogo.GoJni.cachedGetPackageName     // Catch: java.lang.Exception -> L7f
            java.lang.Object[] r2 = new java.lang.Object[r4]     // Catch: java.lang.Exception -> L7f
            java.lang.Object r5 = r0.invoke(r5, r2)     // Catch: java.lang.Exception -> L7f
            java.lang.String r5 = (java.lang.String) r5     // Catch: java.lang.Exception -> L7f
            return r5
        L7f:
            return r1
        */
        throw new UnsupportedOperationException("Method not decompiled: com.autogo.GoJni.getTopPackageOnDisplay(int):java.lang.String");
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
