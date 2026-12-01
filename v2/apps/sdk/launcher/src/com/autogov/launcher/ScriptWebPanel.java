package com.autogov.launcher;

import android.content.Context;
import android.net.Uri;
import android.text.TextUtils;
import android.webkit.WebMessage;
import android.webkit.WebMessagePort;
import android.webkit.WebResourceRequest;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import java.util.function.BiConsumer;

final class ScriptWebPanel extends WebView {
    private static final String ORIGIN = "https://agov.invalid";
    private static final String POLICY = "<meta charset='UTF-8'><meta http-equiv='Content-Security-Policy' "
            + "content=\"default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:\">";
    private WebMessagePort port;
    private long page;

    ScriptWebPanel(Context context) {
        super(context);
        getSettings().setAllowFileAccess(false);
        getSettings().setAllowContentAccess(false);
        getSettings().setBlockNetworkLoads(true);
        getSettings().setJavaScriptCanOpenWindowsAutomatically(false);
    }

    void showText(String text) {
        clearPage();
        loadDataWithBaseURL(null, "<pre>" + TextUtils.htmlEncode(text) + "</pre>", "text/html", "UTF-8", null);
    }

    void showHtml(String contextId, String html, BiConsumer<String, String> onMessage) {
        clearPage();
        final long generation = page;
        final String url = ORIGIN + "/session/" + generation;
        getSettings().setJavaScriptEnabled(true);
        setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                return true;
            }

            @Override public void onPageFinished(WebView view, String loaded) {
                if (generation != page || !url.equals(loaded) || port != null) return;
                WebMessagePort[] channel = createWebMessageChannel();
                port = channel[0];
                port.setWebMessageCallback(new WebMessagePort.WebMessageCallback() {
                    @Override public void onMessage(WebMessagePort ignored, WebMessage message) {
                        String data = message.getData();
                        if (generation == page && data != null && data.length() <= 16000)
                            onMessage.accept(contextId, data);
                    }
                });
                postWebMessage(new WebMessage("agov", new WebMessagePort[] {channel[1]}), Uri.parse(ORIGIN));
            }
        });
        loadDataWithBaseURL(url, POLICY + html, "text/html", "UTF-8", url);
    }

    void clearPage() {
        page++;
        if (port != null) {
            port.close();
            port = null;
        }
        stopLoading();
        setWebViewClient(new WebViewClient());
        getSettings().setJavaScriptEnabled(false);
        loadUrl("about:blank");
    }
}
