package com.auto.go.overlay;

public interface OverlayControlGateway {
    void showMainUi(String url);
    void hideMainUi();
    void moveBall(int side, int y);
}
