package com.autogov.utils;

import android.content.Context;
import android.media.AudioAttributes;
import android.media.AudioFormat;
import android.media.AudioRecord;
import android.media.MediaRecorder;
import android.os.Build;
import android.os.Looper;
import android.os.Parcel;
import java.lang.ref.WeakReference;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.Method;

/** Fallback for ROMs where AudioRecord.Builder assumes ActivityThread.currentApplication() exists. */
final class AudioRecordCompat {
    private static Method method(String name, Class<?>... args) throws ReflectiveOperationException {
        Method m = AudioRecord.class.getDeclaredMethod(name, args);
        m.setAccessible(true);
        return m;
    }

    private static void field(AudioRecord record, String name, Object value) throws ReflectiveOperationException {
        Field f = AudioRecord.class.getDeclaredField(name);
        f.setAccessible(true);
        f.set(record, value);
    }

    static AudioRecord open(Context context, int bufferBytes) throws Exception {
        if (context == null) throw new IllegalStateException("System audio requires a runtime context");
        Constructor<AudioRecord> ctor = AudioRecord.class.getDeclaredConstructor(long.class);
        ctor.setAccessible(true);
        AudioRecord record = ctor.newInstance(0L);
        boolean ready = false;
        try {
            field(record, "mRecordingState", AudioRecord.RECORDSTATE_STOPPED);
            field(record, "mInitializationLooper", Looper.myLooper() != null ? Looper.myLooper() : Looper.getMainLooper());
            AudioAttributes.Builder builder = new AudioAttributes.Builder();
            int source = MediaRecorder.AudioSource.REMOTE_SUBMIX;
            AudioAttributes.Builder.class.getMethod("setInternalCapturePreset", int.class).invoke(builder, source);
            AudioAttributes attributes = builder.build();
            field(record, "mAudioAttributes", attributes);
            int pcm = AudioFormat.ENCODING_PCM_16BIT;
            int channels = AudioFormat.CHANNEL_IN_STEREO;
            int[] rate = {48000}, session = {0};
            method("audioParamCheck", int.class, int.class, int.class).invoke(record, source, rate[0], pcm);
            field(record, "mChannelCount", 2);
            field(record, "mChannelMask", channels);
            method("audioBuffSizeCheck", int.class).invoke(record, bufferBytes);
            WeakReference<AudioRecord> ref = new WeakReference<>(record);
            int status;
            if (Build.VERSION.SDK_INT < 31) {
                status = (Integer)method("native_setup", Object.class,Object.class,int[].class,int.class,int.class,
                        int.class,int.class,int[].class,String.class,long.class).invoke(record, ref,attributes,
                        rate,channels,0,pcm,bufferBytes,session,context.getOpPackageName(),0L);
            } else {
                android.content.AttributionSource attribution = context.getAttributionSource();
                try (AutoCloseable state = (AutoCloseable)attribution.getClass().getMethod("asScopedParcelState").invoke(attribution)) {
                    Parcel parcel = (Parcel)state.getClass().getMethod("getParcel").invoke(state);
                    if (Build.VERSION.SDK_INT < 34) {
                        status = (Integer)method("native_setup", Object.class,Object.class,int[].class,int.class,int.class,
                                int.class,int.class,int[].class,Parcel.class,long.class,int.class).invoke(record,
                                ref,attributes,rate,channels,0,pcm,bufferBytes,session,parcel,0L,0);
                    } else {
                        status = (Integer)method("native_setup", Object.class,Object.class,int[].class,int.class,int.class,
                                int.class,int.class,int[].class,Parcel.class,long.class,int.class,int.class).invoke(record,
                                ref,attributes,rate,channels,0,pcm,bufferBytes,session,parcel,0L,0,0);
                    }
                }
            }
            if (status != 0) throw new IllegalStateException("AudioRecord.native_setup returned " + status);
            field(record, "mSampleRate", rate[0]);
            field(record, "mSessionId", session[0]);
            field(record, "mState", AudioRecord.STATE_INITIALIZED);
            ready = true;
            return record;
        } finally {
            if (!ready) record.release();
        }
    }
}
