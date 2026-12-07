package com.autogov.utils;

import android.graphics.PixelFormat;
import android.graphics.Rect;
import android.media.Image;
import android.media.ImageReader;
import android.os.Handler;
import android.os.HandlerThread;
import android.content.Context;
import dev.agov.compat.DisplayMirror;
import dev.agov.platform.display.DisplayQuery;

/** Latest-image ownership and sequence publication, as in AutoGo's frame store.
 * No pixel byte array is allocated on an ImageReader notification.
 */
public final class NativeFrames {
    private static volatile boolean enabled;
    private static ImageReader mainReader;
    private static AutoCloseable mainMirror;
    private static HandlerThread thread;
    private static int width, height, rotation = -1;
    private static long retryAfter;
    private static long lastRequest;
    private static final long IDLE_MS = 2000;
    private NativeFrames() {}
    public static void enable() { enabled = true; }
    static boolean available() { return enabled; }
    public static native void publish(int id, Image image);
    public static native void release(int id);
    public static native byte[] snapshot(int id);
    public static synchronized void coolDown() {
        closeMain(); retryAfter=android.os.SystemClock.uptimeMillis()+2000;
    }

    static synchronized boolean prepareMain() {
        if (!enabled) return false;
        lastRequest = android.os.SystemClock.uptimeMillis();
        if (lastRequest < retryAfter) return false;
        try {
            int[] info = DisplayQuery.displayInfo(0);
            if (info == null) return false;
            if (mainReader != null && width == info[0] && height == info[1] && rotation == info[3]) return true;
            if (android.os.SystemClock.uptimeMillis() < retryAfter) return false;
            closeMain();
            int w=info[0], h=info[1];
            if(w<=0 || h<=0 || (long)w*h*4>32*1024*1024-8) return false;
            if(thread==null) { thread=new HandlerThread("agov-main-frames"); thread.start(); }
            ImageReader reader=ImageReader.newInstance(w,h,PixelFormat.RGBA_8888,3);
            try {
                Class<?> dm=Class.forName("android.hardware.display.DisplayManagerGlobal");
                Object service=dm.getMethod("getInstance").invoke(null);
                Object display=dm.getMethod("getDisplayInfo",int.class).invoke(service,0);
                int stack=display.getClass().getField("layerStack").getInt(display);
                mainMirror=DisplayMirror.attach(0,w,h,stack,new Rect(0,0,w,h),reader.getSurface());
                mainReader=reader; width=w; height=h; rotation=info[3];
                reader.setOnImageAvailableListener(source -> {
                    synchronized(NativeFrames.class) {
                        if(source!=mainReader) return;
                        Image image=source.acquireLatestImage();
                        if(image!=null) publish(0,image);
                    }
                },new Handler(thread.getLooper()));
                scheduleIdle(reader);
                return true;
            } catch(Exception | LinkageError failure) { reader.close(); throw failure; }
        } catch(Exception | LinkageError failure) {
            closeMain(); retryAfter=android.os.SystemClock.uptimeMillis()+2000;
            return false;
        }
    }
    private static void scheduleIdle(ImageReader reader) {
        new Handler(thread.getLooper()).postDelayed(() -> {
            synchronized(NativeFrames.class) {
                if (mainReader != reader) return;
                if (android.os.SystemClock.uptimeMillis()-lastRequest >= IDLE_MS) closeMain();
                else scheduleIdle(reader);
            }
        }, IDLE_MS);
    }
    private static void closeMain() {
        try { if(mainMirror!=null) mainMirror.close(); } catch(Exception ignored) {}
        mainMirror=null;
        if(enabled) release(0);
        if(mainReader!=null) { mainReader.setOnImageAvailableListener(null,null); mainReader.close(); mainReader=null; }
    }
}
