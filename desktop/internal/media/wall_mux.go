// Package media implements the single-WebSocket multiplexed wall stream,
// static-frame CRC32 deduplication, sync.Pool frame buffers, and LRU thumbnail cache.
// 本文件实现屏幕墙单条多路复用 WebSocket（Mux WS）、静止帧 CRC32 去重、sync.Pool 帧缓冲池与 LRU 缩略图秒显缓存。
package media

import (
	"container/list"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// EndpointEnsurer is a consumer-side duck-typed interface invoked before streaming a device
// (e.g. to lazily acquire an on-demand FRP visitor tunnel for remote phones).
// EndpointEnsurer 是消费端鸭子类型接口：在开始拉取设备视频流前触发（例如为异地手机按需拉起 FRP 懒加载隧道）。
type EndpointEnsurer interface {
	EnsureDeviceEndpoint(deviceID string) error
}

// EndpointToucher is an optional duck-typed interface to keep an active tunnel alive while streaming.
// EndpointToucher 是可选的鸭子类型保活接口：视频流活跃期间定时刷新隧道热度，防止正在观看的大屏被空闲回收。
type EndpointToucher interface {
	TouchDeviceEndpoint(deviceID string)
}

// muxFramePool reuses byte slices for multiplexed wall frames ([4B slotID][12B hdr][payload]) to minimize GC pressure.
// muxFramePool 复用多路复用视频帧缓冲（4B 槽位号 + 12B 帧头 + 图像数据），大幅降低高并发场景下的 GC 压力。
var muxFramePool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 32*1024)
		return &b
	},
}

// frameLRUCache keeps the last wall frame per "deviceID:displayID" so newly scrolled-in cards render in 0ms without black flicker.
// frameLRUCache 按 "deviceID:displayID" 缓存每台设备的最后一帧墙面缩略图，滚动划入视口时 0ms 秒显，消除黑屏闪烁。
type frameLRUCache struct {
	mu      sync.Mutex
	maxSize int
	items   map[string]*list.Element
	order   *list.List
}

type lruFrameEntry struct {
	key   string
	frame []byte
}

func newFrameLRUCache(maxSize int) *frameLRUCache {
	if maxSize <= 0 {
		maxSize = 4096
	}
	return &frameLRUCache{
		maxSize: maxSize,
		items:   make(map[string]*list.Element, 256),
		order:   list.New(),
	}
}

func (c *frameLRUCache) Put(key string, frame []byte) {
	if c == nil || len(frame) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		el.Value.(*lruFrameEntry).frame = frame
		c.order.MoveToFront(el)
		return
	}
	el := c.order.PushFront(&lruFrameEntry{key: key, frame: frame})
	c.items[key] = el
	if c.order.Len() > c.maxSize {
		tail := c.order.Back()
		if tail != nil {
			c.order.Remove(tail)
			delete(c.items, tail.Value.(*lruFrameEntry).key)
		}
	}
}

func (c *frameLRUCache) Get(key string) []byte {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.order.MoveToFront(el)
		return el.Value.(*lruFrameEntry).frame
	}
	return nil
}

func (c *frameLRUCache) Len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}

// broadcastWallFrame deduplicates static JPEG frames via CRC32 (keeping a 5s heartbeat) and caches the latest frame in LRU.
// broadcastWallFrame 对屏幕墙 JPEG 帧做 CRC32 静止帧去重（画面不变时跳过发送，每 5 秒保留一次心跳帧），并写入 LRU 缩略图缓存。
func (h *StreamHub) broadcastWallFrame(ds *deviceStream, jpg []byte) bool {
	if len(jpg) == 0 {
		return false
	}
	sum := crc32.ChecksumIEEE(jpg)
	now := time.Now()

	ds.mu.Lock()
	same := ds.hasCRC && ds.lastCRC == sum && now.Sub(ds.lastFrameAt) < 5*time.Second
	if !same {
		ds.hasCRC = true
		ds.lastCRC = sum
		ds.lastFrameAt = now
	}
	ds.mu.Unlock()

	if same {
		h.dedupSkipped.Add(1)
		return false
	}

	flags := FrameFlagJPEG
	// Auto-detect WebP RIFF header so wall frames carry the exact image codec flag.
	// 自动识别 WebP RIFF 魔数并打上 FrameFlagWebP 标记，前后端无缝兼容 JPEG 与 WebP。
	if len(jpg) >= 12 && string(jpg[0:4]) == "RIFF" && string(jpg[8:12]) == "WEBP" {
		flags |= FrameFlagWebP
	}
	frame := packVideoFrame(flags, ds.width, ds.height, now.UnixMicro(), jpg)
	h.wallBytes.Add(int64(len(jpg)))
	if h.thumbCache != nil {
		h.thumbCache.Put(fmt.Sprintf("%s:%d", ds.deviceID, ds.displayID), frame)
	}
	ds.broadcast(frame, flags)
	return true
}

// parseWallKey splits "deviceID:displayID" (default displayID=0).
// parseWallKey 解析 "deviceID:displayID" 订阅键（缺省 displayID 为 0）。
func parseWallKey(raw string) (string, int) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0
	}
	idx := strings.LastIndex(raw, ":")
	if idx <= 0 {
		return raw, 0
	}
	if d, err := strconv.Atoi(raw[idx+1:]); err == nil && d >= 0 {
		return raw[:idx], d
	}
	return raw, 0
}

type muxSubEntry struct {
	key    string
	slotID uint32
	ds     *deviceStream
	sub    *videoSub
}

// ServeWallMuxWS serves all visible screen-wall cards over a single multiplexed WebSocket connection.
// Client sends JSON: {"subscribe": ["dev1:0", "dev2:0", ...]}
// Server sends JSON slot map: {"type": "slots", "map": {"dev1:0": 1, ...}}
// Server sends binary frames: [0..3] slotID (uint32 BE) + [4..15] 12B video header + payload.
// ServeWallMuxWS 通过单条多路复用 WebSocket 推送当前可视区所有屏幕墙画面，彻底消除百台/千台滚动时的 WebSocket 连接风暴。
func (h *StreamHub) ServeWallMuxWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// 观测日志：记录屏幕墙 WS 退出原因，便于区分"窗口隐藏暂停/浏览器断开/后端写失败"。
	var exitMu sync.Mutex
	exitReason := "client-closed"
	setExit := func(reason string) {
		exitMu.Lock()
		exitReason = reason
		exitMu.Unlock()
	}
	defer func() {
		exitMu.Lock()
		reason := exitReason
		exitMu.Unlock()
		log.Printf("[wall] ws exit reason=%s", reason)
	}()

	done := make(chan struct{})
	var closeOnce sync.Once
	stop := func() { closeOnce.Do(func() { close(done) }) }
	defer stop()

	// Latest-frame-wins coalescing queue per slot so slow clients never build up lag.
	// 按槽位聚合最新帧（后帧覆盖前帧），保证任何慢客户端都不会产生帧堆积延迟。
	var pendingMu sync.Mutex
	pendingFrames := make(map[uint32][]byte)
	pendingCtrl := make([][]byte, 0, 4)
	notifyCh := make(chan struct{}, 1)
	signalWrite := func() {
		select {
		case notifyCh <- struct{}{}:
		default:
		}
	}

	enqueueFrame := func(slotID uint32, frame []byte) {
		pendingMu.Lock()
		pendingFrames[slotID] = frame
		pendingMu.Unlock()
		signalWrite()
	}

	enqueueCtrl := func(msg any) {
		b, err := json.Marshal(msg)
		if err != nil {
			return
		}
		pendingMu.Lock()
		pendingCtrl = append(pendingCtrl, b)
		pendingMu.Unlock()
		signalWrite()
	}

	// Single writer goroutine owns all conn.WriteMessage calls.
	// 单写协程独占 WebSocket 写入，无需锁竞争，并利用 sync.Pool 复用二进制帧切片。
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-done:
				return
			case <-notifyCh:
				for {
					pendingMu.Lock()
					ctrls := pendingCtrl
					pendingCtrl = nil
					frames := pendingFrames
					pendingFrames = make(map[uint32][]byte, len(frames))
					pendingMu.Unlock()

					if len(ctrls) == 0 && len(frames) == 0 {
						break
					}
					for _, cmsg := range ctrls {
						_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
						if err := conn.WriteMessage(websocket.TextMessage, cmsg); err != nil {
							setExit("write-error: " + err.Error())
							stop()
							return
						}
					}
					for slotID, frame := range frames {
						bufPtr := muxFramePool.Get().(*[]byte)
						buf := *bufPtr
						need := 4 + len(frame)
						if cap(buf) < need {
							buf = make([]byte, need)
						} else {
							buf = buf[:need]
						}
						binary.BigEndian.PutUint32(buf[0:4], slotID)
						copy(buf[4:], frame)

						_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
						werr := conn.WriteMessage(websocket.BinaryMessage, buf)
						*bufPtr = buf[:0]
						muxFramePool.Put(bufPtr)
						if werr != nil {
							setExit("write-error: " + werr.Error())
							stop()
							return
						}
					}
				}
			}
		}
	}()

	var subMu sync.Mutex
	active := make(map[string]*muxSubEntry)
	slotByKey := make(map[string]uint32)
	var nextSlot uint32

	cleanupAll := func() {
		subMu.Lock()
		for k, entry := range active {
			close(entry.sub.done)
			h.unsubscribe(entry.ds, entry.sub)
			delete(active, k)
		}
		subMu.Unlock()
	}
	defer func() {
		cleanupAll()
		stop()
		<-writerDone
	}()

	// 订阅签名去重：客户端高频 acquire/release 时会产生大量重复或来回抖动的订阅消息，
	// 若与上次处理的 want/pause 完全一致则直接跳过，避免反复建流/拆流（曾出现上千次/分钟的 open/close 风暴）。
	lastSubSig := "\x00"

	// Reader loop processes {"subscribe": [...]} diff updates from the frontend.
	// 读协程接收前端下发的可视区订阅列表并执行增量增删订阅。
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			setExit("read-error: " + err.Error())
			return
		}
		var req struct {
			Subscribe []string `json:"subscribe"`
			// Pause lists "deviceID:displayID" keys currently reused from an active H.264 big-screen stream
			// so the server stops redundant phone screenshot capture (0 extra phone CPU).
			// Pause 列出当前正由大屏 H.264 帧流本地复用缩略图的设备键，服务端自动暂停重复抓屏，手机端 0 额外 CPU 开销。
			Pause []string `json:"pause"`
		}
		if err := json.Unmarshal(data, &req); err != nil {
			continue
		}

		paused := make(map[string]struct{}, len(req.Pause))
		for _, raw := range req.Pause {
			devID, dispID := parseWallKey(raw)
			if devID != "" {
				paused[fmt.Sprintf("%s:%d", devID, dispID)] = struct{}{}
			}
		}

		want := make(map[string]struct{}, len(req.Subscribe))
		for _, raw := range req.Subscribe {
			devID, dispID := parseWallKey(raw)
			if devID == "" {
				continue
			}
			k := fmt.Sprintf("%s:%d", devID, dispID)
			if _, isPaused := paused[k]; isPaused {
				continue
			}
			want[k] = struct{}{}
		}

		// 计算本次订阅签名（want + pause 排序后拼接），与上次相同则跳过。
		sigKeys := make([]string, 0, len(want))
		for k := range want {
			sigKeys = append(sigKeys, k)
		}
		sort.Strings(sigKeys)
		sigPause := make([]string, 0, len(paused))
		for k := range paused {
			sigPause = append(sigPause, k)
		}
		sort.Strings(sigPause)
		sig := strings.Join(sigKeys, ",") + "|" + strings.Join(sigPause, ",")
		if sig == lastSubSig {
			continue
		}
		lastSubSig = sig

		subMu.Lock()
		// 1. Unsubscribe cards that scrolled out of viewport / 取消已划出视口的设备订阅
		for k, entry := range active {
			if _, keep := want[k]; !keep {
				close(entry.sub.done)
				h.unsubscribe(entry.ds, entry.sub)
				delete(active, k)
			}
		}

		// 2. Subscribe newly visible cards / 订阅新进入视口的设备
		newSlots := make(map[string]uint32)
		for k := range want {
			if _, exists := active[k]; exists {
				continue
			}
			slotID, ok := slotByKey[k]
			if !ok {
				nextSlot++
				slotID = nextSlot
				slotByKey[k] = slotID
			}
			newSlots[k] = slotID

			devID, dispID := parseWallKey(k)
			ds := h.acquire(devID, dispID, "wall")
			sub := &videoSub{
				ch:   make(chan []byte, 2),
				done: make(chan struct{}),
			}
			entry := &muxSubEntry{key: k, slotID: slotID, ds: ds, sub: sub}
			active[k] = entry

			// Push LRU cached thumbnail immediately (0ms) so cards don't flash black on scroll.
			// 立即推送 LRU 缓存的最后一帧缩略图（0ms），翻页滚动不闪黑屏。
			if cached := h.thumbCache.Get(k); len(cached) > 0 {
				enqueueFrame(slotID, cached)
			}

			h.subscribe(ds, sub)
			go func(e *muxSubEntry) {
				for {
					select {
					case <-done:
						return
					case <-e.sub.done:
						return
					case frame, ok := <-e.sub.ch:
						if !ok {
							return
						}
						enqueueFrame(e.slotID, frame)
					}
				}
			}(entry)
		}
		subMu.Unlock()

		if len(newSlots) > 0 {
			enqueueCtrl(map[string]any{
				"type": "slots",
				"map":  newSlots,
			})
		}
	}
}
