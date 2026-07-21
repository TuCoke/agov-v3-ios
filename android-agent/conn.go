package main

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

// writeJSON / sendBinary 串行化所有写(视频回调、心跳、缩略图、结果可能并发)。
func (a *Agent) writeJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return a.writeRaw(websocket.TextMessage, data)
}

// sendBinary 组装 Agent->Server 帧: [type][payload]
func (a *Agent) sendBinary(typ byte, payload []byte) {
	buf := make([]byte, 1+len(payload))
	buf[0] = typ
	copy(buf[1:], payload)
	_ = a.writeRaw(websocket.BinaryMessage, buf)
}

func (a *Agent) writeRaw(mt int, data []byte) error {
	a.mu.Lock()
	conn := a.conn
	a.mu.Unlock()
	if conn == nil {
		return websocket.ErrCloseSent
	}
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	return conn.WriteMessage(mt, data)
}

func (a *Agent) setEncoding(v bool) {
	a.mu.Lock()
	a.encoding = v
	a.mu.Unlock()
}

func (a *Agent) isEncoding() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.encoding
}
