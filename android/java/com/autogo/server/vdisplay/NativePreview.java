package com.autogo.server.vdisplay;

import android.view.InputDevice;
import android.view.MotionEvent;
import java.lang.reflect.Method;

public final class NativePreview {
    private NativePreview() {}
    /** A single active touch on an explicitly selected display. */
    public static final class Window {
        private final int displayId;
        private final long downTime, eventTime;
        private final float x, y;
        private final Object inputManager;
        private final Method submit;

        public Window(int displayId, long downTime, long eventTime, float x, float y,
                      Object inputManager, Method submit) {
            this.displayId = displayId;
            this.downTime = downTime;
            this.eventTime = eventTime;
            this.x = x;
            this.y = y;
            this.inputManager = inputManager;
            this.submit = submit;
        }

        public boolean inject(int action) throws ReflectiveOperationException {
            if (displayId <= 0 || action < MotionEvent.ACTION_DOWN || action > MotionEvent.ACTION_CANCEL) return false;
            MotionEvent.PointerProperties pointer = new MotionEvent.PointerProperties();
            pointer.id = 0;
            pointer.toolType = MotionEvent.TOOL_TYPE_FINGER;
            MotionEvent.PointerCoords coords = new MotionEvent.PointerCoords();
            coords.x = x;
            coords.y = y;
            coords.size = 1;
            coords.pressure = action == MotionEvent.ACTION_UP || action == MotionEvent.ACTION_CANCEL ? 0 : 1;
            MotionEvent event = MotionEvent.obtain(downTime, eventTime, action, 1,
                new MotionEvent.PointerProperties[]{pointer}, new MotionEvent.PointerCoords[]{coords},
                0, 0, 1, 1, 0, 0, InputDevice.SOURCE_TOUCHSCREEN, 0);
            try {
                MotionEvent.class.getMethod("setDisplayId", int.class).invoke(event, displayId);
                if (!Integer.valueOf(displayId).equals(MotionEvent.class.getMethod("getDisplayId").invoke(event))) return false;
                return Boolean.TRUE.equals(submit.invoke(inputManager, event, 1));
            } finally { event.recycle(); }
        }
    }
}
