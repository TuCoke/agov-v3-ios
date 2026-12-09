package com.autogo.server.window;

import android.graphics.Rect;
import android.graphics.Region;
import android.os.Binder;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.Parcel;
import android.os.Process;
import com.ags.BuildConfig;
import java.lang.reflect.InvocationTargetException;
import java.util.concurrent.Callable;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.concurrent.atomic.AtomicLong;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class WindowInputChannels {
    private static final String DESCRIPTOR = "android.os.IInputFlinger";
    private static final AtomicLong NEXT_ID = new AtomicLong(1);
    private static final ConcurrentHashMap<Integer, Registration> REGISTRATIONS = new ConcurrentHashMap<>();
    private static final String TAG = "AutoGoShellInput";

    private WindowInputChannels() {
    }

    public static final class Config {
        public final int displayId;
        public final Rect frame;
        public int inputFeatures;
        public final String name;
        public Region touchableRegion;
        public int flags = 40;
        public int windowType = 2038;

        public Config(int i, String str, Rect rect) {
            if (rect == null) {
                throw new IllegalArgumentException("frame is required");
            }
            this.displayId = i;
            this.name = str;
            this.frame = new Rect(rect);
        }

        /* JADX INFO: Access modifiers changed from: private */
        public Config snapshot() {
            String str;
            if (this.displayId < 0 || (str = this.name) == null || str.isEmpty() || this.frame.isEmpty()) {
                throw new IllegalArgumentException("displayId, name and non-empty local frame required");
            }
            if ((this.inputFeatures & 1) != 0) {
                throw new IllegalArgumentException("NO_INPUT_CHANNEL cannot be used by a receiver");
            }
            Config config = new Config(this.displayId, this.name, this.frame);
            config.flags = this.flags;
            config.windowType = this.windowType;
            config.inputFeatures = this.inputFeatures;
            config.touchableRegion = this.touchableRegion == null ? null : new Region(this.touchableRegion);
            return config;
        }
    }

    public static boolean isSupportedIdentity() {
        return Build.VERSION.SDK_INT >= 34 && (Process.myUid() == 2000 || Process.myUid() == 0);
    }

    public static void checkAvailable() {
        if (!isSupportedIdentity()) {
            throw new UnsupportedOperationException("WindowInputChannels requires Android 14+ and shell/root identity");
        }
        Api.INSTANCE.service();
    }

    public static Registration attachToViewRoot(Object obj, Config config, Object obj2) {
        if (obj2 == null) {
            throw new IllegalArgumentException("outInputChannel is required");
        }
        Looper looperMyLooper = Looper.myLooper();
        if (looperMyLooper == null) {
            throw new IllegalStateException("ViewRoot registration requires a Looper");
        }
        return register(obj, config, looperMyLooper, obj2);
    }

    private static Registration register(final Object obj, Config config, final Looper looper, final Object obj2) {
        checkAvailable();
        if (config != null && looper != null) {
            final Config configSnapshot = config.snapshot();
            return (Registration) onLooper(looper, new Callable() { // from class: com.autogo.server.window.WindowInputChannels$$ExternalSyntheticLambda0
                @Override // java.util.concurrent.Callable
                public final Object call() {
                    return WindowInputChannels.lambda$register$0(obj, configSnapshot, looper, obj2);
                }
            });
        }
        throw new IllegalArgumentException("config and looper required");
    }

    static /* synthetic */ Registration lambda$register$0(Object obj, Config config, Looper looper, Object obj2) throws Exception {
        Api api = Api.INSTANCE;
        if (!api.surfaceClass.isInstance(obj)) {
            throw new IllegalArgumentException("Expected a Java SurfaceControl object");
        }
        if (!((Boolean) api.call(obj, "isValid", new Class[0], new Object[0])).booleanValue()) {
            throw new IllegalArgumentException("SurfaceControl has been released");
        }
        int iIntValue = ((Integer) api.call(obj, "getLayerId", new Class[0], new Object[0])).intValue();
        Object objNewInstance = api.surfaceClass.getConstructor(api.surfaceClass, String.class).newInstance(obj, TAG);
        Registration registration = new Registration(objNewInstance, iIntValue, config, looper);
        if (REGISTRATIONS.putIfAbsent(Integer.valueOf(registration.layerId), registration) != null) {
            api.call(objNewInstance, BuildConfig.BUILD_TYPE, new Class[0], new Object[0]);
            throw new IllegalStateException("This surface already owns an AutoGo input channel");
        }
        try {
            registration.start(obj2);
            return registration;
        } catch (Throwable th) {
            try {
                registration.closeInternal();
            } catch (Throwable th2) {
                th.addSuppressed(th2);
            }
            if (th instanceof Error) {
                throw th;
            }
            throw asRuntime(th);
        }
    }

    public static final class Registration implements AutoCloseable {
        private final IBinder applicationToken;
        private volatile boolean closed;
        private Config config;
        private final long id;
        private final int layerId;
        private final Looper looper;
        private final Object surface;
        private IBinder token;

        private Registration(Object obj, int i, Config config, Looper looper) {
            this.id = WindowInputChannels.NEXT_ID.getAndIncrement();
            this.applicationToken = new Binder();
            this.surface = obj;
            this.layerId = i;
            this.config = config;
            this.looper = looper;
        }

        /* JADX INFO: Access modifiers changed from: private */
        public void start(Object obj) throws Exception {
            Api api = Api.INSTANCE;
            Object objCreateChannel = api.createChannel(this.config.name + "-" + this.id);
            try {
                IBinder iBinder = (IBinder) api.call(objCreateChannel, "getToken", new Class[0], new Object[0]);
                this.token = iBinder;
                if (iBinder == null) {
                    throw new IllegalStateException("InputFlinger returned an empty channel");
                }
                if (!api.channelClass.isInstance(obj)) {
                    throw new IllegalArgumentException("Expected framework outInputChannel");
                }
                api.call(objCreateChannel, "copyTo", new Class[]{api.channelClass}, obj);
                api.publish(this.surface, this.token, this.applicationToken, this.config, false);
                api.call(objCreateChannel, "dispose", new Class[0], new Object[0]);
            } catch (Throwable th) {
                api.call(objCreateChannel, "dispose", new Class[0], new Object[0]);
                throw th;
            }
        }

        public void update(Config config) {
            if (config != null) {
                final Config configSnapshot = config.snapshot();
                WindowInputChannels.onLooper(this.looper, new Callable() { // from class: com.autogo.server.window.WindowInputChannels$Registration$$ExternalSyntheticLambda0
                    @Override // java.util.concurrent.Callable
                    public final Object call() {
                        return this.f$0.m24x7cb7fcfe(configSnapshot);
                    }
                });
                return;
            }
            throw new IllegalArgumentException("config is required");
        }

        /* renamed from: lambda$update$0$com-autogo-server-window-WindowInputChannels$Registration, reason: not valid java name */
        /* synthetic */ Object m24x7cb7fcfe(Config config) throws Exception {
            if (this.closed) {
                throw new IllegalStateException("Input registration is closed");
            }
            if (config.displayId != this.config.displayId) {
                throw new IllegalArgumentException("Close and re-register when changing displays");
            }
            Api.INSTANCE.publish(this.surface, this.token, this.applicationToken, config, false);
            this.config = config;
            return null;
        }

        @Override // java.lang.AutoCloseable
        public void close() {
            WindowInputChannels.onLooper(this.looper, new Callable() { // from class: com.autogo.server.window.WindowInputChannels$Registration$$ExternalSyntheticLambda1
                @Override // java.util.concurrent.Callable
                public final Object call() {
                    return this.f$0.m23x6dd6eed4();
                }
            });
        }

        /* renamed from: lambda$close$1$com-autogo-server-window-WindowInputChannels$Registration, reason: not valid java name */
        /* synthetic */ Object m23x6dd6eed4() throws Exception {
            closeInternal();
            return null;
        }

        /* JADX INFO: Access modifiers changed from: private */
        /* JADX WARN: Removed duplicated region for block: B:21:0x004b A[PHI: r0
  0x004b: PHI (r0v5 'th' java.lang.Error) = (r0v3 'th' java.lang.Error), (r0v9 'th' java.lang.Error) binds: [B:32:0x0073, B:20:0x0049] A[DONT_GENERATE, DONT_INLINE]] */
        /* JADX WARN: Removed duplicated region for block: B:22:0x004d A[PHI: r0 r2
  0x004d: PHI (r0v4 'th' java.lang.Error) = (r0v3 'th' java.lang.Error), (r0v9 'th' java.lang.Error) binds: [B:32:0x0073, B:20:0x0049] A[DONT_GENERATE, DONT_INLINE]
  0x004d: PHI (r2v4 'th' java.lang.Error) = (r2v2 'th' java.lang.Error), (r2v1 'th' java.lang.Error) binds: [B:32:0x0073, B:20:0x0049] A[DONT_GENERATE, DONT_INLINE]] */
        /* JADX WARN: Removed duplicated region for block: B:36:0x007a  */
        /* JADX WARN: Removed duplicated region for block: B:40:0x0082  */
        /*
            Code decompiled incorrectly, please refer to instructions dump.
            To view partially-correct add '--show-bad-code' argument
        */
        public void closeInternal() throws java.lang.Exception {
            /*
                r10 = this;
                java.lang.String r0 = "release"
                boolean r1 = r10.closed
                if (r1 == 0) goto L7
                return
            L7:
                r1 = 1
                r10.closed = r1
                com.autogo.server.window.WindowInputChannels$Api r1 = com.autogo.server.window.WindowInputChannels.Api.INSTANCE
                r8 = 0
                r9 = 0
                android.os.IBinder r2 = r10.token     // Catch: java.lang.Throwable -> L34
                if (r2 == 0) goto L32
                java.lang.Object r2 = r10.surface     // Catch: java.lang.Throwable -> L34
                java.lang.String r3 = "isValid"
                java.lang.Class[] r4 = new java.lang.Class[r9]     // Catch: java.lang.Throwable -> L34
                java.lang.Object[] r5 = new java.lang.Object[r9]     // Catch: java.lang.Throwable -> L34
                java.lang.Object r2 = r1.call(r2, r3, r4, r5)     // Catch: java.lang.Throwable -> L34
                java.lang.Boolean r2 = (java.lang.Boolean) r2     // Catch: java.lang.Throwable -> L34
                boolean r2 = r2.booleanValue()     // Catch: java.lang.Throwable -> L34
                if (r2 == 0) goto L32
                java.lang.Object r3 = r10.surface     // Catch: java.lang.Throwable -> L34
                android.os.IBinder r5 = r10.applicationToken     // Catch: java.lang.Throwable -> L34
                com.autogo.server.window.WindowInputChannels$Config r6 = r10.config     // Catch: java.lang.Throwable -> L34
                r7 = 1
                r4 = 0
                r2 = r1
                r2.publish(r3, r4, r5, r6, r7)     // Catch: java.lang.Throwable -> L34
            L32:
                r2 = r8
                goto L35
            L34:
                r2 = move-exception
            L35:
                android.os.IBinder r3 = r10.token     // Catch: java.lang.Throwable -> L5e
                if (r3 == 0) goto L3c
                r1.removeChannel(r3)     // Catch: java.lang.Throwable -> L5e
            L3c:
                r10.token = r8
                java.lang.Object r3 = r10.surface     // Catch: java.lang.Throwable -> L48
                java.lang.Class[] r4 = new java.lang.Class[r9]     // Catch: java.lang.Throwable -> L48
                java.lang.Object[] r5 = new java.lang.Object[r9]     // Catch: java.lang.Throwable -> L48
                r1.call(r3, r0, r4, r5)     // Catch: java.lang.Throwable -> L48
                goto L50
            L48:
                r0 = move-exception
                if (r2 != 0) goto L4d
            L4b:
                r2 = r0
                goto L50
            L4d:
                r2.addSuppressed(r0)
            L50:
                java.util.concurrent.ConcurrentHashMap r0 = com.autogo.server.window.WindowInputChannels.access$300()
                int r1 = r10.layerId
                java.lang.Integer r1 = java.lang.Integer.valueOf(r1)
                r0.remove(r1, r10)
                goto L76
            L5e:
                r3 = move-exception
                if (r2 != 0) goto L63
                r2 = r3
                goto L66
            L63:
                r2.addSuppressed(r3)     // Catch: java.lang.Throwable -> L85
            L66:
                r10.token = r8
                java.lang.Object r3 = r10.surface     // Catch: java.lang.Throwable -> L72
                java.lang.Class[] r4 = new java.lang.Class[r9]     // Catch: java.lang.Throwable -> L72
                java.lang.Object[] r5 = new java.lang.Object[r9]     // Catch: java.lang.Throwable -> L72
                r1.call(r3, r0, r4, r5)     // Catch: java.lang.Throwable -> L72
                goto L50
            L72:
                r0 = move-exception
                if (r2 != 0) goto L4d
                goto L4b
            L76:
                boolean r0 = r2 instanceof java.lang.Error
                if (r0 != 0) goto L82
                if (r2 != 0) goto L7d
                return
            L7d:
                java.lang.RuntimeException r0 = com.autogo.server.window.WindowInputChannels.access$400(r2)
                throw r0
            L82:
                java.lang.Error r2 = (java.lang.Error) r2
                throw r2
            L85:
                r3 = move-exception
                r10.token = r8
                java.lang.Object r4 = r10.surface     // Catch: java.lang.Throwable -> L92
                java.lang.Class[] r5 = new java.lang.Class[r9]     // Catch: java.lang.Throwable -> L92
                java.lang.Object[] r6 = new java.lang.Object[r9]     // Catch: java.lang.Throwable -> L92
                r1.call(r4, r0, r5, r6)     // Catch: java.lang.Throwable -> L92
                goto L99
            L92:
                r0 = move-exception
                if (r2 != 0) goto L96
                goto L99
            L96:
                r2.addSuppressed(r0)
            L99:
                java.util.concurrent.ConcurrentHashMap r0 = com.autogo.server.window.WindowInputChannels.access$300()
                int r1 = r10.layerId
                java.lang.Integer r1 = java.lang.Integer.valueOf(r1)
                r0.remove(r1, r10)
                throw r3
            */
            throw new UnsupportedOperationException("Method not decompiled: com.autogo.server.window.WindowInputChannels.Registration.closeInternal():void");
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static <T> T onLooper(Looper looper, Callable<T> callable) {
        if (Looper.myLooper() == looper) {
            try {
                return callable.call();
            } catch (Exception e) {
                throw asRuntime(e);
            }
        }
        FutureTask futureTask = new FutureTask(callable);
        if (!new Handler(looper).post(futureTask)) {
            throw new IllegalStateException("Input Looper has stopped");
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
                if (e2.getCause() instanceof Error) {
                    throw ((Error) e2.getCause());
                }
                throw asRuntime(e2.getCause());
            }
        }
        return (T) futureTask.get();
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static RuntimeException asRuntime(Throwable th) {
        while ((th instanceof InvocationTargetException) && th.getCause() != null) {
            th = th.getCause();
        }
        return th instanceof RuntimeException ? (RuntimeException) th : new IllegalStateException("Shell input operation failed", th);
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Api {
        static final Api INSTANCE = new Api();
        final Class<?> applicationClass;
        final Class<?> channelClass;
        private IBinder flinger;
        final Class<?> handleClass;
        final Class<?> surfaceClass;
        final Class<?> transactionClass;

        private Api() {
            try {
                this.surfaceClass = Class.forName("android.view.SurfaceControl");
                this.channelClass = Class.forName("android.view.InputChannel");
                this.handleClass = Class.forName("android.view.InputWindowHandle");
                this.applicationClass = Class.forName("android.view.InputApplicationHandle");
                this.transactionClass = Class.forName("android.view.SurfaceControl$Transaction");
            } catch (ClassNotFoundException e) {
                throw new IllegalStateException("Missing framework input API", e);
            }
        }

        synchronized IBinder service() {
            try {
                IBinder iBinder = this.flinger;
                if (iBinder == null || !iBinder.isBinderAlive()) {
                    IBinder iBinder2 = (IBinder) Class.forName("android.os.ServiceManager").getMethod("getService", String.class).invoke(null, "inputflinger");
                    this.flinger = iBinder2;
                    if (iBinder2 == null || !WindowInputChannels.DESCRIPTOR.equals(iBinder2.getInterfaceDescriptor())) {
                        this.flinger = null;
                        throw new UnsupportedOperationException("InputFlinger service unavailable");
                    }
                }
            } catch (Exception e) {
                throw WindowInputChannels.asRuntime(e);
            }
            return this.flinger;
        }

        Object createChannel(String str) throws Exception {
            Parcel parcelObtain = Parcel.obtain();
            Parcel parcelObtain2 = Parcel.obtain();
            try {
                try {
                    parcelObtain.writeInterfaceToken(WindowInputChannels.DESCRIPTOR);
                    parcelObtain.writeString(str);
                    if (!service().transact(1, parcelObtain, parcelObtain2, 0)) {
                        throw new UnsupportedOperationException("InputFlinger.createInputChannel unavailable");
                    }
                    parcelObtain2.readException();
                    Object objNewInstance = this.channelClass.getConstructor(new Class[0]).newInstance(new Object[0]);
                    call(objNewInstance, "readFromParcel", new Class[]{Parcel.class}, parcelObtain2);
                    return objNewInstance;
                } catch (Exception e) {
                    if (0 != 0) {
                        try {
                            call(null, "dispose", new Class[0], new Object[0]);
                        } catch (Exception e2) {
                            e.addSuppressed(e2);
                        }
                    }
                    throw e;
                }
            } finally {
                parcelObtain.recycle();
                parcelObtain2.recycle();
            }
        }

        void removeChannel(IBinder iBinder) throws Exception {
            Parcel parcelObtain = Parcel.obtain();
            Parcel parcelObtain2 = Parcel.obtain();
            try {
                parcelObtain.writeInterfaceToken(WindowInputChannels.DESCRIPTOR);
                parcelObtain.writeStrongBinder(iBinder);
                if (!service().transact(2, parcelObtain, parcelObtain2, 0)) {
                    throw new UnsupportedOperationException("InputFlinger.removeInputChannel unavailable");
                }
                parcelObtain2.readException();
            } finally {
                parcelObtain.recycle();
                parcelObtain2.recycle();
            }
        }

        void publish(Object obj, IBinder iBinder, IBinder iBinder2, Config config, boolean z) throws Exception {
            Object objNewInstance = this.handleClass.getConstructor(this.applicationClass, Integer.TYPE).newInstance(this.applicationClass.getConstructor(IBinder.class, String.class, Long.TYPE).newInstance(iBinder2, config.name, 5000L), Integer.valueOf(config.displayId));
            set(objNewInstance, "token", iBinder);
            set(objNewInstance, "name", config.name);
            set(objNewInstance, "ownerPid", Integer.valueOf(Process.myPid()));
            set(objNewInstance, "ownerUid", Integer.valueOf(Process.myUid()));
            set(objNewInstance, "layoutParamsType", Integer.valueOf(config.windowType));
            set(objNewInstance, "layoutParamsFlags", Integer.valueOf(config.flags));
            set(objNewInstance, "scaleFactor", Float.valueOf(1.0f));
            set(objNewInstance, "dispatchingTimeoutMillis", 5000L);
            int iConfig = (config.flags & 8) != 0 ? config("NOT_FOCUSABLE") : 0;
            if ((config.flags & 16) != 0) {
                iConfig |= config("NOT_TOUCHABLE");
            }
            if ((config.flags & 262144) != 0) {
                iConfig |= config("WATCH_OUTSIDE_TOUCH");
            }
            if ((config.flags & 8388608) == 0) {
                iConfig |= config("PREVENT_SPLITTING");
            }
            if ((config.flags & 536870912) != 0) {
                iConfig |= config("SLIPPERY");
            }
            if ((config.inputFeatures & 2) != 0) {
                iConfig |= config("DISABLE_USER_ACTIVITY");
            }
            if (z) {
                iConfig |= config("NOT_FOCUSABLE") | config("NO_INPUT_CHANNEL") | config("NOT_TOUCHABLE");
            }
            set(objNewInstance, "inputConfig", Integer.valueOf(iConfig));
            Region region = (Region) this.handleClass.getField("touchableRegion").get(objNewInstance);
            if (!z) {
                region.set(config.touchableRegion == null ? new Region(config.frame) : config.touchableRegion);
                region.op(config.frame, Region.Op.INTERSECT);
            }
            try {
                ((Rect) this.handleClass.getField("frame").get(objNewInstance)).set(config.frame);
            } catch (NoSuchFieldException unused) {
                set(objNewInstance, "frameLeft", Integer.valueOf(config.frame.left));
                set(objNewInstance, "frameTop", Integer.valueOf(config.frame.top));
                set(objNewInstance, "frameRight", Integer.valueOf(config.frame.right));
                set(objNewInstance, "frameBottom", Integer.valueOf(config.frame.bottom));
            }
            Object objNewInstance2 = this.transactionClass.getConstructor(new Class[0]).newInstance(new Object[0]);
            try {
                call(objNewInstance2, "setInputWindowInfo", new Class[]{this.surfaceClass, this.handleClass}, obj, objNewInstance);
                call(objNewInstance2, "setTrustedOverlay", new Class[]{this.surfaceClass, Boolean.TYPE}, obj, true);
                call(objNewInstance2, "apply", new Class[0], new Object[0]);
                call(objNewInstance2, "close", new Class[0], new Object[0]);
            } catch (Throwable th) {
                call(objNewInstance2, "close", new Class[0], new Object[0]);
                throw th;
            }
        }

        private int config(String str) throws Exception {
            Class<?> cls = Class.forName("android.os.InputConfig");
            try {
                return cls.getField(str).getInt(null);
            } catch (NoSuchFieldException e) {
                if (!"PREVENT_SPLITTING".equals(str)) {
                    throw e;
                }
                return cls.getField("DEPRECATED_PREVENT_SPLITTING").getInt(null);
            }
        }

        private void set(Object obj, String str, Object obj2) throws Exception {
            this.handleClass.getField(str).set(obj, obj2);
        }

        Object call(Object obj, String str, Class<?>[] clsArr, Object... objArr) throws Exception {
            try {
                return obj.getClass().getMethod(str, clsArr).invoke(obj, objArr);
            } catch (InvocationTargetException e) {
                throw WindowInputChannels.asRuntime(e);
            }
        }
    }
}
