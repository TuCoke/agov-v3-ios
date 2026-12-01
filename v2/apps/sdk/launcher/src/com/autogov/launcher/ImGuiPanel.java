package com.autogov.launcher;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.opengl.GLES30;
import android.opengl.GLSurfaceView;
import android.opengl.GLUtils;
import android.util.Base64;
import java.util.function.BiConsumer;
import android.view.MotionEvent;
import javax.microedition.khronos.egl.EGL10;
import javax.microedition.khronos.egl.EGLConfig;
import javax.microedition.khronos.egl.EGLContext;
import javax.microedition.khronos.egl.EGLDisplay;
import java.util.ArrayDeque;
import javax.microedition.khronos.opengles.GL10;

final class ImGuiPanel extends GLSurfaceView implements AutoCloseable {
    static { System.loadLibrary("agov_imgui"); }

    private final PanelRenderer renderer = new PanelRenderer();
    private final Runnable onClick;
    private boolean closed;

    private volatile Frame preview;
    private volatile Placement placement;
    private BiConsumer<String, String> onPreviewTap;
    private Placement touchStart;
    private BiConsumer<String, String> onPointer;
    private int pointerId = -1;

    private static final class Frame {
        final String id, jpeg;
        Frame(String id, String jpeg) { this.id = id; this.jpeg = jpeg; }
    }

    private static final class Placement {
        final String id;
        final int width, height;
        final float left, top, right, bottom;
        Placement(String id, int width, int height, int viewportWidth, int viewportHeight) {
            this.id = id;
            this.width = width;
            this.height = height;
            float scale = Math.min((float) viewportWidth / width, (float) viewportHeight / height);
            left = (viewportWidth - width * scale) / 2;
            top = (viewportHeight - height * scale) / 2;
            right = left + width * scale;
            bottom = top + height * scale;
        }
        String coordinates(float x, float y) {
            if (x < left || x >= right || y < top || y >= bottom) return null;
            int px = Math.min(width - 1, (int) ((x - left) * width / (right - left)));
            int py = Math.min(height - 1, (int) ((y - top) * height / (bottom - top)));
            return px + "," + py;
        }
    }

    void preview(String id, String jpeg, BiConsumer<String, String> tap) {
        if (onPointer != null) { cancelPointer(); placement = null; }
        onPointer = null;
        onPreviewTap = tap;
        preview = new Frame(id, jpeg);
        requestRender();
    }

    void interactive(String id, String jpeg, BiConsumer<String, String> callback) {
        Frame old = preview;
        if (onPointer == null || (old != null && !old.id.equals(id))) {
            cancelPointer();
            placement = null;
        }
        onPointer = callback;
        onPreviewTap = null;
        preview = new Frame(id, jpeg);
        requestRender();
    }

    private void cancelPointer() {
        if (pointerId >= 0 && touchStart != null && onPointer != null)
            onPointer.accept(touchStart.id, "cancel,0,0");
        touchStart = null;
        pointerId = -1;
    }

    private boolean input(MotionEvent event) {
        int action = event.getActionMasked();
        Placement target = placement;
        if (action == MotionEvent.ACTION_DOWN) {
            cancelPointer();
            String point = target == null ? null : target.coordinates(event.getX(), event.getY());
            if (point != null) {
                touchStart = target;
                pointerId = event.getPointerId(0);
                onPointer.accept(target.id, "down," + point);
            }
            return true;
        }
        if (pointerId < 0) return true;
        int index = event.findPointerIndex(pointerId);
        if (action == MotionEvent.ACTION_CANCEL || index < 0 || target == null ||
                !touchStart.id.equals(target.id) || touchStart.width != target.width || touchStart.height != target.height) {
            cancelPointer();
            return true;
        }
        String point = target.coordinates(event.getX(index), event.getY(index));
        if (action == MotionEvent.ACTION_UP ||
                (action == MotionEvent.ACTION_POINTER_UP && index == event.getActionIndex())) {
            if (point == null) cancelPointer();
            else {
                pointerId = -1;
                touchStart = null;
                onPointer.accept(target.id, "up," + point);
                performClick();
            }
        } else if (action == MotionEvent.ACTION_MOVE) {
            onPointer.accept(target.id, "move," + (point == null ? "-1,-1" : point));
        }
        return true;
    }

    ImGuiPanel(Context context, Runnable onClick) {
        super(context);
        this.onClick = onClick;
        setEGLContextClientVersion(3);
        setEGLContextFactory(new EGLContextFactory() {
            @Override public EGLContext createContext(EGL10 egl, EGLDisplay display, EGLConfig config) {
                return egl.eglCreateContext(display, config, EGL10.EGL_NO_CONTEXT, new int[] {0x3098, 3, EGL10.EGL_NONE});
            }
            @Override public void destroyContext(EGL10 egl, EGLDisplay display, EGLContext context) {
                renderer.release();
                egl.eglDestroyContext(display, context);
            }
        });
        setRenderer(renderer);
        setRenderMode(RENDERMODE_WHEN_DIRTY);
    }

    void text(String text) {
        cancelPointer();
        onPointer = null;
        preview = null;
        placement = null;
        queueEvent(() -> renderer.text = text);
        requestRender();
    }

    @Override public boolean onTouchEvent(MotionEvent event) {
        int action = event.getActionMasked();
        if (preview != null) {
            if (onPointer != null) return input(event);
            Placement target = placement;
            float x = event.getX(), y = event.getY();
            if (action == MotionEvent.ACTION_DOWN) {
                touchStart = target != null && target.coordinates(x, y) != null ? target : null;
            } else if (action == MotionEvent.ACTION_UP) {
                Placement first = touchStart;
                touchStart = null;
                if (first != null && target != null && first.id.equals(target.id)
                        && first.width == target.width && first.height == target.height) {
                    String point = target.coordinates(x, y);
                    if (point != null && onPreviewTap != null) onPreviewTap.accept(target.id, point);
                }
            } else if (action == MotionEvent.ACTION_CANCEL) {
                touchStart = null;
            }
            return true;
        }
        boolean pressed = action != MotionEvent.ACTION_UP && action != MotionEvent.ACTION_CANCEL;
        float x = event.getX(), y = event.getY();
        if (action == MotionEvent.ACTION_DOWN || action == MotionEvent.ACTION_UP || action == MotionEvent.ACTION_CANCEL)
            queueEvent(() -> renderer.touch.add(new float[] {x, y, pressed ? 1 : 0}));
        requestRender();
        if (action == MotionEvent.ACTION_UP) performClick();
        return true;
    }

    @Override public boolean performClick() {
        super.performClick();
        return true;
    }

    @Override public void close() {
        if (closed) return;
        closed = true;
        if (getParent() instanceof android.view.ViewGroup) {
            ((android.view.ViewGroup) getParent()).removeView(this);
        }
    }

    private final class PanelRenderer implements Renderer {
        private long handle;
        private int texture, imageWidth, imageHeight;
        private Frame uploaded, tested;

        private void upload(Frame frame) {
            tested = frame;
            try {
                byte[] data = Base64.decode(frame.jpeg, Base64.DEFAULT);
                BitmapFactory.Options opts = new BitmapFactory.Options();
                opts.inJustDecodeBounds = true;
                BitmapFactory.decodeByteArray(data, 0, data.length, opts);
                int width = opts.outWidth, height = opts.outHeight;
                if (width <= 0 || height <= 0 || width > 4096 || height > 4096
                        || (long) width * height > (8L << 20)) return;
                opts.inJustDecodeBounds = false;
                Bitmap bitmap = BitmapFactory.decodeByteArray(data, 0, data.length, opts);
                if (bitmap == null) return;
                try {
                    if (texture == 0) {
                        int[] names = new int[1];
                        GLES30.glGenTextures(1, names, 0);
                        texture = names[0];
                    }
                    if (texture == 0) return;
                    GLES30.glBindTexture(GLES30.GL_TEXTURE_2D, texture);
                    GLES30.glTexParameteri(GLES30.GL_TEXTURE_2D, GLES30.GL_TEXTURE_MIN_FILTER, GLES30.GL_LINEAR);
                    GLES30.glTexParameteri(GLES30.GL_TEXTURE_2D, GLES30.GL_TEXTURE_MAG_FILTER, GLES30.GL_LINEAR);
                    GLUtils.texImage2D(GLES30.GL_TEXTURE_2D, 0, bitmap, 0);
                    imageWidth = width;
                    imageHeight = height;
                    uploaded = frame;
                } finally {
                    bitmap.recycle();
                }
            } catch (IllegalArgumentException ignored) {
                // Keep the last valid texture if a frame is malformed.
            }
        }
        private int width, height;
        private String text = "";
        private float x, y;
        private boolean pressed;
        private final ArrayDeque<float[]> touch = new ArrayDeque<>();

        @Override public void onSurfaceCreated(GL10 unused, EGLConfig config) {
            handle = create();
        }

        @Override public void onSurfaceChanged(GL10 unused, int width, int height) {
            this.width = width;
            this.height = height;
        }

        @Override public void onDrawFrame(GL10 unused) {
            Frame next = preview;
            if (next != null && width > 0 && height > 0) {
                if (next != tested) upload(next);
                if (uploaded != null && uploaded.id.equals(next.id)) {
                    Placement box = new Placement(uploaded.id, imageWidth, imageHeight, width, height);
                    drawImage(handle, width, height, texture, box.left, box.top, box.right, box.bottom);
                    placement = box;
                } else {
                    placement = null;
                    draw(handle, width, height, "", -1, -1, false);
                }
                return;
            }
            float[] event = touch.poll();
            if (event != null) {
                x = event[0];
                y = event[1];
                pressed = event[2] != 0;
            }
            if (draw(handle, width, height, text, x, y, pressed)) post(onClick);
            if (!touch.isEmpty()) requestRender();
        }

        void release() {
            if (texture != 0) GLES30.glDeleteTextures(1, new int[] {texture}, 0);
            texture = 0;
            uploaded = null;
            tested = null;
            placement = null;
            destroy(handle);
            handle = 0;
        }
    }

    private static native long create();
    private static native boolean draw(long handle, int width, int height, String text, float x, float y, boolean pressed);
    private static native void drawImage(long handle, int width, int height, int texture,
            float left, float top, float right, float bottom);
    private static native void destroy(long handle);
}
