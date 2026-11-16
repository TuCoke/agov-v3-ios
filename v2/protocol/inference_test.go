package protocol

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInferenceIsEphemeralObservation(t *testing.T) {
	c := Cmd{Cmd: DeviceInferenceCommand, ID: "model-test", SessionID: "session", Inference: &InferenceRequest{BaseURL: "https://example.com/v1", APIKey: "secret", Model: "model", Messages: json.RawMessage(`[{"role":"user","content":"任务"}]`)}}
	if ValidateCommand(c) != nil || !IsObservation(c) {
		t.Fatal("模型请求没有走观察通道")
	}
	c.Cmd = "tap"
	if ValidateCommand(c) == nil {
		t.Fatal("凭据进入动作执行日志")
	}
	if strings.Contains(c.Inference.String(), "secret") {
		t.Fatal("日志格式泄漏凭据")
	}
}
