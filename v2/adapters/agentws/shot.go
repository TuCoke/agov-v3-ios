package hub

import (
	"fmt"
	"time"

	"autogov1/v2/protocol/compat"
)

// CaptureScreenshot 向 agent 请求一张按需全屏截图并等待返回。
func (h *Hub) CaptureScreenshot(deviceID string, timeout time.Duration) ([]byte, error) {
	return h.captureShot(deviceID, proto.Cmd{Type: "cmd", Cmd: "screenshot"}, timeout)
}

// CaptureScreenshotRegion 请求区域截图(归一化 0..1;x2/y2<=0 到边)。对标 AutoGo images.CaptureScreen。
func (h *Hub) CaptureScreenshotRegion(deviceID string, x1, y1, x2, y2 float64, timeout time.Duration) ([]byte, error) {
	return h.captureShot(deviceID, proto.Cmd{Type: "cmd", Cmd: "screenshot", X: x1, Y: y1, X2: x2, Y2: y2}, timeout)
}

// captureShot 下发截图命令(全屏或区域)并等 agent 回二进制帧([0x02])。共用 shotWaiters 交付。
func (h *Hub) captureShot(deviceID string, cmd proto.Cmd, timeout time.Duration) ([]byte, error) {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if !h.CurrentDevice(d) {
		return nil, fmt.Errorf("设备不在线或连接归属已失效: %s", deviceID)
	}
	ch := make(chan []byte, 1)
	d.shotMu.Lock()
	d.shotWaiters = append(d.shotWaiters, ch)
	d.shotMu.Unlock()

	if err := d.conn.WriteJSONTimeout(cmd, deviceWriteTimeout); err != nil {
		d.conn.Close() // 写超时=连接已废,关掉让设备重连
	}

	select {
	case img := <-ch:
		return img, nil
	case <-time.After(timeout):
		// 超时:把自己从等待队列摘掉,别让陈旧 waiter 卡在队头吃掉别人的帧
		d.shotMu.Lock()
		for i, w := range d.shotWaiters {
			if w == ch {
				d.shotWaiters = append(d.shotWaiters[:i], d.shotWaiters[i+1:]...)
				break
			}
		}
		d.shotMu.Unlock()
		return nil, fmt.Errorf("截图超时")
	}
}

// OnScreenshot 收到 agent 的 [0x02] 截图,交给**最老的一个**等待者(FIFO)。
// 一帧对一个请求,避免旧写法"广播给所有 waiter + 清空"导致的串味/丢帧。
func (h *Hub) OnScreenshot(deviceID string, img []byte) {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return
	}
	d.shotMu.Lock()
	if len(d.shotWaiters) == 0 {
		d.shotMu.Unlock()
		return
	}
	ch := d.shotWaiters[0]
	d.shotWaiters = d.shotWaiters[1:]
	d.shotMu.Unlock()
	select {
	case ch <- img:
	default:
	}
}

// RelayThumbnail 把某设备的缩略图转发给所有客户端(网格态)。
func (h *Hub) RelayThumbnail(deviceID string, payload []byte) {
	h.broadcastBinary(deviceID, packBinary(proto.BinThumbnail, deviceID, payload))
}

// HasClients 报告当前是否有控制端在线。
func (h *Hub) HasClients() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients) > 0
}
