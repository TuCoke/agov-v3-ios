package hub

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"autogov1/server/proto"
)

var opSeq uint64 // 查询请求 id 自增源

// Query 向 agent 下发一条命令并按请求 id 等待其 op_result 回执(request-response)。
// 用于查询类命令(app_list/app_info/device_info 等):agent 把 c.ID 原样回填到 op_result.id,
// 这里据 id 精确配对,避免和别的 fire-and-forget op_result 串味。cmd.Cmd/参数由调用方填好。
func (h *Hub) Query(deviceID string, cmd *proto.Cmd, timeout time.Duration) (OpReply, error) {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return OpReply{}, fmt.Errorf("设备不在线: %s", deviceID)
	}
	id := "q" + strconv.FormatUint(atomic.AddUint64(&opSeq, 1), 10)
	ch := make(chan OpReply, 1)
	d.opMu.Lock()
	if d.opWaiters == nil {
		d.opWaiters = make(map[string]chan OpReply)
	}
	d.opWaiters[id] = ch
	d.opMu.Unlock()

	cmd.Type = "cmd"
	cmd.ID = id
	if err := d.conn.WriteJSONTimeout(cmd, deviceWriteTimeout); err != nil {
		d.conn.Close() // 写超时=连接已废,关掉让设备重连
	}

	select {
	case rep := <-ch:
		return rep, nil
	case <-time.After(timeout):
		d.opMu.Lock()
		delete(d.opWaiters, id)
		d.opMu.Unlock()
		return OpReply{}, fmt.Errorf("查询超时: %s", cmd.Cmd)
	}
}

// OnOpResult 收到 agent 的 op_result。若其 id 命中某个 Query 等待者则交付并返回 true
// (调用方据此跳过「落日志」,因为这是查询回执不是用户动作);否则返回 false 按普通结果处理。
func (h *Hub) OnOpResult(deviceID, id string, ok bool, msg string, data json.RawMessage) bool {
	if id == "" {
		return false
	}
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return false
	}
	d.opMu.Lock()
	ch := d.opWaiters[id]
	if ch != nil {
		delete(d.opWaiters, id)
	}
	d.opMu.Unlock()
	if ch == nil {
		return false
	}
	cp := append(json.RawMessage(nil), data...)
	select {
	case ch <- OpReply{OK: ok, Msg: msg, Data: cp}:
	default:
	}
	return true
}
