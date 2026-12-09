package com.autogo.server.window;

import android.graphics.Matrix;
import android.graphics.Rect;
import android.graphics.RectF;
import android.graphics.Region;
import android.graphics.RegionIterator;
import android.util.Pair;
import android.view.InputWindowHandle;
import android.window.WindowInfosListener;
import java.util.ArrayList;
import java.util.function.Consumer;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
final class ImeWindowObserver extends WindowInfosListener {
    private final Consumer<int[]> changed;
    private volatile boolean closed;

    ImeWindowObserver(Consumer<int[]> consumer) {
        this.changed = consumer;
    }

    void start() throws IllegalAccessException, IllegalArgumentException {
        Pair<InputWindowHandle[], WindowInfosListener.DisplayInfo[]> pairRegister = register();
        onWindowInfosChanged((InputWindowHandle[]) pairRegister.first, (WindowInfosListener.DisplayInfo[]) pairRegister.second);
    }

    void stop() {
        this.closed = true;
        unregister();
    }

    @Override // android.window.WindowInfosListener
    public void onWindowInfosChanged(InputWindowHandle[] inputWindowHandleArr, WindowInfosListener.DisplayInfo[] displayInfoArr) throws IllegalAccessException, IllegalArgumentException {
        if (this.closed) {
            return;
        }
        try {
            Matrix matrix = null;
            for (WindowInfosListener.DisplayInfo displayInfo : displayInfoArr) {
                if (displayInfo.getClass().getField("mDisplayId").getInt(displayInfo) == 0) {
                    matrix = (Matrix) displayInfo.getClass().getField("mTransform").get(displayInfo);
                }
            }
            int i = Class.forName("android.os.InputConfig").getField("NOT_VISIBLE").getInt(null);
            Region region = new Region();
            for (InputWindowHandle inputWindowHandle : inputWindowHandleArr) {
                Class<?> cls = inputWindowHandle.getClass();
                int i2 = cls.getField("layoutParamsType").getInt(inputWindowHandle);
                if ((i2 == 2011 || i2 == 2012) && cls.getField("displayId").getInt(inputWindowHandle) == 0 && (cls.getField("inputConfig").getInt(inputWindowHandle) & i) == 0) {
                    Region region2 = (Region) cls.getField("touchableRegion").get(inputWindowHandle);
                    Rect rect = new Rect();
                    RegionIterator regionIterator = new RegionIterator(region2);
                    while (regionIterator.next(rect)) {
                        if (matrix != null) {
                            RectF rectF = new RectF(rect);
                            matrix.mapRect(rectF);
                            rectF.roundOut(rect);
                        }
                        region.op(rect, Region.Op.UNION);
                    }
                }
            }
            ArrayList arrayList = new ArrayList();
            Rect rect2 = new Rect();
            RegionIterator regionIterator2 = new RegionIterator(region);
            while (regionIterator2.next(rect2)) {
                arrayList.add(Integer.valueOf(rect2.left));
                arrayList.add(Integer.valueOf(rect2.top));
                arrayList.add(Integer.valueOf(rect2.right));
                arrayList.add(Integer.valueOf(rect2.bottom));
            }
            int size = arrayList.size();
            int[] iArr = new int[size];
            for (int i3 = 0; i3 < size; i3++) {
                iArr[i3] = ((Integer) arrayList.get(i3)).intValue();
            }
            this.changed.accept(iArr);
        } catch (ReflectiveOperationException | RuntimeException unused) {
            this.changed.accept(null);
        }
    }
}
