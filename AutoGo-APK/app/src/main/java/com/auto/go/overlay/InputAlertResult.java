package com.auto.go.overlay;

public class InputAlertResult {

    private final String text;
    private final boolean confirmed;

    public InputAlertResult(String text, boolean confirmed) {
        this.text = text == null ? "" : text;
        this.confirmed = confirmed;
    }

    public String getText() {
        return text;
    }

    public boolean isConfirmed() {
        return confirmed;
    }
}
