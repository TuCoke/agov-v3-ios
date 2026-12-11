// Package adb implements the persistent binary WebSocket touch channel (16-byte fixed packets)
// and live H.264 encoder feedback (IDR keyframe request + ABR bitrate scaling) toward agov-agent.
// 本文件实现桌面端到手机 agov-agent 的持久化二进制 WebSocket 触控通道（16 字节定长帧）与 H.264 实时反馈控制（关键帧请求 + 动态码率 ABR）。
package adb

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"autogov.dev/agov-cloud/shared/protocol"
	"github.com/gorilla/websocket"
)

// Fixed 16-byte binary touch packet opcodes (shared with agent-android & frontend).
// 定长 16 字节二进制触控帧动作码（与手机端及前端保持严格一致）。
const (
	TouchActionDown   byte = 1
	TouchActionMove   byte = 2
	TouchActionUp     byte = 3
	TouchActionTap    byte = 4
	TouchActionKey    byte = 5
	TouchActionScroll byte = 6
	TouchPacketSize        = 16
)

type touchWSConn struct {
	mu      sync.Mutex
	wsURL   string
	conn    *websocket.Conn
	failAt  time.Time
	backoff time.Duration
}

var (
	touchPoolMu sync.Mutex
	touchPool   = make(map[string]*touchWSConn)
)

func getTouchConn(serial string) *touchWSConn {
	touchPoolMu.Lock()
	defer touchPoolMu.Unlock()
	tc := touchPool[serial]
	if tc == nil {
		tc = &touchWSConn{}
		touchPool[serial] = tc
	}
	return tc
}

// AgentRequestKeyframe asks agov-agent to immediately emit an IDR keyframe for jitter recovery.
// AgentRequestKeyframe 向手机端 agov-agent 发送 PLI 关键帧请求，用于解码积压后的百毫秒级秒恢复。
func (s *Service) AgentRequestKeyframe(ctx context.Context, serial string, displayID int) error {
	body, _ := json.Marshal(map[string]any{
		"action":    "idr",
		"displayId": displayID,
	})
	_, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/h264/control", body, 2*time.Second)
	return err
}

// AgentSetH264Bitrate adjusts the phone's MediaCodec H.264 target bitrate dynamically (ABR).
// AgentSetH264Bitrate 动态调节手机端 H.264 编码器目标码率（ABR 弱网自适应）。
func (s *Service) AgentSetH264Bitrate(ctx context.Context, serial string, displayID, size, bitrate, fps int) error {
	body, _ := json.Marshal(map[string]any{
		"action":    "bitrate",
		"displayId": displayID,
		"size":      size,
		"bitrate":   bitrate,
		"fps":       fps,
	})
	_, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/h264/control", body, 2*time.Second)
	return err
}

// SendBinaryTouch writes a 16-byte binary touch frame over a persistent WebSocket to agov-agent.
// Falls back seamlessly to HTTP /v1/input if the phone runs an older agent without /v1/input/ws.
// SendBinaryTouch 通过持久化 WebSocket 向手机发送 16 字节触控帧；若手机端为旧版无 WS 接口，则自动无感回落 HTTP /v1/input。
func (s *Service) SendBinaryTouch(ctx context.Context, serial string, devW, devH int, pkt []byte) error {
	if len(pkt) < TouchPacketSize {
		return errors.New("touch packet too short")
	}
	base := s.agentBase(serial)
	if base == "" {
		return s.fallbackTouchViaHTTP(ctx, serial, devW, devH, pkt)
	}

	wsURL := strings.Replace(base, "https://", "wss://", 1)
	wsURL = strings.Replace(wsURL, "http://", "ws://", 1) + "/v1/input/ws"

	tc := getTouchConn(serial)
	tc.mu.Lock()
	// If the endpoint changed (e.g. LAN -> FRP or IPv6), drop stale connection.
	// 若设备端点发生变化（如局域网切换至 FRP/IPv6），立即重建持久触控连接。
	if tc.conn != nil && tc.wsURL != wsURL {
		_ = tc.conn.Close()
		tc.conn = nil
	}
	// Back off briefly if the remote agent doesn't support /v1/input/ws yet.
	if tc.conn == nil && !tc.failAt.IsZero() && time.Since(tc.failAt) < tc.backoff {
		tc.mu.Unlock()
		return s.fallbackTouchViaHTTP(ctx, serial, devW, devH, pkt)
	}
	if tc.conn == nil {
		dialer := websocket.Dialer{
			HandshakeTimeout: 2 * time.Second,
			NetDialContext: func(dctx context.Context, network, addr string) (net.Conn, error) {
				c, err := (&net.Dialer{Timeout: 2 * time.Second, KeepAlive: 15 * time.Second}).DialContext(dctx, network, addr)
				if err == nil {
					if tcpC, ok := c.(*net.TCPConn); ok {
						_ = tcpC.SetNoDelay(true)
					}
				}
				return c, err
			},
		}
		c, _, err := dialer.DialContext(ctx, wsURL, nil)
		if err != nil {
			tc.failAt = time.Now()
			if tc.backoff < 10*time.Second {
				if tc.backoff == 0 {
					tc.backoff = 2 * time.Second
				} else {
					tc.backoff *= 2
				}
			}
			tc.mu.Unlock()
			return s.fallbackTouchViaHTTP(ctx, serial, devW, devH, pkt)
		}
		tc.conn = c
		tc.wsURL = wsURL
		tc.failAt = time.Time{}
		tc.backoff = 0
	}

	_ = tc.conn.SetWriteDeadline(time.Now().Add(1500 * time.Millisecond))
	err := tc.conn.WriteMessage(websocket.BinaryMessage, pkt)
	if err != nil {
		_ = tc.conn.Close()
		tc.conn = nil
		tc.mu.Unlock()
		return s.fallbackTouchViaHTTP(ctx, serial, devW, devH, pkt)
	}
	tc.mu.Unlock()
	return nil
}

// fallbackTouchViaHTTP translates high-level binary packets (TAP/KEY/SCROLL) into legacy HTTP /v1/input.
// fallbackTouchViaHTTP 将二进制触控包兼容转换为旧版 HTTP /v1/input（仅在旧版手机尚未升级时兜底）。
func (s *Service) fallbackTouchViaHTTP(ctx context.Context, serial string, devW, devH int, pkt []byte) error {
	action := pkt[0]
	displayID := int(binary.BigEndian.Uint16(pkt[2:4]))
	xNorm := float64(binary.BigEndian.Uint16(pkt[4:6])) / 65535.0
	yNorm := float64(binary.BigEndian.Uint16(pkt[6:8])) / 65535.0
	param1 := binary.BigEndian.Uint32(pkt[8:12])

	switch action {
	case TouchActionTap:
		return s.SendInput(ctx, serial, devW, devH, protocol.NormalizedInput{
			Action: "tap", DisplayID: displayID, X: xNorm, Y: yNorm,
		})
	case TouchActionKey:
		return s.SendInput(ctx, serial, devW, devH, protocol.NormalizedInput{
			Action: "key", DisplayID: displayID, Key: keyCodeToName(int(param1)),
		})
	case TouchActionScroll:
		deltaY := int32(param1)
		y1, y2 := 0.72, 0.32
		if deltaY < 0 {
			y1, y2 = 0.32, 0.72
		}
		return s.SendInput(ctx, serial, devW, devH, protocol.NormalizedInput{
			Action: "swipe", DisplayID: displayID, X: 0.5, Y: y1, X2: 0.5, Y2: y2, Duration: 180,
		})
	default:
		// Ignore intermediate DOWN/MOVE/UP on legacy HTTP-only agents to prevent lag storms.
		return nil
	}
}

func keyCodeToName(code int) string {
	switch code {
	case 3:
		return "home"
	case 4:
		return "back"
	case 24:
		return "vol_up"
	case 25:
		return "vol_down"
	case 26:
		return "power"
	case 66:
		return "enter"
	case 67:
		return "del"
	case 187:
		return "recent"
	default:
		return ""
	}
}

// EncodeBinaryTouchPacket builds a 16-byte Big-Endian binary touch packet.
// EncodeBinaryTouchPacket 构造标准 16 字节大端序二进制触控帧。
func EncodeBinaryTouchPacket(action, finger byte, displayID int, xNorm, yNorm float64, param1, tsMs uint32) []byte {
	clampU16 := func(v float64) uint16 {
		if v <= 0 {
			return 0
		}
		if v >= 1 {
			return 65535
		}
		return uint16(math.Round(v * 65535.0))
	}
	buf := make([]byte, TouchPacketSize)
	buf[0] = action
	buf[1] = finger
	binary.BigEndian.PutUint16(buf[2:4], uint16(displayID))
	binary.BigEndian.PutUint16(buf[4:6], clampU16(xNorm))
	binary.BigEndian.PutUint16(buf[6:8], clampU16(yNorm))
	binary.BigEndian.PutUint32(buf[8:12], param1)
	binary.BigEndian.PutUint32(buf[12:16], tsMs)
	return buf
}
