package com.genymobile.scrcpy.device;

import android.app.ActivityOptions;
import android.content.ComponentName;
import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.drawable.BitmapDrawable;
import android.graphics.drawable.Drawable;
import android.os.Build;
import android.os.Bundle;
import android.os.IBinder;
import android.os.SystemClock;
import android.view.InputEvent;
import android.view.KeyEvent;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.util.Ln;
import com.genymobile.scrcpy.wrappers.ActivityManager;
import com.genymobile.scrcpy.wrappers.ClipboardManager;
import com.genymobile.scrcpy.wrappers.DisplayControl;
import com.genymobile.scrcpy.wrappers.InputManager;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import com.genymobile.scrcpy.wrappers.SurfaceControl;
import com.genymobile.scrcpy.wrappers.WindowManager;
import java.lang.reflect.Array;
import java.lang.reflect.InvocationTargetException;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class Device {
    static final /* synthetic */ boolean $assertionsDisabled = false;
    public static final int DISPLAY_ID_NONE = -1;
    public static final int INJECT_MODE_ASYNC = 0;
    public static final int INJECT_MODE_WAIT_FOR_FINISH = 2;
    public static final int INJECT_MODE_WAIT_FOR_RESULT = 1;
    private static final int KEY_HOLD_REPEAT_INTERVAL_MS = 30;
    public static final int POWER_MODE_NORMAL = 2;
    public static final int POWER_MODE_OFF = 0;
    private static final boolean USE_ANDROID_15_DISPLAY_POWER = false;
    private static final Object KEY_HOLD_LOCK = new Object();
    private static final Map<Long, HeldKey> HELD_KEYS = new HashMap();

    /* JADX INFO: Access modifiers changed from: private */
    public static long getKeyHoldId(int i, int i2) {
        return (i & 4294967295L) ^ (i2 << 32);
    }

    private Device() {
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class HeldKey {
        private final int displayId;
        private final long id;
        private final int injectMode;
        private final int keyCode;
        private int repeat;
        private Thread repeatThread;

        static /* synthetic */ int access$504(HeldKey heldKey) {
            int i = heldKey.repeat + 1;
            heldKey.repeat = i;
            return i;
        }

        private HeldKey(int i, int i2, int i3) {
            this.id = Device.getKeyHoldId(i, i2);
            this.keyCode = i;
            this.displayId = i2;
            this.injectMode = i3;
        }
    }

    public static String getDeviceName() {
        return Build.MODEL;
    }

    public static boolean supportsInputEvents(int i) {
        return i == 0 || Build.VERSION.SDK_INT >= 29;
    }

    public static boolean injectEvent(InputEvent inputEvent, int i, int i2) {
        if (!supportsInputEvents(i)) {
            throw new AssertionError("Could not inject input event if !supportsInputEvents()");
        }
        if (i == 0 || InputManager.setDisplayId(inputEvent, i)) {
            return ServiceManager.getInputManager().injectInputEvent(inputEvent, i2);
        }
        return false;
    }

    public static boolean injectKeyEvent(int i, int i2, int i3, int i4, int i5, int i6) {
        long jUptimeMillis = SystemClock.uptimeMillis();
        return injectEvent(new KeyEvent(jUptimeMillis, jUptimeMillis, i, i2, i3, i4, -1, 0, 0, 257), i5, i6);
    }

    private static void startKeyHoldThread(final HeldKey heldKey) {
        Thread thread = new Thread(new Runnable() { // from class: com.genymobile.scrcpy.device.Device$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() throws InterruptedException {
                Device.repeatHeldKey(heldKey);
            }
        }, "KeyHoldRepeater-" + heldKey.keyCode + "-" + heldKey.displayId);
        heldKey.repeatThread = thread;
        thread.start();
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static void repeatHeldKey(HeldKey heldKey) throws InterruptedException {
        while (!Thread.currentThread().isInterrupted()) {
            try {
                Thread.sleep(30L);
                synchronized (KEY_HOLD_LOCK) {
                    Map<Long, HeldKey> map = HELD_KEYS;
                    if (map.get(Long.valueOf(heldKey.id)) != heldKey) {
                        return;
                    }
                    if (heldKey.repeat < Integer.MAX_VALUE) {
                        HeldKey.access$504(heldKey);
                    }
                    if (!injectKeyEvent(0, heldKey.keyCode, heldKey.repeat, 0, heldKey.displayId, heldKey.injectMode)) {
                        map.remove(Long.valueOf(heldKey.id));
                        return;
                    }
                }
            } catch (InterruptedException unused) {
                Thread.currentThread().interrupt();
                return;
            }
        }
    }

    public static boolean pressReleaseKeycode(int i, int i2, int i3) {
        return injectKeyEvent(0, i, 0, 0, i2, i3) && injectKeyEvent(1, i, 0, 0, i2, i3);
    }

    public static boolean pressReleaseKeycodeDown(int i, int i2, int i3) {
        synchronized (KEY_HOLD_LOCK) {
            long keyHoldId = getKeyHoldId(i, i2);
            Map<Long, HeldKey> map = HELD_KEYS;
            if (map.containsKey(Long.valueOf(keyHoldId))) {
                return true;
            }
            HeldKey heldKey = new HeldKey(i, i2, i3);
            if (!injectKeyEvent(0, i, 0, 0, i2, i3)) {
                return false;
            }
            map.put(Long.valueOf(keyHoldId), heldKey);
            startKeyHoldThread(heldKey);
            return true;
        }
    }

    public static boolean pressReleaseKeycodeUp(int i, int i2, int i3) {
        synchronized (KEY_HOLD_LOCK) {
            HeldKey heldKeyRemove = HELD_KEYS.remove(Long.valueOf(getKeyHoldId(i, i2)));
            if (heldKeyRemove != null) {
                if (heldKeyRemove.repeatThread != null) {
                    heldKeyRemove.repeatThread.interrupt();
                }
                return injectKeyEvent(1, i, 0, 0, i2, i3);
            }
            return injectKeyEvent(1, i, 0, 0, i2, i3);
        }
    }

    public static boolean isScreenOn(int i) {
        return ServiceManager.getPowerManager().isScreenOn(i);
    }

    public static void expandNotificationPanel() throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        ServiceManager.getStatusBarManager().expandNotificationsPanel();
    }

    public static void expandSettingsPanel() throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        ServiceManager.getStatusBarManager().expandSettingsPanel();
    }

    public static void collapsePanels() throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        ServiceManager.getStatusBarManager().collapsePanels();
    }

    public static String getClipboardText() {
        CharSequence text;
        ClipboardManager clipboardManager = ServiceManager.getClipboardManager();
        if (clipboardManager == null || (text = clipboardManager.getText()) == null) {
            return null;
        }
        return text.toString();
    }

    public static boolean setClipboardText(String str) {
        ClipboardManager clipboardManager = ServiceManager.getClipboardManager();
        if (clipboardManager == null) {
            return false;
        }
        return clipboardManager.setText(str);
    }

    public static boolean setDisplayPower(int i, boolean z) {
        IBinder physicalDisplayToken;
        boolean displayPowerMode = true;
        boolean z2 = Build.VERSION.SDK_INT >= 29;
        if (z2 && Build.VERSION.SDK_INT >= 34 && Build.BRAND.equalsIgnoreCase("honor") && SurfaceControl.hasGetBuildInDisplayMethod()) {
            z2 = false;
        }
        int i2 = z ? 2 : 0;
        if (z2) {
            boolean z3 = Build.VERSION.SDK_INT >= 34 && !SurfaceControl.hasGetPhysicalDisplayIdsMethod();
            long[] physicalDisplayIds = z3 ? DisplayControl.getPhysicalDisplayIds() : SurfaceControl.getPhysicalDisplayIds();
            if (physicalDisplayIds == null) {
                Ln.e("Could not get physical display ids");
                return false;
            }
            for (long j : physicalDisplayIds) {
                if (z3) {
                    physicalDisplayToken = DisplayControl.getPhysicalDisplayToken(j);
                } else {
                    physicalDisplayToken = SurfaceControl.getPhysicalDisplayToken(j);
                }
                displayPowerMode &= SurfaceControl.setDisplayPowerMode(physicalDisplayToken, i2);
            }
            return displayPowerMode;
        }
        IBinder builtInDisplay = SurfaceControl.getBuiltInDisplay();
        if (builtInDisplay == null) {
            Ln.e("Could not get built-in display");
            return false;
        }
        return SurfaceControl.setDisplayPowerMode(builtInDisplay, i2);
    }

    public static boolean powerOffScreen(int i) {
        if (isScreenOn(i)) {
            return pressReleaseKeycode(26, i, 0);
        }
        return true;
    }

    public static void rotateDevice(int i) throws IllegalAccessException, SecurityException, IllegalArgumentException, InvocationTargetException {
        WindowManager windowManager = ServiceManager.getWindowManager();
        boolean zIsRotationFrozen = windowManager.isRotationFrozen(i);
        int currentRotation = (getCurrentRotation(i) & 1) ^ 1;
        Ln.i("Device rotation requested: ".concat(currentRotation == 0 ? "portrait" : "landscape"));
        windowManager.freezeRotation(i, currentRotation);
        if (zIsRotationFrozen) {
            return;
        }
        windowManager.thawRotation(i);
    }

    private static int getCurrentRotation(int i) {
        if (i == 0) {
            return ServiceManager.getWindowManager().getRotation();
        }
        return ServiceManager.getDisplayManager().getDisplayInfo(i).getRotation();
    }

    public static List<DeviceApp> listApps() {
        ArrayList arrayList = new ArrayList();
        PackageManager packageManager = FakeContext.get().getPackageManager();
        Iterator<ApplicationInfo> it = getLaunchableApps(packageManager).iterator();
        while (it.hasNext()) {
            arrayList.add(toApp(packageManager, it.next()));
        }
        return arrayList;
    }

    private static List<ApplicationInfo> getLaunchableApps(PackageManager packageManager) {
        ArrayList arrayList = new ArrayList();
        for (ApplicationInfo applicationInfo : packageManager.getInstalledApplications(128)) {
            if (applicationInfo.enabled && getLaunchIntent(packageManager, applicationInfo.packageName) != null) {
                arrayList.add(applicationInfo);
            }
        }
        return arrayList;
    }

    public static Intent getLaunchIntent(PackageManager packageManager, String str) {
        Intent launchIntentForPackage = packageManager.getLaunchIntentForPackage(str);
        return launchIntentForPackage != null ? launchIntentForPackage : packageManager.getLeanbackLaunchIntentForPackage(str);
    }

    private static DeviceApp toApp(PackageManager packageManager, ApplicationInfo applicationInfo) {
        return new DeviceApp(applicationInfo.packageName, packageManager.getApplicationLabel(applicationInfo).toString(), (applicationInfo.flags & 1) != 0);
    }

    /* JADX WARN: Removed duplicated region for block: B:31:0x005a  */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    public static byte[] getAppIconBytes(android.content.pm.PackageManager r3, java.lang.String r4) throws android.content.pm.PackageManager.NameNotFoundException, java.io.IOException {
        /*
            r0 = 128(0x80, float:1.8E-43)
            r1 = 0
            android.content.pm.ApplicationInfo r4 = r3.getApplicationInfo(r4, r0)     // Catch: android.content.pm.PackageManager.NameNotFoundException -> L5d
            int r0 = r4.icon     // Catch: java.lang.Exception -> L16
            if (r0 == 0) goto L16
            android.content.res.Resources r0 = r3.getResourcesForApplication(r4)     // Catch: java.lang.Exception -> L16
            int r2 = r4.icon     // Catch: java.lang.Exception -> L16
            android.graphics.drawable.Drawable r0 = r0.getDrawable(r2, r1)     // Catch: java.lang.Exception -> L16
            goto L17
        L16:
            r0 = r1
        L17:
            if (r0 != 0) goto L1f
            android.graphics.drawable.Drawable r0 = r4.loadIcon(r3)     // Catch: java.lang.Exception -> L1e
            goto L1f
        L1e:
            return r1
        L1f:
            if (r0 != 0) goto L22
            return r1
        L22:
            android.graphics.Bitmap r3 = drawableToBitmap(r0)
            java.io.ByteArrayOutputStream r4 = new java.io.ByteArrayOutputStream
            r4.<init>()
            android.graphics.Bitmap$CompressFormat r0 = android.graphics.Bitmap.CompressFormat.PNG     // Catch: java.lang.Throwable -> L43 java.lang.Exception -> L51
            r2 = 100
            r3.compress(r0, r2, r4)     // Catch: java.lang.Throwable -> L43 java.lang.Exception -> L51
            byte[] r0 = r4.toByteArray()     // Catch: java.lang.Throwable -> L43 java.lang.Exception -> L51
            r4.close()     // Catch: java.io.IOException -> L39
        L39:
            boolean r4 = r3.isRecycled()
            if (r4 != 0) goto L42
            r3.recycle()
        L42:
            return r0
        L43:
            r0 = move-exception
            r4.close()     // Catch: java.io.IOException -> L47
        L47:
            boolean r4 = r3.isRecycled()
            if (r4 != 0) goto L50
            r3.recycle()
        L50:
            throw r0
        L51:
            r4.close()     // Catch: java.io.IOException -> L54
        L54:
            boolean r4 = r3.isRecycled()
            if (r4 != 0) goto L5d
            r3.recycle()
        L5d:
            return r1
        */
        throw new UnsupportedOperationException("Method not decompiled: com.genymobile.scrcpy.device.Device.getAppIconBytes(android.content.pm.PackageManager, java.lang.String):byte[]");
    }

    private static Bitmap drawableToBitmap(Drawable drawable) {
        if (drawable instanceof BitmapDrawable) {
            return ((BitmapDrawable) drawable).getBitmap();
        }
        Bitmap bitmapCreateBitmap = Bitmap.createBitmap(drawable.getIntrinsicWidth(), drawable.getIntrinsicHeight(), Bitmap.Config.ARGB_8888);
        Canvas canvas = new Canvas(bitmapCreateBitmap);
        drawable.setBounds(0, 0, canvas.getWidth(), canvas.getHeight());
        drawable.draw(canvas);
        return bitmapCreateBitmap;
    }

    public static DeviceApp findByPackageName(String str) {
        PackageManager packageManager = FakeContext.get().getPackageManager();
        for (ApplicationInfo applicationInfo : packageManager.getInstalledApplications(128)) {
            if (str.equals(applicationInfo.packageName)) {
                return toApp(packageManager, applicationInfo);
            }
        }
        return null;
    }

    public static List<DeviceApp> findByName(String str) {
        ArrayList arrayList = new ArrayList();
        String lowerCase = str.toLowerCase(Locale.getDefault());
        PackageManager packageManager = FakeContext.get().getPackageManager();
        for (ApplicationInfo applicationInfo : getLaunchableApps(packageManager)) {
            String string = packageManager.getApplicationLabel(applicationInfo).toString();
            if (string.toLowerCase(Locale.getDefault()).startsWith(lowerCase)) {
                arrayList.add(new DeviceApp(applicationInfo.packageName, string, (applicationInfo.flags & 1) != 0));
            }
        }
        return arrayList;
    }

    public static boolean startApp(String str, int i, boolean z) {
        String str2;
        String str3;
        Intent launchIntent;
        Bundle bundle = null;
        if (str.contains("/")) {
            String[] strArrSplit = str.split("/", 2);
            str2 = strArrSplit[0];
            str3 = strArrSplit[1];
            if (!str3.contains(".")) {
                str3 = str2 + "." + str3;
            }
        } else {
            str2 = str;
            str3 = null;
        }
        PackageManager packageManager = FakeContext.get().getPackageManager();
        if (str3 != null) {
            launchIntent = new Intent();
            launchIntent.setComponent(new ComponentName(str2, str3));
        } else {
            launchIntent = getLaunchIntent(packageManager, str2);
            if (launchIntent == null) {
                return false;
            }
        }
        launchIntent.addFlags(268435456);
        if (Build.VERSION.SDK_INT >= 26) {
            ActivityOptions activityOptionsMakeBasic = ActivityOptions.makeBasic();
            activityOptionsMakeBasic.setLaunchDisplayId(i);
            bundle = activityOptionsMakeBasic.toBundle();
        }
        ActivityManager activityManager = ServiceManager.getActivityManager();
        if (z) {
            activityManager.forceStopPackage(str2);
        }
        try {
            activityManager.startActivity(launchIntent, bundle);
            return true;
        } catch (Exception e) {
            Ln.e("Error starting activity: " + e.getMessage());
            return false;
        }
    }

    public static String[][] getAppListInfo(boolean z) throws PackageManager.NameNotFoundException {
        String string;
        String str;
        try {
            PackageManager packageManager = FakeContext.get().getPackageManager();
            List<ApplicationInfo> installedApplications = packageManager.getInstalledApplications(128);
            if (installedApplications != null && !installedApplications.isEmpty()) {
                ArrayList<ApplicationInfo> arrayList = new ArrayList();
                Iterator<ApplicationInfo> it = installedApplications.iterator();
                while (true) {
                    boolean z2 = true;
                    if (!it.hasNext()) {
                        break;
                    }
                    ApplicationInfo next = it.next();
                    if ((next.flags & 1) == 0) {
                        z2 = false;
                    }
                    if (z || !z2) {
                        arrayList.add(next);
                    }
                }
                if (arrayList.isEmpty()) {
                    return new String[0][];
                }
                String[][] strArr = (String[][]) Array.newInstance((Class<?>) String.class, arrayList.size(), 6);
                int i = 0;
                for (ApplicationInfo applicationInfo : arrayList) {
                    try {
                        String strValueOf = "";
                        String str2 = applicationInfo.packageName != null ? applicationInfo.packageName : "";
                        try {
                            string = packageManager.getApplicationLabel(applicationInfo).toString();
                        } catch (Exception unused) {
                            string = str2;
                        }
                        try {
                            PackageInfo packageInfo = packageManager.getPackageInfo(str2, 0);
                            str = packageInfo.versionName != null ? packageInfo.versionName : "";
                            try {
                                strValueOf = String.valueOf(packageInfo.versionCode);
                            } catch (Exception unused2) {
                            }
                        } catch (Exception unused3) {
                            str = "";
                        }
                        boolean z3 = (applicationInfo.flags & 1) != 0;
                        boolean z4 = applicationInfo.enabled;
                        strArr[i][0] = str2;
                        strArr[i][1] = string;
                        strArr[i][2] = str;
                        strArr[i][3] = strValueOf;
                        strArr[i][4] = String.valueOf(z3);
                        strArr[i][5] = String.valueOf(z4);
                        i++;
                    } catch (Exception unused4) {
                    }
                }
                if (i >= arrayList.size()) {
                    return strArr;
                }
                String[][] strArr2 = (String[][]) Array.newInstance((Class<?>) String.class, i, 6);
                System.arraycopy(strArr, 0, strArr2, 0, i);
                return strArr2;
            }
            return new String[0][];
        } catch (Exception unused5) {
            return new String[0][];
        }
    }
}
