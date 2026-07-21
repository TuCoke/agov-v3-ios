package com.auto.go.webui;

import android.content.Context;
import android.os.Handler;
import android.os.Looper;
import android.util.DisplayMetrics;
import android.view.View;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;

public class WebAppInterface {
    private final Context context;
    private final WindowManager windowManager;
    private final View view;
    private final WindowManager.LayoutParams params;

    public WebAppInterface(Context context, WindowManager windowManager, View view, WindowManager.LayoutParams params) {
        this.context = context;
        this.windowManager = windowManager;
        this.view = view;
        this.params = params;
    }

    @JavascriptInterface
    public void setWebViewSizeDp(int width, int height) {
        if (width > 0 && height > 0) {
            new Handler(Looper.getMainLooper()).post(() -> {
                DisplayMetrics dm = context.getResources().getDisplayMetrics();
                params.width = Math.round(width * dm.density);
                params.height = Math.round(height * dm.density);
                if (params.width > dm.widthPixels) {
                    params.width = dm.widthPixels;
                }
                if (params.height > dm.heightPixels) {
                    params.height = dm.heightPixels;
                }
                windowManager.updateViewLayout(view, params);
            });
        }
    }

    @JavascriptInterface
    public void setWebViewSizePx(int width, int height) {
        if (width > 0 && height > 0) {
            new Handler(Looper.getMainLooper()).post(() -> {
                DisplayMetrics dm = context.getResources().getDisplayMetrics();
                params.width = width;
                params.height = height;
                if (params.width > dm.widthPixels) {
                    params.width = dm.widthPixels;
                }
                if (params.height > dm.heightPixels) {
                    params.height = dm.heightPixels;
                }
                windowManager.updateViewLayout(view, params);
            });
        }
    }

    @JavascriptInterface
    public void setWebViewSizePercent(int widthPercent, int heightPercent) {
        if (widthPercent > 0 && heightPercent > 0) {
            new Handler(Looper.getMainLooper()).post(() -> {
                DisplayMetrics dm = context.getResources().getDisplayMetrics();
                int w = (int) (dm.widthPixels * (widthPercent / 100.0f));
                int h = (int) (dm.heightPixels * (heightPercent / 100.0f));
                params.width = w;
                params.height = h;
                if (params.width > dm.widthPixels) {
                    params.width = dm.widthPixels;
                }
                if (params.height > dm.heightPixels) {
                    params.height = dm.heightPixels;
                }
                windowManager.updateViewLayout(view, params);
            });
        }
    }
}

