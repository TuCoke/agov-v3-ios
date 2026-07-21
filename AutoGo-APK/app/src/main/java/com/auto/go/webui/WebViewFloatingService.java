package com.auto.go.webui;

import android.app.Service;
import android.content.Intent;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.util.DisplayMetrics;
import android.util.Log;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.View;
import android.view.WindowManager;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import com.auto.go.R;

/**
 * 独立进程的 WebView 悬浮窗 Service
 * 用于显示UI，与主进程隔离，避免系统升级WebView时影响主进程
 * 使用 Service 而非 Activity，不会抢占底层应用的焦点
 */
public class WebViewFloatingService extends Service {

    private static final String TAG = "WebViewFloatingService";

    private View homePageView;
    private WebView webView;
    private WindowManager windowManager;
    private WindowManager.LayoutParams params;
    private Handler handler = new Handler(Looper.getMainLooper());
    private boolean isAutoSize = true;

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onCreate() {
        super.onCreate();
        Log.d(TAG, "onCreate called");

        windowManager = (WindowManager) getSystemService(WINDOW_SERVICE);
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        String url = WebUiLaunchStore.consumePendingUrl(this);
        Log.d(TAG, "onStartCommand, pending url=" + url);
        if (url != null) {
            showWebView(url);
        } else {
            Log.e(TAG, "Pending URL is null, stopping service");
            stopSelf();
        }
        return START_NOT_STICKY;
    }

    private void showWebView(String url) {
        Log.d(TAG, "showWebView called with url: " + url);
        try {
            // 如果已经有悬浮窗，先销毁旧WebView再移除
            if (homePageView != null) {
                if (webView != null) {
                    try {
                        webView.stopLoading();
                        webView.removeAllViews();
                        webView.destroy();
                    } catch (Exception ignored) {
                    }
                    webView = null;
                }
                try {
                    windowManager.removeView(homePageView);
                } catch (Exception ignored) {
                }
                homePageView = null;
            }

            // 创建悬浮窗View
            homePageView = LayoutInflater.from(this).inflate(R.layout.home_page, null);

            // 设置窗口参数
            DisplayMetrics dm = getResources().getDisplayMetrics();
            Log.d(TAG, "DisplayMetrics: width=" + dm.widthPixels + ", height=" + dm.heightPixels + ", density=" + dm.density);

            params = new WindowManager.LayoutParams(
                    dm.widthPixels - dptopx(30),
                    dm.heightPixels - dptopx(30),
                    android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O ?
                            WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY :
                            WindowManager.LayoutParams.TYPE_PHONE,
                    WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL
                            | WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS,
                    android.graphics.PixelFormat.TRANSLUCENT
            );
            params.gravity = Gravity.CENTER;

            // 初始隐藏
            homePageView.setVisibility(View.GONE);
            windowManager.addView(homePageView, params);
            Log.d(TAG, "FloatingView added to WindowManager");

            // 初始化 WebView
            webView = homePageView.findViewById(R.id.webView);
            webView.setVerticalScrollBarEnabled(false);
            webView.setHorizontalScrollBarEnabled(false);

            WebSettings webSettings = webView.getSettings();
            webSettings.setJavaScriptEnabled(true);
            webSettings.setUseWideViewPort(true);
            webSettings.setLoadWithOverviewMode(true);
            webSettings.setDomStorageEnabled(true);
            webSettings.setDatabaseEnabled(true);
            webSettings.setCacheMode(WebSettings.LOAD_DEFAULT);
            webSettings.setAllowFileAccess(true);
            webSettings.setAllowContentAccess(true);

            // 注册 JS 接口
            webView.addJavascriptInterface(
                    new WebAppInterface(this, windowManager, homePageView, params),
                    "AndroidBridge"
            );

            isAutoSize = true;
            // 设置 WebView 回调
            webView.setWebViewClient(new WebViewClient() {
                @Override
                public void onPageFinished(WebView view, String url) {
                    super.onPageFinished(view, url);
                    Log.d(TAG, "onPageFinished: " + url);
                    injectCustomAlert(view);
                    if (isAutoSize) {
                        isAutoSize = false;
                        injectCustomAutoSize(view);
                    }
                }

                @Override
                public void onReceivedError(WebView view, int errorCode, String description, String failingUrl) {
                    Log.e(TAG, "onReceivedError: code=" + errorCode + ", desc=" + description + ", url=" + failingUrl);
                }
            });

            Log.d(TAG, "Loading url: " + url);
            webView.loadUrl(url);
        } catch (Exception e) {
            Log.e(TAG, "Error in showWebView: " + e.getMessage(), e);
        }
    }

    private void injectCustomAutoSize(WebView webView) {
        String js =
                "(function() {" +
                        "  try {" +
                        "    function parseDimension(str, base) {" +
                        "      if (!str) return {value: 0, unit: 'px'};" +
                        "      str = str.trim();" +
                        "      if (str.endsWith('%')) return { value: parseFloat(str) / 100 * base, unit: 'dp' };" +
                        "      if (str.endsWith('dp')) return { value: parseFloat(str), unit: 'dp' };" +
                        "      if (str.endsWith('px')) return { value: parseFloat(str), unit: 'dp' };" +
                        "      return { value: parseFloat(str), unit: 'dp' };" +
                        "    }" +

                        "    function findMainRect() {" +
                        "      let elements = document.querySelectorAll('body *');" +
                        "      let largest = 0, target = null;" +
                        "      for (let i = 0; i < elements.length; i++) {" +
                        "        let el = elements[i];" +
                        "        let r = el.getBoundingClientRect();" +
                        "        if (r.height >= window.innerHeight * 0.9) continue;" +
                        "        let area = r.width * r.height;" +
                        "        if (area > largest && r.width > 100 && r.height > 50) {" +
                        "          largest = area; target = el;" +
                        "        }" +
                        "      }" +
                        "      return (target || document.body).getBoundingClientRect();" +
                        "    }" +

                        "    var widthMeta = document.querySelector('meta[name=\"webview-width\"]');" +
                        "    var heightMeta = document.querySelector('meta[name=\"webview-height\"]');" +
                        "    var widthStr = widthMeta ? widthMeta.content : null;" +
                        "    var heightStr = heightMeta ? heightMeta.content : null;" +

                        "    if (widthStr && heightStr) {" +
                        "      var w = parseDimension(widthStr, screen.width);" +
                        "      var h = parseDimension(heightStr, screen.height);" +
                        "      if (AndroidBridge.setWebViewSizeDp) AndroidBridge.setWebViewSizeDp(Math.round(w.value), Math.round(h.value));" +
                        "    } else {" +
                        "      var r = findMainRect();" +
                        "      var w = Math.ceil(r.width);" +
                        "      var h = Math.ceil(r.height);" +
                        "      if (AndroidBridge.setWebViewSizeDp) AndroidBridge.setWebViewSizeDp(w, h);" +
                        "    }" +
                        "  } catch(e) {}" +
                        "  return 'done';" +
                        "})();";

        webView.evaluateJavascript(js, value -> {
            handler.post(() -> {
                homePageView.setVisibility(View.VISIBLE);
            });
        });
    }

    private void injectCustomAlert(WebView webView) {
        String js = "(function() {" +
                "if (document.getElementById('__custom_alert_overlay')) return;" +

                "var style = document.createElement('style');" +
                "style.textContent = `" +
                ".overlay{position:fixed;top:0;left:0;width:100%;height:100%;background-color:rgba(0,0,0,0.5);display:none;justify-content:center;align-items:center;opacity:0;transition:opacity 0.3s ease-in-out;z-index:9999}" +
                ".custom-alert{background-color:white;padding:15px;border-radius:6px;box-shadow:0 3px 5px rgba(0,0,0,0.1);max-width:250px;width:90%;transform:scale(0.8);transition:transform 0.3s ease-in-out;}" +
                ".alert-title{font-size:16px;font-weight:bold;margin-bottom:8px;}" +
                ".alert-message{font-size:12px;margin-bottom:15px;}" +
                ".button-container{display:flex;justify-content:flex-end;}" +
                ".alert-button{background-color:#007aff;color:white;padding:6px 12px;border:none;border-radius:3px;cursor:pointer;font-size:12px;margin-left:8px;transition:background-color 0.3s ease-in-out;}" +
                ".alert-button:hover{background-color:#0056b3;}" +
                ".overlay.show{display:flex;opacity:1;}" +
                ".overlay.show .custom-alert{transform:scale(1);}" +
                "`;" +
                "document.head.appendChild(style);" +

                "var overlay = document.createElement('div');" +
                "overlay.className = 'overlay';" +
                "overlay.id = '__custom_alert_overlay';" +
                "overlay.innerHTML = `" +
                "<div class='custom-alert'>" +
                "  <div class='alert-title'>提示</div>" +
                "  <div class='alert-message' id='__alert_msg'>这是一个自定义弹窗消息。</div>" +
                "  <div class='button-container'><button class='alert-button' onclick='document.getElementById(\"__custom_alert_overlay\").classList.remove(\"show\")'>确认</button></div>" +
                "</div>" +
                "`;" +
                "document.body.appendChild(overlay);" +

                "window.customAlert = function(msg) {" +
                "  document.getElementById('__alert_msg').textContent = msg;" +
                "  document.getElementById('__custom_alert_overlay').classList.add('show');" +
                "};" +

                "window.alert = customAlert;" +

                "})();";

        webView.evaluateJavascript(js, null);
    }

    private int dptopx(int dp) {
        float density = getResources().getDisplayMetrics().density;
        return Math.round(dp * density);
    }

    @Override
    public void onDestroy() {
        super.onDestroy();
        Log.d(TAG, "onDestroy called");

        // 清理WebView（不清除缓存和存储数据，以保留localStorage等前端持久化数据）
        if (webView != null) {
            try {
                webView.stopLoading();
                webView.removeAllViews();
                webView.destroy();
            } catch (Exception ignored) {
            }
        }

        // 移除悬浮窗
        if (homePageView != null) {
            try {
                windowManager.removeView(homePageView);
            } catch (Exception ignored) {
            }
        }

    }
}
