package hub

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"
	"github.com/gorilla/websocket"
)

// 验证真正写入 WS 的升级命令携带预约栅栏，而不是只检查命令分类。
func TestSelfUpdateCarriesReservedFence(t *testing.T) {
	peers := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err == nil {
			peers <- peer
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
	d := &Device{ID: "phone", SessionID: "session-update", conn: NewSafeConn(peer),
		Features: []string{protocol.ActionAcknowledgmentV1, protocol.CommandJournalV1, protocol.CommandFenceV1},
		Commands: []string{"self_update"}}
	h.devices[d.ID] = d
	reserved, finished, unknown := false, false, false
	h.BeginDeviceWrite = func(_ context.Context, id, command string) (devices.WriteReservation, error) {
		if id != d.ID || command != "self_update" {
			return devices.WriteReservation{}, errors.New("升级预约目标不匹配")
		}
		reserved = true
		return devices.WriteReservation{Fence: 42, Finish: func(resultUnknown bool) error {
			finished, unknown = true, resultUnknown
			return nil
		}}, nil
	}
	original := &proto.Cmd{Cmd: "self_update", Val: "https://example.invalid/kernel.bin"}
	done := make(chan error, 1)
	go func() {
		reply, err := h.QueryContext(context.Background(), d.ID, original, 3*time.Second)
		if err == nil && !reply.OK {
			err = errors.New("升级回执未成功")
		}
		done <- err
	}()
	_ = wire.SetReadDeadline(time.Now().Add(3 * time.Second))
	var request proto.Cmd
	if err := wire.ReadJSON(&request); err != nil {
		t.Fatal(err)
	}
	if request.Fence != 42 || request.Cmd != "self_update" || request.SessionID != d.SessionID || request.ID == "" || request.DeadlineAt <= 0 {
		t.Fatalf("升级信封缺少有效执行凭据: %+v", request)
	}
	if !h.OnOpResult(d.ID, request.ID, true, "已安装，待重启核对", nil) {
		t.Fatal("升级回执没有匹配到请求")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("升级请求没有结束")
	}
	if !reserved || !finished || unknown {
		t.Fatal("升级预约没有按已知回执正确结束")
	}
	if original.ID != "" || original.Fence != 0 || original.SessionID != "" {
		t.Fatal("升级下发修改了调用方的命令")
	}
}

// 能力不足或预约失败时，不能绕过准入继续下发升级。
func TestSelfUpdateRejectsUnavailableFence(t *testing.T) {
	for _, capable := range []bool{false, true} {
		t.Run(map[bool]string{false: "未声明栅栏能力", true: "预约失败"}[capable], func(t *testing.T) {
			h := New()
			d := &Device{ID: "phone", SessionID: "session-update", conn: &SafeConn{closed: true},
				Features: []string{protocol.ActionAcknowledgmentV1, protocol.CommandJournalV1}, Commands: []string{"self_update"}}
			if capable {
				d.Features = append(d.Features, protocol.CommandFenceV1)
			}
			h.devices[d.ID] = d
			called := false
			reservationErr := errors.New("预约存储不可用")
			h.BeginDeviceWrite = func(context.Context, string, string) (devices.WriteReservation, error) {
				called = true
				return devices.WriteReservation{}, reservationErr
			}
			_, err := h.QueryContext(context.Background(), d.ID, &proto.Cmd{Cmd: "self_update"}, time.Second)
			if capable {
				if !called || !errors.Is(err, reservationErr) {
					t.Fatalf("预约失败未阻止升级: %v", err)
				}
			} else if called || err == nil || !strings.Contains(err.Error(), "未声明写入栅栏能力") {
				t.Fatalf("缺少能力未阻止升级: %v", err)
			}
			if len(d.opWaiters) != 0 {
				t.Fatal("准入失败遗留回执等待者")
			}
		})
	}
}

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

// 模型凭据只能进入安全连接，且必须属于当前设备会话；不能登记持久写入。
func TestDeviceInferencePrivateSession(t *testing.T) {
	peers := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err == nil {
			peers <- peer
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
	d := &Device{ID: "phone", SessionID: "model-session", conn: NewSafeConn(peer), Commands: []string{protocol.DeviceInferenceCommand}}
	h.devices[d.ID] = d
	cmd := &protocol.Cmd{Cmd: protocol.DeviceInferenceCommand, Inference: &protocol.InferenceRequest{
		BaseURL: "https://model.example.invalid/v1", APIKey: "test-secret", Model: "phone", Messages: []byte(`[{"role":"user","content":"test"}]`),
	}}
	if _, err := h.QueryContext(context.Background(), d.ID, cmd, time.Second); err == nil {
		t.Fatal("明文连接不应收到凭据")
	}
	d.InferenceSecure = true
	if _, err := h.QueryContext(context.Background(), d.ID, cmd, time.Second); err == nil {
		t.Fatal("无设备会话不应调用模型")
	}
	ctx, release, err := h.Controls.Acquire(context.Background(), d.ID, "tenant", "test", "ai")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	h.BeginDeviceWrite = func(context.Context, string, string) (devices.WriteReservation, error) {
		t.Error("模型凭据不能进入持久写入预约")
		return devices.WriteReservation{}, errors.New("unexpected")
	}
	done := make(chan error, 1)
	go func() { _, err := h.QueryContext(ctx, d.ID, cmd, time.Second); done <- err }()
	_ = wire.SetReadDeadline(time.Now().Add(2 * time.Second))
	var request protocol.Cmd
	if err := wire.ReadJSON(&request); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(request.ID, "model") || request.Inference == nil || request.Fence != 0 {
		t.Fatal("模型信封不正确")
	}
	h.OnOpResult(d.ID, request.ID, true, "", []byte(`{"content":"done"}`))
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
