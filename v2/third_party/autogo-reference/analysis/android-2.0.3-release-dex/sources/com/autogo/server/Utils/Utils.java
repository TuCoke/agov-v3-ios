package com.autogo.server.Utils;

import android.graphics.Rect;
import android.hardware.display.VirtualDisplay;
import android.media.ImageReader;
import android.os.Build;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.IBinder;
import android.os.Looper;
import android.os.Process;
import android.os.RemoteException;
import android.service.notification.StatusBarNotification;
import android.view.Surface;
import com.autogo.binder.IAutoGoService;
import com.autogo.server.ScreenShot.ScreenShot;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.VirtualDisplayManager;
import com.genymobile.scrcpy.device.Device;
import com.genymobile.scrcpy.device.DisplayInfo;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import com.genymobile.scrcpy.wrappers.SurfaceControl;
import java.io.FileDescriptor;
import java.io.FileOutputStream;
import java.io.PrintStream;
import java.lang.Thread;
import java.lang.reflect.Array;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.util.Map;
import java.util.Objects;
import java.util.concurrent.ConcurrentHashMap;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class Utils {
    private static Method getActiveNotificationsMethod;
    private static IAutoGoService service;
    private static final Map<Integer, DisplayResources> displayResourcesMap = new ConcurrentHashMap();
    private static Handler mainHandler = null;
    private static Object notificationManagerService = null;

    public static void toast(String str, int i, int i2, int i3) {
        if (Build.VERSION.SDK_INT < 34 || Process.myUid() == 2000) {
            OverlayUI.showToast(str, i, i2, i3);
        } else {
            try {
                getAutoGoService().showToast(str, i, i2, i3);
            } catch (Throwable unused) {
            }
        }
    }

    public static String imeGetClipText() {
        try {
            if (Process.myUid() == 2000) {
                return ServiceManager.getClipboardManager().getText().toString();
            }
            return getAutoGoService().getClipboardText();
        } catch (Throwable unused) {
            return "";
        }
    }

    public static boolean imeSetClipText(String str) {
        try {
            if (Process.myUid() == 2000) {
                ServiceManager.getClipboardManager().setText(str);
                return ServiceManager.getClipboardManager().getText().toString().equals(str);
            }
            return getAutoGoService().setClipboardText(str);
        } catch (Throwable unused) {
            return false;
        }
    }

    /* JADX WARN: Multi-variable type inference failed */
    /* JADX WARN: Type inference failed for: r1v11, types: [android.hardware.display.VirtualDisplay] */
    /* JADX WARN: Type inference failed for: r1v12 */
    /* JADX WARN: Type inference failed for: r1v6 */
    /* JADX WARN: Type inference failed for: r1v7, types: [android.hardware.display.VirtualDisplay] */
    public static int vdisplayCreate(int i, int i2, int i3) {
        int iVdisplayCreate;
        ?? r1;
        try {
            if (Process.myUid() == 2000) {
                iVdisplayCreate = VirtualDisplayManager.createVirtualDisplay(i, i2, i3);
            } else {
                iVdisplayCreate = getAutoGoService().vdisplayCreate(i, i2, i3);
            }
            final int i4 = iVdisplayCreate;
            if (i4 < 0) {
                return -1;
            }
            DisplayInfo displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(i4);
            if (displayInfo == null) {
                if (Process.myUid() == 2000) {
                    VirtualDisplayManager.destroyVirtualDisplay(i4);
                } else {
                    getAutoGoService().vdisplayDestroy(i4);
                }
                return -1;
            }
            int layerStack = displayInfo.getLayerStack();
            ImageReader imageReaderNewInstance = ImageReader.newInstance(i, i2, 1, 2);
            HandlerThread handlerThread = new HandlerThread("ImageProcessor-" + i4);
            handlerThread.start();
            Handler handler = new Handler(handlerThread.getLooper());
            AnonymousClass1 anonymousClass1 = null;
            IBinder iBinder = null;
            final DisplayResources displayResources = new DisplayResources();
            displayResources.imageReader = imageReaderNewInstance;
            displayResources.handlerThread = handlerThread;
            imageReaderNewInstance.setOnImageAvailableListener(new ImageReader.OnImageAvailableListener() { // from class: com.autogo.server.Utils.Utils$$ExternalSyntheticLambda1
                @Override // android.media.ImageReader.OnImageAvailableListener
                public final void onImageAvailable(ImageReader imageReader) {
                    displayResources.processImage(i4, imageReader);
                }
            }, handler);
            Surface surface = imageReaderNewInstance.getSurface();
            displayResources.surface = surface;
            try {
                ?? CreateVirtualDisplay = ServiceManager.getDisplayManager().createVirtualDisplay("ag-capture-" + i4, i, i2, i4, surface);
                r1 = CreateVirtualDisplay;
                if (CreateVirtualDisplay == null) {
                    try {
                        throw new Exception("DisplayManager.createVirtualDisplay returned null");
                    } catch (Exception unused) {
                        anonymousClass1 = CreateVirtualDisplay;
                        try {
                            IBinder iBinderCreateDisplay = SurfaceControl.createDisplay("ag-" + i4, false);
                            if (iBinderCreateDisplay == null) {
                                throw new Exception("SurfaceControl.createDisplay returned null");
                            }
                            Rect rect = new Rect(0, 0, i, i2);
                            Rect rect2 = new Rect(0, 0, i, i2);
                            SurfaceControl.openTransaction();
                            try {
                                SurfaceControl.setDisplaySurface(iBinderCreateDisplay, surface);
                                SurfaceControl.setDisplayProjection(iBinderCreateDisplay, 0, rect, rect2);
                                SurfaceControl.setDisplayLayerStack(iBinderCreateDisplay, layerStack);
                                AnonymousClass1 anonymousClass12 = anonymousClass1;
                                iBinder = iBinderCreateDisplay;
                                r1 = anonymousClass12;
                                displayResources.displayToken = iBinder;
                                displayResources.captureDisplay = r1;
                                displayResourcesMap.put(Integer.valueOf(i4), displayResources);
                                return i4;
                            } finally {
                                SurfaceControl.closeTransaction();
                            }
                        } catch (Exception unused2) {
                            displayResources.close();
                            if (Process.myUid() == 2000) {
                                VirtualDisplayManager.destroyVirtualDisplay(i4);
                            } else {
                                getAutoGoService().vdisplayDestroy(i4);
                            }
                            return -1;
                        }
                    }
                }
            } catch (Exception unused3) {
            }
            displayResources.displayToken = iBinder;
            displayResources.captureDisplay = r1;
            displayResourcesMap.put(Integer.valueOf(i4), displayResources);
            return i4;
        } catch (Throwable unused4) {
            return -1;
        }
    }

    public static void vdisplayDestroy(int i) {
        DisplayResources displayResourcesRemove = displayResourcesMap.remove(Integer.valueOf(i));
        if (displayResourcesRemove != null) {
            displayResourcesRemove.close();
        }
        try {
            if (Process.myUid() == 2000) {
                VirtualDisplayManager.destroyVirtualDisplay(i);
            } else {
                getAutoGoService().vdisplayDestroy(i);
            }
        } catch (Throwable unused) {
        }
    }

    public static boolean startApp(String str, int i) {
        try {
            if (Process.myUid() == 2000) {
                return Device.startApp(str, i, false);
            }
            return getAutoGoService().startApp(str, i);
        } catch (Throwable unused) {
            return false;
        }
    }

    public static void setupExceptionHandler() {
        Thread.UncaughtExceptionHandler uncaughtExceptionHandler = new Thread.UncaughtExceptionHandler() { // from class: com.autogo.server.Utils.Utils$$ExternalSyntheticLambda0
            @Override // java.lang.Thread.UncaughtExceptionHandler
            public final void uncaughtException(Thread thread, Throwable th) {
                Utils.lambda$setupExceptionHandler$1(thread, th);
            }
        };
        Thread.setDefaultUncaughtExceptionHandler(uncaughtExceptionHandler);
        try {
            ThreadGroup threadGroup = Thread.currentThread().getThreadGroup();
            while (true) {
                ThreadGroup parent = threadGroup.getParent();
                if (parent == null) {
                    break;
                } else {
                    threadGroup = parent;
                }
            }
            Thread[] threadArr = new Thread[threadGroup.activeCount() * 2];
            int iEnumerate = threadGroup.enumerate(threadArr, true);
            for (int i = 0; i < iEnumerate; i++) {
                Thread thread = threadArr[i];
                if (thread != null) {
                    try {
                        thread.setUncaughtExceptionHandler(uncaughtExceptionHandler);
                    } catch (Throwable unused) {
                    }
                }
            }
        } catch (Throwable unused2) {
        }
    }

    static /* synthetic */ void lambda$setupExceptionHandler$1(Thread thread, Throwable th) {
        String message;
        try {
            message = th.getMessage();
        } catch (Exception unused) {
            System.err.println("错误: " + th.getMessage());
            th.printStackTrace();
        }
        if ((th instanceof UnsatisfiedLinkError) && message != null && (message.contains("com.vivo.framework.vperf.VPerformance") || message.contains("com.vivo.sars.VivoDisplayFrozenChecker") || message.contains("native_perf_lock") || message.contains("com.oplus.") || message.contains("com.xiaomi."))) {
            return;
        }
        PrintStream printStream = new PrintStream(new FileOutputStream(FileDescriptor.err));
        printStream.println(th.getClass().getName() + ": " + th.getMessage());
        for (StackTraceElement stackTraceElement : th.getStackTrace()) {
            printStream.println("\tat " + stackTraceElement.toString());
        }
        for (Throwable cause = th.getCause(); cause != null; cause = cause.getCause()) {
            printStream.println("Caused by: " + cause.getClass().getName() + ": " + cause.getMessage());
            for (StackTraceElement stackTraceElement2 : cause.getStackTrace()) {
                printStream.println("\tat " + stackTraceElement2.toString());
            }
        }
        printStream.flush();
        System.exit(1);
    }

    public static void initMainLooper() {
        Looper.prepare();
        synchronized (Looper.class) {
            try {
                Field declaredField = Looper.class.getDeclaredField("sMainLooper");
                declaredField.setAccessible(true);
                declaredField.set(null, Looper.myLooper());
            } catch (ReflectiveOperationException e) {
                panic("Looper初始化失败 " + e);
            }
        }
    }

    public static IAutoGoService getAutoGoService() throws InterruptedException {
        for (int i = 1; i <= 200; i++) {
            if (isServiceValid(service)) {
                return service;
            }
            service = null;
            IBinder service2 = getService(System.getenv("BINDERID"));
            if (service2 != null) {
                service = IAutoGoService.Stub.asInterface(service2);
            } else {
                try {
                    Thread.sleep(50L);
                } catch (InterruptedException unused) {
                }
            }
        }
        panic("Binder服务连接超时");
        return null;
    }

    private static boolean isServiceValid(IAutoGoService iAutoGoService) {
        if (iAutoGoService == null) {
            return false;
        }
        try {
            return iAutoGoService.Version().equals("1.0");
        } catch (RemoteException unused) {
            return false;
        }
    }

    private static IBinder getService(String str) {
        try {
            return (IBinder) Class.forName("android.os.ServiceManager").getMethod("getService", String.class).invoke(null, str);
        } catch (Exception unused) {
            return null;
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    static class DisplayResources {
        VirtualDisplay captureDisplay;
        private boolean closing;
        IBinder displayToken;
        HandlerThread handlerThread;
        ImageReader imageReader;
        Surface surface;

        private DisplayResources() {
        }

        /* JADX INFO: Access modifiers changed from: package-private */
        public synchronized void processImage(int i, ImageReader imageReader) {
            if (!this.closing) {
                ScreenShot.processImage(imageReader, i);
            }
        }

        void close() {
            synchronized (this) {
                if (this.closing) {
                    return;
                }
                this.closing = true;
                quiet(new Runnable() { // from class: com.autogo.server.Utils.Utils$DisplayResources$$ExternalSyntheticLambda0
                    @Override // java.lang.Runnable
                    public final void run() {
                        this.f$0.m1lambda$close$0$comautogoserverUtilsUtils$DisplayResources();
                    }
                });
                if (this.displayToken != null) {
                    quiet(new Runnable() { // from class: com.autogo.server.Utils.Utils$DisplayResources$$ExternalSyntheticLambda1
                        @Override // java.lang.Runnable
                        public final void run() throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
                            this.f$0.m2lambda$close$1$comautogoserverUtilsUtils$DisplayResources();
                        }
                    });
                }
                final VirtualDisplay virtualDisplay = this.captureDisplay;
                if (virtualDisplay != null) {
                    Objects.requireNonNull(virtualDisplay);
                    quiet(new Runnable() { // from class: com.autogo.server.Utils.Utils$DisplayResources$$ExternalSyntheticLambda2
                        @Override // java.lang.Runnable
                        public final void run() {
                            virtualDisplay.release();
                        }
                    });
                }
                final ImageReader imageReader = this.imageReader;
                if (imageReader != null) {
                    Objects.requireNonNull(imageReader);
                    quiet(new Runnable() { // from class: com.autogo.server.Utils.Utils$DisplayResources$$ExternalSyntheticLambda3
                        @Override // java.lang.Runnable
                        public final void run() {
                            imageReader.close();
                        }
                    });
                }
                final Surface surface = this.surface;
                if (surface != null) {
                    Objects.requireNonNull(surface);
                    quiet(new Runnable() { // from class: com.autogo.server.Utils.Utils$DisplayResources$$ExternalSyntheticLambda4
                        @Override // java.lang.Runnable
                        public final void run() {
                            surface.release();
                        }
                    });
                }
                HandlerThread handlerThread = this.handlerThread;
                if (handlerThread != null) {
                    handlerThread.quitSafely();
                    if (Thread.currentThread() != handlerThread) {
                        try {
                            handlerThread.join();
                        } catch (InterruptedException unused) {
                            Thread.currentThread().interrupt();
                        }
                    }
                }
            }
        }

        /* renamed from: lambda$close$0$com-autogo-server-Utils-Utils$DisplayResources, reason: not valid java name */
        /* synthetic */ void m1lambda$close$0$comautogoserverUtilsUtils$DisplayResources() {
            this.imageReader.setOnImageAvailableListener(null, null);
        }

        /* renamed from: lambda$close$1$com-autogo-server-Utils-Utils$DisplayResources, reason: not valid java name */
        /* synthetic */ void m2lambda$close$1$comautogoserverUtilsUtils$DisplayResources() throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
            SurfaceControl.destroyDisplay(this.displayToken);
        }

        private static void quiet(Runnable runnable) {
            try {
                runnable.run();
            } catch (Throwable unused) {
            }
        }
    }

    public static Handler getMainHandler() {
        if (mainHandler == null) {
            mainHandler = new Handler(Looper.getMainLooper());
        }
        return mainHandler;
    }

    public static void panic(String str) {
        PrintStream printStream = new PrintStream(new FileOutputStream(FileDescriptor.err));
        printStream.println(str);
        printStream.flush();
        System.exit(1);
    }

    public static void showAlert(String str, String str2, String str3, String str4) {
        OverlayUI.showAlert(str, str2, str3, str4, null);
    }

    private static boolean initNotificationManagerService() throws NoSuchMethodException, SecurityException {
        if (notificationManagerService != null) {
            return true;
        }
        try {
            IBinder service2 = getService("notification");
            if (service2 == null) {
                return false;
            }
            getActiveNotificationsMethod = Class.forName("android.app.INotificationManager").getDeclaredMethod("getActiveNotifications", String.class);
            Method declaredMethod = Class.forName("android.app.INotificationManager$Stub").getDeclaredMethod("asInterface", IBinder.class);
            declaredMethod.setAccessible(true);
            notificationManagerService = declaredMethod.invoke(null, service2);
            return true;
        } catch (Exception unused) {
            notificationManagerService = null;
            return false;
        }
    }

    public static String[][] getNotification() throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        String string;
        if (!initNotificationManagerService()) {
            return new String[0][];
        }
        try {
            getActiveNotificationsMethod.setAccessible(true);
            Object objInvoke = getActiveNotificationsMethod.invoke(notificationManagerService, FakeContext.PACKAGE_NAME);
            if (objInvoke == null) {
                return new String[0][];
            }
            StatusBarNotification[] statusBarNotificationArr = (StatusBarNotification[]) objInvoke;
            if (statusBarNotificationArr.length == 0) {
                return new String[0][];
            }
            int i = 0;
            for (StatusBarNotification statusBarNotification : statusBarNotificationArr) {
                if (statusBarNotification != null) {
                    i++;
                }
            }
            String[][] strArr = (String[][]) Array.newInstance((Class<?>) String.class, i, 5);
            int i2 = 0;
            for (StatusBarNotification statusBarNotification2 : statusBarNotificationArr) {
                if (statusBarNotification2 != null) {
                    try {
                        String str = "";
                        String packageName = statusBarNotification2.getPackageName() != null ? statusBarNotification2.getPackageName() : "";
                        String tag = statusBarNotification2.getTag() != null ? statusBarNotification2.getTag() : "";
                        int id = statusBarNotification2.getId();
                        if (statusBarNotification2.getNotification() == null || statusBarNotification2.getNotification().extras == null) {
                            string = "";
                        } else {
                            String string2 = statusBarNotification2.getNotification().extras.getString("android.title", "");
                            if (string2 == null) {
                                string2 = "";
                            }
                            string = statusBarNotification2.getNotification().extras.getString("android.text", "");
                            if (string == null) {
                                string = "";
                            }
                            str = string2;
                        }
                        strArr[i2][0] = packageName;
                        strArr[i2][1] = String.valueOf(id);
                        strArr[i2][2] = tag;
                        strArr[i2][3] = str;
                        strArr[i2][4] = string;
                        i2++;
                    } catch (Exception unused) {
                    }
                }
            }
            if (i2 >= i) {
                return strArr;
            }
            String[][] strArr2 = (String[][]) Array.newInstance((Class<?>) String.class, i2, 5);
            System.arraycopy(strArr, 0, strArr2, 0, i2);
            return strArr2;
        } catch (Exception unused2) {
            return new String[0][];
        }
    }
}
