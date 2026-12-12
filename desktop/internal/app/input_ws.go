// Package app exposes the persistent binary WebSocket touch endpoint (/ws/input/{id})
// delivering 16-byte fixed touch frames (<20ms scrcpy-level latency) with non-blocking MOVE coalescing
// and optional multi-device sync fan-out.
// 本文件实现桌面端持久化二进制 WebSocket 触控接口（/ws/input/{id}）：
// 16 字节定长帧 + 非阻塞异步发送队列 + 连续 MOVE 最新坐标合并，即使在跨网高延迟下也绝不堆积卡手。
package app

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/transport/adb"
	"github.com/gorilla/websocket"
)

var inputWSUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type queuedTouch struct {
	pkt     []byte
	targets []string
}

// handleInputWS serves GET /ws/input/{id}:
// - Binary messages: 16-byte fixed touch frames queued asynchronously with latest-MOVE coalescing.
// - Text messages:   JSON control {"targets": ["id1", "id2", ...]} to update multi-device sync fan-out.
// handleInputWS 处理 GET /ws/input/{id} 持久触控连接：
// - 二进制消息：16 字节定长触控帧，高频 MOVE 自动合并为最新坐标，DOWN/UP/TAP/KEY 严格保序；
// - 文本消息：JSON 指令 {"targets": [...]} 动态更新群控同步目标列表。
func (s *Server) handleInputWS(w http.ResponseWriter, r *http.Request) {
	primaryID := r.PathValue("id")
	if primaryID == "" {
		http.Error(w, "missing device id", http.StatusBadRequest)
		return
	}
	conn, err := inputWSUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// Warm up endpoint asynchronously so WS handshake never stalls.
	// 异步预热远端隧道，避免阻塞 WebSocket 握手。
	go func() { _ = s.EnsureDeviceEndpoint(primaryID) }()

	var targetMu sync.RWMutex
	targets := []string{primaryID}

	// Non-blocking worker with latest-MOVE coalescing so WS reader never stalls behind network RTT.
	// 独立发送协程 + 最新 MOVE 合并槽位，确保 WebSocket 读循环永不因网络 RTT 阻塞。
	done := make(chan struct{})
	defer close(done)

	var moveMu sync.Mutex
	var latestMove *queuedTouch
	sendCh := make(chan queuedTouch, 64)

	// reportInput 把单次触控结果同步到设备状态：
	// 成功 → inputReady=true（前端可继续操作）；
	// 失败 → 只有"必达帧"（DOWN/UP/TAP/KEY）失败才标记 reconnecting，
	//         MOVE/SCROLL 这类可丢帧失败只记日志，不打断拖拽、不闪"通道切换中"遮罩。
	reportInput := func(id string, pkt []byte, err error) {
		reliable := len(pkt) > 0 && pkt[0] != adb.TouchActionMove && pkt[0] != adb.TouchActionScroll
		if err == nil {
			s.Transport.SetDeviceInputState(id, true, "ready", "")
			return
		}
		if reliable {
			log.Printf("[input-ws] device %s reliable input failed: %v", id, err)
			s.Transport.SetDeviceInputState(id, false, "reconnecting", "")
			return
		}
		// 可丢帧失败：拖拽过程中的瞬时丢一帧不影响最终状态，避免触发遮罩/重连风暴
		log.Printf("[input-ws] device %s dropped touch frame: %v", id, err)
	}

	dispatch := func(item queuedTouch) {
		if len(item.targets) == 1 {
			tid := item.targets[0]
			s.TouchDeviceEndpoint(tid)
			ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
			reportInput(tid, item.pkt, s.Transport.SendBinaryTouch(ctx, tid, item.pkt))
			cancel()
			return
		}
		var wg sync.WaitGroup
		for _, tid := range item.targets {
			wg.Add(1)
			go func(id string) {
				defer wg.Done()
				s.TouchDeviceEndpoint(id)
				ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
				defer cancel()
				reportInput(id, item.pkt, s.Transport.SendBinaryTouch(ctx, id, item.pkt))
			}(tid)
		}
		wg.Wait()
	}

	go func() {
		for {
			select {
			case <-done:
				return
			case item := <-sendCh:
				if len(item.pkt) > 0 && item.pkt[0] == adb.TouchActionMove {
					moveMu.Lock()
					if latestMove != nil {
						item = *latestMove
						latestMove = nil
					}
					moveMu.Unlock()
				}
				dispatch(item)
			}
		}
	}()

	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if msgType == websocket.TextMessage {
			var ctrl struct {
				Targets []string `json:"targets"`
			}
			if json.Unmarshal(data, &ctrl) == nil && len(ctrl.Targets) > 0 {
				cp := append([]string(nil), ctrl.Targets...)
				targetMu.Lock()
				targets = cp
				targetMu.Unlock()
				for _, tid := range cp {
					go func(id string) { _ = s.EnsureDeviceEndpoint(id) }(tid)
				}
			}
			continue
		}
		if msgType != websocket.BinaryMessage || len(data) < adb.TouchPacketSize {
			continue
		}

		pkt := append([]byte(nil), data...)
		targetMu.RLock()
		curTargets := targets
		targetMu.RUnlock()

		item := queuedTouch{pkt: pkt, targets: curTargets}
		if pkt[0] == adb.TouchActionMove {
			moveMu.Lock()
			latestMove = &item
			moveMu.Unlock()
			select {
			case sendCh <- item:
			default:
				// Worker is busy; latestMove slot already holds the freshest coordinates.
			}
		} else {
			select {
			case sendCh <- item:
			case <-done:
				return
			}
		}
	}
}
