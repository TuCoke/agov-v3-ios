package main

import (
	"time"

	"github.com/Dasongzi1366/AutoGo/device"
	"github.com/Dasongzi1366/AutoGo/images"
)

// heartbeatLoop 每 5s 上报一次电量/前台应用。
func (a *Agent) heartbeatLoop(stop <-chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			_ = a.writeJSON(heartbeatMsg{Type: "heartbeat", Battery: device.GetBattery(), FgApp: ""})
		}
	}
}

// thumbnailLoop 每 2s 抓一张低质量缩略图上报(网格态用)。
// 正在推 H.264 视频流时跳过,避免与编码抢资源。
func (a *Agent) thumbnailLoop(stop <-chan struct{}) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if a.isEncoding() {
				continue
			}
			a.pushThumbnail()
		}
	}
}

func (a *Agent) pushThumbnail() {
	img := images.CaptureScreen(0, 0, 0, 0, a.displayId)
	if img == nil {
		return
	}
	// 缩到高度 ~320,等比,JPEG 质量 40 —— 网格缩略图够用且省流量
	b := img.Bounds()
	targetH := 320
	targetW := b.Dx() * targetH / max(1, b.Dy())
	small := images.Resize(img, targetW, targetH)
	jpg := images.EncodeToBytes(small, "jpg", 40)
	if len(jpg) > 0 {
		a.sendBinary(BinThumbnail, jpg)
	}
}
