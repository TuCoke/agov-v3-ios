package inference

import (
	"autogov1/v2/protocol"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func input(base string) *protocol.InferenceRequest {
	return &protocol.InferenceRequest{BaseURL: base, APIKey: "test-secret", Model: "autoglm-phone", Messages: json.RawMessage(`[{"role":"user","content":"打开设置"}]`), MaxTokens: 3000, Temperature: 0}
}
func picture(context.Context) ([]byte, error) { return []byte{255, 216, 255, 1}, nil }
func TestPictureOnlyReachesModelAndReplyHasNoImage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Error("请求身份错误")
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		b, _ := json.Marshal(body)
		if !strings.Contains(string(b), "data:image/jpeg;base64,") {
			t.Error("手机没有直接发送图片")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"do(action=Tap, element=[500,300])","reasoning_content":"不得回传的推理"},"finish_reason":"stop"}]}`))
	}))
	defer srv.Close()
	reply, err := New().Run(context.Background(), "model-test", input(srv.URL), picture)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(reply)
	if !protocol.TextOnlyJSON(b) || strings.Contains(string(b), "test-secret") || strings.Contains(string(b), "不得回传") {
		t.Fatal("回执泄漏图片、凭据或推理")
	}
	if reply.Content == "" {
		t.Fatal("决策文字丢失")
	}
}
func TestCanceledBeforeStartDoesNotCaptureOrCallModel(t *testing.T) {
	e := New()
	e.Cancel("model-stopped")
	calls := 0
	_, err := e.Run(context.Background(), "model-stopped", input("https://example.com"), func(context.Context) ([]byte, error) { calls++; return picture(context.Background()) })
	if err == nil || calls != 0 {
		t.Fatal("取消后的请求仍然截图")
	}
}
func TestCancelInFlightAndNoConcurrentModel(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer srv.Close()
	defer close(release)
	e := New()
	done := make(chan error, 1)
	go func() { _, err := e.Run(context.Background(), "model-active", input(srv.URL), picture); done <- err }()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("请求未启动")
	}
	if _, err := e.Run(context.Background(), "model-second", input(srv.URL), picture); err == nil {
		t.Fatal("允许了并发模型请求")
	}
	e.Cancel("model-active")
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("取消返回了可执行决策")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("取消没有结束 HTTP 请求")
	}
}
func TestRedirectNeverLeaksCredential(t *testing.T) {
	var calls atomic.Int32
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer trap.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, trap.URL, 302) }))
	defer srv.Close()
	_, err := New().Run(context.Background(), "model-redirect", input(srv.URL), picture)
	if err == nil || calls.Load() != 0 {
		t.Fatal("携凭据跨站跳转")
	}
}
func TestImageReplyAndImageHistoryAreRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"choices":[{"message":{"content":"data:image/jpeg;base64,blocked"}}]}`))
	}))
	defer srv.Close()
	if _, err := New().Run(context.Background(), "model-image", input(srv.URL), picture); err == nil {
		t.Fatal("图片回传后端")
	}
	req := input(srv.URL)
	req.Messages = json.RawMessage(`[{"role":"user","content":[{"type":"image_url","image_url":{"url":"secret"}}]}]`)
	if _, err := New().Run(context.Background(), "model-history", req, picture); err == nil {
		t.Fatal("接受了服务端图片历史")
	}
}
