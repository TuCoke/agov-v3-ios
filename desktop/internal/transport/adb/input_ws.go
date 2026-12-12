// Package adb implements the persistent binary WebSocket touch channel (16-byte fixed packets)
// with reliable delivery (seq/ack/replay) and live H.264 encoder feedback
// (IDR keyframe request + ABR bitrate scaling) toward agov-agent.
// 本文件实现桌面端到手机 agov-agent 的持久化二进制 WebSocket 触控通道（16 字节定长帧），
// 并在其上补充"可靠输入"语义：帧序号(seq) + 手机回执(ack) + 断线重连后按序重放 + 重连复位(cancel-all)；
// 同时保留 H.264 实时反馈控制（关键帧请求 + 动态码率 ABR）。
//
// 为什么需要可靠输入：FRP 穿透（XTCP→STCP 回落、隧道重建、frps 重启）期间旧连接不会漂移到新通道，
// 触控 WS 必须先断开再重连。若此时仍用"发出去就不管"的 fire-and-forget 语义，
// 用户在切换窗口内的点击会静默丢失，表现为"画面正常但操作不了"。
// 因此把输入分成两类（与 scrcpy 的 droppable 语义一致）：
//   - 可丢帧：MOVE / SCROLL（高频、无状态，只保留最新坐标即可）
//   - 必达帧：DOWN / UP / TAP / KEY（有状态，进入待确认队列，重连后按原 seq 重放）
package adb

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log"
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
	// TouchAckSize 手机端回执帧长度：4 字节大端 seq（与 20 字节上行帧扩展格式对应）。
	// 上行扩展帧 = 16 字节标准触控帧 + 4 字节 seq，拼在同一个 WebSocket binary message 里。
	TouchAckSize = 4
	// maxPendingTouch 待确认的必达帧上限。超过后丢弃最旧的帧并记录日志，
	// 避免长时间断线时无限堆积内存；丢弃时手机端会通过 cancel-all 复位，不会卡死。
	maxPendingTouch = 256
)

// pendingTouch 是一个已发送但尚未被手机端 ack 的必达触控帧。
type pendingTouch struct {
	seq   uint32
	frame []byte
}

type touchWSConn struct {
	mu      sync.Mutex
	wsURL   string
	conn    *websocket.Conn
	failAt  time.Time
	backoff time.Duration
	nextSeq uint32
	pending []pendingTouch
	lastErr string
	closed  bool
	// retrying 表示后台重连协程已启动，避免每次失败都重复拉起。
	retrying bool
	// writeMu 串行化 WebSocket 写（数据帧 + 心跳 ping 并发写会破坏帧结构）。
	writeMu sync.Mutex
	// pingStop 用于停止当前连接的心跳协程。
	pingStop chan struct{}
	// writeFails 连续写失败计数：偶发一次失败不立刻重建连接，避免拖拽时抖动触发重连风暴。
	writeFails int
	// lastKeyAt / lastCancelAt 限频：重连后不要反复 cancel-all + PLI 关键帧请求，
	// 否则拖拽/弱网时会不断打断手势并造成画面 IDR 抖动（表现为"画面掉线"）。
	lastKeyAt    time.Time
	lastCancelAt time.Time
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

// closeConnLocked 关闭当前触控连接并停止心跳协程（调用者需持有 tc.mu）。
func (tc *touchWSConn) closeConnLocked() {
	if tc.pingStop != nil {
		close(tc.pingStop)
		tc.pingStop = nil
	}
	if tc.conn != nil {
		_ = tc.conn.Close()
		tc.conn = nil
	}
	tc.closed = true
}

// pingLoop 每 20 秒发一次 WS ping，防止 FRP/NAT 中间节点回收空闲的触控连接。
// 拖拽间隙经常空闲十几秒，没有心跳会导致下一次触控被迫重连，
// 表现为"拖动结束/再次按下时画面和手势一起抖一下"。
func pingLoop(conn *websocket.Conn, stop chan struct{}) {
	tk := time.NewTicker(20 * time.Second)
	defer tk.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
			// gorilla 允许 WriteControl 与其他写并发调用，无需额外加锁。
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(2*time.Second)); err != nil {
				return
			}
		}
	}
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

// AgentCancelInput asks agov-agent to release every pressed touch point and key.
// 重连/切换后必须先调用它：上一次连接可能停在 DOWN（按下未弹起），
// 不释放会导致手机端触点卡死、后续点击全部无效。
func (s *Service) AgentCancelInput(ctx context.Context, serial string) error {
	_, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/input/cancel", nil, 800*time.Millisecond)
	return err
}

// SendBinaryTouch writes a 16-byte binary touch frame over a persistent WebSocket to agov-agent.
// 必达帧（DOWN/UP/TAP/KEY）会带 seq 进入待确认队列；MOVE/SCROLL 作为可丢帧直接发送。
// 连接失败/断开时保留待确认帧，下一次发送会自动重连并按原 seq 重放；
// 若手机端为旧版无 /v1/input/ws 接口，则退回 HTTP /v1/input 兼容路径。
// SendBinaryTouch 通过持久化 WebSocket 发送触控帧，并保证必达帧在断线重连后被重放。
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

	// 端点变化（FRP 隧道重建 / 回落 STCP / IPv6 变更）：旧连接不可复用，必须重建。
	// 这里不丢弃 pending —— 断线前未确认的必达帧要在新连接上按序重放。
	if tc.conn != nil && tc.wsURL != wsURL {
		tc.closeConnLocked()
	}

	// 先分配 seq 并构造扩展帧：即使当前拨号失败，必达帧也能进入待重放队列，
	// 由后台重连协程在通道恢复后补发，保证"切换窗口内的点击"不丢。
	tc.nextSeq++
	seq := tc.nextSeq
	frame := make([]byte, TouchPacketSize+4)
	copy(frame, pkt[:TouchPacketSize])
	binary.BigEndian.PutUint32(frame[TouchPacketSize:], seq)
	reliable := isReliableTouch(pkt[0])

	// 未连接：退避期内不反复拨号，先入队并交给后台重连协程；否则立即拨号。
	if tc.conn == nil {
		inBackoff := !tc.failAt.IsZero() && time.Since(tc.failAt) < tc.backoff
		if inBackoff {
			if reliable {
				tc.enqueuePendingLocked(seq, frame)
			}
			tc.mu.Unlock()
			s.scheduleTouchRetry(serial, tc)
			return errors.New("touch channel reconnecting")
		}
		if err := s.dialTouchWSLocked(ctx, serial, tc, wsURL); err != nil {
			if reliable {
				tc.enqueuePendingLocked(seq, frame)
			}
			tc.mu.Unlock()
			s.scheduleTouchRetry(serial, tc)
			return err
		}
	}

	// 写超时放宽到 3 秒：弱网/FRP 抖动时偶发一次写阻塞不应立刻判定连接失效，
	// 否则拖拽过程中会频繁断开重连（用户感知就是"滑着滑着画面掉线"）。
	tc.writeMu.Lock()
	_ = tc.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	werr := tc.conn.WriteMessage(websocket.BinaryMessage, frame)
	tc.writeMu.Unlock()
	if werr != nil {
		tc.lastErr = werr.Error()
		tc.writeFails++
		tc.closeConnLocked()
		tc.failAt = time.Now()
		tc.bumpBackoff()
		// 写失败的帧没有发出去，必须进入待重放队列（仅必达帧）。
		if reliable {
			tc.enqueuePendingLocked(seq, frame)
		}
		tc.mu.Unlock()
		s.scheduleTouchRetry(serial, tc)
		return werr
	}
	tc.writeFails = 0

	// 必达帧进入待确认队列；MOVE/SCROLL 等可丢帧不占内存，靠手机端最新坐标合并。
	if reliable {
		tc.enqueuePendingLocked(seq, frame)
	}
	tc.mu.Unlock()
	return nil
}

// scheduleTouchRetry 在触控 WS 断开后启动一个后台重连协程（最多 ~12 秒，每 300ms 一次）：
// 通道恢复后自动重建 WS 并按原 seq 重放未确认的必达帧，无需用户再次点击触发。
func (s *Service) scheduleTouchRetry(serial string, tc *touchWSConn) {
	tc.mu.Lock()
	if tc.retrying || tc.conn != nil {
		tc.mu.Unlock()
		return
	}
	tc.retrying = true
	tc.mu.Unlock()
	go func() {
		defer func() {
			tc.mu.Lock()
			tc.retrying = false
			tc.mu.Unlock()
		}()
		for attempt := 0; attempt < 40; attempt++ {
			time.Sleep(300 * time.Millisecond)
			base := s.agentBase(serial)
			if base == "" {
				continue
			}
			wsURL := strings.Replace(base, "https://", "wss://", 1)
			wsURL = strings.Replace(wsURL, "http://", "ws://", 1) + "/v1/input/ws"
			tc.mu.Lock()
			if tc.conn != nil {
				tc.mu.Unlock()
				return
			}
			dctx, dcancel := context.WithTimeout(context.Background(), 2*time.Second)
			err := s.dialTouchWSLocked(dctx, serial, tc, wsURL)
			dcancel()
			tc.mu.Unlock()
			if err == nil {
				return
			}
		}
	}()
}

// dialTouchWSLocked 建立触控 WS，成功后先做"重连复位"再重放未确认帧。
// 调用者需持有 tc.mu。
func (s *Service) dialTouchWSLocked(ctx context.Context, serial string, tc *touchWSConn, wsURL string) error {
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
		tc.lastErr = err.Error()
		log.Printf("[input-ws] %s dial %s failed: %v", serial, wsURL, err)
		tc.failAt = time.Now()
		tc.bumpBackoff()
		return err
	}
	tc.conn = c
	tc.wsURL = wsURL
	tc.closed = false
	tc.failAt = time.Time{}
	tc.backoff = 0
	tc.writeFails = 0

	// 后台读取手机端 ack（4 字节 seq），确认后从待确认队列里移除。
	go tc.readAcks(c)
	// 心跳保活：防止空闲期（拖拽间隙）被 FRP/NAT 回收连接。
	tc.pingStop = make(chan struct{})
	go pingLoop(c, tc.pingStop)

	// 重连复位：释放上一次连接可能残留的按下状态，再请求关键帧，
	// 最后按原 seq 顺序重放未确认的必达帧，保证"按下-抬起"不丢也不乱序。
	// 注意：cancel-all / PLI 都限频到 2 秒一次——重连风暴时反复 cancel+IDR
	// 会打断正在进行的滑动手势，并让画面不断等关键帧（表现为"画面掉线/卡住"）。
	now := time.Now()
	if now.Sub(tc.lastCancelAt) >= 2*time.Second {
		tc.lastCancelAt = now
		cancelCtx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
		_ = s.AgentCancelInput(cancelCtx, serial)
		cancel()
	}
	if now.Sub(tc.lastKeyAt) >= 2*time.Second {
		tc.lastKeyAt = now
		keyCtx, keyCancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
		_ = s.AgentRequestKeyframe(keyCtx, serial, 0)
		keyCancel()
	}

	for _, item := range append([]pendingTouch(nil), tc.pending...) {
		tc.writeMu.Lock()
		_ = c.SetWriteDeadline(time.Now().Add(3 * time.Second))
		werr := c.WriteMessage(websocket.BinaryMessage, item.frame)
		tc.writeMu.Unlock()
		if werr != nil {
			tc.lastErr = werr.Error()
			tc.closeConnLocked()
			tc.failAt = time.Now()
			tc.bumpBackoff()
			return werr
		}
	}
	return nil
}

// readAcks 持续读取手机端回执帧：4 字节大端 seq，表示该 seq 及之前的必达帧已执行。
// 连接断开后自动退出，等下一次发送时由 dialTouchWSLocked 重建。
func (tc *touchWSConn) readAcks(conn *websocket.Conn) {
	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			// 读循环退出说明连接已断：主动清空 conn，让下一次发送立即重连，
			// 而不是等到写失败才发现（能减少拖拽过程中的空窗）。
			tc.mu.Lock()
			if tc.conn == conn {
				tc.closeConnLocked()
			}
			tc.mu.Unlock()
			return
		}
		if msgType != websocket.BinaryMessage || len(data) != TouchAckSize {
			continue
		}
		ack := binary.BigEndian.Uint32(data)
		tc.mu.Lock()
		drop := 0
		for drop < len(tc.pending) && tc.pending[drop].seq <= ack {
			drop++
		}
		if drop > 0 {
			tc.pending = append(tc.pending[:0], tc.pending[drop:]...)
		}
		tc.mu.Unlock()
	}
}

// enqueuePendingLocked 把必达帧放入待确认队列，超过上限时丢弃最旧帧并记录日志。
func (tc *touchWSConn) enqueuePendingLocked(seq uint32, frame []byte) {
	tc.pending = append(tc.pending, pendingTouch{seq: seq, frame: frame})
	if len(tc.pending) > maxPendingTouch {
		over := len(tc.pending) - maxPendingTouch
		tc.pending = append(tc.pending[:0], tc.pending[over:]...)
		log.Printf("[input-ws] pending overflow, dropped %d oldest reliable frames", over)
	}
}

// bumpBackoff 指数退避：2s 起翻倍，上限 10s。
func (tc *touchWSConn) bumpBackoff() {
	if tc.backoff >= 10*time.Second {
		return
	}
	if tc.backoff == 0 {
		tc.backoff = 2 * time.Second
		return
	}
	tc.backoff *= 2
}

// isReliableTouch 判断触控帧是否属于"必达"语义。
// MOVE/SCROLL 是高频无状态事件，丢一帧不影响最终状态；其余必须有确认。
func isReliableTouch(action byte) bool {
	switch action {
	case TouchActionDown, TouchActionUp, TouchActionTap, TouchActionKey:
		return true
	default:
		return false
	}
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
