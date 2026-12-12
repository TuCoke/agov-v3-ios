// Package main implements a zero-dependency RFC 6455 binary WebSocket touch channel
// for scrcpy-level (<20ms) pointer streaming (DOWN/MOVE/UP/TAP/KEY/SCROLL).
// 本文件实现零外部依赖的 RFC 6455 二进制 WebSocket 触控通道，以 16 字节定长帧实现 scrcpy 级（<20ms）实时跟手触控。
package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"

	"gomaton.dev/sdk/motion"
)

// Fixed 16-byte binary touch packet layout (Big-Endian):
// 定长 16 字节二进制触控帧格式（大端序）：
//
//	[0]      action:   1=DOWN, 2=MOVE, 3=UP, 4=TAP, 5=KEY, 6=SCROLL
//	[1]      fingerID: 0..9
//	[2..3]   displayID (uint16)
//	[4..5]   xNorm     (uint16, 0..65535 -> 0.0..1.0)
//	[6..7]   yNorm     (uint16, 0..65535 -> 0.0..1.0)
//	[8..11]  param1    (uint32: keyCode for KEY, signed deltaY for SCROLL)
//	[12..15] clientTs  (uint32: client ms timestamp for latency tracing)
const (
	TouchActionDown   byte = 1
	TouchActionMove   byte = 2
	TouchActionUp     byte = 3
	TouchActionTap    byte = 4
	TouchActionKey    byte = 5
	TouchActionScroll byte = 6

	touchPacketSize = 16
	// touchSeqSize 扩展帧在 16 字节触控帧后追加的 4 字节 seq（大端）。
	// 桌面端只用扩展帧，旧版桌面端仍发 16 字节帧，这里两种都兼容。
	touchSeqSize = 4
	wsMagicGUID  = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
)

// activeTouch 记录按下的手指/按键，供 /v1/input/cancel 统一释放。
// 重连后桌面端会调用 cancel：若上一次连接停在 DOWN，不释放会让手机端触点卡死。
type activeTouch struct {
	x, y, display int
}

var (
	activeMu      sync.Mutex
	activeTouches = make(map[int]activeTouch) // fingerID -> 最后坐标
	activeKeys    = make(map[int]int)         // keyCode -> displayID
)

// cancelAllInputs 释放所有按下的触点和按键（重连复位用）。
// cancelAllInputs 释放所有按下的触点和按键，避免切换通道后出现"按下未弹起"的卡死状态。
func cancelAllInputs() {
	activeMu.Lock()
	touches := activeTouches
	keys := activeKeys
	activeTouches = make(map[int]activeTouch)
	activeKeys = make(map[int]int)
	activeMu.Unlock()
	for finger, t := range touches {
		motion.TouchUp(t.x, t.y, finger, t.display)
	}
	for code, display := range keys {
		motion.KeyActionUp(code, display)
	}
}

// handleInputWS upgrades HTTP to a persistent binary WebSocket for ultra-low-latency touch injection.
// handleInputWS 将 HTTP 升级为持久化二进制 WebSocket，提供超低延迟实时触控注入（替代逐次 HTTP POST）。
func handleInputWS(w http.ResponseWriter, r *http.Request) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		writeJSON(w, http.StatusUpgradeRequired, map[string]string{"error": "websocket upgrade required"})
		return
	}
	wsKey := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if wsKey == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing Sec-WebSocket-Key"})
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "hijack unsupported"})
		return
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return
	}
	defer conn.Close()

	// Disable Nagle's algorithm so every 16-byte touch packet is flushed immediately.
	// 关闭 Nagle 算法，确保每帧 16 字节触控包毫秒级即时送达。
	if tc, ok := conn.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}

	sum := sha1.Sum([]byte(wsKey + wsMagicGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	if _, err := rw.WriteString(resp); err != nil {
		return
	}
	if err := rw.Flush(); err != nil {
		return
	}

	// Coalesce bursty MOVE events per finger while executing DOWN/UP/TAP/KEY in strict order.
	// 对高频连续 MOVE 事件按手指做最新坐标合并，同时严格保序执行 DOWN/UP/TAP/KEY，彻底杜绝拖拽滞后。
	// execItem 携带桌面端分配的 seq：必达帧执行完后回 ack，桌面端据此从待重放队列移除。
	type execItem struct {
		pkt [touchPacketSize]byte
		seq uint32
	}
	var moveMu sync.Mutex
	latestMove := make(map[uint32][touchPacketSize]byte)
	execCh := make(chan execItem, 128)
	done := make(chan struct{})
	defer close(done)

	// writeMu 串行化所有 WS 写操作（ack / pong / close），避免并发写导致帧交错损坏。
	var writeMu sync.Mutex
	// ackMu 保护 lastAckSeq：同一连接内按 seq 单调去重，重放帧不会重复执行。
	var ackMu sync.Mutex
	var lastAckSeq uint32

	go func() {
		for {
			select {
			case <-done:
				return
			case item := <-execCh:
				pkt := item.pkt
				if pkt[0] == TouchActionMove {
					key := uint32(pkt[1])<<16 | uint32(binary.BigEndian.Uint16(pkt[2:4]))
					moveMu.Lock()
					if newer, ok := latestMove[key]; ok {
						pkt = newer
						delete(latestMove, key)
					}
					moveMu.Unlock()
				}
				executeBinaryTouch(pkt)
				// 必达帧回执：4 字节大端 seq。MOVE/SCROLL 等可丢帧不需要 ack。
				if item.seq > 0 {
					ackMu.Lock()
					if item.seq > lastAckSeq {
						lastAckSeq = item.seq
					}
					ackMu.Unlock()
					var ack [touchSeqSize]byte
					binary.BigEndian.PutUint32(ack[:], item.seq)
					writeMu.Lock()
					_ = writeWSBinaryFrame(conn, ack[:])
					writeMu.Unlock()
				}
			}
		}
	}()

	enqueue := func(pkt [touchPacketSize]byte, seq uint32) bool {
		if pkt[0] == TouchActionMove {
			key := uint32(pkt[1])<<16 | uint32(binary.BigEndian.Uint16(pkt[2:4]))
			moveMu.Lock()
			latestMove[key] = pkt
			moveMu.Unlock()
			select {
			case execCh <- execItem{pkt: pkt, seq: seq}:
			default:
				// Queue busy: the worker will pick up the latestMove entry automatically.
			}
			return true
		}
		select {
		case execCh <- execItem{pkt: pkt, seq: seq}:
			return true
		case <-done:
			return false
		}
	}

	for {
		opcode, payload, err := readWSFrame(rw.Reader)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("[input-ws] closed: %v", err)
			}
			return
		}
		switch opcode {
		case 0x8: // Close
			writeMu.Lock()
			_ = writeWSControlFrame(conn, 0x8, nil)
			writeMu.Unlock()
			return
		case 0x9: // Ping -> Pong
			writeMu.Lock()
			_ = writeWSControlFrame(conn, 0xA, payload)
			writeMu.Unlock()
		case 0x2: // Binary frame
			// 两种格式兼容：
			//   - 扩展帧：16 字节触控 + 4 字节 seq（桌面端新版本，单帧一条 WS 消息）
			//   - 旧帧：连续 16 字节触控帧（旧版桌面端）
			// len==20 或 20 的整数倍且不是 16 的整数倍时按扩展帧解析。
			extended := len(payload) >= touchPacketSize+touchSeqSize &&
				len(payload)%(touchPacketSize+touchSeqSize) == 0 &&
				(len(payload) == touchPacketSize+touchSeqSize || len(payload)%touchPacketSize != 0)
			if extended {
				for off := 0; off+touchPacketSize+touchSeqSize <= len(payload); off += touchPacketSize + touchSeqSize {
					var pkt [touchPacketSize]byte
					copy(pkt[:], payload[off:off+touchPacketSize])
					seq := binary.BigEndian.Uint32(payload[off+touchPacketSize : off+touchPacketSize+touchSeqSize])
					if seq > 0 {
						ackMu.Lock()
						dup := seq <= lastAckSeq
						ackMu.Unlock()
						if dup {
							continue // 重连重放的重复帧，跳过执行但桌面端已按 seq 去重
						}
					}
					if !enqueue(pkt, seq) {
						return
					}
				}
				continue
			}
			for off := 0; off+touchPacketSize <= len(payload); off += touchPacketSize {
				var pkt [touchPacketSize]byte
				copy(pkt[:], payload[off:off+touchPacketSize])
				if !enqueue(pkt, 0) {
					return
				}
			}
		}
	}
}

// executeBinaryTouch dispatches one 16-byte touch packet directly into the v4 SDK motion injector.
// executeBinaryTouch 将单帧 16 字节触控包直接注入 v4 SDK 底层触控引擎。
func executeBinaryTouch(pkt [touchPacketSize]byte) {
	action := pkt[0]
	finger := int(pkt[1])
	displayID := int(binary.BigEndian.Uint16(pkt[2:4]))
	xNorm := float64(binary.BigEndian.Uint16(pkt[4:6])) / 65535.0
	yNorm := float64(binary.BigEndian.Uint16(pkt[6:8])) / 65535.0
	param1 := binary.BigEndian.Uint32(pkt[8:12])

	dw, dh := displayBounds(displayID)
	px := int(math.Round(xNorm * float64(dw)))
	py := int(math.Round(yNorm * float64(dh)))

	switch action {
	case TouchActionDown:
		motion.TouchDown(px, py, finger, displayID)
		// 记录按下的手指，供 /v1/input/cancel 统一释放（重连复位）。
		activeMu.Lock()
		activeTouches[finger] = activeTouch{x: px, y: py, display: displayID}
		activeMu.Unlock()
	case TouchActionMove:
		motion.TouchMove(px, py, finger, displayID)
		activeMu.Lock()
		if t, ok := activeTouches[finger]; ok {
			t.x, t.y, t.display = px, py, displayID
			activeTouches[finger] = t
		}
		activeMu.Unlock()
	case TouchActionUp:
		motion.TouchUp(px, py, finger, displayID)
		activeMu.Lock()
		delete(activeTouches, finger)
		activeMu.Unlock()
	case TouchActionTap:
		motion.Click(px, py, finger, displayID)
	case TouchActionKey:
		motion.KeyAction(int(param1), displayID)
	case TouchActionScroll:
		deltaY := int32(param1)
		y1 := int(float64(dh) * 0.70)
		y2 := int(float64(dh) * 0.34)
		if deltaY < 0 {
			y1, y2 = y2, y1
		}
		motion.Swipe(dw/2, y1, dw/2, y2, 180, finger, displayID)
	}
}

// readWSFrame reads a single RFC 6455 client-to-server WebSocket frame (unmasking payload).
// readWSFrame 解析单帧客户端上行 RFC 6455 WebSocket 数据帧并完成掩码解包。
func readWSFrame(r *bufio.Reader) (byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	opcode := hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > 64*1024 {
		return 0, nil, errors.New("ws frame too large")
	}
	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(r, maskKey[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i&3]
			}
		}
	}
	return opcode, payload, nil
}

// writeWSBinaryFrame 写一个服务端→客户端的二进制 WS 帧（用于回执 ack，长度 < 126）。
// writeWSBinaryFrame 写一个不带掩码的服务端二进制 WebSocket 帧，用于向桌面端回执 seq。
func writeWSBinaryFrame(w io.Writer, payload []byte) error {
	if len(payload) > 125 {
		payload = payload[:125]
	}
	buf := make([]byte, 2+len(payload))
	buf[0] = 0x80 | 0x2 // FIN + binary
	buf[1] = byte(len(payload))
	copy(buf[2:], payload)
	_, err := w.Write(buf)
	return err
}

func writeWSControlFrame(w io.Writer, opcode byte, payload []byte) error {
	if len(payload) > 125 {
		payload = payload[:125]
	}
	buf := make([]byte, 2+len(payload))
	buf[0] = 0x80 | (opcode & 0x0F)
	buf[1] = byte(len(payload))
	copy(buf[2:], payload)
	_, err := w.Write(buf)
	return err
}
