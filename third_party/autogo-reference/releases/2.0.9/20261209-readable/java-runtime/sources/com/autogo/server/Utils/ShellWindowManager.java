package com.autogo.server.Utils;

import android.content.Context;
import android.content.ContextWrapper;
import android.graphics.Point;
import android.graphics.Rect;
import android.graphics.Region;
import android.hardware.display.DisplayManager;
import android.os.Binder;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.IInterface;
import android.os.Looper;
import android.os.Process;
import android.util.Log;
import android.view.Display;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowManager;
import com.ags.BuildConfig;
import com.autogo.server.window.WindowCapturePolicy;
import com.autogo.server.window.WindowInputChannels;
import com.autogo.server.window.WindowLayers;
import com.autogo.server.window.WindowMirrors;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.IdentityHashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.concurrent.CountDownLatch;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class ShellWindowManager implements InvocationHandler {
    private static final int BASE_LAYER = 1000000;
    private static final InputBridge INPUT = new InputBridge();
    private static HostedWindow attaching;
    private static boolean checked;
    private static boolean enabled;
    private static ShellWindowManager instance;
    private static WindowManager proxy;
    private final Context context;
    private final WindowManager delegate;
    private final Display display;
    private final Context hostContext;
    private final WindowMirrors mirrors;
    private int nextLayer;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final IdentityHashMap<View, HostedWindow> windows = new IdentityHashMap<>();
    private final List<HostedWindow> ordered = new ArrayList();
    private final DisplayManager.DisplayListener displayListener = new DisplayManager.DisplayListener() { // from class: com.autogo.server.Utils.ShellWindowManager.1
        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayAdded(int i) {
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayRemoved(int i) {
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayChanged(int i) {
            if (i != 0) {
                return;
            }
            Iterator it = new ArrayList(ShellWindowManager.this.ordered).iterator();
            while (it.hasNext()) {
                HostedWindow hostedWindow = (HostedWindow) it.next();
                try {
                    hostedWindow.update(hostedWindow.params);
                } catch (Exception e) {
                    Log.e("AutoGoShellUI", "Display update failed", e);
                }
            }
        }
    };

    /* JADX INFO: Access modifiers changed from: private */
    interface Action {
        void run() throws Exception;
    }

    static /* synthetic */ int access$208(ShellWindowManager shellWindowManager) {
        int i = shellWindowManager.nextLayer;
        shellWindowManager.nextLayer = i + 1;
        return i;
    }

    private ShellWindowManager(Context context, final WindowManager windowManager) {
        this.context = context;
        this.delegate = windowManager;
        this.hostContext = new ContextWrapper(context) { // from class: com.autogo.server.Utils.ShellWindowManager.2
            @Override // android.content.ContextWrapper, android.content.Context
            public Object getSystemService(String str) {
                return "window".equals(str) ? windowManager : super.getSystemService(str);
            }
        };
        Display display = ((DisplayManager) context.getSystemService("display")).getDisplay(0);
        this.display = display;
        this.mirrors = new WindowMirrors(context, display);
    }

    public static void configureTrustedOverlay(Context context, WindowManager.LayoutParams layoutParams) throws IllegalAccessException, NoSuchFieldException, IllegalArgumentException {
        if (Build.VERSION.SDK_INT < 31) {
            return;
        }
        if (context.checkSelfPermission("android.permission.INTERNAL_SYSTEM_WINDOW") != 0) {
            throw new SecurityException("Shell overlay requires INTERNAL_SYSTEM_WINDOW for pass-through");
        }
        try {
            Field field = WindowManager.LayoutParams.class.getField("privateFlags");
            field.setInt(layoutParams, WindowManager.LayoutParams.class.getField("PRIVATE_FLAG_TRUSTED_OVERLAY").getInt(null) | field.getInt(layoutParams));
        } catch (ReflectiveOperationException e) {
            throw new IllegalStateException("Could not configure trusted shell overlay", e);
        }
    }

    public static synchronized void prepare() {
        if (checked || (!(Process.myUid() == 2000 || Process.myUid() == 0) || Build.VERSION.SDK_INT < 34)) {
            return;
        }
        try {
            Class<?> cls = Class.forName("android.view.WindowManagerGlobal");
            InputBridge inputBridge = INPUT;
            inputBridge.connect();
            Class<?> cls2 = Class.forName("android.view.IWindowSession");
            Object objNewProxyInstance = Proxy.newProxyInstance(cls2.getClassLoader(), new Class[]{cls2}, inputBridge);
            Field declaredField = cls.getDeclaredField("sWindowSession");
            declaredField.setAccessible(true);
            declaredField.set(null, objNewProxyInstance);
            enabled = true;
            checked = true;
        } catch (Exception e) {
            throw new IllegalStateException("Could not prepare the shell native View host", e);
        }
    }

    public static synchronized WindowManager wrap(Context context, WindowManager windowManager) {
        prepare();
        if (!enabled) {
            return WindowLayers.wrapLegacy(WindowCapturePolicy.wrap(windowManager));
        }
        if (instance == null) {
            instance = new ShellWindowManager(context, windowManager);
            proxy = (WindowManager) Proxy.newProxyInstance(WindowManager.class.getClassLoader(), new Class[]{WindowManager.class}, instance);
        }
        return proxy;
    }

    public static boolean bringToFront(final View view) {
        ShellWindowManager shellWindowManager;
        if (!enabled || (shellWindowManager = instance) == null) {
            return false;
        }
        try {
            shellWindowManager.onMain(new Action() { // from class: com.autogo.server.Utils.ShellWindowManager$$ExternalSyntheticLambda1
                @Override // com.autogo.server.Utils.ShellWindowManager.Action
                public final void run() throws Exception {
                    ShellWindowManager.lambda$bringToFront$0(view);
                }
            });
            return true;
        } catch (Exception e) {
            Log.e("AutoGoShellUI", "Could not activate preview", e);
            return true;
        }
    }

    static /* synthetic */ void lambda$bringToFront$0(View view) throws Exception {
        HostedWindow hostedWindowRequire = instance.require(view);
        int iPriority = WindowLayers.priority(view);
        for (HostedWindow hostedWindow : instance.ordered) {
            if (WindowLayers.priority(hostedWindow.view) == iPriority && hostedWindow.layer > hostedWindowRequire.layer) {
                ShellWindowManager shellWindowManager = instance;
                int i = shellWindowManager.nextLayer;
                shellWindowManager.nextLayer = i + 1;
                hostedWindowRequire.layer = WindowLayers.layer(BASE_LAYER, iPriority, i);
                hostedWindowRequire.applySurface();
                return;
            }
        }
    }

    @Override // java.lang.reflect.InvocationHandler
    public Object invoke(Object obj, Method method, final Object[] objArr) throws Exception {
        String name = method.getName();
        name.hashCode();
        switch (name) {
            case "toString":
                return "AutoGoShellWindowManager";
            case "equals":
                return Boolean.valueOf(obj == objArr[0]);
            case "addView":
                onMain(new Action() { // from class: com.autogo.server.Utils.ShellWindowManager$$ExternalSyntheticLambda2
                    @Override // com.autogo.server.Utils.ShellWindowManager.Action
                    public final void run() throws Exception {
                        this.f$0.m0lambda$invoke$1$comautogoserverUtilsShellWindowManager(objArr);
                    }
                });
                return null;
            case "hashCode":
                return Integer.valueOf(System.identityHashCode(obj));
            case "removeViewImmediate":
            case "removeView":
                onMain(new Action() { // from class: com.autogo.server.Utils.ShellWindowManager$$ExternalSyntheticLambda4
                    @Override // com.autogo.server.Utils.ShellWindowManager.Action
                    public final void run() throws Exception {
                        this.f$0.m2lambda$invoke$3$comautogoserverUtilsShellWindowManager(objArr);
                    }
                });
                return null;
            case "updateViewLayout":
                onMain(new Action() { // from class: com.autogo.server.Utils.ShellWindowManager$$ExternalSyntheticLambda3
                    @Override // com.autogo.server.Utils.ShellWindowManager.Action
                    public final void run() throws Exception {
                        this.f$0.m1lambda$invoke$2$comautogoserverUtilsShellWindowManager(objArr);
                    }
                });
                return null;
            default:
                try {
                    return method.invoke(this.delegate, objArr);
                } catch (InvocationTargetException e) {
                    throw e.getCause();
                }
        }
    }

    /* renamed from: lambda$invoke$1$com-autogo-server-Utils-ShellWindowManager, reason: not valid java name */
    /* synthetic */ void m0lambda$invoke$1$comautogoserverUtilsShellWindowManager(Object[] objArr) throws Exception {
        add((View) objArr[0], (ViewGroup.LayoutParams) objArr[1]);
    }

    /* renamed from: lambda$invoke$2$com-autogo-server-Utils-ShellWindowManager, reason: not valid java name */
    /* synthetic */ void m1lambda$invoke$2$comautogoserverUtilsShellWindowManager(Object[] objArr) throws Exception {
        require((View) objArr[0]).update(copyParams((ViewGroup.LayoutParams) objArr[1]));
    }

    /* renamed from: lambda$invoke$3$com-autogo-server-Utils-ShellWindowManager, reason: not valid java name */
    /* synthetic */ void m2lambda$invoke$3$comautogoserverUtilsShellWindowManager(Object[] objArr) throws Exception {
        remove((View) objArr[0]);
    }

    private void onMain(final Action action) throws Exception {
        if (Looper.myLooper() == Looper.getMainLooper()) {
            action.run();
            return;
        }
        final CountDownLatch countDownLatch = new CountDownLatch(1);
        final Throwable[] thArr = new Throwable[1];
        if (!this.main.post(new Runnable() { // from class: com.autogo.server.Utils.ShellWindowManager$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                ShellWindowManager.lambda$onMain$4(action, thArr, countDownLatch);
            }
        })) {
            throw new IllegalStateException("Main Looper has stopped");
        }
        boolean z = false;
        while (true) {
            try {
                countDownLatch.await();
                break;
            } catch (InterruptedException unused) {
                z = true;
            } catch (Throwable th) {
                if (z) {
                    Thread.currentThread().interrupt();
                }
                throw th;
            }
        }
        if (z) {
            Thread.currentThread().interrupt();
        }
        Throwable th2 = thArr[0];
        if (th2 instanceof Error) {
            throw ((Error) th2);
        }
        if (th2 != null) {
            throw ((Exception) th2);
        }
    }

    static /* synthetic */ void lambda$onMain$4(Action action, Throwable[] thArr, CountDownLatch countDownLatch) {
        try {
            action.run();
        } finally {
            try {
            } finally {
            }
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static WindowManager.LayoutParams copyParams(ViewGroup.LayoutParams layoutParams) {
        if (!(layoutParams instanceof WindowManager.LayoutParams)) {
            throw new IllegalArgumentException("WindowManager.LayoutParams required");
        }
        WindowManager.LayoutParams layoutParams2 = new WindowManager.LayoutParams();
        layoutParams2.copyFrom((WindowManager.LayoutParams) layoutParams);
        if (layoutParams2.type < 2000 || layoutParams2.type > 2999) {
            throw new UnsupportedOperationException("Shell native View host supports overlay windows only");
        }
        return layoutParams2;
    }

    private HostedWindow require(View view) {
        HostedWindow hostedWindow = this.windows.get(view);
        if (hostedWindow != null) {
            return hostedWindow;
        }
        throw new IllegalArgumentException("View is not attached to this window manager");
    }

    private void add(View view, ViewGroup.LayoutParams layoutParams) throws Exception {
        HostedWindow hostedWindow;
        if (this.windows.containsKey(view) || view.getParent() != null) {
            throw new IllegalStateException("View already has a parent");
        }
        HostedWindow hostedWindow2 = null;
        try {
            hostedWindow = new HostedWindow(view, copyParams(layoutParams));
        } catch (Exception e) {
            e = e;
        }
        try {
            this.windows.put(view, hostedWindow);
            this.ordered.add(hostedWindow);
            if (this.ordered.size() == 1) {
                ((DisplayManager) this.context.getSystemService("display")).registerDisplayListener(this.displayListener, this.main);
            }
        } catch (Exception e2) {
            e = e2;
            hostedWindow2 = hostedWindow;
            if (hostedWindow2 != null) {
                this.windows.remove(view);
                this.ordered.remove(hostedWindow2);
                hostedWindow2.release();
            }
            throw e;
        }
    }

    private void remove(View view) throws Exception {
        HostedWindow hostedWindowRequire = require(view);
        this.windows.remove(view);
        this.ordered.remove(hostedWindowRequire);
        hostedWindowRequire.release();
        if (this.ordered.isEmpty()) {
            ((DisplayManager) this.context.getSystemService("display")).unregisterDisplayListener(this.displayListener);
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static Object call(Object obj, String str, Class<?>[] clsArr, Object... objArr) throws Exception {
        Method method = obj.getClass().getMethod(str, clsArr);
        method.setAccessible(true);
        return method.invoke(obj, objArr);
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static void closeTransaction(Object obj) {
        try {
            call(obj, "close", new Class[0], new Object[0]);
        } catch (Exception unused) {
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    final class HostedWindow {
        Object contentSurface;
        final Rect frame = new Rect();
        Object host;
        int layer;
        WindowManager.LayoutParams params;
        final Object surface;
        final Class<?> surfaceType;
        final Class<?> transactionType;
        final View view;

        HostedWindow(View view, WindowManager.LayoutParams layoutParams) throws Exception {
            Object objNewInstance;
            Class<?> cls = Class.forName("android.view.SurfaceControl");
            this.surfaceType = cls;
            this.transactionType = Class.forName("android.view.SurfaceControl$Transaction");
            this.view = view;
            this.layer = WindowLayers.layer(ShellWindowManager.BASE_LAYER, WindowLayers.priority(view), ShellWindowManager.access$208(ShellWindowManager.this));
            char c = 0;
            Object objNewInstance2 = Class.forName("android.view.SurfaceControl$Builder").getConstructor(new Class[0]).newInstance(new Object[0]);
            char c2 = 1;
            ShellWindowManager.call(objNewInstance2, "setName", new Class[]{String.class}, "AutoGoShellNativeView-" + this.layer);
            ShellWindowManager.call(objNewInstance2, "setContainerLayer", new Class[0], new Object[0]);
            Object objCall = ShellWindowManager.call(objNewInstance2, "build", new Class[0], new Object[0]);
            this.surface = objCall;
            try {
                Object objNewInstance3 = Class.forName("android.view.SurfaceControl$Builder").getConstructor(new Class[0]).newInstance(new Object[0]);
                ShellWindowManager.call(objNewInstance3, "setName", new Class[]{String.class}, "AutoGoWindowContent-" + this.layer);
                ShellWindowManager.call(objNewInstance3, "setContainerLayer", new Class[0], new Object[0]);
                ShellWindowManager.call(objNewInstance3, "setParent", new Class[]{cls}, objCall);
                this.contentSurface = ShellWindowManager.call(objNewInstance3, "build", new Class[0], new Object[0]);
                Class<?> cls2 = Class.forName("android.view.WindowlessWindowManager");
                Constructor<?>[] constructors = cls2.getConstructors();
                int length = constructors.length;
                int i = 0;
                while (true) {
                    if (i >= length) {
                        objNewInstance = null;
                        break;
                    }
                    Constructor<?> constructor = constructors[i];
                    if (constructor.getParameterCount() == 3) {
                        objNewInstance = constructor.newInstance(ShellWindowManager.this.context.getResources().getConfiguration(), this.contentSurface, null);
                        break;
                    }
                    i++;
                }
                if (objNewInstance == null) {
                    throw new NoSuchMethodException("WindowlessWindowManager constructor");
                }
                Constructor<?>[] constructors2 = Class.forName("android.view.SurfaceControlViewHost").getConstructors();
                int length2 = constructors2.length;
                int i2 = 0;
                while (i2 < length2) {
                    Constructor<?> constructor2 = constructors2[i2];
                    Class<?>[] parameterTypes = constructor2.getParameterTypes();
                    if (parameterTypes.length >= 3 && parameterTypes[c] == Context.class && parameterTypes[c2] == Display.class && parameterTypes[2] == cls2) {
                        if (parameterTypes.length == 3) {
                            this.host = constructor2.newInstance(ShellWindowManager.this.hostContext, ShellWindowManager.this.display, objNewInstance);
                        } else if (parameterTypes.length == 4 && parameterTypes[3] == String.class) {
                            this.host = constructor2.newInstance(ShellWindowManager.this.hostContext, ShellWindowManager.this.display, objNewInstance, "AutoGoShellNativeView");
                        } else if (parameterTypes.length == 4 && parameterTypes[3] == Boolean.TYPE) {
                            this.host = constructor2.newInstance(ShellWindowManager.this.hostContext, ShellWindowManager.this.display, objNewInstance, false);
                        }
                        if (this.host != null) {
                            break;
                        }
                    }
                    i2++;
                    c = 0;
                    c2 = 1;
                }
                if (this.host == null) {
                    throw new NoSuchMethodException("SurfaceControlViewHost constructor");
                }
                this.params = layoutParams;
                layoutFrame(layoutParams);
                WindowManager.LayoutParams layoutParamsHostedParams = hostedParams(layoutParams);
                HostedWindow unused = ShellWindowManager.attaching = this;
                try {
                    ShellWindowManager.call(this.host, "setView", new Class[]{View.class, WindowManager.LayoutParams.class}, view, layoutParamsHostedParams);
                    HostedWindow unused2 = ShellWindowManager.attaching = null;
                    applySurface();
                } catch (Throwable th) {
                    HostedWindow unused3 = ShellWindowManager.attaching = null;
                    throw th;
                }
            } catch (Exception e) {
                release();
                throw e;
            }
        }

        WindowManager.LayoutParams hostedParams(WindowManager.LayoutParams layoutParams) throws Exception {
            WindowManager.LayoutParams layoutParams2 = new WindowManager.LayoutParams();
            layoutParams2.copyFrom(layoutParams);
            layoutParams2.width = this.frame.width();
            layoutParams2.height = this.frame.height();
            layoutParams2.x = 0;
            layoutParams2.y = 0;
            layoutParams2.gravity = 51;
            layoutParams2.horizontalMargin = 0.0f;
            layoutParams2.verticalMargin = 0.0f;
            ((Rect) WindowManager.LayoutParams.class.getField("surfaceInsets").get(layoutParams2)).setEmpty();
            WindowManager.LayoutParams.class.getField("hasManualSurfaceInsets").setBoolean(layoutParams2, true);
            WindowManager.LayoutParams.class.getField("preservePreviousSurfaceInsets").setBoolean(layoutParams2, false);
            return layoutParams2;
        }

        void layoutFrame(WindowManager.LayoutParams layoutParams) {
            int measuredWidth;
            int measuredHeight;
            Point point = new Point();
            ShellWindowManager.this.display.getRealSize(point);
            int iMax = Math.max(1, point.x);
            int iMax2 = Math.max(1, point.y);
            this.view.measure(View.MeasureSpec.makeMeasureSpec(iMax, Integer.MIN_VALUE), View.MeasureSpec.makeMeasureSpec(iMax2, Integer.MIN_VALUE));
            if (layoutParams.width == -1) {
                measuredWidth = iMax;
            } else {
                measuredWidth = layoutParams.width == -2 ? this.view.getMeasuredWidth() : layoutParams.width;
            }
            if (layoutParams.height == -1) {
                measuredHeight = iMax2;
            } else {
                measuredHeight = layoutParams.height == -2 ? this.view.getMeasuredHeight() : layoutParams.height;
            }
            if ((layoutParams.flags & 512) == 0) {
                measuredWidth = Math.min(measuredWidth, iMax);
                measuredHeight = Math.min(measuredHeight, iMax2);
            }
            Gravity.apply(layoutParams.gravity == 0 ? 51 : layoutParams.gravity, Math.max(1, measuredWidth), Math.max(1, measuredHeight), new Rect(0, 0, iMax, iMax2), layoutParams.x + ((int) (layoutParams.horizontalMargin * iMax)), layoutParams.y + ((int) (layoutParams.verticalMargin * iMax2)), this.frame);
        }

        void update(WindowManager.LayoutParams layoutParams) throws Exception {
            WindowManager.LayoutParams layoutParamsCopyParams = ShellWindowManager.copyParams(layoutParams);
            this.params = layoutParamsCopyParams;
            layoutFrame(layoutParamsCopyParams);
            ShellWindowManager.call(this.host, "relayout", new Class[]{WindowManager.LayoutParams.class}, hostedParams(this.params));
            applySurface();
        }

        void applySurface() throws Exception {
            Object objNewInstance = this.transactionType.getConstructor(new Class[0]).newInstance(new Object[0]);
            try {
                ShellWindowManager.call(objNewInstance, "setLayerStack", new Class[]{this.surfaceType, Integer.TYPE}, this.surface, (Integer) ShellWindowManager.call(ShellWindowManager.this.display, "getLayerStack", new Class[0], new Object[0]));
                ShellWindowManager.call(objNewInstance, "setLayer", new Class[]{this.surfaceType, Integer.TYPE}, this.surface, Integer.valueOf(this.layer));
                ShellWindowManager.call(objNewInstance, "setAlpha", new Class[]{this.surfaceType, Float.TYPE}, this.surface, Float.valueOf(Math.max(0.0f, Math.min(1.0f, this.params.alpha))));
                ShellWindowManager.call(objNewInstance, "setPosition", new Class[]{this.surfaceType, Float.TYPE, Float.TYPE}, this.surface, Float.valueOf(this.frame.left), Float.valueOf(this.frame.top));
                ShellWindowManager.call(objNewInstance, "setCrop", new Class[]{this.surfaceType, Rect.class}, this.surface, new Rect(0, 0, this.frame.width(), this.frame.height()));
                ShellWindowManager.call(objNewInstance, "show", new Class[]{this.surfaceType}, this.contentSurface);
                ShellWindowManager.call(objNewInstance, "show", new Class[]{this.surfaceType}, this.surface);
                ShellWindowManager.call(objNewInstance, "apply", new Class[0], new Object[0]);
                ShellWindowManager.INPUT.updateWindow(this);
                ShellWindowManager.this.mirrors.update(this.contentSurface, this.layer, this.params.flags, this.frame.left, this.frame.top, this.frame.width(), this.frame.height(), this.params.alpha);
            } finally {
                ShellWindowManager.closeTransaction(objNewInstance);
            }
        }

        void release() throws IllegalAccessException, InstantiationException, IllegalArgumentException, InvocationTargetException {
            Object objNewInstance;
            if (this.contentSurface != null) {
                ShellWindowManager.this.mirrors.remove(this.contentSurface);
            }
            try {
                Object obj = this.host;
                if (obj != null) {
                    ShellWindowManager.call(obj, BuildConfig.BUILD_TYPE, new Class[0], new Object[0]);
                }
            } catch (Exception e) {
                Log.e("AutoGoShellUI", "View host cleanup failed", e);
            }
            ShellWindowManager.INPUT.removeWindow(this);
            try {
                objNewInstance = this.transactionType.getConstructor(new Class[0]).newInstance(new Object[0]);
            } catch (Exception unused) {
            }
            try {
                Object obj2 = this.contentSurface;
                if (obj2 != null) {
                    ShellWindowManager.call(objNewInstance, "remove", new Class[]{this.surfaceType}, obj2);
                }
                ShellWindowManager.call(objNewInstance, "remove", new Class[]{this.surfaceType}, this.surface);
                ShellWindowManager.call(objNewInstance, "apply", new Class[0], new Object[0]);
                ShellWindowManager.closeTransaction(objNewInstance);
                Object obj3 = this.contentSurface;
                if (obj3 != null) {
                    try {
                        ShellWindowManager.call(obj3, BuildConfig.BUILD_TYPE, new Class[0], new Object[0]);
                    } catch (Exception unused2) {
                    }
                    this.contentSurface = null;
                }
                try {
                    ShellWindowManager.call(this.surface, BuildConfig.BUILD_TYPE, new Class[0], new Object[0]);
                } catch (Exception unused3) {
                }
            } catch (Throwable th) {
                ShellWindowManager.closeTransaction(objNewInstance);
                throw th;
            }
        }
    }

    private static final class InputBridge implements InvocationHandler {
        private final Map<IBinder, Channel> byClient;
        private final IBinder sessionBinder;

        private InputBridge() {
            this.sessionBinder = new Binder();
            this.byClient = new HashMap();
        }

        void connect() {
            WindowInputChannels.checkAvailable();
        }

        @Override // java.lang.reflect.InvocationHandler
        public Object invoke(Object obj, Method method, Object[] objArr) throws Exception {
            String name = method.getName();
            name.hashCode();
            switch (name) {
                case "grantInputChannel":
                    if (hasChannelParams(method, objArr)) {
                        Object obj2 = objArr[0];
                        Object objNewInstance = Class.forName("android.view.InputChannel").getConstructor(new Class[0]).newInstance(new Object[0]);
                        try {
                            grant(((Integer) parameter(obj2, "displayId")).intValue(), parameter(obj2, "surface"), parameter(obj2, "clientToken"), ((Integer) parameter(obj2, "flags")).intValue(), ((Integer) parameter(obj2, "inputFeatures")).intValue(), ((Integer) parameter(obj2, "type")).intValue(), objNewInstance);
                            return objNewInstance;
                        } finally {
                        }
                    } else {
                        if (objArr == null || objArr.length != 12) {
                            throw new UnsupportedOperationException("Unsupported grantInputChannel signature: " + method);
                        }
                        grant(((Integer) objArr[0]).intValue(), objArr[1], objArr[2], ((Integer) objArr[4]).intValue(), ((Integer) objArr[6]).intValue(), ((Integer) objArr[7]).intValue(), objArr[11]);
                        return null;
                    }
                case "toString":
                    return "AutoGoLocalSurfaceSession";
                case "asBinder":
                    return this.sessionBinder;
                case "equals":
                    return Boolean.valueOf(obj == objArr[0]);
                case "remove":
                    Channel channel = this.byClient.get(binder(objArr[0]));
                    if (channel != null) {
                        remove(channel);
                    }
                    return null;
                case "addToDisplay":
                case "addToDisplayWithoutInputChannel":
                case "addToDisplayAsUser":
                    throw new UnsupportedOperationException("Use context WINDOW_SERVICE for shell overlay Views");
                case "hashCode":
                    return Integer.valueOf(System.identityHashCode(obj));
                case "updateInputChannel":
                    if (hasChannelParams(method, objArr)) {
                        Object obj3 = objArr[0];
                        update(parameter(obj3, "channelToken"), ((Integer) parameter(obj3, "flags")).intValue(), ((Integer) parameter(obj3, "inputFeatures")).intValue(), (Region) parameter(obj3, "region"));
                        return null;
                    }
                    if (objArr == null || objArr.length != 7) {
                        throw new UnsupportedOperationException("Unsupported updateInputChannel signature: " + method);
                    }
                    update(objArr[0], ((Integer) objArr[3]).intValue(), ((Integer) objArr[5]).intValue(), (Region) objArr[6]);
                    return null;
                default:
                    Class<?> returnType = method.getReturnType();
                    if (returnType == Boolean.TYPE) {
                        return false;
                    }
                    if (returnType == Integer.TYPE) {
                        return 0;
                    }
                    if (returnType == Long.TYPE) {
                        return 0L;
                    }
                    if (returnType == Float.TYPE) {
                        return Float.valueOf(0.0f);
                    }
                    return null;
            }
        }

        private static IBinder binder(Object obj) {
            return obj instanceof IBinder ? (IBinder) obj : ((IInterface) obj).asBinder();
        }

        private static boolean hasChannelParams(Method method, Object[] objArr) {
            return objArr != null && objArr.length == 1 && objArr[0] != null && method.getParameterTypes().length == 1 && "android.view.WindowInputChannelParams".equals(method.getParameterTypes()[0].getName());
        }

        private static Object parameter(Object obj, String str) throws Exception {
            return obj.getClass().getField(str).get(obj);
        }

        private void update(Object obj, int i, int i2, Region region) {
            for (Channel channel : this.byClient.values()) {
                if (channel.registrationToken.equals(obj)) {
                    channel.flags = i;
                    channel.inputFeatures = i2;
                    channel.region = region == null ? null : new Region(region);
                    channel.publish();
                    return;
                }
            }
        }

        private void grant(int i, Object obj, Object obj2, int i2, int i3, int i4, Object obj3) throws Exception {
            if (ShellWindowManager.attaching == null) {
                throw new UnsupportedOperationException("No shell overlay is being attached");
            }
            Channel channel = new Channel(binder(obj2), ShellWindowManager.attaching, i, i2, i3, i4);
            if (this.byClient.containsKey(channel.client)) {
                throw new IllegalStateException("Client already has a channel");
            }
            channel.registration = WindowInputChannels.attachToViewRoot(obj, channel.config(), obj3);
            try {
                channel.registrationToken = (IBinder) ShellWindowManager.call(obj3, "getToken", new Class[0], new Object[0]);
                this.byClient.put(channel.client, channel);
            } catch (Exception e) {
                try {
                    channel.registration.close();
                } catch (Exception e2) {
                    e.addSuppressed(e2);
                }
                throw e;
            }
        }

        void updateWindow(HostedWindow hostedWindow) {
            for (Channel channel : this.byClient.values()) {
                if (channel.window == hostedWindow) {
                    channel.publish();
                }
            }
        }

        void removeWindow(HostedWindow hostedWindow) {
            Iterator it = new ArrayList(this.byClient.values()).iterator();
            while (it.hasNext()) {
                Channel channel = (Channel) it.next();
                if (channel.window == hostedWindow) {
                    remove(channel);
                }
            }
        }

        private void remove(Channel channel) {
            try {
                try {
                    channel.registration.close();
                } catch (Exception e) {
                    Log.e("AutoGoShellUI", "Input channel cleanup failed", e);
                }
            } finally {
                this.byClient.remove(channel.client);
            }
        }

        private static final class Channel {
            final IBinder client;
            final int displayId;
            int flags;
            int inputFeatures;
            Region region;
            WindowInputChannels.Registration registration;
            IBinder registrationToken;
            final int type;
            final HostedWindow window;

            Channel(IBinder iBinder, HostedWindow hostedWindow, int i, int i2, int i3, int i4) {
                this.client = iBinder;
                this.window = hostedWindow;
                this.displayId = i;
                this.flags = i2;
                this.inputFeatures = i3;
                this.type = i4;
            }

            WindowInputChannels.Config config() {
                WindowInputChannels.Config config = new WindowInputChannels.Config(this.displayId, "AutoGoShellNativeView-" + this.window.layer, new Rect(0, 0, this.window.frame.width(), this.window.frame.height()));
                config.flags = this.flags;
                config.windowType = this.type;
                config.inputFeatures = this.inputFeatures;
                config.touchableRegion = this.region;
                return config;
            }

            void publish() {
                this.registration.update(config());
            }
        }
    }
}
