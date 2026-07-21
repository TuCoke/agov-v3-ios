// Package transport 设备端与服务端的 WS 传输(线程安全写、二进制分帧)。
package transport

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

// Agent->Server 二进制帧类型
const (
	BinVideo      byte = 0x00
	BinThumbnail  byte = 0x01
	BinScreenshot byte = 0x02
)

// Conn 包装 websocket 连接,写加锁(视频/心跳/结果可能并发写)。
type Conn struct {
	c   *websocket.Conn
	wmu sync.Mutex
}

func Dial(url string) (*Conn, error) {
	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return nil, err
	}
	return &Conn{c: c}, nil
}

func (t *Conn) WriteJSON(v any) error {
	data, _ := json.Marshal(v)
	t.wmu.Lock()
	defer t.wmu.Unlock()
	return t.c.WriteMessage(websocket.TextMessage, data)
}

// WriteBinary 发送 [type][payload]。
func (t *Conn) WriteBinary(typ byte, payload []byte) error {
	buf := make([]byte, 1+len(payload))
	buf[0] = typ
	copy(buf[1:], payload)
	t.wmu.Lock()
	defer t.wmu.Unlock()
	return t.c.WriteMessage(websocket.BinaryMessage, buf)
}

// ReadText 读一条文本消息(命令);非文本帧返回 nil,nil 由调用方跳过。
func (t *Conn) ReadText() ([]byte, error) {
	mt, data, err := t.c.ReadMessage()
	if err != nil {
		return nil, err
	}
	if mt != websocket.TextMessage {
		return nil, nil
	}
	return data, nil
}

func (t *Conn) Close() { _ = t.c.Close() }
