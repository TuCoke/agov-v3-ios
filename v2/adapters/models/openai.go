// Package models 实现模型厂商 HTTP 协议，核心只依赖 ModelClient 接口。
package models

import (
	brain "autogov1/v2/core/ai"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Msg = brain.Msg
type ToolDef = brain.ToolDef
type ChatOpts = brain.ChatOpts
type ModelClient = brain.ModelClient

func init() { brain.ModelFactory = NewOpenAIClient }

// openaiClient 是 OpenAI 兼容实现(阿里 MaaS compatible-mode 走这个)。
type openaiClient struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

// NewOpenAIClient 建 OpenAI 兼容客户端。
func NewOpenAIClient(baseURL, apiKey, model string) ModelClient {
	// 180s:带图 + 一堆工具定义的推理请求实测要 86 秒,90 秒的旧上限贴着天花板 ——
	// 稍慢一点就整轮作废,重试再等一轮,反而更慢。宁可让慢请求跑完。
	return &openaiClient{baseURL: baseURL, apiKey: apiKey, model: model,
		http: &http.Client{Timeout: 180 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *openaiClient) Chat(ctx context.Context, messages []Msg, tools []ToolDef, opts ...ChatOpts) (Msg, error) {
	var o ChatOpts
	if len(opts) > 0 {
		o = opts[0]
	}
	body := map[string]any{"model": c.model, "messages": messages}
	if o.MaxTokens > 0 {
		body["max_tokens"] = o.MaxTokens
	}
	if o.Temperature >= 0 {
		body["temperature"] = o.Temperature
	}
	if o.TopP > 0 {
		body["top_p"] = o.TopP
	}
	if len(tools) > 0 {
		body["tools"] = tools
		if o.ForceTool != "" {
			body["tool_choice"] = map[string]any{
				"type": "function", "function": map[string]any{"name": o.ForceTool},
			}
		} else {
			body["tool_choice"] = "auto"
		}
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
			Message      Msg    `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return Msg{}, fmt.Errorf("解析模型响应失败: %v", err)
	}
	if len(out.Choices) == 0 {
		return Msg{}, fmt.Errorf("模型无返回")
	}
	m := out.Choices[0].Message
	m.FinishReason = out.Choices[0].FinishReason
	return m, nil
}
