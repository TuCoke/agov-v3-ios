package com.genymobile.scrcpy;

import com.genymobile.scrcpy.video.ScreenCapture;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class H264Server {
    private static int bitRate = 6000000;
    private static float maxFps = 30.0f;
    private static int maxSize = 720;
    private static final Map<Integer, CallbackSurfaceEncoder> surfaceEncoders = new ConcurrentHashMap();

    public static void setEncoderParams(int i, int i2, int i3) {
        if (i == maxSize && i2 == bitRate && i3 == maxFps) {
            return;
        }
        maxSize = i;
        bitRate = i2;
        maxFps = i3;
        stopAllEncoding();
    }

    public static void startEncoding(H264DataCallback h264DataCallback, int i) {
        stopEncoding(i);
        CallbackSurfaceEncoder callbackSurfaceEncoder = null;
        try {
            CallbackSurfaceEncoder callbackSurfaceEncoder2 = new CallbackSurfaceEncoder(new ScreenCapture(i, maxSize), new CallbackStreamer(h264DataCallback, i), bitRate, maxFps);
            try {
                Map<Integer, CallbackSurfaceEncoder> map = surfaceEncoders;
                map.put(Integer.valueOf(i), callbackSurfaceEncoder2);
                callbackSurfaceEncoder2.runBlocking();
                synchronized (H264Server.class) {
                    if (map.get(Integer.valueOf(i)) == callbackSurfaceEncoder2) {
                        map.remove(Integer.valueOf(i));
                    }
                }
                callbackSurfaceEncoder2.stop();
            } catch (Exception unused) {
                callbackSurfaceEncoder = callbackSurfaceEncoder2;
                synchronized (H264Server.class) {
                    Map<Integer, CallbackSurfaceEncoder> map2 = surfaceEncoders;
                    if (map2.get(Integer.valueOf(i)) == callbackSurfaceEncoder) {
                        map2.remove(Integer.valueOf(i));
                    }
                }
                if (callbackSurfaceEncoder != null) {
                    callbackSurfaceEncoder.stop();
                }
            } catch (Throwable th) {
                th = th;
                callbackSurfaceEncoder = callbackSurfaceEncoder2;
                synchronized (H264Server.class) {
                    Map<Integer, CallbackSurfaceEncoder> map3 = surfaceEncoders;
                    if (map3.get(Integer.valueOf(i)) == callbackSurfaceEncoder) {
                        map3.remove(Integer.valueOf(i));
                    }
                }
                if (callbackSurfaceEncoder != null) {
                    callbackSurfaceEncoder.stop();
                }
                throw th;
            }
        } catch (Exception unused2) {
        } catch (Throwable th2) {
            th = th2;
        }
    }

    public static void stopEncoding(int i) {
        CallbackSurfaceEncoder callbackSurfaceEncoderRemove;
        synchronized (H264Server.class) {
            callbackSurfaceEncoderRemove = surfaceEncoders.remove(Integer.valueOf(i));
        }
        if (callbackSurfaceEncoderRemove != null) {
            callbackSurfaceEncoderRemove.stop();
        }
    }

    public static void stopAllEncoding() {
        synchronized (H264Server.class) {
            for (CallbackSurfaceEncoder callbackSurfaceEncoder : surfaceEncoders.values()) {
                if (callbackSurfaceEncoder != null) {
                    callbackSurfaceEncoder.stop();
                }
            }
            surfaceEncoders.clear();
        }
    }

    public static boolean isEncoding(int i) {
        return surfaceEncoders.containsKey(Integer.valueOf(i));
    }
}
