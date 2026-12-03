//go:build android

// Package bridge —— SDK 内部胶水:连接/拉起 utils.dex 框架桥(agent 的编译产物,以 dex 二进制复用,不含 Java 源)。
// 协议对齐 utils.dex:Unix 抽象 socket @autogov-bridge,帧 = [4B 大端长度][UTF-8 body],一问一答。
// 注入 / UiAutomation / 剪贴板 / 采集的真身都在 dex(二进制)里;Go 只发命令、读回执 —— 纯胶水。
package bridge

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// WriteFrameworkDex stages the framework built alongside the current script.
func WriteFrameworkDex(path string) error {
	data, err := os.ReadFile(frameworkDexPath())
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0400)
}

const (
	maxFrame = 32 * 1024 * 1024
)

var (
	mu          sync.Mutex
	conn        net.Conn
	helper      *os.Process
	generation  uint32
	requestID   uint32
	retryAfter  time.Time
	lastFailure error
)

var socketFrameReply = readReply
var sharedFrames atomic.Uint64
var preferInlineFrames bool

// SharedFrameCount reports how many socket frames arrived via a shared descriptor.
func SharedFrameCount() uint64 { return sharedFrames.Load() }

var localReady func() bool
var localExchange func(string) ([]byte, error)
var pendingLocal <-chan localResult

type localResult struct {
	reply []byte
	err   error
}

const retryDelay = 2 * time.Second

func disconnect(err error) {
	if conn != nil {
		_ = conn.Close()
		conn = nil
	}
	if helper != nil {
		_ = helper.Kill()
		helper = nil
	}
	lastFailure = err
	retryAfter = time.Now().Add(retryDelay)
}

func ensure() bool {
	if localReady != nil {
		if !localReady() {
			lastFailure = errors.New("JNI bridge is not initialized")
			return false
		}
		if generation == 0 {
			generation = 1
		}
		return true
	}
	if conn != nil {
		return true
	}
	if time.Now().Before(retryAfter) {
		return false
	}
	// Each process owns its helper, handles and JS scopes. Use the unique
	// staging name for the socket too so competing scripts cannot join it.
	dir, err := os.MkdirTemp("/data/local/tmp", "agov-sdk-")
	if err != nil {
		disconnect(err)
		return false
	}
	name := filepath.Base(dir)
	path := filepath.Join(dir, "utils.dex")
	if err := WriteFrameworkDex(path); err != nil {
		_ = os.RemoveAll(dir)
		disconnect(err)
		return false
	}
	javaArgs := []string{"-Djava.class.path=" + path}
	if preferInlineFrames || os.Getenv("AGOV_FRAME_TRANSPORT") == "inline" {
		javaArgs = append(javaArgs, "-Dagov.sdk.inlineFrames=true")
	}
	javaArgs = append(javaArgs, "/", "com.autogov.utils.Utils", "sdk-v2", name, strconv.Itoa(os.Getpid()))
	cmd := exec.Command("/system/bin/app_process", javaArgs...)
	cmd.Env = cleanEnv()
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(dir)
		disconnect(err)
		return false
	}
	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		_ = os.RemoveAll(dir)
		done <- err
	}()
	connect := func() bool {
		c := dial("@" + name)
		if c == nil {
			return false
		}
		if !handshake(c) {
			_ = c.Close()
			return false
		}
		conn = c
		helper = cmd.Process
		requestID = 1 // the handshake used request 1
		generation++
		if generation == 0 {
			generation++
		}
		lastFailure = nil
		retryAfter = time.Time{}
		return true
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if connect() {
			return true
		}
		select {
		case err := <-done:
			if err == nil {
				err = io.EOF
			}
			disconnect(err)
			return false
		case <-time.After(50 * time.Millisecond):
		}
	}
	_ = cmd.Process.Kill()
	disconnect(errors.New("框架桥启动超时"))
	return false
}

func dial(name string) net.Conn {
	c, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: name, Net: "unix"})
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

// UnknownReply means bytes were dispatched but execution could not be confirmed.
const UnknownReply = "err outcome_unknown"

var errLocalBusy = errors.New("previous JNI request is still running")

// Available probes the framework bridge.
func Available() bool { mu.Lock(); defer mu.Unlock(); return ensure() }

func Exec(line string) (string, bool) {
	reply, _, ok := ExecAt(line, 0)
	return reply, ok
}

// ExecAt rejects a stale generation before sending any bytes. Expect zero for a fresh request.
func ExecAt(line string, expect uint32) (string, uint32, bool) {
	mu.Lock()
	defer mu.Unlock()
	if expect != 0 && ((conn == nil && localExchange == nil) || generation != expect) {
		return "err stale_handle", 0, false
	}
	if !ensure() {
		return "", 0, false
	}
	timeout := 1500 * time.Millisecond
	if strings.HasPrefix(line, "pkg.list ") {
		timeout = 15 * time.Second
	}
	if strings.HasPrefix(line, "vdisplay.") {
		timeout = 4 * time.Second
	}
	if strings.HasPrefix(line, "vdisplay.launch ") {
		timeout = 10 * time.Second
	}
	reply, uncertain, err := exchange(line, timeout)
	if err != nil {
		if errors.Is(err, errLocalBusy) {
			return "err bridge_busy: request not sent", 0, false
		}
		if uncertain {
			return UnknownReply, 0, false
		}
		return "", 0, false
	}
	s := string(reply)
	return s, generation, s == "ok" || strings.HasPrefix(s, "ok ")
}

func exchange(line string, timeout time.Duration) ([]byte, bool, error) {
	if localExchange != nil {
		if pendingLocal != nil {
			started := time.Now()
			timer := time.NewTimer(timeout)
			defer timer.Stop()
			select {
			case <-pendingLocal:
				pendingLocal = nil
			case <-timer.C:
				return nil, false, errLocalBusy
			}
			timeout -= time.Since(started)
			if timeout <= 0 {
				return nil, false, errLocalBusy
			}
		}
		execute := localExchange
		done := make(chan localResult, 1)
		go func() {
			reply, err := execute(line)
			done <- localResult{reply: reply, err: err}
		}()
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		select {
		case result := <-done:
			return result.reply, result.err != nil, result.err
		case <-timer.C:
			pendingLocal = done
			return nil, true, os.ErrDeadlineExceeded
		}
	}
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		disconnect(err)
		return nil, false, err
	}
	if len(line) > maxFrame-4 {
		return nil, false, errors.New("bridge request too large")
	}
	requestID++
	if requestID == 0 {
		requestID++
	}
	frame := requestFrame(requestID, line)
	n, err := conn.Write(frame)
	if err == nil && n != len(frame) {
		err = io.ErrShortWrite
	}
	if err != nil {
		disconnect(err)
		return nil, n > 0, err
	}
	read := readReply
	if line == "cap.grab" || strings.HasPrefix(line, "vdisplay.grab ") {
		read = socketFrameReply
	}
	reply, err := read(conn, requestID)
	if err != nil {
		disconnect(err)
		return nil, true, err
	}
	_ = conn.SetDeadline(time.Time{})
	return reply, false, nil
}

// GrabFrame returns a complete RGBA frame from the main display.
func GrabFrame() (rgba []byte, w, h int, ok bool) {
	return grabFrameAt("cap.grab", 0)
}

// GrabVirtualFrame transfers frames only from an owned secondary display.
func GrabVirtualFrame(handle int, expect uint32) ([]byte, int, int, bool) {
	if handle <= 0 || expect == 0 {
		return nil, 0, 0, false
	}
	return grabFrameAt("vdisplay.grab "+strconv.Itoa(handle), expect)
}

func grabFrameAt(command string, expect uint32) ([]byte, int, int, bool) {
	mu.Lock()
	defer mu.Unlock()
	if (expect != 0 && ((conn == nil && localExchange == nil) || generation != expect)) || !ensure() {
		return nil, 0, 0, false
	}
	b, _, err := exchange(command, time.Second)
	if err != nil && os.Getenv("AGOV_FRAME_DIAG") == "1" {
		_, _ = os.Stderr.WriteString("agov capture: " + err.Error() + "\n")
	}
	if err != nil || len(b) < 8 {
		return nil, 0, 0, false
	}
	width, height := binary.LittleEndian.Uint32(b[:4]), binary.LittleEndian.Uint32(b[4:8])
	pixels := uint64(width) * uint64(height)
	if pixels == 0 || pixels > maxFrame/4 || pixels*4 != uint64(len(b)-8) {
		return nil, 0, 0, false
	}
	return b[8:], int(width), int(height), true
}

// handshake 用 ping 验证对端确实是本 SDK 的桥（避免连到别人的/残留进程后卡死）。
func handshake(c net.Conn) bool {
	_ = c.SetDeadline(time.Now().Add(800 * time.Millisecond))
	defer c.SetDeadline(time.Time{})
	frame := requestFrame(1, "ping")
	if n, err := c.Write(frame); err != nil || n != len(frame) {
		return false
	}
	reply, err := readReply(c, 1)
	return err == nil && string(reply) == "ok"
}

func requestFrame(id uint32, command string) []byte {
	frame := make([]byte, 8+len(command))
	binary.BigEndian.PutUint32(frame[:4], uint32(4+len(command)))
	binary.BigEndian.PutUint32(frame[4:8], id)
	copy(frame[8:], command)
	return frame
}

func readReply(c io.Reader, id uint32) ([]byte, error) {
	reply, err := readFrameFrom(c)
	if err != nil {
		return nil, err
	}
	if len(reply) < 4 || binary.BigEndian.Uint32(reply[:4]) != id {
		return nil, errors.New("bridge reply request ID mismatch")
	}
	return reply[4:], nil
}

func readFrameFrom(c io.Reader) ([]byte, error) {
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

// Reset disconnects the current connection and clears retry cooldown.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	resetLocked()
}

func resetLocked() {
	if localExchange != nil {
		// Resetting a socket is meaningful only on the remote backend.
		return
	}
	disconnect(nil)
	retryAfter = time.Time{}
}

// Probe resets the bridge and reports why a fresh connection failed.
func Probe() (bool, time.Duration, error) {
	mu.Lock()
	defer mu.Unlock()
	start := time.Now()
	resetLocked()
	if ensure() {
		return true, time.Since(start), nil
	}
	return false, time.Since(start), lastFailure
}
