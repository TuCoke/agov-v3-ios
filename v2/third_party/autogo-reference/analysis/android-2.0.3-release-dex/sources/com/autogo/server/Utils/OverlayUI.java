package com.autogo.server.Utils;

import android.content.Context;
import android.graphics.Point;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Build;
import android.os.Process;
import android.view.Display;
import android.view.View;
import android.view.WindowManager;
import android.view.animation.AlphaAnimation;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;
import com.autogo.GoJni;
import com.genymobile.scrcpy.FakeContext;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public class OverlayUI {
    private static final int ANIMATION_DURATION = 300;
    private static final int DURATION_SHORT = 2000;
    private static final String TAG = "OverlayUI";
    private static boolean isAddView = true;
    private static ToastState toastState;

    public interface AlertCallback {
        void onButton1Click();

        void onButton2Click();
    }

    /* JADX INFO: Access modifiers changed from: private */
    static class ToastState {
        Runnable dismissTask;
        boolean isShowing;
        TextView view;
        WindowManager wm;

        private ToastState() {
        }
    }

    public static void showToast(final String str, final int i, final int i2, final int i3) {
        Utils.getMainHandler().post(new Runnable() { // from class: com.autogo.server.Utils.OverlayUI$$ExternalSyntheticLambda5
            @Override // java.lang.Runnable
            public final void run() {
                OverlayUI.showToastInternal(str, i, i2, i3);
            }
        });
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static void showToastInternal(String str, int i, int i2, int i3) {
        boolean z;
        boolean z2;
        if (!isAddView) {
            try {
                Toast.makeText(FakeContext.get(), str, 0).show();
                return;
            } catch (Throwable unused) {
                return;
            }
        }
        try {
            try {
                FakeContext fakeContext = FakeContext.get();
                float f = fakeContext.getResources().getDisplayMetrics().density;
                int iDp = dp(16, f);
                int iDp2 = dp(64, f);
                if (toastState == null) {
                    ToastState toastState2 = new ToastState();
                    toastState = toastState2;
                    toastState2.wm = (WindowManager) fakeContext.getSystemService("window");
                }
                Point displaySize = getDisplaySize(toastState.wm, fakeContext);
                int i4 = displaySize.x;
                int i5 = displaySize.y;
                int iMax = Math.max(dp(48, f), i5 - (iDp * 2));
                if (toastState.dismissTask != null) {
                    Utils.getMainHandler().removeCallbacks(toastState.dismissTask);
                }
                boolean z3 = toastState.isShowing && toastState.view != null;
                if (toastState.view != null) {
                    toastState.view.clearAnimation();
                    try {
                        toastState.wm.removeView(toastState.view);
                    } catch (Throwable unused2) {
                    }
                    toastState.view = null;
                }
                TextView textView = new TextView(fakeContext);
                textView.setTypeface(Typeface.DEFAULT);
                textView.setText(str);
                textView.setTextColor(-1);
                textView.setTextSize(2, 14.0f);
                textView.setGravity(17);
                textView.setPadding(dp(24, f), dp(14, f), dp(24, f), dp(14, f));
                GradientDrawable gradientDrawable = new GradientDrawable();
                gradientDrawable.setColor(-436207616);
                gradientDrawable.setCornerRadius(25.0f * f);
                textView.setBackground(gradientDrawable);
                boolean z4 = i == -1 && i2 == -1;
                int iMax2 = Math.max(i, 0);
                int iMax3 = Math.max(i2, iDp);
                int iMax4 = Math.max(dp(80, f), i4);
                if (z4) {
                    iMax2 = 0;
                }
                textView.setMaxWidth(iMax4);
                textView.setMaxHeight(iMax);
                textView.measure(View.MeasureSpec.makeMeasureSpec(iMax4, Integer.MIN_VALUE), View.MeasureSpec.makeMeasureSpec(iMax, Integer.MIN_VALUE));
                WindowManager.LayoutParams layoutParams = new WindowManager.LayoutParams(textView.getMeasuredWidth(), textView.getMeasuredHeight(), 2003, 408, -3);
                if (Build.VERSION.SDK_INT >= 28) {
                    layoutParams.layoutInDisplayCutoutMode = 3;
                }
                if (z4) {
                    layoutParams.gravity = 81;
                    layoutParams.y = iDp2;
                } else {
                    int iMax5 = Math.max(0, i4 - textView.getMeasuredWidth());
                    int iMax6 = Math.max(iDp, (i5 - iDp) - textView.getMeasuredHeight());
                    int iMin = Math.min(Math.max(iMax2, 0), iMax5);
                    int iMin2 = Math.min(Math.max(iMax3, iDp), iMax6);
                    layoutParams.gravity = 8388659;
                    layoutParams.x = iMin;
                    layoutParams.y = iMin2;
                }
                int iMyUid = Process.myUid();
                int i6 = DURATION_SHORT;
                if (iMyUid == DURATION_SHORT) {
                    layoutParams.packageName = FakeContext.PACKAGE_NAME;
                }
                try {
                    toastState.wm.addView(textView, layoutParams);
                } catch (Throwable unused3) {
                    if (Process.myUid() == 0) {
                        GoJni.FloatwinPatch();
                        try {
                            try {
                                toastState.wm.addView(textView, layoutParams);
                            } catch (Throwable unused4) {
                                z2 = false;
                                try {
                                    Toast.makeText(FakeContext.get(), str, 0).show();
                                } catch (Throwable unused5) {
                                }
                                isAddView = z2;
                                return;
                            }
                        } catch (Throwable unused6) {
                            z2 = false;
                            isAddView = z2;
                            return;
                        }
                    } else {
                        try {
                            Toast.makeText(FakeContext.get(), str, 0).show();
                        } catch (Throwable unused7) {
                        }
                        isAddView = false;
                        return;
                    }
                }
                toastState.view = textView;
                toastState.isShowing = true;
                if (!z3) {
                    AlphaAnimation alphaAnimation = new AlphaAnimation(0.0f, 1.0f);
                    alphaAnimation.setDuration(300L);
                    textView.startAnimation(alphaAnimation);
                }
                if (i3 > 0) {
                    i6 = i3;
                }
                toastState.dismissTask = new Runnable() { // from class: com.autogo.server.Utils.OverlayUI$$ExternalSyntheticLambda1
                    @Override // java.lang.Runnable
                    public final void run() {
                        OverlayUI.dismissToast();
                    }
                };
                Utils.getMainHandler().postDelayed(toastState.dismissTask, i6);
            } catch (Throwable unused8) {
                z = false;
                try {
                    Toast.makeText(FakeContext.get(), str, 0).show();
                } catch (Throwable unused9) {
                }
                isAddView = z;
            }
        } catch (Throwable unused10) {
            z = false;
            isAddView = z;
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static void dismissToast() {
        ToastState toastState2 = toastState;
        if (toastState2 == null || !toastState2.isShowing || toastState.view == null) {
            return;
        }
        try {
            AlphaAnimation alphaAnimation = new AlphaAnimation(1.0f, 0.0f);
            alphaAnimation.setDuration(300L);
            toastState.view.startAnimation(alphaAnimation);
            Utils.getMainHandler().postDelayed(new Runnable() { // from class: com.autogo.server.Utils.OverlayUI$$ExternalSyntheticLambda0
                @Override // java.lang.Runnable
                public final void run() {
                    OverlayUI.lambda$dismissToast$1();
                }
            }, 300L);
        } catch (Throwable unused) {
        }
    }

    static /* synthetic */ void lambda$dismissToast$1() {
        ToastState toastState2 = toastState;
        if (toastState2 == null || toastState2.view == null) {
            return;
        }
        try {
            toastState.wm.removeView(toastState.view);
        } catch (Throwable unused) {
        }
        toastState.view = null;
        toastState.isShowing = false;
    }

    public static void cancelToast() {
        Utils.getMainHandler().post(new Runnable() { // from class: com.autogo.server.Utils.OverlayUI$$ExternalSyntheticLambda4
            @Override // java.lang.Runnable
            public final void run() {
                OverlayUI.lambda$cancelToast$2();
            }
        });
    }

    static /* synthetic */ void lambda$cancelToast$2() {
        ToastState toastState2 = toastState;
        if (toastState2 != null) {
            if (toastState2.dismissTask != null) {
                Utils.getMainHandler().removeCallbacks(toastState.dismissTask);
            }
            if (toastState.view != null) {
                try {
                    toastState.wm.removeView(toastState.view);
                } catch (Throwable unused) {
                }
                toastState.view = null;
                toastState.isShowing = false;
            }
        }
    }

    public static void showAlert(final String str, final String str2, final String str3, final String str4, final AlertCallback alertCallback) {
        Utils.getMainHandler().post(new Runnable() { // from class: com.autogo.server.Utils.OverlayUI$$ExternalSyntheticLambda6
            @Override // java.lang.Runnable
            public final void run() {
                OverlayUI.showAlertInternal(str, str2, str3, str4, alertCallback);
            }
        });
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static void showAlertInternal(String str, String str2, String str3, String str4, final AlertCallback alertCallback) {
        try {
            FakeContext fakeContext = FakeContext.get();
            float f = fakeContext.getResources().getDisplayMetrics().density;
            final WindowManager windowManager = (WindowManager) fakeContext.getSystemService("window");
            final LinearLayout linearLayout = new LinearLayout(fakeContext);
            linearLayout.setOrientation(1);
            linearLayout.setGravity(1);
            GradientDrawable gradientDrawable = new GradientDrawable();
            gradientDrawable.setColor(-1);
            gradientDrawable.setCornerRadius(12.0f * f);
            linearLayout.setBackground(gradientDrawable);
            linearLayout.setElevation(10.0f * f);
            TextView textView = new TextView(fakeContext);
            try {
                textView.setTypeface(Typeface.DEFAULT);
            } catch (Throwable unused) {
            }
            textView.setText(str);
            textView.setTextColor(-16777216);
            textView.setTextSize(2, 18.0f);
            try {
                textView.setTypeface(null, 1);
            } catch (Throwable unused2) {
            }
            textView.setGravity(17);
            textView.setPadding(dp(24, f), dp(20, f), dp(24, f), dp(10, f));
            linearLayout.addView(textView);
            TextView textView2 = new TextView(fakeContext);
            try {
                textView2.setTypeface(Typeface.DEFAULT);
            } catch (Throwable unused3) {
            }
            textView2.setText(str2);
            textView2.setTextColor(-13421773);
            textView2.setTextSize(2, 15.0f);
            textView2.setGravity(17);
            textView2.setPadding(dp(24, f), 0, dp(24, f), dp(20, f));
            linearLayout.addView(textView2);
            View view = new View(fakeContext);
            view.setBackgroundColor(-1118482);
            linearLayout.addView(view, new LinearLayout.LayoutParams(-1, dp(1, f)));
            LinearLayout linearLayout2 = new LinearLayout(fakeContext);
            linearLayout2.setOrientation(0);
            if (!str3.isEmpty()) {
                TextView textView3 = new TextView(fakeContext);
                try {
                    textView3.setTypeface(Typeface.DEFAULT);
                } catch (Throwable unused4) {
                }
                textView3.setText(str3);
                textView3.setTextColor(-14575885);
                textView3.setTextSize(2, 16.0f);
                textView3.setGravity(17);
                textView3.setPadding(0, dp(14, f), 0, dp(14, f));
                textView3.setSoundEffectsEnabled(false);
                linearLayout2.addView(textView3, new LinearLayout.LayoutParams(0, -2, 1.0f));
                textView3.setOnClickListener(new View.OnClickListener() { // from class: com.autogo.server.Utils.OverlayUI$$ExternalSyntheticLambda2
                    @Override // android.view.View.OnClickListener
                    public final void onClick(View view2) {
                        OverlayUI.lambda$showAlertInternal$4(alertCallback, windowManager, linearLayout, view2);
                    }
                });
                View view2 = new View(fakeContext);
                view2.setBackgroundColor(-1118482);
                linearLayout2.addView(view2, new LinearLayout.LayoutParams(dp(1, f), -1));
            }
            if (!str4.isEmpty()) {
                TextView textView4 = new TextView(fakeContext);
                try {
                    textView4.setTypeface(Typeface.DEFAULT);
                } catch (Throwable unused5) {
                }
                textView4.setText(str4);
                textView4.setTextColor(-14575885);
                textView4.setTextSize(2, 16.0f);
                textView4.setGravity(17);
                textView4.setPadding(0, dp(14, f), 0, dp(14, f));
                textView4.setSoundEffectsEnabled(false);
                linearLayout2.addView(textView4, new LinearLayout.LayoutParams(0, -2, 1.0f));
                textView4.setOnClickListener(new View.OnClickListener() { // from class: com.autogo.server.Utils.OverlayUI$$ExternalSyntheticLambda3
                    @Override // android.view.View.OnClickListener
                    public final void onClick(View view3) {
                        OverlayUI.lambda$showAlertInternal$5(alertCallback, windowManager, linearLayout, view3);
                    }
                });
            }
            linearLayout.addView(linearLayout2, new LinearLayout.LayoutParams(-1, -2));
            int iDp = dp(280, f);
            linearLayout.measure(View.MeasureSpec.makeMeasureSpec(iDp, 1073741824), View.MeasureSpec.makeMeasureSpec(0, 0));
            WindowManager.LayoutParams layoutParams = new WindowManager.LayoutParams(iDp, linearLayout.getMeasuredHeight(), 2003, 264, -3);
            layoutParams.gravity = 17;
            if (Process.myUid() == DURATION_SHORT) {
                layoutParams.packageName = FakeContext.PACKAGE_NAME;
            }
            try {
                windowManager.addView(linearLayout, layoutParams);
            } catch (Throwable unused6) {
                if (Process.myUid() == 0) {
                    GoJni.FloatwinPatch();
                    windowManager.addView(linearLayout, layoutParams);
                }
            }
        } catch (Throwable unused7) {
        }
    }

    static /* synthetic */ void lambda$showAlertInternal$4(AlertCallback alertCallback, WindowManager windowManager, LinearLayout linearLayout, View view) {
        if (alertCallback != null) {
            alertCallback.onButton1Click();
        }
        windowManager.removeView(linearLayout);
    }

    static /* synthetic */ void lambda$showAlertInternal$5(AlertCallback alertCallback, WindowManager windowManager, LinearLayout linearLayout, View view) {
        if (alertCallback != null) {
            alertCallback.onButton2Click();
        }
        windowManager.removeView(linearLayout);
    }

    private static int dp(int i, float f) {
        return Math.round(i * f);
    }

    private static Point getDisplaySize(WindowManager windowManager, Context context) {
        Point point = new Point(context.getResources().getDisplayMetrics().widthPixels, context.getResources().getDisplayMetrics().heightPixels);
        if (windowManager == null) {
            return point;
        }
        try {
            Display defaultDisplay = windowManager.getDefaultDisplay();
            if (defaultDisplay != null) {
                Point point2 = new Point();
                defaultDisplay.getRealSize(point2);
                if (point2.x > 0) {
                    if (point2.y > 0) {
                        return point2;
                    }
                }
            }
        } catch (Throwable unused) {
        }
        return point;
    }
}
