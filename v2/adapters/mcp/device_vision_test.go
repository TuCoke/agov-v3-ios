package mcp

import (
	"context"
	"testing"
)

func TestDeviceVisionSkipsServerScreenshot(t *testing.T) {
	old := DeviceVisionAsk
	defer func() { DeviceVisionAsk = old }()
	called := false
	DeviceVisionAsk = func(_ context.Context, id, sys, user string) (string, error) {
		called = id == "phone"
		return `{"found":true,"x":0.3,"y":0.4}`, nil
	}
	image, err := visionScreenshot(context.Background(), nil, "phone")
	if err != nil || image != nil {
		t.Fatal("取了服务端截图")
	}
	found, x, y, err := LocateDeviceTarget(context.Background(), "phone", "搜索按钮")
	if err != nil || !found || x != 0.3 || y != 0.4 || !called {
		t.Fatalf("设备视觉定位失败 %v", err)
	}
}
