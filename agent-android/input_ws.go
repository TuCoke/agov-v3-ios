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
	wsMagicGUID     = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
)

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
	var moveMu sync.Mutex
	latestMove := make(map[uint32][touchPacketSize]byte)
	execCh := make(chan [touchPacketSize]byte, 64)
	done := make(chan struct{})
	defer close(done)

	go func() {
		for {
			select {
			case <-done:
				return
			case pkt := <-execCh:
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
			}
		}
	}()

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
			_ = writeWSControlFrame(conn, 0x8, nil)
			return
		case 0x9: // Ping -> Pong
			_ = writeWSControlFrame(conn, 0xA, payload)
		case 0x2: // Binary frame (supports 1 or more concatenated 16-byte touch packets)
			for off := 0; off+touchPacketSize <= len(payload); off += touchPacketSize {
				var pkt [touchPacketSize]byte
				copy(pkt[:], payload[off:off+touchPacketSize])
				if pkt[0] == TouchActionMove {
					key := uint32(pkt[1])<<16 | uint32(binary.BigEndian.Uint16(pkt[2:4]))
					moveMu.Lock()
					latestMove[key] = pkt
					moveMu.Unlock()
					select {
					case execCh <- pkt:
					default:
						// Queue busy: the worker will pick up the latestMove entry automatically.
					}
				} else {
					select {
					case execCh <- pkt:
					case <-done:
						return
					}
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
	case TouchActionMove:
		motion.TouchMove(px, py, finger, displayID)
	case TouchActionUp:
		motion.TouchUp(px, py, finger, displayID)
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
