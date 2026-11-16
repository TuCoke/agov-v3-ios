package hub

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"
	"slices"
)

// ErrExecutionUnknown 表示命令可能已经发到设备，执行层不能据此自动重播。
var ErrExecutionUnknown = devices.ErrExecutionUnknown
var ErrAcknowledgmentUnsupported = devices.ErrAcknowledgmentUnsupported

// Query 向 agent 下发一条命令并按请求 id 等待其 op_result 回执(request-response)。
// 用于查询类命令(app_list/app_info/device_info 等):agent 把 c.ID 原样回填到 op_result.id,
// 这里据 id 精确配对,避免和别的 fire-and-forget op_result 串味。cmd.Cmd/参数由调用方填好。
func (h *Hub) Query(deviceID string, cmd *proto.Cmd, timeout time.Duration) (OpReply, error) {
	return h.QueryContext(context.Background(), deviceID, cmd, timeout)
}

// QueryContext 支持调用方取消等待；取消等待不代表设备没有执行。
func (h *Hub) QueryContext(ctx context.Context, deviceID string, cmd *proto.Cmd, timeout time.Duration) (reply OpReply, resultErr error) {
	if cmd == nil || timeout <= 0 {
		return OpReply{}, fmt.Errorf("命令或超时无效")
	}
	if err := ctx.Err(); err != nil {
		return OpReply{}, err
	}
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if !h.CurrentDevice(d) {
		return OpReply{}, fmt.Errorf("设备不在线或连接归属已失效: %s", deviceID)
	}
	// 每次请求都核对当前连接，防止重连后把模型凭据送到明文或旧能力连接。
	if cmd.Cmd == protocol.DeviceInferenceCommand {
		if !d.InferenceSecure || !slices.Contains(d.Commands, protocol.DeviceInferenceCommand) {
			return OpReply{}, fmt.Errorf("设备缺少安全模型通道，请升级内核并使用 WSS")
		}
		if h.Controls == nil || !h.Controls.Owns(ctx, deviceID) {
			return OpReply{}, fmt.Errorf("手机模型请求需要有效设备会话")
		}
	}
	if protocol.RequiresActionAcknowledgment(cmd.Cmd) && !slices.Contains(d.Features, protocol.ActionAcknowledgmentV1) {
		return OpReply{}, ErrAcknowledgmentUnsupported
	}
	if slices.Contains(d.Features, protocol.CommandJournalV1) && !slices.Contains(d.Commands, cmd.Cmd) && !protocol.IsControlSignal(cmd.Cmd) {
		return OpReply{}, fmt.Errorf("设备未声明命令能力: %s", cmd.Cmd)
	}
	// 随机 ID 避免服务重启后与旧连接或迟到回执重复配对。
	id := "q" + rand.Text()
	if cmd.Cmd == protocol.DeviceInferenceCommand {
		id = "model" + rand.Text()
	}
	if record, ok := operation.RecordFromContext(ctx); cmd.Cmd != protocol.DeviceInferenceCommand && ok && record.Target.Kind == "device" && record.Target.ID == deviceID {
		id = record.ID
	}
	ch := make(chan OpReply, 1)
	d.opMu.Lock()
	if d.opClosed {
		d.opMu.Unlock()
		return OpReply{}, fmt.Errorf("设备连接已关闭")
	}
	if d.opWaiters == nil {
		d.opWaiters = make(map[string]chan OpReply)
	}
	d.opWaiters[id] = ch
	d.opMu.Unlock()
	defer func() { d.opMu.Lock(); delete(d.opWaiters, id); d.opMu.Unlock() }()

	// 不修改调用方的命令，避免并发调用共享指针时串改请求 ID。
	request := *cmd
	request.Type = "cmd"
	request.ID = id
	request.SessionID = d.SessionID
	request.DeadlineAt = time.Now().Add(timeout).UnixMilli()
	if deadline, ok := ctx.Deadline(); ok && deadline.UnixMilli() < request.DeadlineAt {
		request.DeadlineAt = deadline.UnixMilli()
	}
	if err := protocol.ValidateCommand(request); err != nil {
		return OpReply{}, err
	}
	// 只读查询不改变设备现场，不登记写隔离；未知命令保守视作写入。
	//
	// 【会话级输入法命令不登记隔离】ime_on / ime_off 是"一段 AI 会话的开关":
	//   - 幂等:重复设置同一个输入法结果相同;
	//   - 可核对:settings get secure default_input_method 一查就知道;
	//   - 但极易在途:任务因"无进展/停止/超时"收尾时,最后一条往往就是它。
	// 以前只放行 ime_off,ime_on 走普通写入 → 收尾取消 → unknown → 隔离整台设备。
	// 实测:一次 AI 任务就能把设备锁死,连内核热更新都被挡在队列里。
	sessionCmd := (cmd.Cmd == "ime_on" || cmd.Cmd == "ime_off") && devices.IsCleanup(ctx, deviceID)
	cleanup := sessionCmd
	metadata := cmd.Cmd == "command_result" || cmd.Cmd == "command_cancel" || cmd.Cmd == protocol.DeviceInferenceCommand
	// 内核升级同样修改设备程序，必须复用持久写入预约并携带栅栏。
	if permission, known := perm.DeviceCommand[cmd.Cmd]; (!known || permission != perm.DeviceView) && h.BeginDeviceWrite != nil && !metadata {
		if !slices.Contains(d.Features, protocol.CommandFenceV1) {
			return OpReply{}, fmt.Errorf("设备未声明写入栅栏能力，请升级 Agent")
		}
		reservation, err := h.BeginDeviceWrite(ctx, deviceID, cmd.Cmd)
		if err != nil {
			// 阶段写进错误里:凭据准备失败和命令发送失败是两回事,排查方向完全不同。
			return OpReply{}, fmt.Errorf("设备写入凭据准备失败: %w", err)
		}
		request.Fence = reservation.Fence
		finish := reservation.Finish
		defer func() {
			if recover() != nil {
				reply = OpReply{}
				resultErr = fmt.Errorf("设备命令处理异常，%w", ErrExecutionUnknown)
			}
			unknown := errors.Is(resultErr, ErrExecutionUnknown)
			if err := finish(unknown && !cleanup); err != nil {
				resultErr = fmt.Errorf("设备命令结果登记失败，%w", ErrExecutionUnknown)
			}
		}()
	}
	if err := ctx.Err(); err != nil {
		return OpReply{}, err
	}
	if err := d.conn.WriteJSONTimeout(&request, deviceWriteTimeout); err != nil {
		d.conn.Close() // 写超时=连接已废,关掉让设备重连
		return OpReply{}, fmt.Errorf("下发失败，%w: %w", ErrExecutionUnknown, err)
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case rep, open := <-ch:
		if !open {
			return OpReply{}, fmt.Errorf("设备连接已断开，%w: %s", ErrExecutionUnknown, cmd.Cmd)
		}
		if rep.State == "unknown" || rep.State == "running" || rep.State == "queued" {
			return OpReply{}, ErrExecutionUnknown
		}
		return rep, nil
	case <-ctx.Done():
		h.cancelDeviceRequest(d, id)
		return OpReply{}, fmt.Errorf("等待已取消，%w: %w", ErrExecutionUnknown, ctx.Err())
	case <-timer.C:
		h.cancelDeviceRequest(d, id)
		return OpReply{}, fmt.Errorf("查询超时，%w: %s", ErrExecutionUnknown, cmd.Cmd)
	}
}

// failWaiters 只清理所属连接的等待者，不触碰同设备的新连接。
func (d *Device) failWaiters() {
	d.opMu.Lock()
	defer d.opMu.Unlock()
	d.opClosed = true
	for id, ch := range d.opWaiters {
		delete(d.opWaiters, id)
		close(ch)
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
	return h.DeliverOpResult(d, id, ok, msg, data, "")
}

// DeliverOpResult 绑定来源连接，旧连接的回执不能送进新连接的等待队列。
func (h *Hub) DeliverOpResult(d *Device, id string, ok bool, msg string, data json.RawMessage, state string) bool {
	if d == nil || id == "" {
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
	case ch <- OpReply{OK: ok, Msg: msg, Data: cp, State: state}:
	default:
	}
	return true
}

func (h *Hub) cancelDeviceRequest(d *Device, id string) {
	if !slices.Contains(d.Features, protocol.CommandJournalV1) {
		return
	}
	// 取消是尽力通知；无论是否写成功，都不能将云端未知状态改成未执行。
	_ = d.conn.WriteJSONTimeout(&proto.Cmd{Type: "cmd", Cmd: "command_cancel", ID: "cancel" + rand.Text(), RequestID: id, SessionID: d.SessionID}, deviceWriteTimeout)
}

func (h *Hub) CurrentDevice(d *Device) bool {
	if d == nil {
		return false
	}
	// 先查询归属，再核对连接代次，慢查询期间可能已经发生重连。
	if !d.authorizedOwner() {
		return false
	}
	return h.currentConnection(d)
}
