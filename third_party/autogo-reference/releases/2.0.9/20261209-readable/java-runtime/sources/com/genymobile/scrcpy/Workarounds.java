package com.genymobile.scrcpy;

import android.app.Application;
import android.content.AttributionSource;
import android.content.Context;
import android.content.ContextWrapper;
import android.content.pm.ApplicationInfo;
import android.graphics.Typeface;
import android.media.AudioAttributes;
import android.media.AudioRecord;
import android.os.Build;
import android.os.Looper;
import android.os.Parcel;
import android.os.Process;
import android.util.Log;
import com.genymobile.scrcpy.audio.AudioCaptureException;
import java.io.OutputStream;
import java.io.PrintStream;
import java.lang.ref.WeakReference;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.util.Map;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class Workarounds {
    private static final Object ACTIVITY_THREAD;
    private static final Class<?> ACTIVITY_THREAD_CLASS;

    static {
        try {
            Class<?> cls = Class.forName("android.app.ActivityThread");
            ACTIVITY_THREAD_CLASS = cls;
            Constructor<?> declaredConstructor = cls.getDeclaredConstructor(new Class[0]);
            declaredConstructor.setAccessible(true);
            Object objNewInstance = declaredConstructor.newInstance(new Object[0]);
            ACTIVITY_THREAD = objNewInstance;
            Field declaredField = cls.getDeclaredField("sCurrentActivityThread");
            declaredField.setAccessible(true);
            declaredField.set(null, objNewInstance);
            Field declaredField2 = cls.getDeclaredField("mSystemThread");
            declaredField2.setAccessible(true);
            declaredField2.setBoolean(objNewInstance, true);
        } catch (Exception e) {
            throw new AssertionError(e);
        }
    }

    private Workarounds() {
    }

    public static void apply() throws IllegalAccessException, ClassNotFoundException, IllegalArgumentException, InvocationTargetException {
        initApplicationSharedMemory();
        preloadVendorUiLibraries();
        if (Build.VERSION.SDK_INT >= 31) {
            fillConfigurationController();
        }
        if (!Build.BRAND.equalsIgnoreCase("ONYX")) {
            fillAppInfo();
        }
        fillAppContext();
        initTypeface();
    }

    private static void initApplicationSharedMemory() throws ClassNotFoundException {
        if (Build.VERSION.SDK_INT < 37) {
            return;
        }
        try {
            Class<?> cls = Class.forName("com.android.internal.os.ApplicationSharedMemory");
            synchronized (cls) {
                try {
                    try {
                        cls.getMethod("getInstance", new Class[0]).invoke(null, new Object[0]);
                    } catch (InvocationTargetException e) {
                        if (!(e.getCause() instanceof IllegalStateException)) {
                            throw e;
                        }
                        Object objInvoke = cls.getMethod("create", new Class[0]).invoke(null, new Object[0]);
                        try {
                            cls.getMethod("setInstance", cls).invoke(null, objInvoke);
                            cls.getMethod("closeFileDescriptor", new Class[0]).invoke(objInvoke, new Object[0]);
                        } catch (ReflectiveOperationException | RuntimeException e2) {
                            try {
                                ((AutoCloseable) objInvoke).close();
                            } catch (Exception e3) {
                                e2.addSuppressed(e3);
                            }
                            throw e2;
                        }
                    }
                } catch (Throwable th) {
                    throw th;
                }
            }
        } catch (ClassNotFoundException unused) {
        } catch (LinkageError e4) {
            e = e4;
            throw new IllegalStateException("Could not initialize application shared memory", e);
        } catch (ReflectiveOperationException e5) {
            e = e5;
            throw new IllegalStateException("Could not initialize application shared memory", e);
        } catch (RuntimeException e6) {
            e = e6;
            throw new IllegalStateException("Could not initialize application shared memory", e);
        }
    }

    private static void preloadVendorUiLibraries() throws IllegalAccessException, ClassNotFoundException, IllegalArgumentException, InvocationTargetException {
        int iMyUid = Process.myUid();
        if (Build.VERSION.SDK_INT >= 36) {
            if (iMyUid == 0 || iMyUid == 2000) {
                try {
                    Class<?> cls = Class.forName("com.android.internal.os.ZygoteInitExtImpl");
                    cls.getMethod("hookPreloadSharedLibraries", new Class[0]).invoke(cls.getConstructor(Object.class).newInstance(null), new Object[0]);
                    Log.i("AutoGoVendorUi", "Preloaded OEM UI libraries for app_process");
                } catch (ClassNotFoundException | NoSuchMethodException unused) {
                } catch (LinkageError e) {
                    e = e;
                    Log.w("AutoGoVendorUi", "Could not preload OEM UI libraries", e);
                } catch (ReflectiveOperationException e2) {
                    e = e2;
                    Log.w("AutoGoVendorUi", "Could not preload OEM UI libraries", e);
                }
            }
        }
    }

    private static void fillAppInfo() {
        try {
            Class<?> cls = Class.forName("android.app.ActivityThread$AppBindData");
            Constructor<?> declaredConstructor = cls.getDeclaredConstructor(new Class[0]);
            declaredConstructor.setAccessible(true);
            Object objNewInstance = declaredConstructor.newInstance(new Object[0]);
            ApplicationInfo applicationInfo = new ApplicationInfo();
            applicationInfo.packageName = FakeContext.PACKAGE_NAME;
            Field declaredField = cls.getDeclaredField("appInfo");
            declaredField.setAccessible(true);
            declaredField.set(objNewInstance, applicationInfo);
            Field declaredField2 = ACTIVITY_THREAD_CLASS.getDeclaredField("mBoundApplication");
            declaredField2.setAccessible(true);
            declaredField2.set(ACTIVITY_THREAD, objNewInstance);
        } catch (Throwable unused) {
        }
    }

    private static void fillAppContext() {
        try {
            Application application = new Application();
            Field declaredField = ContextWrapper.class.getDeclaredField("mBase");
            declaredField.setAccessible(true);
            declaredField.set(application, FakeContext.get());
            Field declaredField2 = ACTIVITY_THREAD_CLASS.getDeclaredField("mInitialApplication");
            declaredField2.setAccessible(true);
            declaredField2.set(ACTIVITY_THREAD, application);
        } catch (Throwable unused) {
        }
    }

    private static void fillConfigurationController() {
        try {
            Constructor<?> declaredConstructor = Class.forName("android.app.ConfigurationController").getDeclaredConstructor(Class.forName("android.app.ActivityThreadInternal"));
            declaredConstructor.setAccessible(true);
            Object obj = ACTIVITY_THREAD;
            Object objNewInstance = declaredConstructor.newInstance(obj);
            Field declaredField = ACTIVITY_THREAD_CLASS.getDeclaredField("mConfigurationController");
            declaredField.setAccessible(true);
            declaredField.set(obj, objNewInstance);
        } catch (Throwable unused) {
        }
    }

    static Context getSystemContext() {
        PrintStream printStream = System.err;
        try {
            Method declaredMethod = ACTIVITY_THREAD_CLASS.getDeclaredMethod("getSystemContext", new Class[0]);
            System.setErr(new PrintStream(new OutputStream() { // from class: com.genymobile.scrcpy.Workarounds.1
                @Override // java.io.OutputStream
                public void write(int i) {
                }
            }));
            Context context = (Context) declaredMethod.invoke(ACTIVITY_THREAD, new Object[0]);
            System.setErr(printStream);
            return context;
        } catch (Throwable unused) {
            System.setErr(printStream);
            return null;
        }
    }

    public static synchronized void initTypeface() {
        if (hasSystemTypefaces()) {
            return;
        }
        try {
            Method declaredMethod = Typeface.class.getDeclaredMethod("loadPreinstalledSystemFontMap", new Class[0]);
            declaredMethod.setAccessible(true);
            declaredMethod.invoke(null, new Object[0]);
        } catch (ReflectiveOperationException e) {
            e = e;
        } catch (RuntimeException e2) {
            e = e2;
        }
        if (hasSystemTypefaces()) {
            return;
        }
        e = new IllegalStateException("System font map has missing default typefaces");
        try {
            loadLegacySystemFontMap();
            if (hasSystemTypefaces()) {
            } else {
                throw new IllegalStateException("Legacy font map has missing default typefaces");
            }
        } catch (ReflectiveOperationException | RuntimeException e3) {
            e3.addSuppressed(e);
            throw new IllegalStateException("Could not initialize the system font map", e3);
        }
    }

    private static void loadLegacySystemFontMap() throws SecurityException, ReflectiveOperationException, IllegalArgumentException {
        Class<?> cls = Class.forName("android.graphics.fonts.SystemFonts");
        Class<?> cls2 = Class.forName("android.text.FontConfig");
        Method declaredMethod = cls.getDeclaredMethod("getSystemPreinstalledFontConfigFromLegacyXml", new Class[0]);
        declaredMethod.setAccessible(true);
        Object objInvoke = declaredMethod.invoke(null, new Object[0]);
        Method declaredMethod2 = cls.getDeclaredMethod("buildSystemFallback", cls2);
        declaredMethod2.setAccessible(true);
        Object objInvoke2 = declaredMethod2.invoke(null, objInvoke);
        Method declaredMethod3 = cls.getDeclaredMethod("buildSystemTypefaces", cls2, Map.class);
        declaredMethod3.setAccessible(true);
        Map map = (Map) declaredMethod3.invoke(null, objInvoke, objInvoke2);
        if (map == null || map.get("sans-serif") == null) {
            throw new IllegalStateException("Legacy system font configuration has no sans-serif family");
        }
        Method declaredMethod4 = Typeface.class.getDeclaredMethod("setSystemFontMap", Map.class);
        declaredMethod4.setAccessible(true);
        declaredMethod4.invoke(null, map);
    }

    private static boolean hasSystemTypefaces() {
        if (Typeface.DEFAULT == null || Typeface.DEFAULT_BOLD == null || Typeface.SANS_SERIF == null || Typeface.SERIF == null || Typeface.MONOSPACE == null) {
            return false;
        }
        for (int i = 0; i <= 3; i++) {
            try {
                if (Typeface.defaultFromStyle(i) == null) {
                    return false;
                }
            } catch (RuntimeException unused) {
                return false;
            }
        }
        return true;
    }

    public static AudioRecord createAudioRecord(int i, int i2, int i3, int i4, int i5, int i6) throws Exception {
        int iIntValue;
        int iIntValue2;
        try {
            Constructor declaredConstructor = AudioRecord.class.getDeclaredConstructor(Long.TYPE);
            declaredConstructor.setAccessible(true);
            AudioRecord audioRecord = (AudioRecord) declaredConstructor.newInstance(0L);
            Field declaredField = AudioRecord.class.getDeclaredField("mRecordingState");
            declaredField.setAccessible(true);
            declaredField.set(audioRecord, 1);
            Looper looperMyLooper = Looper.myLooper();
            if (looperMyLooper == null) {
                looperMyLooper = Looper.getMainLooper();
            }
            Field declaredField2 = AudioRecord.class.getDeclaredField("mInitializationLooper");
            declaredField2.setAccessible(true);
            declaredField2.set(audioRecord, looperMyLooper);
            AudioAttributes.Builder builder = new AudioAttributes.Builder();
            AudioAttributes.Builder.class.getMethod("setInternalCapturePreset", Integer.TYPE).invoke(builder, Integer.valueOf(i));
            AudioAttributes audioAttributesBuild = builder.build();
            Field declaredField3 = AudioRecord.class.getDeclaredField("mAudioAttributes");
            declaredField3.setAccessible(true);
            declaredField3.set(audioRecord, audioAttributesBuild);
            Method declaredMethod = AudioRecord.class.getDeclaredMethod("audioParamCheck", Integer.TYPE, Integer.TYPE, Integer.TYPE);
            declaredMethod.setAccessible(true);
            declaredMethod.invoke(audioRecord, Integer.valueOf(i), Integer.valueOf(i2), Integer.valueOf(i6));
            Field declaredField4 = AudioRecord.class.getDeclaredField("mChannelCount");
            declaredField4.setAccessible(true);
            declaredField4.set(audioRecord, Integer.valueOf(i4));
            Field declaredField5 = AudioRecord.class.getDeclaredField("mChannelMask");
            declaredField5.setAccessible(true);
            declaredField5.set(audioRecord, Integer.valueOf(i5));
            int minBufferSize = AudioRecord.getMinBufferSize(i2, i3, i6) * 8;
            Method declaredMethod2 = AudioRecord.class.getDeclaredMethod("audioBuffSizeCheck", Integer.TYPE);
            declaredMethod2.setAccessible(true);
            declaredMethod2.invoke(audioRecord, Integer.valueOf(minBufferSize));
            int[] iArr = {i2};
            int[] iArr2 = {0};
            if (Build.VERSION.SDK_INT < 31) {
                Method declaredMethod3 = AudioRecord.class.getDeclaredMethod("native_setup", Object.class, Object.class, int[].class, Integer.TYPE, Integer.TYPE, Integer.TYPE, Integer.TYPE, int[].class, String.class, Long.TYPE);
                declaredMethod3.setAccessible(true);
                iIntValue2 = ((Integer) declaredMethod3.invoke(audioRecord, new WeakReference(audioRecord), audioAttributesBuild, iArr, Integer.valueOf(i5), 0, Integer.valueOf(audioRecord.getAudioFormat()), Integer.valueOf(minBufferSize), iArr2, FakeContext.get().getOpPackageName(), 0L)).intValue();
            } else {
                AttributionSource attributionSource = FakeContext.get().getAttributionSource();
                Method declaredMethod4 = AttributionSource.class.getDeclaredMethod("asScopedParcelState", new Class[0]);
                declaredMethod4.setAccessible(true);
                AutoCloseable autoCloseable = (AutoCloseable) declaredMethod4.invoke(attributionSource, new Object[0]);
                try {
                    Parcel parcel = (Parcel) autoCloseable.getClass().getDeclaredMethod("getParcel", new Class[0]).invoke(autoCloseable, new Object[0]);
                    if (Build.VERSION.SDK_INT < 34) {
                        Method declaredMethod5 = AudioRecord.class.getDeclaredMethod("native_setup", Object.class, Object.class, int[].class, Integer.TYPE, Integer.TYPE, Integer.TYPE, Integer.TYPE, int[].class, Parcel.class, Long.TYPE, Integer.TYPE);
                        declaredMethod5.setAccessible(true);
                        iIntValue = ((Integer) declaredMethod5.invoke(audioRecord, new WeakReference(audioRecord), audioAttributesBuild, iArr, Integer.valueOf(i5), 0, Integer.valueOf(audioRecord.getAudioFormat()), Integer.valueOf(minBufferSize), iArr2, parcel, 0L, 0)).intValue();
                    } else {
                        Method declaredMethod6 = AudioRecord.class.getDeclaredMethod("native_setup", Object.class, Object.class, int[].class, Integer.TYPE, Integer.TYPE, Integer.TYPE, Integer.TYPE, int[].class, Parcel.class, Long.TYPE, Integer.TYPE, Integer.TYPE);
                        declaredMethod6.setAccessible(true);
                        iIntValue = ((Integer) declaredMethod6.invoke(audioRecord, new WeakReference(audioRecord), audioAttributesBuild, iArr, Integer.valueOf(i5), 0, Integer.valueOf(audioRecord.getAudioFormat()), Integer.valueOf(minBufferSize), iArr2, parcel, 0L, 0, 0)).intValue();
                    }
                    if (autoCloseable != null) {
                        autoCloseable.close();
                    }
                    iIntValue2 = iIntValue;
                } finally {
                }
            }
            if (iIntValue2 != 0) {
                throw new RuntimeException("Cannot create AudioRecord, error code: " + iIntValue2);
            }
            Field declaredField6 = AudioRecord.class.getDeclaredField("mSampleRate");
            declaredField6.setAccessible(true);
            declaredField6.set(audioRecord, Integer.valueOf(iArr[0]));
            Field declaredField7 = AudioRecord.class.getDeclaredField("mSessionId");
            declaredField7.setAccessible(true);
            declaredField7.set(audioRecord, Integer.valueOf(iArr2[0]));
            Field declaredField8 = AudioRecord.class.getDeclaredField("mState");
            declaredField8.setAccessible(true);
            declaredField8.set(audioRecord, 1);
            return audioRecord;
        } catch (Exception e) {
            throw new AudioCaptureException("Cannot create AudioRecord: " + e.getMessage());
        }
    }
}
