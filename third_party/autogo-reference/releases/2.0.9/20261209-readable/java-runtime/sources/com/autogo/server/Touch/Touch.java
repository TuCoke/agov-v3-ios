package com.autogo.server.Touch;

import android.os.SystemClock;
import android.view.MotionEvent;
import com.genymobile.scrcpy.control.Pointer;
import com.genymobile.scrcpy.control.PointersState;
import com.genymobile.scrcpy.device.Device;
import com.genymobile.scrcpy.device.Point;
import com.genymobile.scrcpy.util.Ln;
import com.genymobile.scrcpy.wrappers.InputManager;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.util.Random;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class Touch {
    static long lastTouchDown;
    private static final PointersState pointersState = new PointersState();
    private static final MotionEvent.PointerProperties[] pointerProperties = new MotionEvent.PointerProperties[10];
    private static final MotionEvent.PointerCoords[] pointerCoords = new MotionEvent.PointerCoords[10];
    private static final InputManager inputManager = ServiceManager.getInputManager();

    static {
        initPointers();
    }

    private static void initPointers() {
        for (int i = 0; i < 10; i++) {
            MotionEvent.PointerProperties pointerProperties2 = new MotionEvent.PointerProperties();
            pointerProperties2.toolType = 1;
            MotionEvent.PointerCoords pointerCoords2 = new MotionEvent.PointerCoords();
            pointerCoords2.orientation = 0.0f;
            pointerCoords2.size = 0.0f;
            pointerProperties[i] = pointerProperties2;
            pointerCoords[i] = pointerCoords2;
        }
    }

    private static synchronized boolean injectTouchEvent(int i, long j, int i2, int i3, float f, int i4) {
        int i5;
        MotionEvent motionEventObtain;
        int i6 = i;
        synchronized (Touch.class) {
            long jUptimeMillis = SystemClock.uptimeMillis();
            PointersState pointersState2 = pointersState;
            int pointerIndex = pointersState2.getPointerIndex(j);
            if (pointerIndex == -1) {
                Ln.w("Too many pointers for touch event");
                return false;
            }
            Pointer pointer = pointersState2.get(pointerIndex);
            pointer.setPoint(new Point(i2, i3));
            pointer.setPressure(f);
            pointer.setUp(i6 == 1);
            MotionEvent.PointerProperties[] pointerPropertiesArr = pointerProperties;
            MotionEvent.PointerCoords[] pointerCoordsArr = pointerCoords;
            int iUpdate = pointersState2.update(pointerPropertiesArr, pointerCoordsArr);
            if (iUpdate == 1) {
                if (i6 == 0) {
                    lastTouchDown = jUptimeMillis;
                    i5 = 0;
                } else if (i6 == 1) {
                    i5 = 1;
                }
                motionEventObtain = MotionEvent.obtain(lastTouchDown, jUptimeMillis, i5, iUpdate, pointerPropertiesArr, pointerCoordsArr, 0, 0, 1.0f, 1.0f, 0, 0, 4098, 0);
                if (i4 == 0 && !InputManager.setDisplayId(motionEventObtain, i4)) {
                    Ln.w("Failed to set display id " + i4 + " for touch event");
                    return false;
                }
                return inputManager.injectInputEvent(motionEventObtain, 0);
            }
            if (iUpdate > 1) {
                if (i6 == 0) {
                    i6 = (pointerIndex << 8) | 5;
                } else if (i6 == 1) {
                    i6 = (pointerIndex << 8) | 6;
                }
            }
            i5 = i6;
            motionEventObtain = MotionEvent.obtain(lastTouchDown, jUptimeMillis, i5, iUpdate, pointerPropertiesArr, pointerCoordsArr, 0, 0, 1.0f, 1.0f, 0, 0, 4098, 0);
            if (i4 == 0) {
            }
            return inputManager.injectInputEvent(motionEventObtain, 0);
        }
    }

    public static void up(int i, int i2, int i3, int i4) {
        injectTouchEvent(1, i3, i, i2, 0.0f, i4);
    }

    public static void move(int i, int i2, int i3, int i4) {
        injectTouchEvent(2, i3, i, i2, 1.0f, i4);
    }

    public static void down(int i, int i2, int i3, int i4) {
        injectTouchEvent(0, i3, i, i2, 1.0f, i4);
    }

    public static void keyCode(int i, int i2) {
        Device.pressReleaseKeycode(i, i2, 0);
    }

    public static void keyCodeDown(int i, int i2) {
        Device.pressReleaseKeycodeDown(i, i2, 0);
    }

    public static void keyCodeUp(int i, int i2) {
        Device.pressReleaseKeycodeUp(i, i2, 0);
    }

    public static void swipe(int i, int i2, int i3, int i4, int i5, int i6, int i7) throws InterruptedException {
        int i8;
        long j;
        long j2;
        down(i, i2, i6, i7);
        int iMax = Math.max(i5 / 10, 1);
        float f = iMax;
        float f2 = (i3 - i) / f;
        float f3 = (i4 - i2) / f;
        long j3 = (i5 * 1000000) / iMax;
        long jNanoTime = System.nanoTime();
        int i9 = 0;
        while (i9 < iMax) {
            i9++;
            long jNanoTime2 = (i9 * j3) - (System.nanoTime() - jNanoTime);
            if (jNanoTime2 > 0) {
                i8 = iMax;
                j = j3;
                j2 = 1000000;
                try {
                    Thread.sleep(jNanoTime2 / 1000000, (int) (jNanoTime2 % 1000000));
                } catch (InterruptedException unused) {
                }
            } else {
                i8 = iMax;
                j = j3;
                j2 = 1000000;
            }
            float f4 = i9;
            move(((int) (f2 * f4)) + i, ((int) (f4 * f3)) + i2, i6, i7);
            iMax = i8;
            j3 = j;
        }
        up(i3, i4, i6, i7);
    }

    public static void swipeWithBezier(int i, int i2, int i3, int i4, int i5, int i6, int i7) throws InterruptedException {
        float f;
        float f2;
        int i8 = i;
        down(i8, i2, i6, i7);
        Random random = new Random();
        int iMax = Math.max(i5 / 10, 1);
        long j = (i5 * 1000000) / iMax;
        float f3 = i4 - i2;
        float fMin = Math.min((float) Math.sqrt((r0 * r0) + (f3 * f3)), 200.0f) * 0.4f;
        float fAtan2 = ((float) Math.atan2(f3, i3 - i8)) + 1.5707964f;
        float fNextFloat = (random.nextFloat() - 0.5f) * fMin;
        double d = fAtan2;
        float fCos = ((i8 + i3) / 2) + (((float) Math.cos(d)) * fNextFloat);
        float fSin = (fNextFloat * ((float) Math.sin(d))) + ((i2 + i4) / 2);
        long jNanoTime = System.nanoTime();
        int i9 = 0;
        while (i9 <= iMax) {
            float f4 = i9 / iMax;
            float f5 = 1.0f - f4;
            float f6 = f5 * f5;
            float f7 = 2.0f * f4 * f5;
            float f8 = f4 * f4;
            float f9 = (i8 * f6) + (f7 * fCos) + (i3 * f8);
            float f10 = (f6 * i2) + (f7 * fSin) + (f8 * i4);
            int i10 = i9 + 1;
            long jNanoTime2 = (i10 * j) - (System.nanoTime() - jNanoTime);
            if (jNanoTime2 > 0) {
                f = fSin;
                f2 = fCos;
                try {
                    Thread.sleep(jNanoTime2 / 1000000, (int) (jNanoTime2 % 1000000));
                } catch (InterruptedException e) {
                    e.printStackTrace();
                }
            } else {
                f = fSin;
                f2 = fCos;
            }
            move((int) f9, (int) f10, i6, i7);
            i8 = i;
            fCos = f2;
            i9 = i10;
            fSin = f;
        }
        up(i3, i4, i6, i7);
    }
}
