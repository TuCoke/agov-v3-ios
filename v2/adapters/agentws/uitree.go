package hub

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"autogov1/v2/protocol/compat"
)

var uiSeq uint64 // ui_dump 请求 id 自增源

// CaptureUITree 向 agent 请求一次控件树(ui_dump)并按请求 id 等待返回原始 nodes JSON。
// request-response,和 Query(op_result)同套路:下发时带唯一 id,agent 原样回填到 ui_result.id,
// 这里据 id 精确配对——避免 ui_click/ui_scroll 等动作类 ui_result(无 nodes)被误当作本请求的回执。
// 供 agentv2/brain/MCP 编排按元素定位用。
func (h *Hub) CaptureUITree(deviceID string, timeout time.Duration) (json.RawMessage, error) {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return nil, fmt.Errorf("设备不在线: %s", deviceID)
	}
	id := "u" + strconv.FormatUint(atomic.AddUint64(&uiSeq, 1), 10)
	ch := make(chan []byte, 1)
	d.uiMu.Lock()
	if d.uiWaiters == nil {
		d.uiWaiters = make(map[string]chan []byte)
	}
	d.uiWaiters[id] = ch
	d.uiMu.Unlock()

	if err := d.conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "ui_dump", ID: id}, deviceWriteTimeout); err != nil {
		d.conn.Close()
	}

	select {
	case nodes := <-ch:
		return nodes, nil
	case <-time.After(timeout):
		d.uiMu.Lock()
		delete(d.uiWaiters, id)
		d.uiMu.Unlock()
		return nil, fmt.Errorf("读控件树超时")
	}
}

// OnUITree 收到 agent 的 ui_result。只有带 id 且命中某个 CaptureUITree 等待者的(=真·ui_dump 回执)
// 才交付并返回 true;无 id(ui_click/ui_scroll/ui_long_click 等动作结果,或控制台/MCP 主动 dump)
// 返回 false,交给调用方(main)广播给控制台。据此根治"动作结果被 dump 等待者误消费成空树"的串味。
func (h *Hub) OnUITree(deviceID, id string, nodes json.RawMessage) bool {
	if id == "" {
		return false
	}
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return false
	}
	d.uiMu.Lock()
	ch := d.uiWaiters[id]
	if ch != nil {
		delete(d.uiWaiters, id)
	}
	d.uiMu.Unlock()
	if ch == nil {
		return false
	}
	cp := append(json.RawMessage(nil), nodes...)
	select {
	case ch <- cp:
	default:
	}
	return true
}
