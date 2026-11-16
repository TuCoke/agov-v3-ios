package app

import (
	"autogov1/v2/adapters/agentws"
	"autogov1/v2/agent/inference"
	brain "autogov1/v2/core/ai"
	"autogov1/v2/protocol"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDeviceModelBridgeUsesTextOnlyWireAndPhoneImage(t *testing.T) {
	received := false
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var v any
		json.NewDecoder(r.Body).Decode(&v)
		b, _ := json.Marshal(v)
		received = strings.Contains(string(b), "data:image/jpeg;base64,")
		w.Write([]byte(`{"choices":[{"message":{"content":"finish(message=已完成)"},"finish_reason":"stop"}]}`))
	}))
	defer model.Close()
	phone := inference.New()
	client := &deviceModelClient{base: context.Background(), device: "test", cfg: brain.Config{BaseURL: model.URL, APIKey: "test-secret", Model: "autoglm-phone"}, query: func(ctx context.Context, cmd *protocol.Cmd, _ time.Duration) (hub.OpReply, error) {
		if cmd.Cmd != protocol.DeviceInferenceCommand || !protocol.TextOnlyJSON(cmd.Inference.Messages) {
			t.Fatal("后端发出了图片")
		}
		result, err := phone.Run(ctx, "model-test", cmd.Inference, func(context.Context) ([]byte, error) { return []byte{255, 216, 255}, nil })
		if err != nil {
			return hub.OpReply{}, err
		}
		raw, _ := json.Marshal(result)
		if !protocol.TextOnlyJSON(raw) {
			t.Fatal("图片回流服务器")
		}
		return hub.OpReply{OK: true, Data: raw}, nil
	}}
	reply, err := client.Chat(context.Background(), []brain.Msg{{Role: "user", Content: "任务"}}, nil)
	if err != nil || !received || reply.Content == "" {
		t.Fatalf("直传链路失败 %v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	client.base = canceled
	if _, err := client.Chat(context.Background(), []brain.Msg{{Role: "user", Content: "任务"}}, nil); err == nil {
		t.Fatal("任务停止后仍获取决策")
	}
}
