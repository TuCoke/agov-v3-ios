package dev.agov.compat;

import android.graphics.Rect;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.view.Surface;
import android.os.IBinder;

public final class DisplayMirror {
    public static AutoCloseable attach(int id,int w,int h,int stack,Rect source,Surface surface) throws Exception {
        try {
            VirtualDisplay display = (VirtualDisplay)DisplayManager.class.getMethod("createVirtualDisplay",
                String.class,int.class,int.class,int.class,Surface.class).invoke(null,"agov-avc",w,h,id,surface);
            if (display == null) throw new IllegalStateException("DisplayManager returned no mirror");
            return display::release;
        } catch (ReflectiveOperationException | IllegalStateException first) {
            try { return attachLayer(w,h,stack,source,surface); }
            catch (Exception failure) { failure.addSuppressed(first); throw failure; }
        }
    }

    private static AutoCloseable attachLayer(int w,int h,int stack,Rect source,Surface surface) throws Exception {
        Class<?> sc = Class.forName("android.view.SurfaceControl");
        Class<?> transaction = Class.forName("android.view.SurfaceControl$Transaction");
        IBinder mirror = (IBinder)sc.getMethod("createDisplay",String.class,boolean.class).invoke(null,"agov-avc",false);
            if (mirror == null) throw new IllegalStateException("Failed to create capture mirror");
        try {
            try (AutoCloseable tx = (AutoCloseable)transaction.getConstructor().newInstance()) {
                transaction.getMethod("setDisplaySurface",IBinder.class,Surface.class).invoke(tx,mirror,surface);
                float factor = Math.min((float)w/source.width(), (float)h/source.height());
                int dw = Math.round(source.width()*factor), dh = Math.round(source.height()*factor);
                int x=(w-dw)/2, y=(h-dh)/2;
                transaction.getMethod("setDisplayProjection",IBinder.class,int.class,Rect.class,Rect.class)
                    .invoke(tx,mirror,0,source,new Rect(x,y,x+dw,y+dh));
                transaction.getMethod("setDisplayLayerStack",IBinder.class,int.class).invoke(tx,mirror,stack);
                transaction.getMethod("apply").invoke(tx);
            }
            return () -> sc.getMethod("destroyDisplay",IBinder.class).invoke(null,mirror);
        } catch (Exception failure) {
            try { sc.getMethod("destroyDisplay",IBinder.class).invoke(null,mirror); }
            catch (Exception cleanup) { failure.addSuppressed(cleanup); }
            throw failure;
        }
    }
}
