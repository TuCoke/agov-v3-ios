package media

import (
	"context"
	"encoding/binary"
	"io"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// ServeAudioWS proxies the framed AAC stream from agov-agent (/v1/audio) to the browser WebCodecs AudioDecoder.
// Each WS binary message carries: [1B isConfig][8B pts int64 BE][AAC bytes]
func (h *StreamHub) ServeAudioWS(w http.ResponseWriter, r *http.Request, deviceID string) {
	dev, ok := h.mgr.Get(deviceID)
	if !ok || !dev.Online {
		http.Error(w, "device offline", http.StatusServiceUnavailable)
		return
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	go func() {
		defer cancel()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	var body io.ReadCloser
	if dev.Platform == "ios" {
		body, err = h.mgr.IOS().OpenAudioStream(ctx, dev.Endpoint, dev.Token)
	} else {
		body, err = h.mgr.ADB().OpenAgentAudioStream(ctx, dev.Endpoint)
	}
	if err != nil {
		return
	}
	defer body.Close()

	var hdr [13]byte
	for {
		if _, err := io.ReadFull(body, hdr[:]); err != nil {
			return
		}
		flags := hdr[0]
		n := binary.BigEndian.Uint32(hdr[9:13])
		if n == 0 || n > 1<<20 {
			return
		}
		pkt := make([]byte, 9+n)
		pkt[0] = flags
		copy(pkt[1:9], hdr[1:9])
		if _, err := io.ReadFull(body, pkt[9:]); err != nil {
			return
		}
		h.audioBytes.Add(int64(n))
		_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if err := conn.WriteMessage(websocket.BinaryMessage, pkt); err != nil {
			return
		}
	}
}
