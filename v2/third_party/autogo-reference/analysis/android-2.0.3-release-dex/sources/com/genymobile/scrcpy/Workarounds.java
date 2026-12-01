package com.genymobile.scrcpy;

import android.app.Application;
import android.content.AttributionSource;
import android.content.Context;
import android.content.ContextWrapper;
import android.content.pm.ApplicationInfo;
import android.graphics.Typeface;
import android.graphics.fonts.FontVariationAxis;
import android.media.AudioAttributes;
import android.media.AudioRecord;
import android.os.Build;
import android.os.Looper;
import android.os.Parcel;
import com.genymobile.scrcpy.audio.AudioCaptureException;
import java.io.File;
import java.io.OutputStream;
import java.io.PrintStream;
import java.lang.ref.WeakReference;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.util.Map;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public final class Workarounds {
    private static final Object ACTIVITY_THREAD;
    private static final Class<?> ACTIVITY_THREAD_CLASS;
    private static String fontPath;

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

    public static void apply() {
        if (Build.VERSION.SDK_INT >= 31) {
            fillConfigurationController();
        }
        if (!Build.BRAND.equalsIgnoreCase("ONYX")) {
            fillAppInfo();
        }
        fillAppContext();
        initTypeface();
        try {
            Typeface.create(Typeface.DEFAULT, 0);
        } catch (Throwable unused) {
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
        try {
            Method declaredMethod = ACTIVITY_THREAD_CLASS.getDeclaredMethod("getSystemContext", new Class[0]);
            System.setErr(new PrintStream(new OutputStream() { // from class: com.genymobile.scrcpy.Workarounds.1
                @Override // java.io.OutputStream
                public void write(int i) {
                }
            }));
            Context context = (Context) declaredMethod.invoke(ACTIVITY_THREAD, new Object[0]);
            System.setErr(System.err);
            return context;
        } catch (Throwable unused) {
            return null;
        }
    }

    public static void initTypeface() {
        if (fontPath == null) {
            fontPath = getFontPath();
        }
        try {
            Class<?> cls = Class.forName("android.graphics.Typeface");
            try {
                Field declaredField = cls.getDeclaredField("DEFAULT");
                declaredField.setAccessible(true);
                if (declaredField.get(null) != null) {
                    return;
                }
            } catch (Throwable unused) {
            }
            try {
                Object objCreateTypefaceNative = createTypefaceNative(cls);
                if (objCreateTypefaceNative != null) {
                    setDefaultTypefaces(cls, objCreateTypefaceNative);
                    return;
                }
            } catch (Throwable unused2) {
            }
            try {
                Object objInvoke = cls.getDeclaredMethod("createFromFile", String.class).invoke(null, fontPath);
                if (objInvoke != null) {
                    setDefaultTypefaces(cls, objInvoke);
                    return;
                }
            } catch (Throwable unused3) {
            }
            Typeface.create(Typeface.SANS_SERIF, 0);
        } catch (Throwable unused4) {
        }
    }

    private static Object createTypefaceNative(Class<?> cls) throws Exception {
        Class<?> cls2 = Class.forName("android.graphics.FontFamily");
        Constructor<?> declaredConstructor = cls2.getDeclaredConstructor(new Class[0]);
        declaredConstructor.setAccessible(true);
        Object objNewInstance = declaredConstructor.newInstance(new Object[0]);
        Method declaredMethod = cls2.getDeclaredMethod("addFont", String.class, Integer.TYPE, FontVariationAxis[].class, Integer.TYPE, Integer.TYPE);
        declaredMethod.setAccessible(true);
        declaredMethod.invoke(objNewInstance, fontPath, 0, null, 400, 0);
        Method declaredMethod2 = cls2.getDeclaredMethod("freeze", new Class[0]);
        declaredMethod2.setAccessible(true);
        declaredMethod2.invoke(objNewInstance, new Object[0]);
        Field declaredField = cls2.getDeclaredField("mNativePtr");
        declaredField.setAccessible(true);
        long j = declaredField.getLong(objNewInstance);
        if (j == 0) {
            throw new RuntimeException("FontFamily native ptr is 0");
        }
        Method declaredMethod3 = cls.getDeclaredMethod("nativeCreateFromArray", long[].class, Long.TYPE, Integer.TYPE, Integer.TYPE);
        declaredMethod3.setAccessible(true);
        long jLongValue = ((Long) declaredMethod3.invoke(null, new long[]{j}, 0L, 400, 0)).longValue();
        if (jLongValue == 0) {
            throw new RuntimeException("Typeface native ptr is 0");
        }
        Constructor<?> declaredConstructor2 = cls.getDeclaredConstructor(Long.TYPE);
        declaredConstructor2.setAccessible(true);
        return declaredConstructor2.newInstance(Long.valueOf(jLongValue));
    }

    private static void setDefaultTypefaces(Class<?> cls, Object obj) {
        String[] strArr = {"DEFAULT", "DEFAULT_BOLD", "SANS_SERIF", "SERIF", "MONOSPACE", "sDefaultTypeface"};
        for (int i = 0; i < 6; i++) {
            try {
                Field declaredField = cls.getDeclaredField(strArr[i]);
                declaredField.setAccessible(true);
                declaredField.set(null, obj);
            } catch (Throwable unused) {
            }
        }
        try {
            Field declaredField2 = cls.getDeclaredField("sSystemFontMap");
            declaredField2.setAccessible(true);
            Map map = (Map) declaredField2.get(null);
            if (map != null) {
                map.put("sans-serif", obj);
                map.put("serif", obj);
                map.put("monospace", obj);
            }
        } catch (Throwable unused2) {
        }
    }

    private static String getFontPath() {
        String[] strArr = {"/system/fonts/NotoSansCJK-Regular.ttc", "/system/fonts/NotoSerifCJK-Regular.ttc", "/system/fonts/NotoSansSC-Regular.otf", "/system/fonts/DroidSansFallback.ttf", "/system/fonts/Roboto-Regular.ttf"};
        for (int i = 0; i < 5; i++) {
            String str = strArr[i];
            File file = new File(str);
            if (file.exists() && file.canRead()) {
                return str;
            }
        }
        return null;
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
