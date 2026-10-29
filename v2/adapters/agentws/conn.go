package hub

import (
	"encoding/json"
	"errors"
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

func NewSafeConn(c *websocket.Conn) *SafeConn { c.SetReadLimit(8 << 20); return &SafeConn{conn: c} }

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

// ErrWriteBusy 表示连接当前正在写,非阻塞写把这次机会让给了别人。
var ErrWriteBusy = errors.New("连接写通道忙")

// TryWriteJSON 非阻塞写:拿不到写锁就立即返回 ErrWriteBusy,不排队。
//
// 【为什么需要】实时输入的移动帧描述的是"当前位置",后面还有更新的帧;
// 让它排在视频/日志写后面,只会把抬起那一帧一起拖住 —— 设备端看到的就是
// "按下去很久没抬",于是判成长按。移动帧丢最新的没关系,按下和抬起一帧都不能丢,
// 所以只有移动帧走这条"忙就跳过"的路径。
func (s *SafeConn) TryWriteJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if !s.writeMu.TryLock() {
		return ErrWriteBusy
	}
	defer s.writeMu.Unlock()
	s.closeMu.RLock()
	closed := s.closed
	s.closeMu.RUnlock()
	if closed {
		return websocket.ErrCloseSent
	}
	_ = s.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	err = s.conn.WriteMessage(websocket.TextMessage, data)
	_ = s.conn.SetWriteDeadline(time.Time{})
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

// CloseReason 主动拒绝对端时用:先发一个【带原因的 WebSocket 关闭帧】,再关连接。
//
// 【为什么要它】服务端拒绝一个 agent(名额满/已移除/是别人的设备)时,原来是直接 Close ——
// 对端只看到一行冷冰冰的 "close 1006 unexpected EOF",完全不知道为什么,只会无脑重连。
// 排查这种"注册后被断开"要一路翻到数据库才知道是"被移除"。发个带原因的关闭帧后,
// gorilla 的 CloseError.Error() 会把这段原因文本带出来,agent 现有的"连不上: <err>"日志
// 就直接打出"已被移除,去控制台恢复接入"这类人话。code 用 4000+ 应用段。
func (s *SafeConn) CloseReason(code int, reason string) error {
	s.closeMu.RLock()
	already := s.closed
	s.closeMu.RUnlock()
	if !already {
		// 给对端 1 秒读到关闭帧;发不发得出去都无所谓,后面照样关。
		s.writeMu.Lock()
		_ = s.conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(code, reason),
			time.Now().Add(time.Second))
		s.writeMu.Unlock()
	}
	return s.Close() // 复用幂等 Close
}

func (s *SafeConn) RemoteAddr() string { return s.conn.RemoteAddr().String() }
