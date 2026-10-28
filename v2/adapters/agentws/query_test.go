package hub

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"autogov1/v2/protocol/compat"
	"github.com/gorilla/websocket"
)

func TestQueryWriteFailureCleansWaiterImmediately(t *testing.T) {
	h := New()
	d := &Device{ID: "phone", conn: &SafeConn{closed: true}}
	h.devices[d.ID] = d
	if _, err := h.Query(d.ID, &proto.Cmd{Cmd: "app_list"}, time.Minute); err == nil {
		t.Fatal("写入失败没有返回错误")
	}
	if len(d.opWaiters) != 0 {
		t.Fatal("写失败遗留等待者")
	}
}

func TestQueryCancellationAndDisconnect(t *testing.T) {
	for _, cancelRequest := range []bool{true, false} {
		t.Run(map[bool]string{true: "取消等待", false: "设备断线"}[cancelRequest], func(t *testing.T) {
			peers := make(chan *websocket.Conn, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
				if err == nil {
					peers <- c
				}
			}))
			defer srv.Close()
			wire, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer wire.Close()
			peer := <-peers
			defer peer.Close()
			h := New()
			d := &Device{ID: "phone", conn: NewSafeConn(peer)}
			h.devices[d.ID] = d
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			original := &proto.Cmd{Cmd: "app_list"}
			done := make(chan error, 1)
			go func() { _, err := h.QueryContext(ctx, d.ID, original, time.Minute); done <- err }()
			_ = wire.SetReadDeadline(time.Now().Add(3 * time.Second))
			var request proto.Cmd
			if err := wire.ReadJSON(&request); err != nil {
				t.Fatal(err)
			}
			if request.ID == "" {
				t.Fatal("缺少配对 ID")
			}
			if cancelRequest {
				cancel()
			} else {
				h.RemoveDevice(d)
			}
			select {
			case err := <-done:
				if err == nil {
					t.Fatal("取消或断线被当作成功")
				}
				if cancelRequest && !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("没有及时退出等待")
			}
			if original.ID != "" || original.Type != "" {
				t.Fatal("修改了调用方命令")
			}
			d.opMu.Lock()
			remaining := len(d.opWaiters)
			d.opMu.Unlock()
			if remaining != 0 {
				t.Fatal("等待者未清理")
			}
		})
	}
}
