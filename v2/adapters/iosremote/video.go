package iosremote

import (
	"autogov1/v2/agent/transport"
	"autogov1/v2/protocol"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"log"
	"time"
)

func (s *Session) startVideo(ctx context.Context, server *transport.Conn, c protocol.Cmd) error {
	s.videoMu.Lock()
	running := s.videoCancel != nil
	s.videoMu.Unlock()
	if running {
		return nil
	}
	if c.Mode != "" && c.Mode != "ws" {
		return fmt.Errorf("本地 iOS 适配只支持 WS 投屏，请在控制台选择 WS")
	}
	u := *s.phone.base
	if u.Scheme == "https" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	u.Path = "/video/ws"
	dial := websocket.Dialer{HandshakeTimeout: 8 * time.Second}
	ws, _, err := dial.DialContext(ctx, u.String(), nil)
	if err != nil {
		return err
	}
	width, fps, bitrate := 640, 10, 600000
	if c.VWidth > 0 {
		width = c.VWidth
	}
	if c.VFps > 0 {
		fps = c.VFps
	}
	if c.Bitrate > 0 {
		bitrate = c.Bitrate
	}
	ws.SetReadLimit((4 << 20) + 40)
	_ = ws.SetWriteDeadline(time.Now().Add(3 * time.Second))
	if err = ws.WriteJSON(map[string]any{"type": "start", "token": s.phone.token, "options": map[string]any{"durationSeconds": 120, "maxSize": width, "fps": fps, "bitrate": bitrate}}); err != nil {
		ws.Close()
		return err
	}
	_ = ws.SetReadDeadline(time.Now().Add(10 * time.Second))
	var hello struct{ Type, Error string }
	if err = ws.ReadJSON(&hello); err != nil {
		ws.Close()
		return err
	}
	if hello.Type != "started" {
		ws.Close()
		return fmt.Errorf("iOS 视频未启动: %s", hello.Error)
	}
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	s.videoMu.Lock()
	s.videoCancel = cancel
	s.videoDone = done
	s.videoSocket = ws
	s.videoMu.Unlock()
	go func() { <-run.Done(); ws.Close() }()
	go func() {
		defer close(done)
		defer cancel()
		defer ws.Close()
		defer func() {
			s.videoMu.Lock()
			if s.videoDone == done {
				s.videoCancel = nil
				s.videoSocket = nil
			}
			s.videoMu.Unlock()
		}()
		var previous uint64
		for {
			_ = ws.SetReadDeadline(time.Now().Add(20 * time.Second))
			kind, b, e := ws.ReadMessage()
			if e != nil {
				if run.Err() == nil {
					log.Printf("iOS 视频连接结束: %v", e)
				}
				return
			}
			if kind == websocket.TextMessage {
				var message struct{ Type, Error string }
				if json.Unmarshal(b, &message) == nil && message.Type == "ended" {
					log.Printf("iOS 调试视频到期/结束: %s；当前单次上限120秒", message.Error)
					return
				}
				continue
			}
			if kind != websocket.BinaryMessage || len(b) < 40 || string(b[:4]) != "AGV1" {
				log.Printf("iOS 视频协议帧无效")
				return
			}
			seq := binary.BigEndian.Uint64(b[8:16])
			size := binary.BigEndian.Uint32(b[32:36])
			if int(size) != len(b)-40 || seq <= previous {
				log.Printf("iOS 视频序列或长度无效")
				return
			}
			previous = seq
			if e = server.WriteBinary(transport.BinVideo, b[40:]); e != nil {
				return
			}
		}
	}()
	return nil
}
func (s *Session) stopVideo() {
	s.videoMu.Lock()
	cancel, done, ws := s.videoCancel, s.videoDone, s.videoSocket
	s.videoMu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	if ws != nil {
		ws.Close()
	}
	<-done
}
func (s *Session) videoCommand(kind string, bitrate int) error {
	s.videoMu.Lock()
	defer s.videoMu.Unlock()
	if s.videoSocket == nil {
		return fmt.Errorf("iOS 视频未运行")
	}
	_ = s.videoSocket.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return s.videoSocket.WriteJSON(map[string]any{"type": kind, "bitrate": bitrate})
}
