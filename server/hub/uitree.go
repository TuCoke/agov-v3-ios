package hub

import (
	"encoding/json"
	"fmt"
	"time"

	"autogov1/server/proto"
)

// CaptureUITree 向 agent 请求一次控件树(ui_dump)并等待返回原始 nodes JSON。
// request-response,和 CaptureScreenshot 同套路;供 agentv2 编排按元素定位用。
func (h *Hub) CaptureUITree(deviceID string, timeout time.Duration) (json.RawMessage, error) {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return nil, fmt.Errorf("设备不在线: %s", deviceID)
	}
	ch := make(chan []byte, 1)
	d.uiMu.Lock()
	d.uiWaiters = append(d.uiWaiters, ch)
	d.uiMu.Unlock()

	_ = d.conn.WriteJSON(proto.Cmd{Type: "cmd", Cmd: "ui_dump"})

	select {
	case nodes := <-ch:
		return nodes, nil
	case <-time.After(timeout):
		d.uiMu.Lock()
		for i, w := range d.uiWaiters {
			if w == ch {
				d.uiWaiters = append(d.uiWaiters[:i], d.uiWaiters[i+1:]...)
				break
			}
		}
		d.uiMu.Unlock()
		return nil, fmt.Errorf("读控件树超时")
	}
}

// OnUITree 收到 agent 的 ui_result,把 nodes 交给最老的一个等待者(有的话)。
// 返回 true 表示被某个 agentv2 请求消费了(handleAgent 据此决定是否还要广播给控制台)。
func (h *Hub) OnUITree(deviceID string, nodes json.RawMessage) bool {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return false
	}
	d.uiMu.Lock()
	if len(d.uiWaiters) == 0 {
		d.uiMu.Unlock()
		return false
	}
	ch := d.uiWaiters[0]
	d.uiWaiters = d.uiWaiters[1:]
	d.uiMu.Unlock()
	cp := make([]byte, len(nodes))
	copy(cp, nodes)
	select {
	case ch <- cp:
	default:
	}
	return true
}
