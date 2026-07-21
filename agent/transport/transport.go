// Package transport 设备端与服务端的 WS 传输(线程安全写、二进制分帧)。
package transport

import (
	"encoding/json"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

// authToken 公网服务端鉴权 token;非空则拨号时附到每个 URL 上(?token= 或 &token=)。
// 覆盖所有端点(静态/发现/切公网),一处设置全生效。
var authToken string

// SetToken 设置鉴权 token(main 从 -token 传入;空=不带)。
func SetToken(t string) { authToken = t }

func withToken(url string) string {
	if authToken == "" || strings.Contains(url, "token=") {
		return url
	}
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	return url + sep + "token=" + authToken
}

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
	c, _, err := websocket.DefaultDialer.Dial(withToken(url), nil)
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
