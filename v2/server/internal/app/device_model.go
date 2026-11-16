package app

import (
	"autogov1/v2/adapters/agentws"
	brain "autogov1/v2/core/ai"
	"autogov1/v2/protocol"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// 只把文字对话和模型配置送到手机。回执是模型文字/动作，服务端继续解析、授权并下发动作。
type deviceModelBridge struct {
	brain.ToolBridge
	base   context.Context
	device string
}

func (b *deviceModelBridge) ExecutionModel(c brain.Config) brain.ModelClient {
	return &deviceModelClient{base: b.base, device: b.device, cfg: c}
}

type deviceModelClient struct {
	base   context.Context
	device string
	cfg    brain.Config
	query  func(context.Context, *protocol.Cmd, time.Duration) (hub.OpReply, error)
}

func (m *deviceModelClient) Chat(ctx context.Context, messages []brain.Msg, tools []brain.ToolDef, options ...brain.ChatOpts) (brain.Msg, error) {
	empty := brain.Msg{}
	if ctx.Err() != nil || m.base.Err() != nil {
		return empty, fmt.Errorf("本次 AI 任务已结束")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(m.base, cancel)
	defer stop()
	clean := append([]brain.Msg(nil), messages...)
	for i := range clean {
		clean[i].Reasoning = ""
	}
	raw, err := json.Marshal(clean)
	if err != nil || !protocol.TextOnlyJSON(raw) {
		return empty, fmt.Errorf("手机决策链路拒绝服务器图片历史")
	}
	var toolRaw json.RawMessage
	if len(tools) > 0 {
		toolRaw, _ = json.Marshal(tools)
	}
	opt := brain.ChatOpts{Temperature: -1}
	if len(options) > 0 {
		opt = options[0]
	}
	request := &protocol.InferenceRequest{BaseURL: m.cfg.BaseURL, APIKey: m.cfg.APIKey, Model: m.cfg.Model, Messages: raw, Tools: toolRaw, MaxTokens: opt.MaxTokens, Temperature: opt.Temperature, TopP: opt.TopP, ForceTool: opt.ForceTool}
	if err := protocol.ValidateInference(request); err != nil {
		return empty, err
	}
	query := m.query
	if query == nil {
		query = func(ctx context.Context, c *protocol.Cmd, d time.Duration) (hub.OpReply, error) {
			return h.QueryContext(ctx, m.device, c, d)
		}
	}
	rep, err := query(ctx, &protocol.Cmd{Cmd: protocol.DeviceInferenceCommand, Inference: request}, 120*time.Second)
	if ctx.Err() != nil || m.base.Err() != nil {
		return empty, fmt.Errorf("手机决策返回时任务已停止")
	}
	if err != nil {
		return empty, fmt.Errorf("手机直连模型请求未完成，请查看设备连接状态")
	}
	if !rep.OK {
		return empty, fmt.Errorf("手机模型请求失败：%s", strings.ReplaceAll(rep.Msg, m.cfg.APIKey, "[凭据已隐藏]"))
	}
	if len(rep.Data) > 64<<10 || !protocol.TextOnlyJSON(rep.Data) {
		return empty, fmt.Errorf("手机模型回执包含禁止上传的内容")
	}
	var reply protocol.InferenceReply
	if json.Unmarshal(rep.Data, &reply) != nil {
		return empty, fmt.Errorf("手机模型回执格式无效")
	}
	var calls []brain.ToolCall
	if len(reply.ToolCalls) > 0 {
		if json.Unmarshal(reply.ToolCalls, &calls) != nil {
			return empty, fmt.Errorf("手机模型工具回执格式无效")
		}
	}
	return brain.Msg{Role: "assistant", Content: reply.Content, ToolCalls: calls, FinishReason: reply.FinishReason}, nil
}
