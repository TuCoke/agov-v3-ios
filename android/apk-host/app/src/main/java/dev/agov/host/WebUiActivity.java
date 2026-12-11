package dev.agov.host;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.os.Bundle;
import android.webkit.JavascriptInterface;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

public final class WebUiActivity extends Activity {
    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        WebView wv = new WebView(this);
        WebSettings settings = wv.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setAllowFileAccess(true);
        settings.setAllowFileAccessFromFileURLs(true);
        settings.setAllowUniversalAccessFromFileURLs(true);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_ALWAYS_ALLOW);
        wv.setWebViewClient(new WebViewClient());
        wv.addJavascriptInterface(new AgovBridge(), "AgovHost");

        String url = getIntent().getStringExtra("url");
        if (url == null || url.isEmpty()) {
            url = "file:///android_asset/webui/ui.html";
        }
        wv.loadUrl(url);
        setContentView(wv);
    }

    private final class AgovBridge {
        @JavascriptInterface
        public void close() {
            runOnUiThread(WebUiActivity.this::finish);
        }

        @JavascriptInterface
        public int apkctlPort() {
            return ApkCtlServer.PORT;
        }
    }
}
