package com.autogo.server.window;

import android.R;
import android.graphics.Point;
import android.graphics.Region;
import android.graphics.SurfaceTexture;
import android.hardware.display.DisplayManager;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.MotionEvent;
import android.view.Surface;
import android.view.TextureView;
import android.view.View;
import android.view.WindowManager;
import com.autogo.server.Utils.ShellWindowManager;
import com.genymobile.scrcpy.FakeContext;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.ArrayDeque;
import java.util.Arrays;
import java.util.concurrent.Callable;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.concurrent.TimeUnit;
import java.util.function.Consumer;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class RenderWindowHost {
    private static final int EVENT_SIZE = 7;
    private static final Handler MAIN = new Handler(Looper.getMainLooper());
    private static final int MAX_EVENTS = 512;
    public static final int PROTOCOL_VERSION = 1;
    private static volatile Host current;

    private RenderWindowHost() {
    }

    public static int[] getDisplaySize() {
        WindowManager windowManager = (WindowManager) FakeContext.get().getSystemService("window");
        Point point = new Point();
        windowManager.getDefaultDisplay().getRealSize(point);
        return new int[]{point.x, point.y};
    }

    public static void create(final int i, final int i2) {
        if (Looper.myLooper() == Looper.getMainLooper()) {
            throw new IllegalStateException("Create/render the native window on a worker thread");
        }
        Host host = (Host) onMain(new Callable() { // from class: com.autogo.server.window.RenderWindowHost$$ExternalSyntheticLambda6
            @Override // java.util.concurrent.Callable
            public final Object call() {
                return RenderWindowHost.lambda$create$0(i, i2);
            }
        });
        try {
            if (!host.ready.await(10L, TimeUnit.SECONDS) || host.surface == null) {
                throw new IllegalStateException("Timed out waiting for the rendering Surface");
            }
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            destroy();
            throw new IllegalStateException("Interrupted creating render window", e);
        } catch (RuntimeException e2) {
            destroy();
            throw e2;
        }
    }

    static /* synthetic */ Host lambda$create$0(int i, int i2) throws Exception {
        if (current != null) {
            throw new IllegalStateException("Render window already exists");
        }
        Host host = new Host(i, i2);
        current = host;
        try {
            host.add();
            return host;
        } catch (Throwable th) {
            current = null;
            host.dispose();
            throw th;
        }
    }

    public static Surface acquireSurface() {
        Host host = current;
        if (host == null) {
            return null;
        }
        synchronized (host.lock) {
            if (!host.closing && host.surface != null && host.surface.isValid()) {
                host.leases++;
                return host.surface;
            }
            return null;
        }
    }

    public static void releaseSurface() {
        Host host = current;
        if (host == null) {
            return;
        }
        synchronized (host.lock) {
            if (host.leases <= 0) {
                throw new IllegalStateException("Unbalanced Surface lease");
            }
            host.leases--;
            host.lock.notifyAll();
        }
    }

    public static float[] drainEvents() {
        float[] fArr;
        Host host = current;
        if (host == null) {
            return new float[0];
        }
        synchronized (host.events) {
            fArr = new float[host.events.size() * EVENT_SIZE];
            int i = 0;
            while (!host.events.isEmpty()) {
                System.arraycopy(host.events.removeFirst(), 0, fArr, i, EVENT_SIZE);
                i += EVENT_SIZE;
            }
        }
        return fArr;
    }

    public static void setTouchableRegions(int[] iArr) {
        if (iArr == null || iArr.length % 4 != 0) {
            throw new IllegalArgumentException("Rectangles must contain groups of four coordinates");
        }
        if (iArr.length > 16384) {
            throw new IllegalArgumentException("Too many rectangles");
        }
        final Host host = current;
        if (host == null) {
            return;
        }
        final int[] iArr2 = (int[]) iArr.clone();
        MAIN.post(new Runnable() { // from class: com.autogo.server.window.RenderWindowHost$$ExternalSyntheticLambda4
            @Override // java.lang.Runnable
            public final void run() {
                RenderWindowHost.lambda$setTouchableRegions$1(host, iArr2);
            }
        });
    }

    static /* synthetic */ void lambda$setTouchableRegions$1(Host host, int[] iArr) {
        if (current != host || host.closing || Arrays.equals(host.rectangles, iArr)) {
            return;
        }
        host.rectangles = iArr;
        host.view.requestLayout();
    }

    public static void setImeState(final boolean z, final int i) {
        final Host host = current;
        if (host == null) {
            return;
        }
        MAIN.post(new Runnable() { // from class: com.autogo.server.window.RenderWindowHost$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                RenderWindowHost.lambda$setImeState$4(host, i, z);
            }
        });
    }

    static /* synthetic */ void lambda$setImeState$4(final Host host, int i, boolean z) {
        if (current != host || host.closing) {
            return;
        }
        host.imeFallbackTop = i;
        if (host.imeActive != z) {
            host.imeActive = z;
            host.view.requestLayout();
            if (z && Build.VERSION.SDK_INT >= 34) {
                try {
                    host.imeObserver = new ImeWindowObserver(new Consumer() { // from class: com.autogo.server.window.RenderWindowHost$$ExternalSyntheticLambda1
                        @Override // java.util.function.Consumer
                        public final void accept(Object obj) {
                            RenderWindowHost.MAIN.post(new Runnable() { // from class: com.autogo.server.window.RenderWindowHost$$ExternalSyntheticLambda2
                                @Override // java.lang.Runnable
                                public final void run() {
                                    RenderWindowHost.lambda$setImeState$2(host, iArr);
                                }
                            });
                        }
                    });
                    host.imeObserver.start();
                } catch (Throwable th) {
                    Log.w("AutoGoIme", "Using APK keyboard insets", th);
                    host.stopImeObserver();
                }
            } else if (!z) {
                host.stopImeObserver();
            }
        }
        host.updateImeRegion();
    }

    static /* synthetic */ void lambda$setImeState$2(Host host, int[] iArr) {
        if (current == host && !host.closing && host.imeActive) {
            host.imeObserved = iArr;
            host.updateImeRegion();
        }
    }

    public static int[] getImeOcclusion() {
        Host host = current;
        return host == null ? new int[0] : host.imeOcclusion;
    }

    public static void setVisible(final boolean z) {
        final Host host = current;
        if (host == null) {
            return;
        }
        MAIN.post(new Runnable() { // from class: com.autogo.server.window.RenderWindowHost$$ExternalSyntheticLambda5
            @Override // java.lang.Runnable
            public final void run() {
                RenderWindowHost.lambda$setVisible$5(host, z);
            }
        });
    }

    static /* synthetic */ void lambda$setVisible$5(Host host, boolean z) {
        if (current != host || host.closing || host.visible == z) {
            return;
        }
        host.visible = z;
        host.cancelInput();
        host.view.setVisibility(z ? 0 : 4);
        host.view.requestLayout();
    }

    public static void destroy() {
        onMain(new Callable() { // from class: com.autogo.server.window.RenderWindowHost$$ExternalSyntheticLambda3
            @Override // java.util.concurrent.Callable
            public final Object call() {
                return RenderWindowHost.lambda$destroy$6();
            }
        });
    }

    static /* synthetic */ Object lambda$destroy$6() throws Exception {
        Host host = current;
        if (host != null) {
            host.dispose();
            current = null;
        }
        return null;
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Host implements TextureView.SurfaceTextureListener, DisplayManager.DisplayListener {
        boolean added;
        boolean closing;
        final DisplayManager displays;
        boolean imeActive;
        int[] imeObserved;
        ImeWindowObserver imeObserver;
        Object insetsListener;
        int leases;
        final WindowManager.LayoutParams params;
        volatile Surface surface;
        final TextureView view;
        final WindowManager wm;
        final Object lock = new Object();
        final CountDownLatch ready = new CountDownLatch(1);
        final ArrayDeque<float[]> events = new ArrayDeque<>();
        boolean visible = true;
        int primaryPointer = -1;
        int[] rectangles = new int[0];
        int imeFallbackTop = -1;
        volatile int[] imeOcclusion = new int[0];

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayAdded(int i) {
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayRemoved(int i) {
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public void onSurfaceTextureSizeChanged(SurfaceTexture surfaceTexture, int i, int i2) {
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public void onSurfaceTextureUpdated(SurfaceTexture surfaceTexture) {
        }

        void stopImeObserver() {
            ImeWindowObserver imeWindowObserver = this.imeObserver;
            if (imeWindowObserver != null) {
                try {
                    imeWindowObserver.stop();
                } catch (Throwable unused) {
                }
                this.imeObserver = null;
            }
            this.imeObserved = null;
        }

        void updateImeRegion() {
            int[] iArr = new int[0];
            if (this.imeActive) {
                int[] iArr2 = this.imeObserved;
                if (iArr2 == null || iArr2.length <= 0) {
                    int i = this.imeFallbackTop;
                    if (i >= 0) {
                        iArr = new int[]{0, i, this.params.width, this.params.height};
                    }
                } else {
                    iArr = (int[]) iArr2.clone();
                }
            }
            if (iArr.length > 0) {
                int[] iArr3 = new int[2];
                this.view.getLocationOnScreen(iArr3);
                for (int i2 = 0; i2 < iArr.length; i2 += 4) {
                    iArr[i2] = iArr[i2] - iArr3[0];
                    int i3 = i2 + 1;
                    iArr[i3] = iArr[i3] - iArr3[1];
                    int i4 = i2 + 2;
                    iArr[i4] = iArr[i4] - iArr3[0];
                    int i5 = i2 + 3;
                    iArr[i5] = iArr[i5] - iArr3[1];
                }
            }
            if (Arrays.equals(iArr, this.imeOcclusion)) {
                return;
            }
            this.imeOcclusion = iArr;
            this.view.requestLayout();
        }

        Host(int i, int i2) throws Exception {
            if (i <= 0 || i2 <= 0) {
                throw new IllegalArgumentException("Positive window size required");
            }
            FakeContext fakeContext = FakeContext.get();
            this.wm = (WindowManager) fakeContext.getSystemService("window");
            this.displays = (DisplayManager) fakeContext.getSystemService("display");
            TextureView textureView = new TextureView(fakeContext);
            this.view = textureView;
            textureView.setOpaque(false);
            textureView.setSurfaceTextureListener(this);
            textureView.setOnTouchListener(new View.OnTouchListener() { // from class: com.autogo.server.window.RenderWindowHost$Host$$ExternalSyntheticLambda0
                @Override // android.view.View.OnTouchListener
                public final boolean onTouch(View view, MotionEvent motionEvent) {
                    return this.f$0.m20lambda$new$0$comautogoserverwindowRenderWindowHost$Host(view, motionEvent);
                }
            });
            textureView.setOnGenericMotionListener(new View.OnGenericMotionListener() { // from class: com.autogo.server.window.RenderWindowHost$Host$$ExternalSyntheticLambda1
                @Override // android.view.View.OnGenericMotionListener
                public final boolean onGenericMotion(View view, MotionEvent motionEvent) {
                    return this.f$0.m21lambda$new$1$comautogoserverwindowRenderWindowHost$Host(view, motionEvent);
                }
            });
            WindowManager.LayoutParams layoutParams = new WindowManager.LayoutParams(i, i2, Build.VERSION.SDK_INT >= 26 ? 2038 : 2003, R.id.hdr, -3);
            this.params = layoutParams;
            layoutParams.gravity = 51;
            layoutParams.packageName = fakeContext.getPackageName();
            layoutParams.setTitle("AutoGoRenderWindow");
            layoutParams.windowAnimations = 0;
            ShellWindowManager.configureTrustedOverlay(fakeContext, layoutParams);
            final Class<?> cls = Class.forName("android.view.ViewTreeObserver$OnComputeInternalInsetsListener");
            this.insetsListener = Proxy.newProxyInstance(cls.getClassLoader(), new Class[]{cls}, new InvocationHandler() { // from class: com.autogo.server.window.RenderWindowHost$Host$$ExternalSyntheticLambda2
                @Override // java.lang.reflect.InvocationHandler
                public final Object invoke(Object obj, Method method, Object[] objArr) {
                    return this.f$0.m22lambda$new$2$comautogoserverwindowRenderWindowHost$Host(obj, method, objArr);
                }
            });
            if (WindowCapturePolicy.usesLegacyOwnedSurfaces()) {
                textureView.addOnAttachStateChangeListener(new View.OnAttachStateChangeListener() { // from class: com.autogo.server.window.RenderWindowHost.Host.1
                    @Override // android.view.View.OnAttachStateChangeListener
                    public void onViewDetachedFromWindow(View view) {
                    }

                    @Override // android.view.View.OnAttachStateChangeListener
                    public void onViewAttachedToWindow(View view) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
                        try {
                            view.getViewTreeObserver().getClass().getMethod("addOnComputeInternalInsetsListener", cls).invoke(view.getViewTreeObserver(), Host.this.insetsListener);
                            view.requestLayout();
                        } catch (ReflectiveOperationException e) {
                            throw new IllegalStateException(e);
                        }
                    }
                });
            } else {
                textureView.getViewTreeObserver().getClass().getMethod("addOnComputeInternalInsetsListener", cls).invoke(textureView.getViewTreeObserver(), this.insetsListener);
            }
        }

        /* renamed from: lambda$new$0$com-autogo-server-window-RenderWindowHost$Host, reason: not valid java name */
        /* synthetic */ boolean m20lambda$new$0$comautogoserverwindowRenderWindowHost$Host(View view, MotionEvent motionEvent) {
            record(motionEvent);
            return true;
        }

        /* renamed from: lambda$new$1$com-autogo-server-window-RenderWindowHost$Host, reason: not valid java name */
        /* synthetic */ boolean m21lambda$new$1$comautogoserverwindowRenderWindowHost$Host(View view, MotionEvent motionEvent) {
            record(motionEvent);
            return true;
        }

        /* renamed from: lambda$new$2$com-autogo-server-window-RenderWindowHost$Host, reason: not valid java name */
        /* synthetic */ Object m22lambda$new$2$comautogoserverwindowRenderWindowHost$Host(Object obj, Method method, Object[] objArr) throws Throwable {
            int i;
            int i2;
            if ("hashCode".equals(method.getName())) {
                return Integer.valueOf(System.identityHashCode(obj));
            }
            int i3 = 0;
            if ("equals".equals(method.getName())) {
                return Boolean.valueOf(obj == objArr[0]);
            }
            if ("toString".equals(method.getName())) {
                return "AutoGoRenderInsets";
            }
            if (!"onComputeInternalInsets".equals(method.getName())) {
                return null;
            }
            Object obj2 = objArr[0];
            obj2.getClass().getMethod("setTouchableInsets", Integer.TYPE).invoke(obj2, 3);
            Region region = (Region) obj2.getClass().getField("touchableRegion").get(obj2);
            region.setEmpty();
            if (!this.visible || this.closing) {
                return null;
            }
            if (this.imeActive) {
                region.set(0, 0, this.params.width, this.params.height);
            }
            int i4 = 0;
            while (true) {
                int[] iArr = this.rectangles;
                if (i4 >= iArr.length) {
                    break;
                }
                int i5 = iArr[i4 + 2];
                int i6 = iArr[i4];
                if (i5 > i6 && (i = iArr[i4 + 3]) > (i2 = iArr[i4 + 1])) {
                    region.op(i6, i2, i5, i, Region.Op.UNION);
                }
                i4 += 4;
            }
            int[] iArr2 = this.imeOcclusion;
            while (true) {
                int i7 = i3 + 3;
                if (i7 >= iArr2.length) {
                    return null;
                }
                region.op(iArr2[i3], iArr2[i3 + 1], iArr2[i3 + 2], iArr2[i7], Region.Op.DIFFERENCE);
                i3 += 4;
            }
        }

        void add() {
            this.wm.addView(this.view, this.params);
            this.added = true;
            this.displays.registerDisplayListener(this, RenderWindowHost.MAIN);
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayChanged(int i) {
            if (i != 0 || this.closing) {
                return;
            }
            Point point = new Point();
            this.wm.getDefaultDisplay().getRealSize(point);
            if (point.x <= 0 || point.y <= 0) {
                return;
            }
            if (this.params.width == point.x && this.params.height == point.y) {
                return;
            }
            this.params.width = point.x;
            this.params.height = point.y;
            cancelInput();
            this.wm.updateViewLayout(this.view, this.params);
        }

        private void record(MotionEvent motionEvent) {
            int i;
            if (!this.visible || this.closing) {
                return;
            }
            int actionMasked = motionEvent.getActionMasked();
            if (motionEvent.getPointerCount() == 0) {
                cancelInput();
                return;
            }
            boolean z = (motionEvent.getSource() & 8194) == 8194;
            int actionIndex = motionEvent.getActionIndex();
            if (!z) {
                if (actionMasked == 0) {
                    this.primaryPointer = motionEvent.getPointerId(actionIndex);
                }
                if (actionMasked == 5) {
                    return;
                }
                if (actionMasked == 6) {
                    if (motionEvent.getPointerId(actionIndex) != this.primaryPointer) {
                        return;
                    } else {
                        actionMasked = 1;
                    }
                } else {
                    int iFindPointerIndex = motionEvent.findPointerIndex(this.primaryPointer);
                    if (iFindPointerIndex >= 0) {
                        actionIndex = iFindPointerIndex;
                    } else if (actionMasked != 3) {
                        return;
                    }
                }
            }
            if (z) {
                i = 0;
            } else {
                i = motionEvent.getToolType(actionIndex) == 2 ? 2 : 1;
            }
            enqueue(new float[]{actionMasked, motionEvent.getX(actionIndex), motionEvent.getY(actionIndex), z ? motionEvent.getButtonState() : (actionMasked == 1 || actionMasked == 3) ? 0 : 1, motionEvent.getAxisValue(9), motionEvent.getAxisValue(10), i});
            if (z) {
                return;
            }
            if (actionMasked == 1 || actionMasked == 3) {
                this.primaryPointer = -1;
            }
        }

        private void enqueue(float[] fArr) {
            synchronized (this.events) {
                if (this.events.size() >= RenderWindowHost.MAX_EVENTS) {
                    this.events.clear();
                    this.events.add(new float[]{3.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 1.0f});
                }
                this.events.add(fArr);
            }
        }

        void cancelInput() {
            this.primaryPointer = -1;
            enqueue(new float[]{3.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 1.0f});
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public void onSurfaceTextureAvailable(SurfaceTexture surfaceTexture, int i, int i2) {
            synchronized (this.lock) {
                if (!this.closing) {
                    this.surface = new Surface(surfaceTexture);
                }
            }
            this.ready.countDown();
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public boolean onSurfaceTextureDestroyed(SurfaceTexture surfaceTexture) {
            boolean z;
            synchronized (this.lock) {
                Surface surface = this.surface;
                this.surface = null;
                z = false;
                while (this.leases != 0) {
                    try {
                        this.lock.wait();
                    } catch (InterruptedException unused) {
                        z = true;
                    }
                }
                if (surface != null) {
                    surface.release();
                }
            }
            if (z) {
                Thread.currentThread().interrupt();
            }
            cancelInput();
            return true;
        }

        void dispose() {
            stopImeObserver();
            synchronized (this.lock) {
                if (this.leases != 0) {
                    throw new IllegalStateException("Release the native Surface lease before destroy");
                }
                this.closing = true;
            }
            this.displays.unregisterDisplayListener(this);
            if (this.added) {
                this.wm.removeViewImmediate(this.view);
                this.added = false;
            }
            synchronized (this.lock) {
                if (this.surface != null) {
                    this.surface.release();
                    this.surface = null;
                }
            }
            this.ready.countDown();
            synchronized (this.events) {
                this.events.clear();
            }
        }
    }

    private static <T> T onMain(Callable<T> callable) {
        if (Looper.myLooper() == Looper.getMainLooper()) {
            try {
                return callable.call();
            } catch (Exception e) {
                throw failure(e);
            }
        }
        FutureTask futureTask = new FutureTask(callable);
        if (!MAIN.post(futureTask)) {
            throw new IllegalStateException("Main Looper has stopped");
        }
        boolean z = false;
        while (true) {
            try {
                try {
                    break;
                } finally {
                    if (z) {
                        Thread.currentThread().interrupt();
                    }
                }
            } catch (InterruptedException unused) {
                z = true;
            } catch (ExecutionException e2) {
                throw failure(e2.getCause());
            }
        }
        return (T) futureTask.get();
    }

    private static RuntimeException failure(Throwable th) {
        if (th instanceof Error) {
            throw ((Error) th);
        }
        return th instanceof RuntimeException ? (RuntimeException) th : new IllegalStateException(th);
    }
}
