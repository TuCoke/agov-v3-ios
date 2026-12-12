package media

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/transport"
	"autogov.dev/agov-cloud/shared/protocol"
	"github.com/gorilla/websocket"
)

// Binary frame header (12 bytes):
// [0]    Flags: bit0=Keyframe, bit1=Config(SPS/PPS), bit6=WebP payload, bit7=Image frame (JPEG/WebP)
// [1..2] Width (uint16 big-endian)
// [3..4] Height (uint16 big-endian)
// [5..11] TimestampUs (uint56 big-endian, 7 bytes)
const (
	FrameFlagKeyframe byte = 0x01
	FrameFlagConfig   byte = 0x02
	FrameFlagWebP     byte = 0x40
	FrameFlagJPEG     byte = 0x80
)

func packVideoFrame(flags byte, w, h int, tsUs int64, payload []byte) []byte {
	buf := make([]byte, 12+len(payload))
	buf[0] = flags
	binary.BigEndian.PutUint16(buf[1:3], uint16(w))
	binary.BigEndian.PutUint16(buf[3:5], uint16(h))
	u := uint64(tsUs)
	buf[5] = byte(u >> 48)
	buf[6] = byte(u >> 40)
	buf[7] = byte(u >> 32)
	buf[8] = byte(u >> 24)
	buf[9] = byte(u >> 16)
	buf[10] = byte(u >> 8)
	buf[11] = byte(u)
	copy(buf[12:], payload)
	return buf
}

type videoSub struct {
	ch   chan []byte
	done chan struct{}
}

type deviceStream struct {
	key       string
	deviceID  string
	displayID int
	profile   string // wall | control
	width     int
	height    int

	mu          sync.RWMutex
	subs        map[*videoSub]struct{}
	lastConfig  []byte // packed SPS+PPS frame
	lastKey     []byte // packed IDR keyframe
	lastCRC     uint32
	hasCRC      bool
	lastFrameAt time.Time
	cancel      context.CancelFunc
	// lastSourceLog 仅用于日志限频：源流错误每 5 秒最多记一条。
	lastSourceLog time.Time
}

type StreamQualityConfig struct {
	WallWidth      int `json:"wallWidth"`
	WallQuality    int `json:"wallQuality"`
	WallFPS        int `json:"wallFps"`
	ControlMaxSide int `json:"controlMaxSide"`
	ControlBitrate int `json:"controlBitrate"`
	ControlFPS     int `json:"controlFps"`
}

func DefaultQualityConfig() StreamQualityConfig {
	return StreamQualityConfig{
		WallWidth:      240,
		WallQuality:    38,
		WallFPS:        4,
		ControlMaxSide: 960,
		ControlBitrate: 1500000,
		ControlFPS:     24,
	}
}

type TrafficSnapshot struct {
	TotalBps      int64 `json:"totalBps"`
	WallBps       int64 `json:"wallBps"`
	ControlBps    int64 `json:"controlBps"`
	AudioBps      int64 `json:"audioBps"`
	ActiveWall    int   `json:"activeWall"`
	ActiveControl int   `json:"activeControl"`
	TotalBytes    int64 `json:"totalBytes"`
}

type StreamHub struct {
	mgr      *transport.Manager
	mediaSvc *Service
	upgrader websocket.Upgrader

	mu      sync.Mutex
	streams map[string]*deviceStream

	cfgMu   sync.RWMutex
	quality StreamQualityConfig

	wallBytes    atomic.Int64
	controlBytes atomic.Int64
	audioBytes   atomic.Int64
	dedupSkipped atomic.Int64

	thumbCache *frameLRUCache
	ensurerMu  sync.RWMutex
	ensurer    EndpointEnsurer

	statMu   sync.RWMutex
	lastStat TrafficSnapshot
}

func NewStreamHub(mgr *transport.Manager, mediaSvc *Service) *StreamHub {
	h := &StreamHub{
		mgr:      mgr,
		mediaSvc: mediaSvc,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		streams:    make(map[string]*deviceStream),
		quality:    DefaultQualityConfig(),
		thumbCache: newFrameLRUCache(4096),
	}
	return h
}

// SetEndpointEnsurer attaches an optional duck-typed hook invoked before streaming a device
// (used to lazily acquire FRP visitor tunnels only when a device is actually viewed).
// SetEndpointEnsurer 注册可选的鸭子类型钩子：在开始拉取视频流前按需打通远端隧道（待机 0 隧道）。
func (h *StreamHub) SetEndpointEnsurer(e EndpointEnsurer) {
	h.ensurerMu.Lock()
	h.ensurer = e
	h.ensurerMu.Unlock()
}

func (h *StreamHub) ensureEndpoint(deviceID string) {
	h.ensurerMu.RLock()
	e := h.ensurer
	h.ensurerMu.RUnlock()
	if e != nil {
		_ = e.EnsureDeviceEndpoint(deviceID)
	}
}

func (h *StreamHub) touchEndpoint(deviceID string) {
	h.ensurerMu.RLock()
	e := h.ensurer
	h.ensurerMu.RUnlock()
	if t, ok := e.(EndpointToucher); ok {
		t.TouchDeviceEndpoint(deviceID)
	}
}

// RestartDeviceStreams cancels active wall/control streams for deviceID so they immediately re-acquire
// with updated transport endpoints (e.g. switching from LAN to lazy FRP XTCP tunnel).
// RestartDeviceStreams 重启指定设备的活跃视频流，使传输模式切换（如 Wi-Fi → FRP XTCP）立即生效。
func (h *StreamHub) RestartDeviceStreams(deviceID string) {
	h.mu.Lock()
	for k, ds := range h.streams {
		if ds.deviceID == deviceID {
			ds.cancel()
			delete(h.streams, k)
			log.Printf("[stream] restart %s reason=endpoint-changed", k)
		}
	}
	h.mu.Unlock()
}

func (h *StreamHub) GetQualityConfig() StreamQualityConfig {
	h.cfgMu.RLock()
	defer h.cfgMu.RUnlock()
	return h.quality
}

// UpdateQualityConfig applies new wall/control quality settings immediately and restarts active streams cleanly.
func (h *StreamHub) UpdateQualityConfig(cfg StreamQualityConfig) {
	if cfg.WallWidth < 160 {
		cfg.WallWidth = 240
	}
	if cfg.WallQuality < 20 || cfg.WallQuality > 95 {
		cfg.WallQuality = 38
	}
	if cfg.WallFPS < 1 || cfg.WallFPS > 30 {
		cfg.WallFPS = 4
	}
	if cfg.ControlMaxSide < 480 {
		cfg.ControlMaxSide = 960
	}
	if cfg.ControlBitrate < 500000 {
		cfg.ControlBitrate = 1500000
	}
	if cfg.ControlFPS < 10 || cfg.ControlFPS > 60 {
		cfg.ControlFPS = 24
	}

	h.cfgMu.Lock()
	changed := h.quality != cfg
	h.quality = cfg
	h.cfgMu.Unlock()

	if !changed {
		return
	}
	// Restart active streams so new bitrate/resolution/fps takes effect immediately
	h.mu.Lock()
	for k, ds := range h.streams {
		ds.cancel()
		delete(h.streams, k)
	}
	h.mu.Unlock()
}

// StartTrafficLoop samples real-time bandwidth every second and invokes onTick.
func (h *StreamHub) StartTrafficLoop(ctx context.Context, onTick func(TrafficSnapshot)) {
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		var prevWall, prevCtrl, prevAudio int64
		var lastSent TrafficSnapshot
		var hasSent bool
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				curWall := h.wallBytes.Load()
				curCtrl := h.controlBytes.Load()
				curAudio := h.audioBytes.Load()
				dw := curWall - prevWall
				dc := curCtrl - prevCtrl
				da := curAudio - prevAudio
				prevWall, prevCtrl, prevAudio = curWall, curCtrl, curAudio

				h.mu.Lock()
				var aw, ac int
				for _, ds := range h.streams {
					if ds.profile == "control" {
						ac++
					} else {
						aw++
					}
				}
				h.mu.Unlock()

				snap := TrafficSnapshot{
					TotalBps:      dw + dc + da,
					WallBps:       dw,
					ControlBps:    dc,
					AudioBps:      da,
					ActiveWall:    aw,
					ActiveControl: ac,
					TotalBytes:    curWall + curCtrl + curAudio,
				}
				h.statMu.Lock()
				h.lastStat = snap
				h.statMu.Unlock()
				if onTick != nil && (!hasSent || snap != lastSent) {
					lastSent = snap
					hasSent = true
					onTick(snap)
				}
			}
		}
	}()
}

func (h *StreamHub) TrafficSnapshot() TrafficSnapshot {
	h.statMu.RLock()
	defer h.statMu.RUnlock()
	return h.lastStat
}

func (h *StreamHub) ServeVideoWS(w http.ResponseWriter, r *http.Request, deviceID string, displayID int, profile string) {
	if profile != "control" {
		profile = "wall"
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// 观测日志：记录视频 WS 退出的原因（客户端关闭/读错误/写错误/源流结束），
	// 用于区分"是浏览器先断"还是"后端源流先断"，此前完全没有记录。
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
		log.Printf("[stream] ws exit dev=%s display=%d profile=%s reason=%s", deviceID, displayID, profile, reason)
	}()

	ds := h.acquire(deviceID, displayID, profile)
	bufCap := 24
	if profile == "wall" {
		// Wall JPEG frames are independent; keeping only the latest 2 frames eliminates lag and cuts memory usage
		bufCap = 2
	}
	sub := &videoSub{
		ch:   make(chan []byte, bufCap),
		done: make(chan struct{}),
	}
	h.subscribe(ds, sub)
	defer h.unsubscribe(ds, sub)

	// Read loop handles close promptly AND processes upstream PLI keyframe requests & ABR telemetry.
	// 读协程负责感知断连，并实时处理前端上行的 PLI 关键帧请求（0x01）与 ABR 拥塞遥测（0x02）。
	qcfgInit := h.GetQualityConfig()
	abr := NewABRController(qcfgInit.ControlBitrate)
	var lastPLI time.Time
	go func() {
		defer close(sub.done)
		for {
			msgType, payload, err := conn.ReadMessage()
			if err != nil {
				setExit("read-error: " + err.Error())
				return
			}
			if profile != "control" || msgType != websocket.BinaryMessage || len(payload) == 0 {
				continue
			}
			switch payload[0] {
			case CtrlReqKeyframe:
				if time.Since(lastPLI) < 800*time.Millisecond {
					continue
				}
				lastPLI = time.Now()
				go func() {
					pctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
					defer cancel()
					_ = h.mgr.RequestH264Keyframe(pctx, deviceID, displayID)
				}()
			case CtrlABRTelemetry:
				if len(payload) < 7 {
					continue
				}
				dropped := binary.BigEndian.Uint16(payload[1:3])
				qDepth := payload[3]
				fps := payload[4]
				rttMs := binary.BigEndian.Uint16(payload[5:7])
				if newBR, apply := abr.OnTelemetry(time.Now(), dropped, qDepth, fps, rttMs); apply {
					qcfg := h.GetQualityConfig()
					go func(br int) {
						actx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
						defer cancel()
						_ = h.mgr.AdjustH264Bitrate(actx, deviceID, displayID, qcfg.ControlMaxSide, br, qcfg.ControlFPS)
					}(newBR)
				}
			}
		}
	}()

	for {
		select {
		case <-sub.done:
			setExit("stream-ended")
			return
		case frame, ok := <-sub.ch:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
			if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
				setExit("write-error: " + err.Error())
				return
			}
		}
	}
}

func (h *StreamHub) acquire(deviceID string, displayID int, profile string) *deviceStream {
	key := fmt.Sprintf("%s:%d:%s", deviceID, displayID, profile)
	h.mu.Lock()
	defer h.mu.Unlock()
	if ds, ok := h.streams[key]; ok {
		return ds
	}
	ctx, cancel := context.WithCancel(context.Background())
	ds := &deviceStream{
		key:       key,
		deviceID:  deviceID,
		displayID: displayID,
		profile:   profile,
		subs:      make(map[*videoSub]struct{}),
		cancel:    cancel,
	}
	h.streams[key] = ds
	log.Printf("[stream] open %s device=%s profile=%s", key, deviceID, profile)
	go h.runStream(ctx, ds)
	return ds
}

func (h *StreamHub) subscribe(ds *deviceStream, sub *videoSub) {
	ds.mu.Lock()
	ds.subs[sub] = struct{}{}
	cfg := ds.lastConfig
	key := ds.lastKey
	ds.mu.Unlock()

	if len(cfg) > 0 {
		select {
		case sub.ch <- cfg:
		default:
		}
	}
	if len(key) > 0 {
		select {
		case sub.ch <- key:
		default:
		}
	}
}

func (h *StreamHub) unsubscribe(ds *deviceStream, sub *videoSub) {
	ds.mu.Lock()
	delete(ds.subs, sub)
	empty := len(ds.subs) == 0
	ds.mu.Unlock()

	if empty {
		h.mu.Lock()
		ds.mu.RLock()
		stillEmpty := len(ds.subs) == 0
		ds.mu.RUnlock()
		if stillEmpty {
			ds.cancel()
			delete(h.streams, ds.key)
			log.Printf("[stream] close %s reason=no-subscribers", ds.key)
		}
		h.mu.Unlock()
	}
}

func (ds *deviceStream) broadcast(frame []byte, flags byte) {
	ds.mu.Lock()
	if flags&FrameFlagConfig != 0 {
		ds.lastConfig = frame
	}
	if flags&FrameFlagKeyframe != 0 {
		ds.lastKey = frame
	}
	for sub := range ds.subs {
		select {
		case sub.ch <- frame:
		default:
			// Backpressure: drain stale queued frames so slow clients jump directly to the latest keyframe/JPEG
			if flags&(FrameFlagConfig|FrameFlagKeyframe|FrameFlagJPEG) != 0 {
				for {
					select {
					case <-sub.ch:
					default:
						goto drained
					}
				}
			drained:
				select {
				case sub.ch <- frame:
				default:
				}
			}
		}
	}
	ds.mu.Unlock()
}

func (h *StreamHub) runStream(ctx context.Context, ds *deviceStream) {
	// Keep lazy FRP tunnel alive while this stream is actively watched (prevents idle LRU eviction).
	// 视频流运行期间每 20 秒续期一次懒加载 FRP 隧道，绝不误断正在观看的大屏或屏幕墙。
	go func() {
		tk := time.NewTicker(20 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tk.C:
				h.touchEndpoint(ds.deviceID)
			}
		}
	}()

	for {
		if ctx.Err() != nil {
			return
		}
		dev, ok := h.mgr.Get(ds.deviceID)
		if !ok || !dev.Online {
			select {
			case <-ctx.Done():
				return
			case <-time.After(1 * time.Second):
				continue
			}
		}

		// Lazily ensure on-demand tunnel (e.g. FRP visitor LRU pool) before streaming.
		// 拉流前按需确保远端隧道已就绪（如 FRP Visitor LRU 懒加载池）。
		h.ensureEndpoint(dev.ID)

		qcfg := h.GetQualityConfig()
		// 1. Screen Wall (outer grid): unified low-bandwidth frame stream with CRC32 dedup + LRU thumb cache
		if ds.profile == "wall" {
			err := h.mgr.StreamFrames(ctx, dev.ID, ds.displayID, qcfg.WallWidth, qcfg.WallQuality, qcfg.WallFPS, func(jpg []byte) {
				h.broadcastWallFrame(ds, jpg)
			})
			if ctx.Err() != nil {
				return
			}
			if err == nil {
				continue
			}
			// 观测日志：源流失败原因（限频 5 秒），用于判断是 FRP/agent 断还是采集失败。
			if time.Since(ds.lastSourceLog) > 5*time.Second {
				ds.lastSourceLog = time.Now()
				log.Printf("[stream] wall-source error key=%s err=%v", ds.key, err)
			}
			h.pumpSingleJPEG(ctx, ds)
			select {
			case <-ctx.Done():
				return
			case <-time.After(600 * time.Millisecond):
			}
			continue
		}

		// 2. Big Screen Control (profile == "control"): strictly H.264 hardware stream, NEVER fall back to JPEG.
		// 大屏操控严格保持 H.264 硬件编码流，绝不退回 JPEG。
		w, ht, _ := computeStreamProfile(dev.Width, dev.Height, ds.profile)
		ds.width, ds.height = w, ht
		herr := h.streamDriverH264(ctx, dev.ID, ds.displayID, qcfg.ControlMaxSide, w, ht, qcfg.ControlBitrate, qcfg.ControlFPS, ds)
		if herr == nil || ctx.Err() != nil {
			continue
		}
		// 观测日志：大屏 H.264 源失败原因（限频 5 秒）。
		if time.Since(ds.lastSourceLog) > 5*time.Second {
			ds.lastSourceLog = time.Now()
			log.Printf("[stream] h264-source error key=%s err=%v", ds.key, herr)
		}

		// Secondary H.264 path: unprovisioned USB-only Android physical screen via adb screenrecord (still H.264).
		// 备用 H.264 通道：未烧录 Agent 的 USB 安卓真机通过 adb screenrecord 输出原生 H.264。
		if dev.Platform == protocol.PlatformAndroid && ds.displayID == 0 && dev.Transport == protocol.TransportUSB {
			_ = h.streamAndroidH264(ctx, dev.Endpoint, w, ht, qcfg.ControlBitrate, ds)
			if ctx.Err() != nil {
				return
			}
		}

		// Retry H.264 after brief backoff (never downgrade control stream to JPEG).
		// 短暂退避后重连 H.264，绝不降级为 JPEG。
		select {
		case <-ctx.Done():
			return
		case <-time.After(400 * time.Millisecond):
		}
	}
}

func (h *StreamHub) pumpSingleJPEG(ctx context.Context, ds *deviceStream) {
	data, _, err := h.mediaSvc.GetFrame(ctx, ds.deviceID, ds.displayID, 60*time.Millisecond)
	if err != nil || len(data) == 0 {
		return
	}
	if ds.profile == "control" {
		h.controlBytes.Add(int64(len(data)))
		frame := packVideoFrame(FrameFlagJPEG, ds.width, ds.height, time.Now().UnixMicro(), data)
		ds.broadcast(frame, FrameFlagJPEG)
		return
	}
	h.broadcastWallFrame(ds, data)
}

func computeStreamProfile(devW, devH int, profile string) (int, int, int) {
	if devW <= 0 || devH <= 0 {
		devW, devH = 1080, 2400
	}
	maxSide := 540
	bitrate := 1200000
	if profile == "control" {
		maxSide = 720
		bitrate = 3000000
	}
	w, h := devW, devH
	if w > maxSide {
		h = int(float64(h) * float64(maxSide) / float64(w))
		w = maxSide
	}
	// H.264 hardware encoders require dimensions divisible by 16
	w = (w / 16) * 16
	h = (h / 16) * 16
	if w < 160 {
		w = 160
	}
	if h < 160 {
		h = 160
	}
	return w, h, bitrate
}

func (h *StreamHub) streamDriverH264(ctx context.Context, deviceID string, displayID, maxSide, w, ht, bitrate, fps int, ds *deviceStream) error {
	if maxSide <= 0 {
		maxSide = 1280
	}
	body, err := h.mgr.OpenH264Stream(ctx, deviceID, displayID, maxSide, bitrate, fps)
	if err != nil {
		return err
	}
	defer body.Close()
	return h.consumeFramedH264(body, w, ht, ds)
}

func (h *StreamHub) consumeFramedH264(body io.Reader, w, ht int, ds *deviceStream) error {

	var sps, pps []byte
	produced := 0
	handleNAL := func(nal []byte) {
		if len(nal) < 5 {
			return
		}
		startLen := 4
		if nal[0] == 0 && nal[1] == 0 && nal[2] == 1 {
			startLen = 3
		}
		nalType := nal[startLen] & 0x1F
		tsUs := time.Now().UnixMicro()
		switch nalType {
		case 7: // SPS
			sps = append([]byte(nil), nal...)
			if len(pps) > 0 {
				cfg := append(append([]byte(nil), sps...), pps...)
				ds.broadcast(packVideoFrame(FrameFlagConfig, w, ht, tsUs, cfg), FrameFlagConfig)
			}
		case 8: // PPS
			pps = append([]byte(nil), nal...)
			if len(sps) > 0 {
				cfg := append(append([]byte(nil), sps...), pps...)
				ds.broadcast(packVideoFrame(FrameFlagConfig, w, ht, tsUs, cfg), FrameFlagConfig)
			}
		case 5: // IDR Keyframe (prepend SPS+PPS for WebCodecs Annex-B stability)
			var payload []byte
			if len(sps) > 0 && len(pps) > 0 {
				payload = make([]byte, 0, len(sps)+len(pps)+len(nal))
				payload = append(payload, sps...)
				payload = append(payload, pps...)
				payload = append(payload, nal...)
			} else {
				payload = nal
			}
			produced++
			ds.broadcast(packVideoFrame(FrameFlagKeyframe, w, ht, tsUs, payload), FrameFlagKeyframe)
		case 1: // P-frame
			produced++
			ds.broadcast(packVideoFrame(0, w, ht, tsUs, nal), 0)
		}
	}

	// Read length-prefixed MediaCodec packets ([4B BE len][Annex-B NAL(s)]) with zero frame delay
	br := bufio.NewReaderSize(body, 128*1024)
	var hdr [4]byte
	for {
		if _, err := io.ReadFull(br, hdr[:]); err != nil {
			if produced == 0 {
				return err
			}
			return nil
		}
		n := binary.BigEndian.Uint32(hdr[:])
		if n == 0 || n > 16<<20 {
			return fmt.Errorf("invalid h264 packet size: %d", n)
		}
		pkt := make([]byte, n)
		if _, err := io.ReadFull(br, pkt); err != nil {
			if produced == 0 {
				return err
			}
			return nil
		}
		h.controlBytes.Add(int64(n))
		// Split all NAL units inside this packet immediately (including the final NAL)
		rem := emitCompleteNALs(pkt, handleNAL)
		if len(rem) > 4 {
			handleNAL(rem)
		}
	}
}

func (h *StreamHub) streamAndroidH264(ctx context.Context, serial string, w, ht, bitrate int, ds *deviceStream) error {
	// Android screenrecord has a 180s max per invocation; seamless auto-restart handles continuous streaming.
	args := []string{
		"-s", serial, "exec-out", "screenrecord",
		"--output-format=h264",
		fmt.Sprintf("--size=%dx%d", w, ht),
		fmt.Sprintf("--bit-rate=%d", bitrate),
		"--time-limit=175",
		"-",
	}
	cmd := execCommandHidden(ctx, h.mgr.ADB().ADBPath(), args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	var sps, pps []byte
	produced := 0
	parseErr := ParseAnnexB(stdout, func(nal []byte) {
		if len(nal) < 5 {
			return
		}
		startLen := 4
		if nal[0] == 0 && nal[1] == 0 && nal[2] == 1 {
			startLen = 3
		}
		nalType := nal[startLen] & 0x1F
		tsUs := time.Now().UnixMicro()
		switch nalType {
		case 7: // SPS
			sps = append([]byte(nil), nal...)
			if len(pps) > 0 {
				cfg := append(append([]byte(nil), sps...), pps...)
				ds.broadcast(packVideoFrame(FrameFlagConfig, w, ht, tsUs, cfg), FrameFlagConfig)
			}
		case 8: // PPS
			pps = append([]byte(nil), nal...)
			if len(sps) > 0 {
				cfg := append(append([]byte(nil), sps...), pps...)
				ds.broadcast(packVideoFrame(FrameFlagConfig, w, ht, tsUs, cfg), FrameFlagConfig)
			}
		case 5: // IDR Keyframe (prepend SPS+PPS for WebCodecs Annex-B stability)
			var payload []byte
			if len(sps) > 0 && len(pps) > 0 {
				payload = make([]byte, 0, len(sps)+len(pps)+len(nal))
				payload = append(payload, sps...)
				payload = append(payload, pps...)
				payload = append(payload, nal...)
			} else {
				payload = nal
			}
			produced++
			ds.broadcast(packVideoFrame(FrameFlagKeyframe, w, ht, tsUs, payload), FrameFlagKeyframe)
		case 1: // Non-IDR P-frame
			produced++
			ds.broadcast(packVideoFrame(0, w, ht, tsUs, nal), 0)
		}
	})
	if produced == 0 {
		if parseErr != nil {
			return parseErr
		}
		return io.EOF
	}
	return nil
}

// ParseAnnexB splits a raw H.264 Annex-B byte stream into individual NAL units (including their start codes).
func ParseAnnexB(r io.Reader, onNAL func(nal []byte)) error {
	br := bufio.NewReaderSize(r, 128*1024)
	var buf []byte
	tmp := make([]byte, 32*1024)

	for {
		n, err := br.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			buf = emitCompleteNALs(buf, onNAL)
		}
		if err != nil {
			if len(buf) > 4 {
				onNAL(buf)
			}
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func emitCompleteNALs(buf []byte, onNAL func(nal []byte)) []byte {
	first := findStartCode(buf, 0)
	if first < 0 {
		if len(buf) > 3 {
			return buf[len(buf)-3:]
		}
		return buf
	}
	if first > 0 {
		buf = buf[first:]
	}
	for {
		scLen := 4
		if len(buf) >= 3 && buf[0] == 0 && buf[1] == 0 && buf[2] == 1 {
			scLen = 3
		}
		next := findStartCode(buf, scLen)
		if next < 0 {
			return buf
		}
		nal := make([]byte, next)
		copy(nal, buf[:next])
		onNAL(nal)
		buf = buf[next:]
	}
}

func findStartCode(b []byte, from int) int {
	for i := from; i+3 <= len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 {
			if b[i+2] == 1 {
				return i
			}
			if i+4 <= len(b) && b[i+2] == 0 && b[i+3] == 1 {
				return i
			}
		}
	}
	return -1
}

// Helper so stream.go compiles cleanly on all OSes (implemented in cmd_windows.go / cmd_other.go)
func execCommandHidden(ctx context.Context, name string, args ...string) *exec.Cmd {
	return newHiddenExec(ctx, name, args...)
}

var _ = bytes.Index
