package com.auto.go.overlay;

import java.util.concurrent.CountDownLatch;

public class AlertRequest {

    private final String title;
    private final String message;
    private final CountDownLatch latch;
    private final boolean showCopyButton;

    public AlertRequest(String title, String message, CountDownLatch latch, boolean showCopyButton) {
        this.title = title == null ? "" : title;
        this.message = message == null ? "" : message;
        this.latch = latch;
        this.showCopyButton = showCopyButton;
    }

    public String getTitle() {
        return title;
    }

    public String getMessage() {
        return message;
    }

    public CountDownLatch getLatch() {
        return latch;
    }

    public boolean isShowCopyButton() {
        return showCopyButton;
    }
}
