package media

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/transport"
	"autogov.dev/agov-cloud/shared/protocol"
	"github.com/gorilla/websocket"
)

// Binary frame header (12 bytes):
// [0]    Flags: bit0=Keyframe, bit1=Config(SPS/PPS), bit7=JPEG fallback
// [1..2] Width (uint16 big-endian)
// [3..4] Height (uint16 big-endian)
// [5..11] TimestampUs (uint56 big-endian, 7 bytes)
const (
	FrameFlagKeyframe byte = 0x01
	FrameFlagConfig   byte = 0x02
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

	mu         sync.RWMutex
	subs       map[*videoSub]struct{}
	lastConfig []byte // packed SPS+PPS frame
	lastKey    []byte // packed IDR keyframe
	cancel     context.CancelFunc
}

type StreamHub struct {
	mgr      *transport.Manager
	mediaSvc *Service
	upgrader websocket.Upgrader

	mu      sync.Mutex
	streams map[string]*deviceStream
}

func NewStreamHub(mgr *transport.Manager, mediaSvc *Service) *StreamHub {
	return &StreamHub{
		mgr:      mgr,
		mediaSvc: mediaSvc,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		streams: make(map[string]*deviceStream),
	}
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

	ds := h.acquire(deviceID, displayID, profile)
	sub := &videoSub{
		ch:   make(chan []byte, 24),
		done: make(chan struct{}),
	}
	h.subscribe(ds, sub)
	defer h.unsubscribe(ds, sub)

	// Drain client read loop to detect close promptly
	go func() {
		defer close(sub.done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-sub.done:
			return
		case frame, ok := <-sub.ch:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
			if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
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
			// Backpressure: if slow client queue is full, drop older buffered frames and push keyframes immediately
			if flags&(FrameFlagConfig|FrameFlagKeyframe|FrameFlagJPEG) != 0 {
				select {
				case <-sub.ch:
				default:
				}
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

		if dev.Platform == protocol.PlatformAndroid {
			// 1. Screen Wall (outer grid): low-bandwidth image stream via SDK agov-agent to save bandwidth across 50-100 devices
			if ds.profile == "wall" {
				err := h.mgr.ADB().StreamAgentFrames(ctx, dev.Endpoint, ds.displayID, 360, 48, 8, func(jpg []byte) {
					ds.broadcast(packVideoFrame(FrameFlagJPEG, ds.width, ds.height, time.Now().UnixMicro(), jpg), FrameFlagJPEG)
				})
				if ctx.Err() != nil {
					return
				}
				if err != nil {
					// Fallback if agov-agent not provisioned yet
					h.pumpSingleJPEG(ctx, ds)
					select {
					case <-ctx.Done():
						return
					case <-time.After(800 * time.Millisecond):
					}
				}
				continue
			}

			// 2. Big Screen Control (profile == "control"): true v4 SDK hardware H.264 video stream (/v1/h264)
			// Works over BOTH USB and Wi-Fi LAN, and for BOTH physical screen (0) and virtual displays (1..N)!
			w, ht, bitrate := computeStreamProfile(dev.Width, dev.Height, ds.profile)
			ds.width, ds.height = w, ht
			if err := h.streamAgentH264(ctx, dev.Endpoint, ds.displayID, w, ht, bitrate, 30, ds); err == nil || ctx.Err() != nil {
				continue
			}

			// Fallback for unprovisioned USB-only physical screen
			if ds.displayID == 0 && dev.Transport == protocol.TransportUSB {
				_ = h.streamAndroidH264(ctx, dev.Endpoint, w, ht, bitrate, ds)
				if ctx.Err() != nil {
					return
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(350 * time.Millisecond):
			}
			continue
		}

		// iOS / non-Android: continuous fast binary frame stream over WebSocket
		h.pumpSingleJPEG(ctx, ds)
		interval := 250 * time.Millisecond
		if ds.profile == "control" {
			interval = 80 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func (h *StreamHub) pumpSingleJPEG(ctx context.Context, ds *deviceStream) {
	data, _, err := h.mediaSvc.GetFrame(ctx, ds.deviceID, ds.displayID, 60*time.Millisecond)
	if err != nil || len(data) == 0 {
		return
	}
	frame := packVideoFrame(FrameFlagJPEG, ds.width, ds.height, time.Now().UnixMicro(), data)
	ds.broadcast(frame, FrameFlagJPEG)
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

func (h *StreamHub) streamAgentH264(ctx context.Context, serial string, displayID, w, ht, bitrate, fps int, ds *deviceStream) error {
	// scrcpy ScreenCapture maxSize applies to the longest side of the screen
	maxSide := ht
	if w > maxSide {
		maxSide = w
	}
	if maxSide > 1280 {
		maxSide = 1280
	}
	body, err := h.mgr.ADB().OpenAgentH264Stream(ctx, serial, displayID, maxSide, bitrate, fps)
	if err != nil {
		return err
	}
	defer body.Close()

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
