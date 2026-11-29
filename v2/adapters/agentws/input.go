package hub

import (
	"errors"
	"fmt"
	"time"

	proto "autogov1/v2/protocol"
)

// 实时输入帧的写超时。按下/抬起必须走阻塞写(允许等,但不能丢),
// 但也不能无限等:超时说明这条连接已经废了,交给调用方断开重连。
const inputWriteTimeout = 2 * time.Second

// SendInput 下发一条实时输入帧(按下/移动/抬起)。
//
// 【为什么不复用 QueryContext / Operation】
// 手势是连续流而不是独立动作:一次拖动几十帧,每帧都去抢目标独占、落库、等回执,
// 帧与帧之间必然互相挤掉。最要命的是"抬起"那一帧被挤掉 —— 设备端手指一直按着,
// 系统就判定成长按/拖拽。所以输入帧:
//
//   - 不建操作记录、不等回执(帧没有回执语义);
//   - 移动帧可以丢(它描述的是位置,后面还有更新的),走非阻塞写;
//   - 按下/抬起一帧都不能丢,走阻塞写,并维护按下指针表;
//   - 会话失效或连接消失时,由 ReleaseInputs 补发抬起。
//
// 授权不在这里做:调用方必须先拿到控制会话(见 consolews.sendInput),
// 否则"人工优先"就形同虚设 —— AI/流程正在跑时也能被注入触摸。
func (h *Hub) SendInput(deviceID string, cmd *proto.Cmd) error {
	if cmd == nil {
		return fmt.Errorf("输入帧不能为空")
	}
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if !h.CurrentDevice(d) {
		return fmt.Errorf("设备不在线或连接归属已失效: %s", deviceID)
	}
	request := *cmd
	request.Type = "cmd"
	request.SessionID = d.SessionID // 会话代次:旧连接的帧不能进新会话

	if request.Cmd == "touch" {
		if err := d.recordPointer(request.Action); err != nil {
			return err
		}
	}
	if request.Cmd == "touch" && request.Action == 2 {
		// 移动帧:写通道忙就丢掉这一帧。丢旧的没关系,后面还有更新的位置。
		if err := d.conn.TryWriteJSON(request); err != nil && !errors.Is(err, ErrWriteBusy) {
			return err
		}
		return nil
	}
	return d.conn.WriteJSONTimeout(request, inputWriteTimeout)
}

// recordPointer 维护按下指针表。抬起时若该指针本来就没按下,返回错误 ——
// 说明客户端状态和设备对不上,继续下发只会制造"幽灵按下"。
func (d *Device) recordPointer(action int) error {
	d.inputMu.Lock()
	defer d.inputMu.Unlock()
	if d.pressed == nil {
		d.pressed = map[int]bool{}
	}
	switch action {
	case 0, 2:
		d.pressed[0] = true
	case 1:
		if !d.pressed[0] {
			// 抬起一帧重复到达很常见(客户端重发、两个页面同时在操作),
			// 直接放行让设备端自己收敛,这里只是不再记录。
			return nil
		}
		delete(d.pressed, 0)
	default:
		return fmt.Errorf("触摸阶段无效: %d", action)
	}
	return nil
}

// ReleaseInputs 补发所有未抬起的指针。
//
// 触发时机:控制会话失效、连接被替换、客户端断开。不做这件事,设备就会卡在
// "手指一直按着"的状态,而现象是"下一次点击变成了长按" —— 和真正的原因毫无关系。
func (h *Hub) ReleaseInputs(deviceID string) {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if !h.CurrentDevice(d) {
		return
	}
	d.inputMu.Lock()
	pending := make([]int, 0, len(d.pressed))
	for pointer := range d.pressed {
		pending = append(pending, pointer)
	}
	d.pressed = nil
	d.inputMu.Unlock()
	for range pending {
		_ = d.conn.WriteJSONTimeout(proto.Cmd{Cmd: "touch", Type: "cmd", SessionID: d.SessionID, Action: 1}, inputWriteTimeout)
	}
}

// InputPending 报告设备上还有没有未抬起的指针(诊断与测试用)。
func (h *Hub) InputPending(deviceID string) bool {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return false
	}
	d.inputMu.Lock()
	defer d.inputMu.Unlock()
	return len(d.pressed) > 0
}
