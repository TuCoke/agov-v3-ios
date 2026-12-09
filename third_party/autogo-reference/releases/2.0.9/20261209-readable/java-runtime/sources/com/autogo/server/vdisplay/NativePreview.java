package com.autogo.server.vdisplay;

import android.content.Context;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.content.res.ColorStateList;
import android.content.res.Configuration;
import android.graphics.Canvas;
import android.graphics.ColorFilter;
import android.graphics.Matrix;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.Point;
import android.graphics.Rect;
import android.graphics.RectF;
import android.graphics.SurfaceTexture;
import android.graphics.Typeface;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.RippleDrawable;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.text.TextUtils;
import android.util.Log;
import android.view.MotionEvent;
import android.view.Surface;
import android.view.TextureView;
import android.view.View;
import android.view.ViewConfiguration;
import android.view.WindowManager;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import com.autogo.server.Utils.ShellWindowManager;
import com.autogo.server.Utils.Utils;
import com.autogo.server.vdisplay.NativePreview;
import com.autogo.server.vdisplay.PreviewAudio;
import com.autogo.server.window.WindowLayers;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.device.DisplayInfo;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import com.genymobile.scrcpy.wrappers.SurfaceControl;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class NativePreview {
    public static final int DESTROY = 6;
    public static final int HIDE = 2;
    private static final int MAXIMIZE_ICON = 5;
    private static final int MINIMIZE_ICON = 1;
    private static final int MUTE_ICON = 8;
    public static final int POSITION = 5;
    private static final int RESIZE_ICON = 3;
    private static final int RESTORE_ICON = 2;
    private static final int ROTATE_ICON = 0;
    private static final int SCREEN_ICON = 4;
    public static final int SHOW = 1;
    public static final int SIZE = 4;
    private static final int SOUND_ICON = 7;
    private static final String TAG = "AutoGoNativePreview";
    public static final int TITLE = 3;
    private static final int UNMAXIMIZE_ICON = 6;
    private static Palette lastPalette;
    private static boolean themeRefreshScheduled;
    private static final Handler MAIN = new Handler(Looper.getMainLooper());
    private static final Map<Integer, Window> WINDOWS = new HashMap();
    private static int activePreviewId = -1;
    private static final Runnable THEME_REFRESH = new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview.1
        @Override // java.lang.Runnable
        public void run() {
            boolean unused = NativePreview.themeRefreshScheduled = false;
            Palette palette = NativePreview.readPalette();
            for (Window window : NativePreview.WINDOWS.values()) {
                if (window.added) {
                    window.applyPalette(palette);
                }
            }
            NativePreview.updateThemeWatch();
        }
    };

    /* JADX INFO: Access modifiers changed from: private */
    public static void updateThemeWatch() {
        Iterator<Window> it = WINDOWS.values().iterator();
        while (it.hasNext()) {
            if (it.next().added) {
                if (themeRefreshScheduled) {
                    return;
                }
                themeRefreshScheduled = true;
                MAIN.postDelayed(THEME_REFRESH, 1000L);
                return;
            }
        }
        MAIN.removeCallbacks(THEME_REFRESH);
        themeRefreshScheduled = false;
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static Palette readPalette() {
        Configuration configuration = ServiceManager.getActivityManager().getConfiguration();
        if (configuration == null) {
            Palette palette = lastPalette;
            if (palette != null) {
                return palette;
            }
            configuration = FakeContext.get().getResources().getConfiguration();
        }
        int i = configuration.uiMode & 48;
        if (i == 32) {
            lastPalette = Palette.DARK;
        } else if (i == 16 || lastPalette == null) {
            lastPalette = Palette.LIGHT;
        }
        return lastPalette;
    }

    private static final class Palette {
        final int accent;
        final int border;
        final int canvas;
        final int chrome;
        final int muted;
        final int ripple;
        final int text;
        static final Palette LIGHT = new Palette(-460035, -2827032, -14866119, -10589312, -14192671, -1183242, 574321356);
        static final Palette DARK = new Palette(-14933200, -13287084, -1182982, -6049854, -8341761, -16249838, 863939327);

        Palette(int i, int i2, int i3, int i4, int i5, int i6, int i7) {
            this.chrome = i;
            this.border = i2;
            this.text = i3;
            this.muted = i4;
            this.accent = i5;
            this.canvas = i6;
            this.ripple = i7;
        }
    }

    private NativePreview() {
    }

    public static boolean control(final int i, final int i2, final int i3, final int i4, final String str) {
        boolean zBooleanValue;
        if (Looper.myLooper() == Looper.getMainLooper()) {
            return apply(i, i2, i3, i4, str);
        }
        FutureTask futureTask = new FutureTask(new Callable() { // from class: com.autogo.server.vdisplay.NativePreview$$ExternalSyntheticLambda0
            @Override // java.util.concurrent.Callable
            public final Object call() {
                return Boolean.valueOf(NativePreview.apply(i, i2, i3, i4, str));
            }
        });
        boolean z = false;
        if (!MAIN.post(futureTask)) {
            return false;
        }
        boolean z2 = false;
        while (true) {
            try {
                try {
                    zBooleanValue = ((Boolean) futureTask.get()).booleanValue();
                    break;
                } catch (InterruptedException unused) {
                    z2 = true;
                } catch (ExecutionException e) {
                    Log.e(TAG, "Preview command failed", e.getCause());
                    if (z2) {
                        Thread.currentThread().interrupt();
                    }
                    return z;
                }
            } catch (Throwable th) {
                if (z2) {
                    Thread.currentThread().interrupt();
                }
                throw th;
            }
        }
        if (z2) {
            Thread.currentThread().interrupt();
        }
        return zBooleanValue;
    }

    private static boolean apply(int i, int i2, int i3, int i4, String str) {
        DisplayInfo displayInfo;
        Map<Integer, Window> map = WINDOWS;
        Window window = map.get(Integer.valueOf(i));
        try {
            if (i2 == 6) {
                PreviewAudio.releaseAsync(i);
                if (window != null) {
                    map.remove(Integer.valueOf(i));
                    window.hide();
                }
                return true;
            }
            if (window == null) {
                if (i2 == 2) {
                    return true;
                }
                if (i <= 0 || (displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(i)) == null) {
                    return false;
                }
                Window window2 = new Window(i, displayInfo.getSize().getWidth(), displayInfo.getSize().getHeight());
                try {
                    map.put(Integer.valueOf(i), window2);
                    window = window2;
                } catch (Throwable th) {
                    th = th;
                    window = window2;
                    Log.e(TAG, "display=" + i + " command=" + i2 + " failed", th);
                    if (window != null && i2 == 1) {
                        window.hide();
                    }
                    return false;
                }
            }
            if (i2 == 1) {
                window.show();
            } else if (i2 == 2) {
                window.hide();
            } else if (i2 == 3) {
                window.setTitle(str);
            } else if (i2 != 4) {
                if (i2 != 5) {
                    return false;
                }
                window.setPosition(i3, i4);
            } else {
                if (i4 != 0) {
                    return false;
                }
                window.setScale(i3);
            }
            return true;
        } catch (Throwable th2) {
            th = th2;
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Window implements TextureView.SurfaceTextureListener, DisplayManager.DisplayListener {
        boolean added;
        Drawable appIcon;
        boolean audioBusy;
        ImageView audioButton;
        boolean audioMuted;
        FrameLayout body;
        final List<ImageView> buttons;
        final Context context;
        final MotionEvent.PointerCoords[] coordinates;
        final float density;
        final DisplayManager displays;
        long downTime;
        ImageView fullRestoreButton;
        PreviewGeometry geometry;
        TextView hint;
        ImageView iconView;
        final int id;
        int lastX;
        int lastY;
        boolean listening;
        boolean maximized;
        final List<Runnable> menuRefreshers;
        boolean minimizeRequested;
        boolean minimized;
        WindowManager.LayoutParams minimizedParams;
        Mirror mirror;
        int normalX;
        int normalY;
        final List<ImageView> overflowActions;
        FrameLayout overflowLayer;
        Palette palette;
        final WindowManager.LayoutParams params;
        int pointer;
        final MotionEvent.PointerProperties[] properties;
        FrameLayout root;
        boolean rotated;
        final boolean rotationAllowed;
        float scalePercent;
        int sourceHeight;
        int sourceWidth;
        TextView status;
        TextureView texture;
        String title;
        TextView titleView;
        final WindowManager wm;

        static /* synthetic */ void lambda$showExpanded$6() {
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayAdded(int i) {
        }

        Window(int i, int i2, int i3) throws IllegalAccessException, NoSuchFieldException, IllegalArgumentException {
            FakeContext fakeContext = FakeContext.get();
            this.context = fakeContext;
            this.wm = (WindowManager) fakeContext.getSystemService("window");
            this.displays = (DisplayManager) fakeContext.getSystemService("display");
            this.density = fakeContext.getResources().getDisplayMetrics().density;
            this.scalePercent = 50.0f;
            this.buttons = new ArrayList();
            this.overflowActions = new ArrayList();
            this.menuRefreshers = new ArrayList();
            this.pointer = -1;
            MotionEvent.PointerProperties[] pointerPropertiesArr = {new MotionEvent.PointerProperties()};
            this.properties = pointerPropertiesArr;
            this.coordinates = new MotionEvent.PointerCoords[]{new MotionEvent.PointerCoords()};
            this.rotationAllowed = Utils.isVirtualDisplayCreatedLandscape(i);
            this.id = i;
            this.sourceWidth = i2;
            this.sourceHeight = i3;
            this.title = "虚拟屏 " + i;
            WindowManager.LayoutParams layoutParams = new WindowManager.LayoutParams(1, 1, Build.VERSION.SDK_INT >= 26 ? 2038 : 2003, 16777512, -3);
            this.params = layoutParams;
            layoutParams.gravity = 51;
            layoutParams.x = 50;
            layoutParams.y = 80;
            layoutParams.packageName = fakeContext.getPackageName();
            layoutParams.setTitle("AutoGoNativePreview-" + i);
            layoutParams.windowAnimations = 0;
            applyScale();
            ShellWindowManager.configureTrustedOverlay(fakeContext, layoutParams);
            pointerPropertiesArr[0].id = 0;
            pointerPropertiesArr[0].toolType = 1;
        }

        int dp(int i) {
            return Math.max(1, Math.round(i * this.density));
        }

        TextView label(String str, int i, int i2) {
            TextView textView = new TextView(this.context);
            textView.setText(str);
            textView.setTextSize(i);
            textView.setIncludeFontPadding(false);
            textView.setTypeface(Typeface.DEFAULT);
            textView.setTextColor(i2);
            textView.setGravity(16);
            return textView;
        }

        ImageView button(int i, String str, final Runnable runnable) {
            ImageView imageView = new ImageView(this.context);
            imageView.setImageDrawable(new ChromeIcon(i, this.palette.muted));
            imageView.setPadding(dp(12), dp(12), dp(12), dp(12));
            imageView.setContentDescription(str);
            imageView.setOnClickListener(new View.OnClickListener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda0
                @Override // android.view.View.OnClickListener
                public final void onClick(View view) {
                    runnable.run();
                }
            });
            imageView.setBackground(new RippleDrawable(ColorStateList.valueOf(this.palette.ripple), null, round(-1, dp(NativePreview.MUTE_ICON))));
            this.buttons.add(imageView);
            return imageView;
        }

        GradientDrawable round(int i, int i2) {
            GradientDrawable gradientDrawable = new GradientDrawable();
            gradientDrawable.setColor(i);
            gradientDrawable.setCornerRadius(i2);
            return gradientDrawable;
        }

        /* renamed from: com.autogo.server.vdisplay.NativePreview$Window$1, reason: invalid class name */
        class AnonymousClass1 extends FrameLayout {
            boolean activateAfterUp;

            AnonymousClass1(Context context) {
                super(context);
            }

            @Override // android.view.ViewGroup, android.view.View
            public boolean dispatchTouchEvent(MotionEvent motionEvent) {
                int actionMasked = motionEvent.getActionMasked();
                if (actionMasked == 0) {
                    this.activateAfterUp = false;
                    if (NativePreview.activePreviewId != Window.this.id) {
                        if (ShellWindowManager.bringToFront(this)) {
                            int unused = NativePreview.activePreviewId = Window.this.id;
                        } else {
                            this.activateAfterUp = true;
                        }
                    }
                }
                boolean zDispatchTouchEvent = super.dispatchTouchEvent(motionEvent);
                if (actionMasked == 1 && this.activateAfterUp) {
                    this.activateAfterUp = false;
                    NativePreview.MAIN.post(new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$1$$ExternalSyntheticLambda0
                        @Override // java.lang.Runnable
                        public final void run() {
                            this.f$0.m18xa795d52b(this);
                        }
                    });
                } else if (actionMasked == 3) {
                    this.activateAfterUp = false;
                }
                return zDispatchTouchEvent;
            }

            /* renamed from: lambda$dispatchTouchEvent$0$com-autogo-server-vdisplay-NativePreview$Window$1, reason: not valid java name */
            /* synthetic */ void m18xa795d52b(FrameLayout frameLayout) {
                Window.this.activateLegacy(frameLayout);
            }
        }

        void createRoot() {
            this.palette = (!this.maximized || this.minimized) ? NativePreview.readPalette() : Palette.DARK;
            AnonymousClass1 anonymousClass1 = new AnonymousClass1(this.context);
            this.root = anonymousClass1;
            WindowLayers.mark(anonymousClass1, 0);
            if (Build.VERSION.SDK_INT >= 29) {
                this.root.setForceDarkAllowed(false);
            }
            boolean z = this.maximized && !this.minimized;
            GradientDrawable gradientDrawableRound = round(z ? -16777216 : this.palette.chrome, z ? 0 : dp(10));
            gradientDrawableRound.setStroke(z ? 0 : dp(1), this.palette.border);
            this.root.setBackground(gradientDrawableRound);
            this.root.setClipToOutline(true);
            this.root.setElevation(z ? 0.0f : dp(NativePreview.MUTE_ICON));
            int iDp = z ? 0 : dp(1);
            this.root.setPadding(iDp, iDp, iDp, iDp);
        }

        ImageView createAppIcon() {
            ImageView imageView = new ImageView(this.context);
            this.iconView = imageView;
            imageView.setScaleType(ImageView.ScaleType.FIT_CENTER);
            ImageView imageView2 = this.iconView;
            Drawable chromeIcon = this.appIcon;
            if (chromeIcon == null) {
                chromeIcon = new ChromeIcon(4, this.palette.accent);
            }
            imageView2.setImageDrawable(chromeIcon);
            return this.iconView;
        }

        void setTitle(String str) throws PackageManager.NameNotFoundException {
            if (str == null) {
                str = "";
            }
            this.title = str;
            if (str.indexOf(46) > 0 && this.title.indexOf(32) < 0) {
                try {
                    PackageManager packageManager = this.context.getPackageManager();
                    ApplicationInfo applicationInfo = packageManager.getApplicationInfo(this.title, 0);
                    CharSequence applicationLabel = packageManager.getApplicationLabel(applicationInfo);
                    if (applicationLabel != null && applicationLabel.length() > 0) {
                        this.title = applicationLabel.toString();
                    }
                    this.appIcon = packageManager.getApplicationIcon(applicationInfo);
                } catch (PackageManager.NameNotFoundException | RuntimeException unused) {
                }
            }
            updateTitle();
        }

        void show() {
            if (this.minimizeRequested) {
                showMinimized();
            } else {
                showExpanded();
            }
        }

        void restore() {
            this.minimizeRequested = false;
            showExpanded();
        }

        void showExpanded() {
            if (!this.added || this.minimized) {
                detach();
                this.minimized = false;
                applyScale();
                createRoot();
                if (this.maximized) {
                    this.root.addView(createBody(), new FrameLayout.LayoutParams(-1, -1));
                    ImageView imageViewButton = button(6, "恢复预览大小", new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda15
                        @Override // java.lang.Runnable
                        public final void run() {
                            this.f$0.m8xa9d0ddc0();
                        }
                    });
                    this.fullRestoreButton = imageViewButton;
                    imageViewButton.setPadding(dp(9), dp(9), dp(9), dp(9));
                    this.fullRestoreButton.setBackground(new RippleDrawable(ColorStateList.valueOf(Palette.DARK.ripple), round(-870308302, dp(NativePreview.MUTE_ICON)), null));
                    this.root.addView(this.fullRestoreButton);
                    positionFullRestoreButton();
                    attach(this.params);
                    return;
                }
                LinearLayout linearLayout = new LinearLayout(this.context);
                linearLayout.setOrientation(1);
                this.root.addView(linearLayout, new FrameLayout.LayoutParams(-1, -1));
                final LinearLayout linearLayout2 = new LinearLayout(this.context);
                linearLayout2.setGravity(16);
                linearLayout2.setPadding(dp(2), 0, dp(2), 0);
                createAppIcon();
                this.iconView.setPadding(dp(11), dp(11), dp(11), dp(11));
                this.iconView.setOnClickListener(new View.OnClickListener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda16
                    @Override // android.view.View.OnClickListener
                    public final void onClick(View view) {
                        this.f$0.m9xa95a77c1(view);
                    }
                });
                linearLayout2.addView(this.iconView, new LinearLayout.LayoutParams(dp(44), dp(44)));
                TextView textViewLabel = label(this.title, 13, this.palette.text);
                this.titleView = textViewLabel;
                textViewLabel.setSingleLine(true);
                this.titleView.setEllipsize(TextUtils.TruncateAt.END);
                this.titleView.setTypeface(Typeface.create("sans-serif-medium", 0));
                LinearLayout.LayoutParams layoutParams = new LinearLayout.LayoutParams(0, -1, 1.0f);
                layoutParams.leftMargin = dp(4);
                linearLayout2.addView(this.titleView, layoutParams);
                ImageView imageViewButton2 = button(NativePreview.SOUND_ICON, "静音此屏应用", new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda1
                    @Override // java.lang.Runnable
                    public final void run() {
                        this.f$0.toggleAudio();
                    }
                });
                this.audioButton = imageViewButton2;
                linearLayout2.addView(imageViewButton2, new LinearLayout.LayoutParams(dp(44), -1));
                updateAudioButton();
                if (this.rotationAllowed) {
                    linearLayout2.addView(button(0, "旋转预览", new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda2
                        @Override // java.lang.Runnable
                        public final void run() {
                            this.f$0.m10xa8e411c2();
                        }
                    }), new LinearLayout.LayoutParams(dp(44), -1));
                }
                linearLayout2.addView(button(5, "最大化预览", new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda3
                    @Override // java.lang.Runnable
                    public final void run() {
                        this.f$0.m11xa86dabc3();
                    }
                }), new LinearLayout.LayoutParams(dp(44), -1));
                linearLayout2.addView(button(1, "最小化预览", new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda4
                    @Override // java.lang.Runnable
                    public final void run() {
                        this.f$0.minimize();
                    }
                }), new LinearLayout.LayoutParams(dp(44), -1));
                final ArrayList arrayList = new ArrayList(this.buttons);
                final ImageView imageView = this.iconView;
                final FrameLayout frameLayout = this.root;
                linearLayout2.addOnLayoutChangeListener(new View.OnLayoutChangeListener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda5
                    @Override // android.view.View.OnLayoutChangeListener
                    public final void onLayoutChange(View view, int i, int i2, int i3, int i4, int i5, int i6, int i7, int i8) {
                        this.f$0.m12xa7f745c4(frameLayout, linearLayout2, arrayList, imageView, view, i, i2, i3, i4, i5, i6, i7, i8);
                    }
                });
                linearLayout.addView(linearLayout2, new LinearLayout.LayoutParams(-1, dp(44)));
                createBody();
                linearLayout.addView(this.body, new LinearLayout.LayoutParams(-1, 0, 1.0f));
                TextView textViewLabel2 = label("#" + this.id + "   ·   " + this.sourceWidth + " × " + this.sourceHeight, 10, this.palette.muted);
                this.hint = textViewLabel2;
                textViewLabel2.setPadding(dp(10), 0, dp(44), 0);
                linearLayout.addView(this.hint, new LinearLayout.LayoutParams(-1, dp(20)));
                ImageView imageViewButton3 = button(3, "调整预览大小", new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda6
                    @Override // java.lang.Runnable
                    public final void run() {
                        NativePreview.Window.lambda$showExpanded$6();
                    }
                });
                imageViewButton3.setPadding(dp(22), dp(22), dp(6), dp(6));
                this.root.addView(imageViewButton3, new FrameLayout.LayoutParams(dp(44), dp(44), 85));
                drag(this.titleView, false);
                drag(linearLayout2, false);
                drag(imageViewButton3, true);
                attach(this.params);
            }
        }

        /* renamed from: lambda$showExpanded$1$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m8xa9d0ddc0() {
            setMaximized(false);
        }

        /* renamed from: lambda$showExpanded$2$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m9xa95a77c1(View view) {
            toggleOverflow();
        }

        /* renamed from: lambda$showExpanded$3$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m10xa8e411c2() {
            rotate(!this.rotated);
        }

        /* renamed from: lambda$showExpanded$4$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m11xa86dabc3() {
            setMaximized(true);
        }

        /* renamed from: lambda$showExpanded$5$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m12xa7f745c4(FrameLayout frameLayout, LinearLayout linearLayout, List list, ImageView imageView, View view, int i, int i2, int i3, int i4, int i5, int i6, int i7, int i8) {
            if (this.root != frameLayout) {
                return;
            }
            int i9 = i3 - i;
            int size = list.size() - Math.max(0, Math.min(list.size(), ((Math.max(0, (i9 - linearLayout.getPaddingLeft()) - linearLayout.getPaddingRight()) - dp(44)) - dp(28)) / dp(44)));
            ArrayList arrayList = new ArrayList(list.subList(0, size));
            if (!this.overflowActions.equals(arrayList)) {
                dismissOverflow();
                this.overflowActions.clear();
                this.overflowActions.addAll(arrayList);
            } else if (this.overflowLayer != null && (i9 != i7 - i5 || i4 - i2 != i8 - i6)) {
                dismissOverflow();
            }
            int i10 = 0;
            while (i10 < list.size()) {
                ((ImageView) list.get(i10)).setVisibility(i10 < size ? NativePreview.MUTE_ICON : 0);
                i10++;
            }
            imageView.setContentDescription(size > 0 ? "应用图标，更多操作（" + size + "）" : "应用图标");
            imageView.setClickable(size > 0);
        }

        void dismissOverflow() {
            FrameLayout frameLayout;
            FrameLayout frameLayout2 = this.overflowLayer;
            if (frameLayout2 != null && (frameLayout = this.root) != null) {
                frameLayout.removeView(frameLayout2);
            }
            this.overflowLayer = null;
            this.menuRefreshers.clear();
        }

        void toggleOverflow() {
            if (this.overflowLayer != null) {
                dismissOverflow();
                return;
            }
            if (this.overflowActions.isEmpty() || this.root == null || this.minimized || this.maximized) {
                return;
            }
            FrameLayout frameLayout = new FrameLayout(this.context);
            frameLayout.setOnClickListener(new View.OnClickListener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda9
                @Override // android.view.View.OnClickListener
                public final void onClick(View view) {
                    this.f$0.m15x228d8726(view);
                }
            });
            int i = 12;
            frameLayout.setElevation(dp(12));
            FrameLayout.LayoutParams layoutParams = new FrameLayout.LayoutParams(-1, -1);
            layoutParams.topMargin = dp(44);
            this.root.addView(frameLayout, layoutParams);
            this.overflowLayer = frameLayout;
            final ScrollView scrollView = new ScrollView(this.context);
            scrollView.setFillViewport(false);
            scrollView.setVerticalScrollBarEnabled(false);
            scrollView.setClipToOutline(true);
            LinearLayout linearLayout = new LinearLayout(this.context);
            linearLayout.setOrientation(1);
            linearLayout.setPadding(dp(4), dp(4), dp(4), dp(4));
            linearLayout.setClickable(true);
            int i2 = -2;
            scrollView.addView(linearLayout, new FrameLayout.LayoutParams(-1, -2));
            int i3 = 16;
            int iMax = Math.max(1, Math.min(dp(240), this.root.getWidth() - dp(16)));
            int i4 = NativePreview.MUTE_ICON;
            int i5 = 48;
            FrameLayout.LayoutParams layoutParams2 = new FrameLayout.LayoutParams(iMax, Math.max(1, Math.min(dp(NativePreview.MUTE_ICON) + (dp(48) * this.overflowActions.size()), this.root.getHeight() - dp(60))), 51);
            layoutParams2.leftMargin = dp(NativePreview.MUTE_ICON);
            layoutParams2.topMargin = dp(4);
            frameLayout.addView(scrollView, layoutParams2);
            for (final ImageView imageView : this.overflowActions) {
                final LinearLayout linearLayout2 = new LinearLayout(this.context);
                linearLayout2.setGravity(i3);
                linearLayout2.setMinimumHeight(dp(i5));
                linearLayout2.setPadding(dp(i4), dp(6), dp(i4), dp(6));
                final ImageView imageView2 = new ImageView(this.context);
                linearLayout2.addView(imageView2, new LinearLayout.LayoutParams(dp(20), dp(20)));
                final TextView textViewLabel = label("", i, this.palette.text);
                textViewLabel.setMaxLines(2);
                textViewLabel.setEllipsize(TextUtils.TruncateAt.END);
                LinearLayout.LayoutParams layoutParams3 = new LinearLayout.LayoutParams(0, i2, 1.0f);
                layoutParams3.leftMargin = dp(i4);
                linearLayout2.addView(textViewLabel, layoutParams3);
                linearLayout.addView(linearLayout2, new LinearLayout.LayoutParams(-1, i2));
                linearLayout2.setOnClickListener(new View.OnClickListener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda10
                    @Override // android.view.View.OnClickListener
                    public final void onClick(View view) {
                        this.f$0.m16x22172127(imageView, view);
                    }
                });
                this.menuRefreshers.add(new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda11
                    @Override // java.lang.Runnable
                    public final void run() {
                        this.f$0.m17x21a0bb28(imageView, textViewLabel, linearLayout2, imageView2);
                    }
                });
                layoutParams2 = layoutParams2;
                i5 = 48;
                i4 = i4;
                i = 12;
                i2 = -2;
                i3 = 16;
            }
            FrameLayout.LayoutParams layoutParams4 = layoutParams2;
            this.menuRefreshers.add(new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda12
                @Override // java.lang.Runnable
                public final void run() {
                    this.f$0.m14x6c706fd0(scrollView);
                }
            });
            refreshOverflow();
            linearLayout.measure(View.MeasureSpec.makeMeasureSpec(iMax, 1073741824), View.MeasureSpec.makeMeasureSpec(0, 0));
            layoutParams4.height = Math.max(1, Math.min(linearLayout.getMeasuredHeight(), this.root.getHeight() - dp(60)));
            scrollView.setLayoutParams(layoutParams4);
        }

        /* renamed from: lambda$toggleOverflow$7$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m15x228d8726(View view) {
            dismissOverflow();
        }

        /* renamed from: lambda$toggleOverflow$8$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m16x22172127(ImageView imageView, View view) {
            if (imageView.isEnabled()) {
                dismissOverflow();
                imageView.performClick();
            }
        }

        /* renamed from: lambda$toggleOverflow$9$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m17x21a0bb28(ImageView imageView, TextView textView, LinearLayout linearLayout, ImageView imageView2) {
            CharSequence contentDescription = imageView.getContentDescription();
            textView.setText(contentDescription);
            textView.setTextColor(this.palette.text);
            linearLayout.setContentDescription(contentDescription);
            imageView2.setImageDrawable(new ChromeIcon(((ChromeIcon) imageView.getDrawable()).kind, (imageView == this.audioButton && this.audioMuted) ? this.palette.accent : this.palette.muted));
            linearLayout.setEnabled(imageView.isEnabled());
            linearLayout.setAlpha(imageView.isEnabled() ? 1.0f : 0.45f);
            linearLayout.setBackground(new RippleDrawable(ColorStateList.valueOf(this.palette.ripple), null, round(-1, dp(6))));
        }

        /* renamed from: lambda$toggleOverflow$10$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m14x6c706fd0(ScrollView scrollView) {
            GradientDrawable gradientDrawableRound = round(this.palette.chrome, dp(NativePreview.MUTE_ICON));
            gradientDrawableRound.setStroke(dp(1), this.palette.border);
            scrollView.setBackground(gradientDrawableRound);
        }

        void refreshOverflow() {
            Iterator<Runnable> it = this.menuRefreshers.iterator();
            while (it.hasNext()) {
                it.next().run();
            }
        }

        FrameLayout createBody() {
            FrameLayout frameLayout = new FrameLayout(this.context);
            this.body = frameLayout;
            frameLayout.setBackgroundColor(this.maximized ? -16777216 : this.palette.canvas);
            TextureView textureView = new TextureView(this.context);
            this.texture = textureView;
            textureView.setSurfaceTextureListener(this);
            this.texture.setOpaque(false);
            this.texture.setOnTouchListener(new View.OnTouchListener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda13
                @Override // android.view.View.OnTouchListener
                public final boolean onTouch(View view, MotionEvent motionEvent) {
                    return this.f$0.m6x18944d09(view, motionEvent);
                }
            });
            this.body.addView(this.texture, new FrameLayout.LayoutParams(imageWidth(), imageHeight(), 17));
            TextView textViewLabel = label("正在连接画面…", 12, this.palette.muted);
            this.status = textViewLabel;
            textViewLabel.setGravity(17);
            this.status.setClickable(false);
            this.body.addView(this.status, new FrameLayout.LayoutParams(-1, -1));
            return this.body;
        }

        /* renamed from: lambda$createBody$11$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ boolean m6x18944d09(View view, MotionEvent motionEvent) {
            return touch(motionEvent);
        }

        void positionFullRestoreButton() {
            if (this.fullRestoreButton == null) {
                return;
            }
            int iDp = dp(40);
            int iDp2 = dp(NativePreview.MUTE_ICON);
            int iMax = Math.max(0, (this.params.height - imageHeight()) / 2);
            FrameLayout.LayoutParams layoutParams = new FrameLayout.LayoutParams(iDp, iDp, 53);
            layoutParams.rightMargin = iDp2;
            if (iMax >= (iDp2 * 2) + iDp) {
                iDp2 = (iMax - iDp) / 2;
            }
            layoutParams.topMargin = iDp2;
            this.fullRestoreButton.setLayoutParams(layoutParams);
        }

        void attach(WindowManager.LayoutParams layoutParams) {
            this.displays.registerDisplayListener(this, NativePreview.MAIN);
            this.listening = true;
            try {
                this.wm.addView(this.root, layoutParams);
                this.added = true;
                int unused = NativePreview.activePreviewId = this.id;
                NativePreview.updateThemeWatch();
            } catch (Throwable th) {
                hide();
                throw th;
            }
        }

        void activateLegacy(FrameLayout frameLayout) {
            if (this.added && this.root == frameLayout && NativePreview.activePreviewId != this.id) {
                try {
                    this.wm.removeViewImmediate(this.root);
                    this.added = false;
                    this.wm.addView(this.root, this.minimized ? this.minimizedParams : this.params);
                    this.added = true;
                    int unused = NativePreview.activePreviewId = this.id;
                } catch (RuntimeException e) {
                    Log.e(NativePreview.TAG, "Could not activate legacy preview", e);
                    hide();
                }
            }
        }

        void minimize() {
            this.minimizeRequested = true;
            if (this.added) {
                showMinimized();
            }
        }

        void showMinimized() {
            if (this.added && this.minimized) {
                return;
            }
            detach();
            this.minimized = true;
            WindowManager.LayoutParams layoutParams = new WindowManager.LayoutParams();
            this.minimizedParams = layoutParams;
            layoutParams.copyFrom(this.params);
            this.minimizedParams.width = dp(180);
            this.minimizedParams.height = dp(48);
            constrainMinimizedPosition();
            createRoot();
            LinearLayout linearLayout = new LinearLayout(this.context);
            linearLayout.setGravity(16);
            linearLayout.setPadding(dp(10), 0, 0, 0);
            this.root.addView(linearLayout, new FrameLayout.LayoutParams(-1, -1));
            linearLayout.addView(createAppIcon(), new LinearLayout.LayoutParams(dp(24), dp(24)));
            TextView textViewLabel = label(this.title + "  #" + this.id, 12, this.palette.text);
            this.titleView = textViewLabel;
            textViewLabel.setSingleLine(true);
            this.titleView.setEllipsize(TextUtils.TruncateAt.END);
            LinearLayout.LayoutParams layoutParams2 = new LinearLayout.LayoutParams(0, -1, 1.0f);
            layoutParams2.leftMargin = dp(NativePreview.MUTE_ICON);
            linearLayout.addView(this.titleView, layoutParams2);
            linearLayout.addView(button(2, "恢复预览", new Runnable() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda14
                @Override // java.lang.Runnable
                public final void run() {
                    this.f$0.restore();
                }
            }), new LinearLayout.LayoutParams(dp(48), -1));
            minimizedDrag(linearLayout);
            minimizedDrag(this.titleView);
            minimizedDrag(this.iconView);
            try {
                attach(this.minimizedParams);
            } catch (RuntimeException e) {
                Log.w(NativePreview.TAG, "Minimize failed; restoring preview", e);
                restore();
            }
        }

        void constrainMinimizedPosition() {
            Point point = new Point();
            this.wm.getDefaultDisplay().getRealSize(point);
            this.minimizedParams.x = Math.max(dp(NativePreview.MUTE_ICON), Math.min(this.minimizedParams.x, (point.x - this.minimizedParams.width) - dp(NativePreview.MUTE_ICON)));
            this.minimizedParams.y = Math.max(dp(28), Math.min(this.minimizedParams.y, (point.y - this.minimizedParams.height) - dp(28)));
        }

        /* renamed from: lambda$minimizedDrag$12$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m7x9d7787c8(View view) {
            restore();
        }

        void minimizedDrag(View view) {
            view.setContentDescription("点击恢复预览，拖动可移动");
            view.setOnClickListener(new View.OnClickListener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda7
                @Override // android.view.View.OnClickListener
                public final void onClick(View view2) {
                    this.f$0.m7x9d7787c8(view2);
                }
            });
            view.setOnTouchListener(new View.OnTouchListener() { // from class: com.autogo.server.vdisplay.NativePreview.Window.2
                boolean moved;
                final int slop;
                float startX;
                float startY;
                int x;
                int y;

                {
                    this.slop = ViewConfiguration.get(Window.this.context).getScaledTouchSlop();
                }

                @Override // android.view.View.OnTouchListener
                public boolean onTouch(View view2, MotionEvent motionEvent) {
                    int actionMasked = motionEvent.getActionMasked();
                    if (actionMasked == 0) {
                        this.startX = motionEvent.getRawX();
                        this.startY = motionEvent.getRawY();
                        this.x = Window.this.minimizedParams.x;
                        this.y = Window.this.minimizedParams.y;
                        this.moved = false;
                        return true;
                    }
                    if (actionMasked == 1) {
                        if (!this.moved) {
                            view2.performClick();
                        }
                        return true;
                    }
                    if (actionMasked != 2) {
                        return true;
                    }
                    int iRound = Math.round(motionEvent.getRawX() - this.startX);
                    int iRound2 = Math.round(motionEvent.getRawY() - this.startY);
                    if (Math.abs(iRound) > this.slop || Math.abs(iRound2) > this.slop) {
                        this.moved = true;
                    }
                    if (this.moved) {
                        Window.this.minimizedParams.x = this.x + iRound;
                        Window.this.minimizedParams.y = this.y + iRound2;
                        Window.this.constrainMinimizedPosition();
                        Window.this.updateLayout();
                    }
                    return true;
                }
            });
        }

        void drag(View view, final boolean z) {
            view.setOnTouchListener(new View.OnTouchListener() { // from class: com.autogo.server.vdisplay.NativePreview.Window.3
                float startScale;
                float startX;
                float startY;
                int x;
                int y;

                @Override // android.view.View.OnTouchListener
                public boolean onTouch(View view2, MotionEvent motionEvent) {
                    if (Window.this.maximized) {
                        return true;
                    }
                    int actionMasked = motionEvent.getActionMasked();
                    if (actionMasked == 0) {
                        Window.this.dismissOverflow();
                        Window.this.cancel();
                        this.startX = motionEvent.getRawX();
                        this.startY = motionEvent.getRawY();
                        this.x = Window.this.params.x;
                        this.y = Window.this.params.y;
                        this.startScale = Window.this.scalePercent;
                        return true;
                    }
                    if (actionMasked == 1) {
                        view2.performClick();
                        return true;
                    }
                    if (actionMasked != 2) {
                        return true;
                    }
                    int iRound = Math.round(motionEvent.getRawX() - this.startX);
                    int iRound2 = Math.round(motionEvent.getRawY() - this.startY);
                    if (z) {
                        double d = Window.this.rotated ? Window.this.sourceHeight : Window.this.sourceWidth;
                        double d2 = Window.this.rotated ? Window.this.sourceWidth : Window.this.sourceHeight;
                        Window.this.scalePercent = Math.max(10.0f, Math.min(99.0f, this.startScale + ((float) ((((iRound * d) + (iRound2 * d2)) * 100.0d) / ((d * d) + (d2 * d2))))));
                        Window.this.applyScale();
                    } else {
                        Window.this.params.x = this.x + iRound;
                        Window.this.params.y = this.y + iRound2;
                        Window.this.updateLayout();
                    }
                    return true;
                }
            });
        }

        float pictureScale() {
            if (!this.maximized) {
                return this.scalePercent / 100.0f;
            }
            boolean z = this.rotated;
            return Math.min(this.params.width / (z ? this.sourceHeight : this.sourceWidth), this.params.height / (z ? this.sourceWidth : this.sourceHeight));
        }

        int imageWidth() {
            return Math.max(1, Math.round((this.rotated ? this.sourceHeight : this.sourceWidth) * pictureScale()));
        }

        int imageHeight() {
            return Math.max(1, Math.round((this.rotated ? this.sourceWidth : this.sourceHeight) * pictureScale()));
        }

        Rect availableBounds() {
            Point point = new Point();
            this.wm.getDefaultDisplay().getRealSize(point);
            return new Rect(0, 0, Math.max(1, point.x), Math.max(1, point.y));
        }

        void applyScale() {
            dismissOverflow();
            if (this.maximized) {
                this.params.flags |= 512;
            } else {
                this.params.flags &= -513;
            }
            if (Build.VERSION.SDK_INT >= 28) {
                this.params.layoutInDisplayCutoutMode = (!this.maximized || Build.VERSION.SDK_INT < 30) ? 1 : 3;
            }
            if (this.maximized) {
                Rect rectAvailableBounds = availableBounds();
                this.params.x = rectAvailableBounds.left;
                this.params.y = rectAvailableBounds.top;
                this.params.width = rectAvailableBounds.width();
                this.params.height = rectAvailableBounds.height();
            } else {
                this.params.width = Math.max(imageWidth(), dp(this.rotationAllowed ? 184 : 140)) + (dp(1) * 2);
                this.params.height = imageHeight() + dp(44) + dp(20) + (dp(1) * 2);
            }
            TextureView textureView = this.texture;
            if (textureView != null) {
                textureView.setLayoutParams(new FrameLayout.LayoutParams(imageWidth(), imageHeight(), 17));
            }
            positionFullRestoreButton();
            updateLayout();
        }

        void setScale(int i) {
            if (i < 10) {
                minimize();
                return;
            }
            if (i >= 100) {
                setMaximized(true);
                return;
            }
            cancel();
            boolean z = this.maximized;
            if (z) {
                this.maximized = false;
                this.params.x = this.normalX;
                this.params.y = this.normalY;
            }
            this.scalePercent = i;
            this.minimizeRequested = false;
            applyScale();
            boolean z2 = this.added;
            if (z2 && z) {
                detach();
                showExpanded();
            } else if (z2 && this.minimized) {
                showExpanded();
            }
        }

        void setMaximized(boolean z) {
            cancel();
            boolean z2 = this.maximized != z;
            if (z2) {
                if (z) {
                    this.normalX = this.params.x;
                    this.normalY = this.params.y;
                } else {
                    this.params.x = this.normalX;
                    this.params.y = this.normalY;
                }
                this.maximized = z;
            }
            this.minimizeRequested = false;
            applyScale();
            boolean z3 = this.added;
            if (z3 && z2) {
                detach();
                showExpanded();
            } else if (z3 && this.minimized) {
                showExpanded();
            }
        }

        void rotate(boolean z) {
            if (!this.rotationAllowed || this.rotated == z) {
                return;
            }
            cancel();
            this.rotated = z;
            applyScale();
            transform();
        }

        void applyPalette(Palette palette) {
            FrameLayout frameLayout;
            if (this.maximized && !this.minimized) {
                palette = Palette.DARK;
            }
            if (this.palette == palette || (frameLayout = this.root) == null) {
                return;
            }
            this.palette = palette;
            GradientDrawable gradientDrawable = (GradientDrawable) frameLayout.getBackground();
            gradientDrawable.setColor((!this.maximized || this.minimized) ? palette.chrome : -16777216);
            gradientDrawable.setStroke((!this.maximized || this.minimized) ? dp(1) : 0, palette.border);
            FrameLayout frameLayout2 = this.body;
            if (frameLayout2 != null) {
                frameLayout2.setBackgroundColor(this.maximized ? -16777216 : palette.canvas);
            }
            TextView textView = this.titleView;
            if (textView != null) {
                textView.setTextColor(palette.text);
            }
            TextView textView2 = this.hint;
            if (textView2 != null) {
                textView2.setTextColor(palette.muted);
            }
            TextView textView3 = this.status;
            if (textView3 != null) {
                textView3.setTextColor(palette.muted);
            }
            ImageView imageView = this.iconView;
            if (imageView != null && this.appIcon == null) {
                ((ChromeIcon) imageView.getDrawable()).setColor(palette.accent);
            }
            for (ImageView imageView2 : this.buttons) {
                ((ChromeIcon) imageView2.getDrawable()).setColor(palette.muted);
                ((RippleDrawable) imageView2.getBackground()).setColor(ColorStateList.valueOf(palette.ripple));
            }
            updateAudioButton();
            refreshOverflow();
        }

        void toggleAudio() {
            if (this.audioBusy) {
                return;
            }
            this.audioBusy = true;
            updateAudioButton();
            PreviewAudio.setMuted(this.id, true ^ this.audioMuted, new PreviewAudio.Listener() { // from class: com.autogo.server.vdisplay.NativePreview$Window$$ExternalSyntheticLambda8
                @Override // com.autogo.server.vdisplay.PreviewAudio.Listener
                public final void changed(boolean z, String str) {
                    this.f$0.m13xb4fc9701(z, str);
                }
            });
        }

        /* renamed from: lambda$toggleAudio$13$com-autogo-server-vdisplay-NativePreview$Window, reason: not valid java name */
        /* synthetic */ void m13xb4fc9701(boolean z, String str) {
            if (NativePreview.WINDOWS.get(Integer.valueOf(this.id)) != this) {
                return;
            }
            this.audioMuted = z;
            this.audioBusy = false;
            updateAudioButton();
            if (str != null) {
                Utils.toast("静音操作失败：" + str, 0, 0, 3000);
            }
        }

        void updateAudioButton() {
            ImageView imageView = this.audioButton;
            if (imageView == null) {
                return;
            }
            boolean z = this.audioMuted;
            imageView.setImageDrawable(new ChromeIcon(z ? NativePreview.MUTE_ICON : NativePreview.SOUND_ICON, z ? this.palette.accent : this.palette.muted));
            this.audioButton.setContentDescription(this.audioBusy ? "正在切换声音" : this.audioMuted ? "恢复此屏应用声音" : "静音此屏应用");
            this.audioButton.setEnabled(!this.audioBusy);
            this.audioButton.setAlpha(this.audioBusy ? 0.45f : 1.0f);
            refreshOverflow();
        }

        void updateTitle() {
            TextView textView = this.titleView;
            if (textView != null) {
                textView.setText(this.minimized ? this.title + "  #" + this.id : this.title);
            }
            ImageView imageView = this.iconView;
            if (imageView != null) {
                Drawable chromeIcon = this.appIcon;
                if (chromeIcon == null) {
                    chromeIcon = new ChromeIcon(4, this.palette.accent);
                }
                imageView.setImageDrawable(chromeIcon);
            }
        }

        void setPosition(int i, int i2) {
            WindowManager.LayoutParams layoutParams;
            if (this.maximized) {
                this.normalX = i;
                this.normalY = i2;
            } else {
                this.params.x = i;
                this.params.y = i2;
            }
            if (this.minimized && (layoutParams = this.minimizedParams) != null) {
                layoutParams.x = i;
                this.minimizedParams.y = i2;
            }
            updateLayout();
        }

        void updateLayout() {
            if (this.added) {
                this.wm.updateViewLayout(this.root, this.minimized ? this.minimizedParams : this.params);
            }
        }

        void hide() {
            detach();
            this.minimized = false;
        }

        void detach() {
            dismissOverflow();
            this.overflowActions.clear();
            if (NativePreview.activePreviewId == this.id) {
                int unused = NativePreview.activePreviewId = -1;
            }
            cancel();
            if (this.listening) {
                this.listening = false;
                try {
                    this.displays.unregisterDisplayListener(this);
                } catch (RuntimeException e) {
                    Log.w(NativePreview.TAG, "Unregister preview listener", e);
                }
            }
            closeMirror();
            if (this.added) {
                this.added = false;
                try {
                    this.wm.removeViewImmediate(this.root);
                } catch (RuntimeException e2) {
                    Log.w(NativePreview.TAG, "Remove preview", e2);
                }
            }
            this.root = null;
            this.body = null;
            this.texture = null;
            this.titleView = null;
            this.status = null;
            this.hint = null;
            this.iconView = null;
            this.fullRestoreButton = null;
            this.geometry = null;
            this.buttons.clear();
            this.audioButton = null;
            NativePreview.updateThemeWatch();
        }

        void closeMirror() {
            Mirror mirror = this.mirror;
            this.mirror = null;
            if (mirror != null) {
                mirror.close();
            }
        }

        void connect(SurfaceTexture surfaceTexture) {
            closeMirror();
            try {
                surfaceTexture.setDefaultBufferSize(this.sourceWidth, this.sourceHeight);
                this.mirror = new Mirror(this.id, this.sourceWidth, this.sourceHeight, new Surface(surfaceTexture));
                TextView textView = this.status;
                if (textView != null) {
                    textView.setText("等待首帧…");
                    this.status.setVisibility(0);
                }
                transform();
            } catch (Exception e) {
                Log.e(NativePreview.TAG, "Preview mirror failed display=" + this.id, e);
                TextView textView2 = this.status;
                if (textView2 != null) {
                    textView2.setText("画面连接失败，可隐藏后重试");
                    this.status.setVisibility(0);
                }
            }
        }

        void transform() {
            TextureView textureView = this.texture;
            if (textureView == null || textureView.getWidth() <= 0 || this.texture.getHeight() <= 0) {
                return;
            }
            this.geometry = new PreviewGeometry(this.sourceWidth, this.sourceHeight, this.texture.getWidth(), this.texture.getHeight(), this.rotated);
            Matrix matrix = new Matrix();
            matrix.setPolyToPoly(new float[]{0.0f, 0.0f, this.texture.getWidth(), 0.0f, 0.0f, this.texture.getHeight()}, 0, this.geometry.corners(), 0, 3);
            this.texture.setTransform(matrix);
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public void onSurfaceTextureAvailable(SurfaceTexture surfaceTexture, int i, int i2) {
            connect(surfaceTexture);
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public void onSurfaceTextureSizeChanged(SurfaceTexture surfaceTexture, int i, int i2) {
            cancel();
            surfaceTexture.setDefaultBufferSize(this.sourceWidth, this.sourceHeight);
            transform();
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public boolean onSurfaceTextureDestroyed(SurfaceTexture surfaceTexture) {
            cancel();
            closeMirror();
            return true;
        }

        @Override // android.view.TextureView.SurfaceTextureListener
        public void onSurfaceTextureUpdated(SurfaceTexture surfaceTexture) {
            TextView textView = this.status;
            if (textView != null) {
                textView.setVisibility(NativePreview.MUTE_ICON);
            }
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayRemoved(int i) {
            if (i == this.id) {
                NativePreview.WINDOWS.remove(Integer.valueOf(this.id));
                hide();
            }
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayChanged(int i) {
            DisplayInfo displayInfo;
            if (i == 0 && this.added) {
                if (this.minimized) {
                    constrainMinimizedPosition();
                    updateLayout();
                } else if (this.maximized) {
                    applyScale();
                }
            }
            if (i == this.id && (displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(this.id)) != null) {
                int width = displayInfo.getSize().getWidth();
                int height = displayInfo.getSize().getHeight();
                if (width == this.sourceWidth && height == this.sourceHeight) {
                    return;
                }
                cancel();
                this.sourceWidth = width;
                this.sourceHeight = height;
                applyScale();
                TextView textView = this.hint;
                if (textView != null) {
                    textView.setText("#" + this.id + "   ·   " + width + " × " + height);
                }
                TextureView textureView = this.texture;
                if (textureView == null || !textureView.isAvailable()) {
                    return;
                }
                connect(this.texture.getSurfaceTexture());
            }
        }

        boolean touch(MotionEvent motionEvent) {
            if (this.geometry != null && this.mirror != null) {
                int actionMasked = motionEvent.getActionMasked();
                if (actionMasked == 0) {
                    cancel();
                    if (!this.geometry.contains(motionEvent.getX(), motionEvent.getY())) {
                        return true;
                    }
                    this.pointer = motionEvent.getPointerId(0);
                    this.downTime = motionEvent.getEventTime();
                }
                int i = this.pointer;
                if (i < 0) {
                    return true;
                }
                if (actionMasked == 3) {
                    cancel();
                    return true;
                }
                int iFindPointerIndex = motionEvent.findPointerIndex(i);
                if (iFindPointerIndex < 0) {
                    cancel();
                    return true;
                }
                int[] iArrSource = this.geometry.source(motionEvent.getX(iFindPointerIndex), motionEvent.getY(iFindPointerIndex));
                this.lastX = iArrSource[0];
                this.lastY = iArrSource[1];
                if (actionMasked == 6 && motionEvent.getPointerId(motionEvent.getActionIndex()) == this.pointer) {
                    actionMasked = 1;
                }
                if (actionMasked == 0 || actionMasked == 2 || actionMasked == 1) {
                    if (!inject(actionMasked)) {
                        cancel();
                        return true;
                    }
                    if (actionMasked == 1) {
                        this.pointer = -1;
                    }
                }
            }
            return true;
        }

        /* JADX WARN: Removed duplicated region for block: B:22:0x0076 A[Catch: RuntimeException -> 0x0070, all -> 0x0083, TRY_LEAVE, TryCatch #1 {all -> 0x0083, blocks: (B:10:0x005a, B:12:0x0062, B:14:0x0067, B:22:0x0076, B:29:0x0087), top: B:34:0x005a }] */
        /*
            Code decompiled incorrectly, please refer to instructions dump.
            To view partially-correct add '--show-bad-code' argument
        */
        boolean inject(int r24) {
            /*
                r23 = this;
                r1 = r23
                r0 = r24
                java.lang.String r15 = "Preview input failed display="
                android.view.MotionEvent$PointerCoords[] r2 = r1.coordinates
                r14 = 0
                r2 = r2[r14]
                int r3 = r1.lastX
                float r3 = (float) r3
                r2.x = r3
                android.view.MotionEvent$PointerCoords[] r2 = r1.coordinates
                r2 = r2[r14]
                int r3 = r1.lastY
                float r3 = (float) r3
                r2.y = r3
                android.view.MotionEvent$PointerCoords[] r2 = r1.coordinates
                r2 = r2[r14]
                r3 = 1065353216(0x3f800000, float:1.0)
                r13 = 1
                if (r0 == r13) goto L28
                r4 = 3
                if (r0 != r4) goto L26
                goto L28
            L26:
                r4 = r3
                goto L29
            L28:
                r4 = 0
            L29:
                r2.pressure = r4
                android.view.MotionEvent$PointerCoords[] r2 = r1.coordinates
                r2 = r2[r14]
                r2.size = r3
                long r2 = r1.downTime
                long r4 = android.os.SystemClock.uptimeMillis()
                android.view.MotionEvent$PointerProperties[] r8 = r1.properties
                android.view.MotionEvent$PointerCoords[] r9 = r1.coordinates
                r16 = 4098(0x1002, float:5.743E-42)
                r17 = 0
                r7 = 1
                r10 = 0
                r11 = 0
                r12 = 1065353216(0x3f800000, float:1.0)
                r18 = 1065353216(0x3f800000, float:1.0)
                r19 = 0
                r20 = 0
                r6 = r24
                r21 = r13
                r13 = r18
                r14 = r19
                r22 = r15
                r15 = r20
                android.view.MotionEvent r2 = android.view.MotionEvent.obtain(r2, r4, r6, r7, r8, r9, r10, r11, r12, r13, r14, r15, r16, r17)
                int r3 = r1.id     // Catch: java.lang.Throwable -> L83 java.lang.RuntimeException -> L85
                boolean r3 = com.genymobile.scrcpy.wrappers.InputManager.setDisplayId(r2, r3)     // Catch: java.lang.Throwable -> L83 java.lang.RuntimeException -> L85
                if (r3 == 0) goto L72
                com.genymobile.scrcpy.wrappers.InputManager r3 = com.genymobile.scrcpy.wrappers.ServiceManager.getInputManager()     // Catch: java.lang.Throwable -> L83 java.lang.RuntimeException -> L85
                r4 = 0
                boolean r3 = r3.injectInputEvent(r2, r4)     // Catch: java.lang.RuntimeException -> L70 java.lang.Throwable -> L83
                if (r3 == 0) goto L73
                r14 = r21
                goto L74
            L70:
                r0 = move-exception
                goto L87
            L72:
                r4 = 0
            L73:
                r14 = r4
            L74:
                if (r14 == 0) goto L7f
                int r3 = r1.id     // Catch: java.lang.RuntimeException -> L70 java.lang.Throwable -> L83
                int r5 = r1.lastX     // Catch: java.lang.RuntimeException -> L70 java.lang.Throwable -> L83
                int r6 = r1.lastY     // Catch: java.lang.RuntimeException -> L70 java.lang.Throwable -> L83
                com.autogo.GoJni.VdisplayPreviewEvent(r3, r0, r5, r6)     // Catch: java.lang.RuntimeException -> L70 java.lang.Throwable -> L83
            L7f:
                r2.recycle()
                return r14
            L83:
                r0 = move-exception
                goto La1
            L85:
                r0 = move-exception
                r4 = 0
            L87:
                java.lang.String r3 = "AutoGoNativePreview"
                java.lang.StringBuilder r5 = new java.lang.StringBuilder     // Catch: java.lang.Throwable -> L83
                r6 = r22
                r5.<init>(r6)     // Catch: java.lang.Throwable -> L83
                int r6 = r1.id     // Catch: java.lang.Throwable -> L83
                java.lang.StringBuilder r5 = r5.append(r6)     // Catch: java.lang.Throwable -> L83
                java.lang.String r5 = r5.toString()     // Catch: java.lang.Throwable -> L83
                android.util.Log.w(r3, r5, r0)     // Catch: java.lang.Throwable -> L83
                r2.recycle()
                return r4
            La1:
                r2.recycle()
                throw r0
            */
            throw new UnsupportedOperationException("Method not decompiled: com.autogo.server.vdisplay.NativePreview.Window.inject(int):boolean");
        }

        void cancel() {
            if (this.pointer >= 0) {
                this.pointer = -1;
                inject(3);
            }
        }
    }

    private static final class ChromeIcon extends Drawable {
        private static final Path ROTATION_ARROWS = rotationArrows();
        final int kind;
        final Paint paint;

        @Override // android.graphics.drawable.Drawable
        public int getOpacity() {
            return -3;
        }

        private static Path rotationArrows() {
            Path path = new Path();
            path.moveTo(18.5f, 9.0f);
            path.lineTo(21.5f, 12.0f);
            path.lineTo(22.8f, 8.0f);
            path.moveTo(5.5f, 15.0f);
            path.lineTo(2.5f, 12.0f);
            path.lineTo(1.2f, 16.0f);
            return path;
        }

        void setColor(int i) {
            this.paint.setColor(i);
            invalidateSelf();
        }

        ChromeIcon(int i, int i2) {
            Paint paint = new Paint(1);
            this.paint = paint;
            this.kind = i;
            paint.setColor(i2);
            paint.setStyle(Paint.Style.STROKE);
            paint.setStrokeWidth(1.7f);
            paint.setStrokeCap(Paint.Cap.ROUND);
            paint.setStrokeJoin(Paint.Join.ROUND);
        }

        @Override // android.graphics.drawable.Drawable
        public void draw(Canvas canvas) {
            Rect bounds = getBounds();
            int iSave = canvas.save();
            canvas.translate(bounds.left, bounds.top);
            canvas.scale(bounds.width() / 24.0f, bounds.height() / 24.0f);
            int i = this.kind;
            if (i == 0) {
                int iSave2 = canvas.save();
                canvas.rotate(-35.0f, 11.2f, 12.0f);
                canvas.drawRoundRect(new RectF(6.2f, 4.5f, 16.2f, 19.5f), 1.8f, 1.8f, this.paint);
                canvas.restoreToCount(iSave2);
                canvas.drawArc(new RectF(3.51444f, 1.990373f, 21.51444f, 19.990374f), -70.62626f, 73.87238f, false, this.paint);
                canvas.drawArc(new RectF(2.48556f, 4.009627f, 20.48556f, 22.009626f), 109.37374f, 73.87238f, false, this.paint);
                canvas.drawPath(ROTATION_ARROWS, this.paint);
            } else if (i == 1) {
                canvas.drawLine(6.0f, 15.0f, 18.0f, 15.0f, this.paint);
            } else if (i == 5) {
                canvas.drawLine(5.0f, 10.0f, 5.0f, 5.0f, this.paint);
                canvas.drawLine(5.0f, 5.0f, 10.0f, 5.0f, this.paint);
                canvas.drawLine(14.0f, 5.0f, 19.0f, 5.0f, this.paint);
                canvas.drawLine(19.0f, 5.0f, 19.0f, 10.0f, this.paint);
                canvas.drawLine(19.0f, 14.0f, 19.0f, 19.0f, this.paint);
                canvas.drawLine(19.0f, 19.0f, 14.0f, 19.0f, this.paint);
                canvas.drawLine(10.0f, 19.0f, 5.0f, 19.0f, this.paint);
                canvas.drawLine(5.0f, 19.0f, 5.0f, 14.0f, this.paint);
            } else if (i == 6) {
                canvas.drawRoundRect(new RectF(4.0f, 8.0f, 16.0f, 20.0f), 1.0f, 1.0f, this.paint);
                canvas.drawLine(8.0f, 4.0f, 20.0f, 4.0f, this.paint);
                canvas.drawLine(20.0f, 4.0f, 20.0f, 16.0f, this.paint);
            } else if (i == NativePreview.SOUND_ICON || i == NativePreview.MUTE_ICON) {
                Path path = new Path();
                path.moveTo(3.0f, 9.0f);
                path.lineTo(7.0f, 9.0f);
                path.lineTo(12.0f, 5.0f);
                path.lineTo(12.0f, 19.0f);
                path.lineTo(7.0f, 15.0f);
                path.lineTo(3.0f, 15.0f);
                path.close();
                canvas.drawPath(path, this.paint);
                if (this.kind == NativePreview.MUTE_ICON) {
                    canvas.drawLine(16.0f, 9.0f, 22.0f, 15.0f, this.paint);
                    canvas.drawLine(16.0f, 15.0f, 22.0f, 9.0f, this.paint);
                } else {
                    canvas.drawArc(new RectF(11.0f, 7.0f, 21.0f, 17.0f), -60.0f, 120.0f, false, this.paint);
                    canvas.drawArc(new RectF(8.0f, 3.0f, 26.0f, 21.0f), -55.0f, 110.0f, false, this.paint);
                }
            } else if (i == 3) {
                canvas.drawLine(7.0f, 20.0f, 20.0f, 7.0f, this.paint);
                canvas.drawLine(13.0f, 20.0f, 20.0f, 13.0f, this.paint);
            } else {
                canvas.drawRoundRect(new RectF(4.0f, 5.0f, 20.0f, 18.0f), 2.0f, 2.0f, this.paint);
                if (this.kind == 2) {
                    canvas.drawLine(4.0f, 9.0f, 20.0f, 9.0f, this.paint);
                } else {
                    canvas.drawLine(12.0f, 18.0f, 12.0f, 21.0f, this.paint);
                    canvas.drawLine(8.0f, 21.0f, 16.0f, 21.0f, this.paint);
                }
            }
            canvas.restoreToCount(iSave);
        }

        @Override // android.graphics.drawable.Drawable
        public void setAlpha(int i) {
            this.paint.setAlpha(i);
        }

        @Override // android.graphics.drawable.Drawable
        public void setColorFilter(ColorFilter colorFilter) {
            this.paint.setColorFilter(colorFilter);
        }
    }

    private static final class Mirror {
        VirtualDisplay display;
        final Surface surface;
        IBinder token;

        Mirror(int i, int i2, int i3, Surface surface) throws Exception {
            this.surface = surface;
            try {
                VirtualDisplay virtualDisplayCreateVirtualDisplay = ServiceManager.getDisplayManager().createVirtualDisplay("AutoGoPreview-" + i, i2, i3, i, surface);
                this.display = virtualDisplayCreateVirtualDisplay;
                if (virtualDisplayCreateVirtualDisplay != null) {
                } else {
                    throw new IllegalStateException("Null preview mirror");
                }
            } catch (Exception e) {
                try {
                    DisplayInfo displayInfo = ServiceManager.getDisplayManager().getDisplayInfo(i);
                    if (displayInfo == null) {
                        throw e;
                    }
                    try {
                        IBinder iBinderCreateDisplay = SurfaceControl.createDisplay("AutoGoPreview-" + i, false);
                        this.token = iBinderCreateDisplay;
                        if (iBinderCreateDisplay == null) {
                            throw new IllegalStateException("Null legacy preview mirror");
                        }
                        SurfaceControl.openTransaction();
                        try {
                            SurfaceControl.setDisplaySurface(this.token, surface);
                            SurfaceControl.setDisplayProjection(this.token, 0, new Rect(0, 0, i2, i3), new Rect(0, 0, i2, i3));
                            SurfaceControl.setDisplayLayerStack(this.token, displayInfo.getLayerStack());
                        } finally {
                            SurfaceControl.closeTransaction();
                        }
                    } catch (Exception e2) {
                        e2.addSuppressed(e);
                        throw e2;
                    }
                } catch (Exception e3) {
                    close();
                    throw e3;
                }
            }
        }

        void close() {
            VirtualDisplay virtualDisplay = this.display;
            this.display = null;
            IBinder iBinder = this.token;
            this.token = null;
            if (virtualDisplay != null) {
                try {
                    virtualDisplay.release();
                } catch (RuntimeException e) {
                    Log.w(NativePreview.TAG, "Release preview display", e);
                }
            }
            if (iBinder != null) {
                try {
                    SurfaceControl.destroyDisplay(iBinder);
                } catch (Exception e2) {
                    Log.w(NativePreview.TAG, "Release legacy preview display", e2);
                }
            }
            try {
                this.surface.release();
            } catch (RuntimeException e3) {
                Log.w(NativePreview.TAG, "Release preview surface", e3);
            }
        }
    }
}
