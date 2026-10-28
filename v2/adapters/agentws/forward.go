package hub

import "autogov1/v2/protocol/compat"

// Agent 上报结果 → 广播给所有控制端。

func (h *Hub) ForwardResult(deviceID string, m *proto.AgentMsg) {
	h.broadcast(proto.ServerMsg{Type: "result", DeviceID: deviceID, ID: m.ID, OK: m.OK, Data: m.Data})
}

func (h *Hub) ForwardFindtap(deviceID string, m *proto.AgentMsg) {
	if m.OK {
		extra := ""
		if m.Msg != "" {
			extra = " " + m.Msg
		}
		h.Logf(deviceID, "ok", "端上找图命中 @(%.3f,%.3f) 置信%.2f%s", m.X, m.Y, m.Score, extra)
	} else {
		h.Logf(deviceID, "warn", "端上找图未命中: %s", m.Msg)
	}
	h.broadcast(proto.ServerMsg{Type: "findtap_result", DeviceID: deviceID, OK: m.OK, Msg: m.Msg, X: m.X, Y: m.Y, Score: m.Score})
}

func (h *Hub) ForwardYolo(deviceID string, m *proto.AgentMsg) {
	if m.OK {
		h.Logf(deviceID, "ok", "YOLO %s", m.Msg)
	} else {
		h.Logf(deviceID, "warn", "YOLO 失败: %s", m.Msg)
	}
	h.broadcast(proto.ServerMsg{Type: "yolo_result", DeviceID: deviceID, OK: m.OK, Msg: m.Msg, Boxes: m.Boxes})
}

// ForwardOCR 广播端上 OCR 结果(boxes:label=文字/score=置信度/归一化坐标),供控制台实时叠框。
func (h *Hub) ForwardOCR(deviceID string, m *proto.AgentMsg) {
	if m.OK {
		h.Logf(deviceID, "ok", "OCR %s", m.Msg)
	} else {
		h.Logf(deviceID, "warn", "OCR 失败: %s", m.Msg)
	}
	h.broadcast(proto.ServerMsg{Type: "ocr_result", DeviceID: deviceID, OK: m.OK, Msg: m.Msg, Boxes: m.Boxes})
}

func (h *Hub) ForwardUI(deviceID string, m *proto.AgentMsg) {
	if m.OK {
		h.Logf(deviceID, "ok", "控件 %s", m.Msg)
	} else {
		h.Logf(deviceID, "warn", "控件操作失败: %s", m.Msg)
	}
	h.broadcast(proto.ServerMsg{Type: "ui_result", DeviceID: deviceID, OK: m.OK, Msg: m.Msg, Nodes: m.Nodes})
}
