package motion

import (
	"encoding/binary"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

// 独立的请求/回执 socket 和锁，让 ui.dump/vid.stop 不占输入注入通道。
// 主桥连接仍拥有进程生命周期；辅助连接失败只清理自身，不杀整个 Java 桥。
type auxiliaryBridge struct {
	mu         sync.Mutex
	name       string
	conn       net.Conn
	generation uint64
}

var inputBridge = auxiliaryBridge{name: "@autogov-input"}
var mediaBridge = auxiliaryBridge{name: "@autogov-media-control"}

func auxiliaryBridgeFor(line string) *auxiliaryBridge {
	command, _, _ := strings.Cut(line, " ")
	if strings.HasPrefix(command, "vid.") {
		return &mediaBridge
	}
	switch command {
	case "t", "d", "m", "u", "s", "k", "kd", "ku", "inj.diag":
		return &inputBridge
	}
	return nil
}

func (b *auxiliaryBridge) drop() {
	if b.conn != nil {
		_ = b.conn.Close()
	}
	b.conn = nil
}

func (b *auxiliaryBridge) exec(line string) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn != nil && b.generation != bridgeGeneration.Load() {
		b.drop()
	}
	if b.conn == nil {
		uMu.Lock()
		ready := utilsStart()
		generation := bridgeGeneration.Load()
		uMu.Unlock()
		if !ready {
			return ackNoBridge, false
		}
		conn, err := net.DialTimeout("unix", b.name, time.Second)
		if err != nil {
			return ackNoBridge, false
		}
		b.conn, b.generation = conn, generation
	}
	_ = b.conn.SetDeadline(time.Now().Add(6 * time.Second))
	body := []byte(line)
	frame := make([]byte, 4+len(body))
	binary.BigEndian.PutUint32(frame, uint32(len(body)))
	copy(frame[4:], body)
	// 已写出部分请求也属于结果不确定，不自动重放、不杀主桥。
	for len(frame) > 0 {
		n, err := b.conn.Write(frame)
		if err != nil || n == 0 {
			b.drop()
			return ackLost, false
		}
		frame = frame[n:]
	}
	var header [4]byte
	if _, err := io.ReadFull(b.conn, header[:]); err != nil {
		b.drop()
		return ackLost, false
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > maxFrameBytes {
		b.drop()
		return ackLost, false
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(b.conn, data); err != nil {
		b.drop()
		return ackLost, false
	}
	ack := strings.TrimSpace(string(data))
	return ack, ack == "ok" || strings.HasPrefix(ack, "ok ")
}
