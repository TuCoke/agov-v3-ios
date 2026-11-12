package iosremote

import (
	"autogov1/v2/protocol"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScreenshotRequestsJPEG(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("鉴权头缺失")
		}
		var request struct {
			Method string         `json:"method"`
			Args   map[string]any `json:"args"`
		}
		if json.NewDecoder(r.Body).Decode(&request) != nil || request.Method != "capture.screenshot" || request.Args["jpeg"] != true {
			t.Error("没有明确请求 JPEG")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]any{"base64": base64.StdEncoding.EncodeToString([]byte{255, 216, 255, 217})}})
	}))
	defer server.Close()
	client, e := New(server.URL, "secret")
	if e != nil {
		t.Fatal(e)
	}
	b, e := client.Screenshot(context.Background())
	if e != nil || len(b) != 4 {
		t.Fatal(e, b)
	}
}
func TestCancelPropagatesToPhoneRequest(t *testing.T) {
	entered, stopped := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(entered); <-r.Context().Done(); close(stopped) }))
	defer server.Close()
	client, _ := New(server.URL, "secret")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- client.Healthy(ctx) }()
	<-entered
	cancel()
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("取消请求被当成成功")
		}
	case <-time.After(time.Second):
		t.Fatal("取消未返回")
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("手机请求未收到取消")
	}
}
func TestWakeAndLongPressAreDeclared(t *testing.T) {
	for _, name := range []string{"wake", "sleep", "long_press"} {
		if !supports(name) {
			t.Fatal("协议命令未声明", name)
		}
	}
	for _, endpoint := range []string{"https://user:pass@example.com", "http://example.com/secret", "http://example.com?token=x"} {
		if _, e := New(endpoint, "secret"); e == nil {
			t.Fatal("不安全地址被接受", endpoint)
		}
	}
}

// 安装列表必须能被既有应用解析器消费；Android 返回键不得转成其他按键。
func TestPlatformCommandContracts(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req struct {
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		if req.Method != "app.list_all" {
			t.Errorf("意外调用: %s", req.Method)
		}
		_, _ = w.Write([]byte(`{"ok":true,"data":[{"bundleId":"com.apple.Preferences","name":"设置","system":true}]}`))
	}))
	defer server.Close()
	client, _ := New(server.URL, "secret")
	out, err := client.execute(context.Background(), protocol.Cmd{Cmd: "app_list"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(out)
	var apps []struct {
		Pkg   string `json:"pkg"`
		Label string `json:"label"`
	}
	if json.Unmarshal(b, &apps) != nil || len(apps) != 1 || apps[0].Pkg != "com.apple.Preferences" || apps[0].Label != "设置" {
		t.Fatalf("应用列表协议不匹配: %s", b)
	}
	if _, err = client.execute(context.Background(), protocol.Cmd{Cmd: "key", Key: 4}); err == nil {
		t.Fatal("错误接受安卓返回键")
	}
	if calls != 1 {
		t.Fatal("不支持的返回键被发送到了手机")
	}
}

// 已解锁任务必须按顺序亮屏、读锁状态、回首页并核对前台。
func TestPrepareTaskConfirmsHome(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		methods = append(methods, req.Method)
		var data any = map[string]any{}
		if req.Method == "device.unlocked" {
			data = map[string]any{"unlocked": 1}
		}
		if req.Method == "app.foreground" {
			data = "com.apple.springboard"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": data})
	}))
	defer server.Close()
	client, _ := New(server.URL, "secret")
	if _, err := client.prepareTask(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(methods)
	if string(b) != `["device.wake","device.unlocked","motion.key","app.foreground"]` {
		t.Fatalf("屏幕准备次序错误: %s", b)
	}
}

// 锁状态不可辨认时立即停止，不能继续主页键或模型点击。
func TestPrepareTaskFailsClosedOnUnknownLock(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"ok":true,"data":{}}`))
	}))
	defer server.Close()
	client, _ := New(server.URL, "secret")
	if _, err := client.prepareTask(context.Background()); err == nil {
		t.Fatal("未知锁状态被误报为已就绪")
	}
	if calls != 2 {
		t.Fatalf("锁状态未知后仍发送动作: %d", calls)
	}
}

// 截图占用宿主时，取消排队的动作不得触达手机，也不能卡住后续请求。
func TestUnaryQueueCancellation(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		_, _ = w.Write([]byte(`{"ok":true,"data":{"ready":true}}`))
	}))
	defer server.Close()
	client, _ := New(server.URL, "secret")
	done := make(chan error, 1)
	go func() { done <- client.Invoke(context.Background(), "capture.screenshot", map[string]any{}, nil) }()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := client.Invoke(ctx, "motion.tap", map[string]any{}, nil); err != context.DeadlineExceeded {
		t.Fatalf("等待取消未生效: %v", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
