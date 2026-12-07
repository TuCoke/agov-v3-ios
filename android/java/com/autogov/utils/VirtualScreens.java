package com.autogov.utils;

import android.content.Context;
import android.graphics.PixelFormat;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.media.Image;
import android.media.ImageReader;
import android.os.Handler;
import android.os.HandlerThread;

import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.util.HashMap;
import java.util.Map;

final class VirtualScreens implements AutoCloseable {
    // Android 11+ framework display flags absent from the public SDK stubs.
    private static final int SUPPORTS_TOUCH = 1 << 6;

    private final Map<Integer, Screen> displays = new HashMap<>();
    private HandlerThread thread;
    private int nextHandle = 1;

    static final class Screen implements AutoCloseable {
        final ImageReader reader;
        final VirtualDisplay display;
        private Image pending;
        private byte[] frame;
        private boolean closed;
        private boolean nativeFrames;
        long touchDownTime;
        final android.util.SparseArray<android.graphics.Point> fingers = new android.util.SparseArray<>();
        final Map<Integer, Long> keyDownTimes = new HashMap<>();

        Screen(ImageReader reader, VirtualDisplay display) {
            this.reader = reader;
            this.display = display;
        }

        synchronized byte[] latestFrame() {
            if (closed) return null;
            if (nativeFrames) return NativeFrames.snapshot(id());
            read(reader);
            if (pending == null) return frame;
            try (Image image = pending) {
                pending = null;
                int w = image.getWidth(), h = image.getHeight();
                Image.Plane plane = image.getPlanes()[0];
                ByteBuffer pixels = plane.getBuffer();
                int row = w * 4, stride = plane.getRowStride(), start = pixels.position();
                if (plane.getPixelStride() != 4 || stride < row ||
                        (long) (h - 1) * stride + row > pixels.remaining()) return frame;
                byte[] data = new byte[8 + row * h];
                ByteBuffer.wrap(data).order(ByteOrder.LITTLE_ENDIAN).putInt(w).putInt(h);
                if (stride == row) {
                    pixels.get(data, 8, row * h);
                } else {
                    for (int y = 0; y < h; y++) {
                        pixels.position(start + y * stride);
                        pixels.get(data, 8 + y * row, row);
                    }
                }
                frame = data;
            }
            return frame;
        }

        synchronized void read(ImageReader source) {
            if (closed) return;
            Image newest = source.acquireLatestImage();
            if (newest == null) return;
            if (nativeFrames) { NativeFrames.publish(id(), newest); return; }
            if (pending != null) pending.close();
            pending = newest;
        }

        int id() { return display.getDisplay().getDisplayId(); }

        @Override public synchronized void close() {
            if (closed) return;
            closed = true;
            if (nativeFrames) NativeFrames.release(id());
            if (pending != null) { pending.close(); pending = null; }
            frame = null;
            try { display.release(); } finally { reader.close(); }
        }
    }

    synchronized boolean enableNative(int id) {
        if (!NativeFrames.available()) return false;
        for (Screen screen : displays.values()) {
            if (screen.id() != id) continue;
            synchronized(screen) {
                if (screen.closed) return false;
                screen.nativeFrames = true;
                if (screen.pending != null) {
                    NativeFrames.publish(id, screen.pending); screen.pending=null;
                }
                screen.read(screen.reader);
            }
            return true;
        }
        return false;
    }

    synchronized String create(Context context, int w, int h, int dpi) throws Exception {
        if (android.os.Build.VERSION.SDK_INT < 29)
            throw new UnsupportedOperationException("virtual display sessions require Android 10");
        if (w <= 0 || h <= 0 || w > 4096 || h > 4096 || dpi <= 0 || dpi > 1000
                || (long) w * h * 4 + 8 > 32 * 1024 * 1024)
            throw new IllegalArgumentException("invalid display dimensions or density");
        if (context == null) throw new IllegalStateException("shell context unavailable");
        // Preserve the previous four maximum-size displays' aggregate pixel budget.
        long pixels = (long) w * h;
        for (Screen screen : displays.values())
            pixels += (long) screen.reader.getWidth() * screen.reader.getHeight();
        if (displays.size() >= 8 || pixels > 4L * ((32 * 1024 * 1024 - 8) / 4))
            throw new IllegalStateException("virtual display capacity exceeded");

        // Use the shell context itself so DisplayManager reports the caller's package to system_server.
        DisplayManager manager = DisplayManager.class.getConstructor(Context.class).newInstance(context);
        if (thread == null) {
            thread = new HandlerThread("agov-vdisplay-frames");
            thread.start();
        }
        ImageReader reader = ImageReader.newInstance(w, h, PixelFormat.RGBA_8888, 3);
        VirtualDisplay display = null;
        boolean ready = false;
        try {
            // AccessibilityManager excludes private virtual displays. OWN_CONTENT_ONLY
            // disables mirroring. Public displays return tasks to the primary display on release.
            int flags = DisplayManager.VIRTUAL_DISPLAY_FLAG_PUBLIC | DisplayManager.VIRTUAL_DISPLAY_FLAG_PRESENTATION
                    | DisplayManager.VIRTUAL_DISPLAY_FLAG_OWN_CONTENT_ONLY
                    | SUPPORTS_TOUCH;
            int api = android.os.Build.VERSION.SDK_INT;
            int preferred = api >= 34 ? 64713 : api >= 33 ? 15561 : 201;
            // Leave DESTROY_CONTENT_ON_REMOVAL unset so the next script can reuse the task.
            preferred |= DisplayManager.VIRTUAL_DISPLAY_FLAG_PRESENTATION;
            try {
                display = manager.createVirtualDisplay("AGOV Virtual Display", w, h, dpi, reader.getSurface(), preferred);
            } catch (SecurityException | IllegalArgumentException unavailableFlags) {
                android.util.Log.i("AGOV", "Retrying virtual display with basic flags", unavailableFlags);
            }
            if (display == null)
                display = manager.createVirtualDisplay("AGOV Virtual Display", w, h, dpi, reader.getSurface(), flags);
            if (display == null) throw new IllegalStateException("no secondary display");
            Screen screen = new Screen(reader, display);
            if (display == null || screen.id() <= 0) throw new IllegalStateException("no secondary display");
            configureLocalIme(screen.id());
            reader.setOnImageAvailableListener(screen::read, new Handler(thread.getLooper()));
            int handle = nextHandle++;
            displays.put(handle, screen);
            ready = true;
            return "ok " + handle + " " + screen.id();
        } finally {
            if (!ready) {
                try { if (display != null) display.release(); } finally { reader.close(); }
            }
        }
    }

    private static void configureLocalIme(int displayId) {
        try {
            Object service = Class.forName("android.view.WindowManagerGlobal")
                    .getMethod("getWindowManagerService").invoke(null);
            Class<?> manager = Class.forName("android.view.IWindowManager");
            if (android.os.Build.VERSION.SDK_INT >= 31)
                manager.getMethod("setDisplayImePolicy", int.class, int.class).invoke(service, displayId, 0);
            else
                manager.getMethod("setShouldShowIme", int.class, boolean.class).invoke(service, displayId, true);
        } catch (ReflectiveOperationException | RuntimeException unsupported) {
            android.util.Log.d("AGOV", "Local IME policy unavailable for display " + displayId, unsupported);
        }
    }

    synchronized Screen get(int handle) {
        Screen screen = displays.get(handle);
        if (screen == null || screen.id() <= 0 || !screen.display.getDisplay().isValid())
            throw new IllegalStateException("virtual display is unavailable");
        return screen;
    }

    synchronized void destroy(int handle) {
        Screen screen = displays.remove(handle);
        if (screen != null) screen.close();
    }

    @Override public synchronized void close() {
        try {
            for (Screen screen : displays.values()) {
                try { screen.close(); } catch (RuntimeException ignored) {}
            }
            displays.clear();
        } finally {
            if (thread != null) thread.quitSafely();
        }
    }
}
