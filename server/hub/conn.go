package hub

import (
	"encoding/json"
	"sync"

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
