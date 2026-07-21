package brain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ---- OpenAI 兼容 chat 报文类型 ----

// Msg 一条对话消息。Content 可为纯字符串,或多模态分片数组(文本 + 图片)。
type Msg struct {
	Role       string     `json:"role"`
	Content    any        `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

// ToolCall 模型要求调用的一个工具。
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall 工具调用的名字与参数(参数是 JSON 字符串)。
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ToolDef 一个可供模型调用的工具(function calling 定义)。
type ToolDef struct {
	Type     string         `json:"type"` // 恒 "function"
	Function FunctionSchema `json:"function"`
}

// FunctionSchema function 定义:名字 + 说明 + JSON Schema 入参。
type FunctionSchema struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// TextPart / ImagePart 构造多模态 Content 数组的分片。
func TextPart(s string) map[string]any { return map[string]any{"type": "text", "text": s} }
func ImagePart(dataURL string) map[string]any {
	return map[string]any{"type": "image_url", "image_url": map[string]any{"url": dataURL}}
}

// ModelClient 是"脑"对模型的唯一依赖 —— 换模型只换实现/配置,别处不动。
type ModelClient interface {
	// Chat 发一轮对话。tools 非空则开启 function calling。返回 assistant 消息(可能带 tool_calls)。
	Chat(ctx context.Context, messages []Msg, tools []ToolDef) (Msg, error)
}

// openaiClient 是 OpenAI 兼容实现(阿里 MaaS compatible-mode 走这个)。
type openaiClient struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

// NewOpenAIClient 建 OpenAI 兼容客户端。
func NewOpenAIClient(baseURL, apiKey, model string) ModelClient {
	return &openaiClient{baseURL: baseURL, apiKey: apiKey, model: model,
		http: &http.Client{Timeout: 90 * time.Second}}
}

func (c *openaiClient) Chat(ctx context.Context, messages []Msg, tools []ToolDef) (Msg, error) {
	body := map[string]any{"model": c.model, "messages": messages}
	if len(tools) > 0 {
		body["tools"] = tools
		body["tool_choice"] = "auto"
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return Msg{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return Msg{}, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return Msg{}, fmt.Errorf("模型返回 %d: %s", resp.StatusCode, string(data))
	}
	var out struct {
		Choices []struct {
			Message Msg `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return Msg{}, fmt.Errorf("解析模型响应失败: %v", err)
	}
	if len(out.Choices) == 0 {
		return Msg{}, fmt.Errorf("模型无返回")
	}
	return out.Choices[0].Message, nil
}
