// Package inference 只负责手机截图直传模型，不执行任何模型动作，不持久化凭据或图片。
package inference

import (
	"autogov1/v2/protocol"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Engine struct {
	mu       sync.Mutex
	active   map[string]context.CancelFunc
	canceled map[string]time.Time
	gate     chan struct{}
	Client   *http.Client
}

func New() *Engine {
	return &Engine{active: map[string]context.CancelFunc{}, canceled: map[string]time.Time{}, gate: make(chan struct{}, 1), Client: &http.Client{Timeout: 120 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (e *Engine) Cancel(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	for k, t := range e.canceled {
		if now.Sub(t) > 2*time.Minute {
			delete(e.canceled, k)
		}
	}
	if len(e.canceled) < 256 {
		e.canceled[id] = now
	}
	if f := e.active[id]; f != nil {
		f()
	}
}
func (e *Engine) Run(parent context.Context, id string, r *protocol.InferenceRequest, capture func(context.Context) ([]byte, error)) (protocol.InferenceReply, error) {
	empty := protocol.InferenceReply{}
	if err := protocol.ValidateInference(r); err != nil {
		return empty, err
	}
	select {
	case e.gate <- struct{}{}:
		defer func() { <-e.gate }()
	default:
		return empty, fmt.Errorf("手机已有模型请求，请等待结束")
	}
	ctx, cancel := context.WithTimeout(parent, 120*time.Second)
	defer cancel()
	e.mu.Lock()
	_, stopped := e.canceled[id]
	if !stopped {
		e.active[id] = cancel
	}
	e.mu.Unlock()
	defer func() { e.mu.Lock(); delete(e.active, id); delete(e.canceled, id); e.mu.Unlock() }()
	if stopped || ctx.Err() != nil {
		return empty, fmt.Errorf("手机模型请求已取消")
	}
	image, err := capture(ctx)
	if err != nil || len(image) < 3 || len(image) > 4<<20 || image[0] != 0xff || image[1] != 0xd8 || image[2] != 0xff {
		return empty, fmt.Errorf("手机截图采集失败")
	}
	if ctx.Err() != nil {
		return empty, fmt.Errorf("手机模型请求已取消")
	}
	var messages []map[string]any
	if json.Unmarshal(r.Messages, &messages) != nil || len(messages) == 0 || len(messages) > 64 {
		return empty, fmt.Errorf("模型对话格式无效")
	}
	last := messages[len(messages)-1]
	if last["role"] != "user" {
		return empty, fmt.Errorf("最新模型消息必须是观察消息")
	}
	var parts []any
	switch text := last["content"].(type) {
	case string:
		parts = []any{map[string]any{"type": "text", "text": text}}
	case []any:
		parts = text
	default:
		return empty, fmt.Errorf("模型观察文字格式无效")
	}
	last["content"] = append([]any{map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(image)}}}, parts...)
	body := map[string]any{"model": r.Model, "messages": messages, "stream": false}
	if r.MaxTokens > 0 {
		body["max_tokens"] = r.MaxTokens
	}
	if r.Temperature >= 0 {
		body["temperature"] = r.Temperature
	}
	if r.TopP > 0 {
		body["top_p"] = r.TopP
	}
	if len(r.Tools) > 0 {
		body["tools"] = r.Tools
	}
	if r.ForceTool != "" {
		body["tool_choice"] = map[string]any{"type": "function", "function": map[string]any{"name": r.ForceTool}}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return empty, fmt.Errorf("模型请求编码失败")
	}
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(r.BaseURL, "/")+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return empty, fmt.Errorf("模型请求创建失败")
	}
	req.Header.Set("Authorization", "Bearer "+r.APIKey)
	req.Header.Set("Content-Type", "application/json")
	response, err := e.Client.Do(req)
	if err != nil {
		return empty, fmt.Errorf("手机直连模型失败或已取消，请检查手机网络与模型配置")
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return empty, fmt.Errorf("手机模型服务返回 HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, (256<<10)+1))
	if err != nil || len(data) > 256<<10 {
		return empty, fmt.Errorf("模型响应读取失败或超过上限")
	}
	var result struct {
		Choices []struct {
			Message struct {
				Content   string          `json:"content"`
				ToolCalls json.RawMessage `json:"tool_calls"`
			} `json:"message"`
			Finish string `json:"finish_reason"`
		} `json:"choices"`
	}
	if json.Unmarshal(data, &result) != nil || len(result.Choices) != 1 {
		return empty, fmt.Errorf("模型响应格式无效")
	}
	choice := result.Choices[0]
	reply := protocol.InferenceReply{Content: choice.Message.Content, ToolCalls: choice.Message.ToolCalls, FinishReason: choice.Finish}
	safe, _ := json.Marshal(reply)
	if len(safe) > 64<<10 || !protocol.TextOnlyJSON(safe) || strings.Contains(string(safe), r.APIKey) {
		return empty, fmt.Errorf("模型返回包含禁止上传的内容")
	}
	if ctx.Err() != nil {
		return empty, fmt.Errorf("手机模型请求已取消")
	}
	return reply, nil
}
