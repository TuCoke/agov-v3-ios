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

	// FinishReason 只在【收到】的消息上有意义,不参与请求序列化(json:"-")。
	// 值为 "length" 表示输出被 max_tokens 截断 —— 推理模型思考占满额度时,
	// content 和 tool_calls 会一起变空,不看这个字段就分不清
	// 「模型不想调工具」和「话没说完就被切断」,两者的处理方式完全不同。
	FinishReason string `json:"-"`

	// Reasoning 是推理模型的思考过程(GLM/DeepSeek 系放在 reasoning_content)。
	// 只在收到的消息上有意义,不回传。它可能有几千字而 content 是空的 ——
	// 不读这个字段,"模型没产出动作"看起来就和"模型罢工"一模一样,实则是它想了半天没收口。
	Reasoning string `json:"reasoning_content,omitempty"`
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

// ChatOpts 可选调用参数(零值=默认行为)。以可变参数传入,老调用点无需改动。
type ChatOpts struct {
	// ForceTool 非空 = 强制模型必须调用这个工具,用它的入参承载结构化结果。
	// 这是拿结构化输出的正路:取值合法性由 JSON Schema 的 enum 在协议层兜死,
	// 而不是回头去解析模型的自然语言(实测被 "inffective" 这种拼写变体打穿过)。
	// 空 = tool_choice: auto。
	//
	// 注意范围:「指定唯一工具」这种强制 glm 是认的(反思一直走这条路,稳定),
	// 但「必须选一个工具、选哪个你定」(tool_choice:"required")它收下参数却不遵守。
	// 所以决策不走 FC 而走文本动作协议 —— 见 actproto.go。
	ForceTool string
	// MaxTokens 输出上限。0 = 不传,用服务端默认。
	// 注意:GLM 系推理模型会先花大量 token 思考(reasoning),给小了 content/tool_calls
	// 会直接是空的 —— 实测 max_tokens=10 时 content 为空串、9 个 token 全花在思考上。
	MaxTokens int
	// Temperature 采样温度。负数 = 不传,用服务端默认。
	//
	// 用负数而不是 0 表示"不传":0 是个【有意义的取值】(确定性输出),
	// 而 Go 的零值恰好也是 0 —— 用 0 当哨兵就永远传不出 temperature=0。
	// autoglm-phone 要的正是 0(见 decidePhone)。
	Temperature float64
	// TopP 核采样。0 = 不传,用服务端默认(top_p=0 本身无意义,可以安全当哨兵)。
	TopP float64
}

// noTemp 表示"不传 temperature"。见 ChatOpts.Temperature 的说明。
const noTemp = -1.0

// ModelClient 是"脑"对模型的唯一依赖 —— 换模型只换实现/配置,别处不动。
type ModelClient interface {
	// Chat 发一轮对话。tools 非空则开启 function calling。返回 assistant 消息(可能带 tool_calls)。
	Chat(ctx context.Context, messages []Msg, tools []ToolDef, opts ...ChatOpts) (Msg, error)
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
	// 180s:带图 + 一堆工具定义的推理请求实测要 86 秒,90 秒的旧上限贴着天花板 ——
	// 稍慢一点就整轮作废,重试再等一轮,反而更慢。宁可让慢请求跑完。
	return &openaiClient{baseURL: baseURL, apiKey: apiKey, model: model,
		http: &http.Client{Timeout: 180 * time.Second}}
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
