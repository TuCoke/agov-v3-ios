package com.autogo.server.imgui;

import android.os.Handler;
import android.os.Looper;
import android.os.Process;
import android.util.Log;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import com.autogo.GoJni;
import com.genymobile.scrcpy.FakeContext;
import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class ImGuiTouchHelper {
    private static final String TAG = "ImGuiTouchHelper";
    private static WindowManager windowManager;
    private static final List<TouchableView> views = new ArrayList();
    private static final Handler mainHandler = new Handler(Looper.getMainLooper());

    private static class NativeTouchListener implements View.OnTouchListener {
        @Override // android.view.View.OnTouchListener
        public native boolean onTouch(View view, MotionEvent motionEvent);

        private NativeTouchListener() {
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    static class TouchableView extends View {
        public int cachedHeight;
        public int cachedLeft;
        public int cachedTop;
        public int cachedWidth;
        private final NativeTouchListener touchListener;

        public TouchableView() {
            super(FakeContext.get());
            NativeTouchListener nativeTouchListener = new NativeTouchListener();
            this.touchListener = nativeTouchListener;
            this.cachedLeft = -1;
            this.cachedTop = -1;
            this.cachedWidth = -1;
            this.cachedHeight = -1;
            setOnTouchListener(nativeTouchListener);
        }

        public boolean needsUpdate(int i, int i2, int i3, int i4) {
            return (this.cachedLeft == i && this.cachedTop == i2 && this.cachedWidth == i3 && this.cachedHeight == i4) ? false : true;
        }

        public void updateCache(int i, int i2, int i3, int i4) {
            this.cachedLeft = i;
            this.cachedTop = i2;
            this.cachedWidth = i3;
            this.cachedHeight = i4;
        }
    }

    public static void updateTouchableRegions(final int[] iArr) {
        mainHandler.post(new Runnable() { // from class: com.autogo.server.imgui.ImGuiTouchHelper$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                ImGuiTouchHelper.lambda$updateTouchableRegions$0(iArr);
            }
        });
    }

    static /* synthetic */ void lambda$updateTouchableRegions$0(int[] iArr) {
        int length;
        int i;
        try {
            if (windowManager == null) {
                windowManager = (WindowManager) FakeContext.get().getSystemService("window");
            }
            length = iArr.length / 4;
            views.size();
        } catch (Exception e) {
            Log.e(TAG, "Exception in updateTouchableRegions", e);
            return;
        }
        while (true) {
            List<TouchableView> list = views;
            if (list.size() <= length) {
                break;
            }
            try {
                windowManager.removeView(list.remove(list.size() - 1));
            } catch (Exception e2) {
                Log.w(TAG, "Failed to remove view: " + e2.getMessage());
            }
            Log.e(TAG, "Exception in updateTouchableRegions", e);
            return;
        }
        while (true) {
            List<TouchableView> list2 = views;
            if (list2.size() >= length) {
                break;
            }
            TouchableView touchableView = new TouchableView();
            list2.add(touchableView);
            WindowManager.LayoutParams layoutParams = new WindowManager.LayoutParams(1, 1, 2003, 296, -3);
            layoutParams.gravity = 51;
            layoutParams.x = 0;
            layoutParams.y = 0;
            layoutParams.windowAnimations = 0;
            if (Process.myUid() == 2000) {
                layoutParams.packageName = FakeContext.PACKAGE_NAME;
            }
            try {
                windowManager.addView(touchableView, layoutParams);
            } catch (Throwable unused) {
                if (Process.myUid() == 0) {
                    GoJni.FloatwinPatch();
                    windowManager.addView(touchableView, layoutParams);
                }
            }
            Log.e(TAG, "Exception in updateTouchableRegions", e);
            return;
        }
        for (i = 0; i < length; i++) {
            int i2 = i * 4;
            int i3 = iArr[i2];
            int i4 = iArr[i2 + 1];
            int i5 = iArr[i2 + 2] - i3;
            int i6 = iArr[i2 + 3] - i4;
            TouchableView touchableView2 = views.get(i);
            if (touchableView2.needsUpdate(i3, i4, i5, i6)) {
                WindowManager.LayoutParams layoutParams2 = (WindowManager.LayoutParams) touchableView2.getLayoutParams();
                layoutParams2.x = i3;
                layoutParams2.y = i4;
                layoutParams2.width = i5;
                layoutParams2.height = i6;
                windowManager.updateViewLayout(touchableView2, layoutParams2);
                touchableView2.updateCache(i3, i4, i5, i6);
            }
        }
    }

    public static void destroy() {
        mainHandler.post(new Runnable() { // from class: com.autogo.server.imgui.ImGuiTouchHelper$$ExternalSyntheticLambda1
            @Override // java.lang.Runnable
            public final void run() {
                ImGuiTouchHelper.lambda$destroy$1();
            }
        });
    }

    static /* synthetic */ void lambda$destroy$1() {
        Iterator<TouchableView> it = views.iterator();
        while (it.hasNext()) {
            try {
                windowManager.removeView(it.next());
            } catch (Exception unused) {
            }
        }
        views.clear();
    }
}
