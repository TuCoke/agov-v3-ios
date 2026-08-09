package hub

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// SafeConn 线程安全的 WebSocket 包装:gorilla 写非并发安全,统一写锁串行化。
type SafeConn struct {
	conn    *websocket.Conn
	writeMu sync.Mutex
	closed  bool
	closeMu sync.RWMutex
}

func NewSafeConn(c *websocket.Conn) *SafeConn { return &SafeConn{conn: c} }

func (s *SafeConn) WriteJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.write(websocket.TextMessage, data)
}

func (s *SafeConn) WriteBinary(data []byte) error { return s.write(websocket.BinaryMessage, data) }

// WriteBinaryTimeout 带写超时的二进制写。
//
// 为什么需要:无超时的 WriteMessage 在对端不收数据时会一直卡在 TCP 发送缓冲上
// (手机 4G、公网慢连接都会),而视频转发是在 agent 的读循环里调的 ——
// 卡住的不只是这一个观看者,是整台设备的消息通道(日志/回执/心跳全堵在后面)。
//
// 注意 gorilla 的语义:写超时一旦触发,该连接就废了(不能再写),所以调用方
// 拿到错误就应该断开这个客户端,而不是重试。
func (s *SafeConn) WriteBinaryTimeout(data []byte, d time.Duration) error {
	s.closeMu.RLock()
	if s.closed {
		s.closeMu.RUnlock()
		return websocket.ErrCloseSent
	}
	s.closeMu.RUnlock()

	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = s.conn.SetWriteDeadline(time.Now().Add(d))
	err := s.conn.WriteMessage(websocket.BinaryMessage, data)
	_ = s.conn.SetWriteDeadline(time.Time{}) // 清掉,别影响后续普通写
	return err
}

// WriteJSONTimeout 带写超时的 JSON 写。
//
// 和 WriteBinaryTimeout 同一个道理,只是这次栽在日志通道上:broadcast 原来是同步阻塞写,
// 客户端一旦停止读取(浏览器切后台、脚本退出但连接没关),TCP 发送缓冲填满后
// WriteJSON 就一直卡着 —— 而 Logf 在 brain 的任务循环里每步都调,
// 结果是一个卡住的观察者把整个自动化任务拖停,日志停在半路、既不报错也不收尾。
//
// 同样注意 gorilla 的语义:超时一旦触发该连接就废了,调用方应当断开它而不是重试。
func (s *SafeConn) WriteJSONTimeout(v interface{}, d time.Duration) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	s.closeMu.RLock()
	if s.closed {
		s.closeMu.RUnlock()
		return websocket.ErrCloseSent
	}
	s.closeMu.RUnlock()

	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = s.conn.SetWriteDeadline(time.Now().Add(d))
	err = s.conn.WriteMessage(websocket.TextMessage, data)
	_ = s.conn.SetWriteDeadline(time.Time{}) // 清掉,别影响后续普通写
	return err
}

func (s *SafeConn) write(mt int, data []byte) error {
	s.closeMu.RLock()
	if s.closed {
		s.closeMu.RUnlock()
		return websocket.ErrCloseSent
	}
	s.closeMu.RUnlock()

	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	return s.conn.WriteMessage(mt, data)
}

func (s *SafeConn) ReadMessage() (int, []byte, error) { return s.conn.ReadMessage() }

func (s *SafeConn) Close() error {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return s.conn.Close()
}

func (s *SafeConn) RemoteAddr() string { return s.conn.RemoteAddr().String() }
