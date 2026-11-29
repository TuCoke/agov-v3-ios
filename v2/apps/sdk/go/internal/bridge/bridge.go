// Package bridge —— SDK 内部胶水:连接/拉起 utils.dex 框架桥(agent 的编译产物,以 dex 二进制复用,不含 Java 源)。
// 协议对齐 utils.dex:Unix 抽象 socket @autogov-bridge,帧 = [4B 大端长度][UTF-8 body],一问一答。
// 注入 / UiAutomation / 剪贴板 / 采集的真身都在 dex(二进制)里;Go 只发命令、读回执 —— 纯胶水。
package bridge

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

//go:embed utils.dex
var utilsDex []byte

const (
	sockName = "@agov-sdk-bridge"
	dexPath  = "/data/local/tmp/agov-sdk-bridge.dex"
	maxFrame = 32 * 1024 * 1024
)

var (
	mu    sync.Mutex
	conn  net.Conn
	state int // 0 未初始化 1 就绪 2 不可用
	fails int // 连续失败次数：够 maxFails 次才彻底停用（之前每次都允许重试）
)

// maxFails 连续失败到这个次数才把桥判死；之前每次调用都会重连重试。
const maxFails = 2

// ensure 确保桥可用:先连(agent/root 起的也能连);连不上则释放内嵌 dex + app_process 拉起再连。
func ensure() bool {
	if state == 1 {
		return true
	}
	if state == 2 {
		return false
	}
	// 已有桥：给两次机会（应对瞬时忙/刚重启），两次都不行才去拉新的
	for i := 0; i < 2; i++ {
		if c := dial(); c != nil {
			if handshake(c) {
				conn, state, fails = c, 1, 0
				return true
			}
			// 连上了但不像本 SDK 的桥（别人的/上一轮残留的进程）→ 断开，继续
			_ = c.Close()
		}
		if i == 0 {
			time.Sleep(150 * time.Millisecond) // 只在两次之间等，首轮不浪费时间
		}
	}
	// 释放 dex：缺失或大小变化都要重写（否则设备上残留旧 dex，新命令永远不可用）
	rewrote := false
	if st, err := os.Stat(dexPath); err != nil || st.Size() != int64(len(utilsDex)) {
		_ = os.Remove(dexPath)
		_ = os.WriteFile(dexPath, utilsDex, 0o644)
		rewrote = true
	}
	if rewrote {
		// 旧桥进程还持有旧 dex：先杀掉，否则新命令永远不可用
		_ = exec.Command("sh", "-c", "pkill -f agov-sdk-bridge.dex 2>/dev/null; true").Run()
		time.Sleep(120 * time.Millisecond)
	}
	// 拉起桥;剔除 LD_LIBRARY_PATH,免污染 app_process(SDK 二进制常带 LD_LIBRARY_PATH=libs)
	cmd := exec.Command("sh", "-c", "app_process -Djava.class.path="+dexPath+" / com.autogov.utils.Utils >/dev/null 2>&1 </dev/null")
	cmd.Env = cleanEnv()
	if err := cmd.Start(); err != nil {
		state = 2
		return false
	}
	for i := 0; i < 100; i++ {
		if c := dial(); c != nil {
			if handshake(c) {
				conn, state, fails = c, 1, 0
				return true
			}
			_ = c.Close()
		}
		time.Sleep(50 * time.Millisecond)
	}
	state = 2
	return false
}

func dial() net.Conn {
	c, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: sockName, Net: "unix"})
	if err != nil {
		return nil
	}
	return c
}

func cleanEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "LD_LIBRARY_PATH=") || strings.HasPrefix(kv, "LD_PRELOAD=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func writeFrame(b []byte) error {
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(b)))
	if _, err := conn.Write(hdr[:]); err != nil {
		return err
	}
	_, err := conn.Write(b)
	return err
}

func readFrame() ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > maxFrame {
		return nil, io.ErrUnexpectedEOF
	}
	buf := make([]byte, n)
	_, err := io.ReadFull(conn, buf)
	return buf, err
}

// Available 桥是否可用(会尝试连接/拉起)。
func Available() bool { mu.Lock(); defer mu.Unlock(); return ensure() }

// Exec 发一条文本命令,返回回执与是否成功。桥不可用返回 ("", false)。
func Exec(line string) (string, bool) {
	mu.Lock()
	defer mu.Unlock()
	if !ensure() {
		return "", false
	}
	// 桥可能连上但迟迟不回帧（某些 ROM 的框架会挂）；给个上限，超时就断开并回退。
	_ = conn.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	if err := writeFrame([]byte(line)); err != nil {
		_ = conn.Close()
		conn, state = nil, 0
		return "", false
	}
	reply, err := readFrame()
	if err != nil {
		// 连上但不回帧：这个 ROM 的桥基本用不了，本进程内别再试，直接走 input 回退。
		_ = conn.Close()
		conn, state = nil, 2
		return "", false
	}
	_ = conn.SetDeadline(time.Time{})
	s := string(reply)
	return s, strings.HasPrefix(s, "ok")
}

// GrabFrame 经桥 in-process 截屏(cap.grab):回执是二进制 [4:w LE][4:h LE][w*h*4 RGBA]。
// 比 screencap 起进程快;桥不可用返回 ok=false。
func GrabFrame() (rgba []byte, w, h int, ok bool) {
	mu.Lock()
	defer mu.Unlock()
	if !ensure() {
		return nil, 0, 0, false
	}
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		_ = conn.Close()
		conn, state = nil, 0
		return nil, 0, 0, false
	}
	if err := writeFrame([]byte("cap.grab")); err != nil {
		_ = conn.Close()
		conn, state = nil, 0
		return nil, 0, 0, false
	}
	b, err := readFrame()
	if err != nil {
		_ = conn.Close()
		conn, state = nil, 0
		return nil, 0, 0, false
	}
	_ = conn.SetDeadline(time.Time{})
	if len(b) < 8 {
		return nil, 0, 0, false
	}
	le := func(p []byte) int { return int(p[0]) | int(p[1])<<8 | int(p[2])<<16 | int(p[3])<<24 }
	w, h = le(b[0:4]), le(b[4:8])
	if w <= 0 || h <= 0 || len(b) != 8+w*h*4 {
		return nil, 0, 0, false
	}
	return b[8:], w, h, true
}

// handshake 用 ping 验证对端确实是本 SDK 的桥（避免连到别人的/残留进程后卡死）。
func handshake(c net.Conn) bool {
	_ = c.SetDeadline(time.Now().Add(800 * time.Millisecond))
	defer c.SetDeadline(time.Time{})
	if err := writeFrameTo(c, []byte("ping")); err != nil {
		return false
	}
	reply, err := readFrameFrom(c)
	if err != nil {
		return false
	}
	return strings.HasPrefix(string(reply), "ok")
}

func writeFrameTo(c net.Conn, b []byte) error {
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(b)))
	if _, err := c.Write(hdr[:]); err != nil {
		return err
	}
	_, err := c.Write(b)
	return err
}

func readFrameFrom(c net.Conn) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(c, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > maxFrame {
		return nil, io.ErrUnexpectedEOF
	}
	buf := make([]byte, n)
	_, err := io.ReadFull(c, buf)
	return buf, err
}

// bumpFail 记录一次桥失败；到 maxFails 才彻底停用（本进程内不再试）。
func bumpFail() {
	fails++
	if fails >= maxFails {
		state = 2
	}
}

// Reset 清掉"桥不可用"的判断，下次调用重新探测（agov bridge reset 会用它）。
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
	conn, state, fails = nil, 0, 0
}

// Probe 主动探测一次：返回 (可用, 握手耗时, 错误)。
func Probe() (bool, time.Duration, error) {
	mu.Lock()
	defer mu.Unlock()
	start := time.Now()
	Reset()
	if ensure() {
		return true, time.Since(start), nil
	}
	return false, time.Since(start), errors.New("框架桥不可用（已回退 input 命令）")
}
