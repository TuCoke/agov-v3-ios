package protocol

import (
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/url"
	"strings"
)

const DeviceInferenceCommand = "ai_model"

// InferenceRequest 只允许通过已鉴权的 Agent 私有连接传输，禁止写入日志、快照及执行日志。
// Messages 只有文字历史；最新截图由手机采集并在本机加入请求。
type InferenceRequest struct {
	BaseURL     string          `json:"baseUrl"`
	APIKey      string          `json:"apiKey"`
	Model       string          `json:"model"`
	Messages    json.RawMessage `json:"messages"`
	Tools       json.RawMessage `json:"tools,omitempty"`
	MaxTokens   int             `json:"maxTokens"`
	Temperature float64         `json:"temperature"`
	TopP        float64         `json:"topP"`
	ForceTool   string          `json:"forceTool,omitempty"`
}

func (InferenceRequest) String() string { return "[手机模型请求：凭据已隐藏]" }

type InferenceReply struct {
	Content      string          `json:"content"`
	ToolCalls    json.RawMessage `json:"toolCalls,omitempty"`
	FinishReason string          `json:"finishReason,omitempty"`
}

// TextOnlyJSON 拒绝图片分片、数据 URL 和模型推理字段，防止图片或隐藏推理经历史回流后端。
func TextOnlyJSON(raw []byte) bool {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return false
	}
	var check func(any) bool
	check = func(v any) bool {
		switch x := v.(type) {
		case map[string]any:
			for k, v := range x {
				if k == "image_url" || k == "input_image" || k == "reasoning_content" {
					return false
				}
				if !check(v) {
					return false
				}
			}
		case []any:
			for _, v := range x {
				if !check(v) {
					return false
				}
			}
		case string:
			if strings.Contains(strings.ToLower(x), "data:image/") {
				return false
			}
		}
		return true
	}
	return check(v)
}
func ValidateInference(r *InferenceRequest) error {
	if r == nil || len(r.Messages) == 0 || len(r.Messages) > 192<<10 || len(r.Tools) > 64<<10 || len(r.APIKey) == 0 || len(r.APIKey) > 8192 || strings.ContainsAny(r.APIKey, "\r\n") || len(r.Model) == 0 || len(r.Model) > 128 || len(r.BaseURL) > 2048 {
		return fmt.Errorf("手机模型请求参数无效")
	}
	u, e := url.Parse(r.BaseURL)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("模型服务地址无效")
	}
	ip := net.ParseIP(u.Hostname())
	local := u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return fmt.Errorf("手机直连模型要求 HTTPS")
	}
	if !TextOnlyJSON(r.Messages) || (len(r.Tools) > 0 && !TextOnlyJSON(r.Tools)) {
		return fmt.Errorf("模型历史只允许文字，不允许回传图片")
	}
	if math.IsNaN(r.Temperature) || math.IsInf(r.Temperature, 0) || r.Temperature < -1 || r.Temperature > 2 || math.IsNaN(r.TopP) || math.IsInf(r.TopP, 0) || r.TopP < 0 || r.TopP > 1 || r.MaxTokens < 0 || r.MaxTokens > 8192 || len(r.ForceTool) > 128 {
		return fmt.Errorf("模型调用预算无效")
	}
	return nil
}
