package capture

import (
	"fmt"
	"net"
	"testing"
)

// 旧连接的读错误不能停止已经换好的编码流；本批仅编写，不执行。
func TestStalePumpDoesNotStopReplacement(t *testing.T) {
	old, oldPeer := net.Pipe()
	current, currentPeer := net.Pipe()
	defer old.Close()
	defer oldPeer.Close()
	defer current.Close()
	defer currentPeer.Close()
	stream := &bridgeStream{running: true, conn: current, stop: make(chan struct{})}
	stream.dropped(old, fmt.Errorf("旧连接已关闭"))
	if !stream.running || stream.conn != current {
		t.Fatal("旧连接回调破坏了当前流")
	}
	select {
	case <-stream.stop:
		t.Fatal("新流被错误停止")
	default:
	}
}
