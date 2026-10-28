package brain

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"time"
)

// 模型自检 —— 配置界面上那个「测试」按钮。
//
// 【为什么必须分阶段报,而不是一句"失败"】:配错模型有四种完全不同的原因,
// 修法也完全不同,而它们在业务日志里长得一模一样(都是"AI 执行失败"):
//
//	连不上   → 地址写错 / 少写 https / 服务器出不了网
//	401/403  → key 错了、过期了、或者粘贴时多带了空格
//	404      → 端点路径不对(填到 /chat/completions 了)或模型名拼错
//	不认图片 → 是个纯文本模型。我们大部分能力要它看屏幕,这条最隐蔽 ——
//	           文本对话完全正常,一到真机上就"每一步都点空"
//
// 最后一条尤其值得单独测:纯文本模型也会【收下】带图的请求(直接忽略图),
// 所以只看"有没有报错"是判断不出来的。这里发一张纯红色小图问它什么颜色,
// 答不上来就说明它根本没看见。

// ProbeResult 一次自检的结果。
type ProbeResult struct {
	OK        bool   `json:"ok"`
	Stage     string `json:"stage"`   // reach|auth|model|quota|server|protocol|vision|done
	Message   string `json:"message"` // 给人看的一句话,失败时说清怎么修
	LatencyMS int64  `json:"latencyMs"`
	Reply     string `json:"reply,omitempty"`

	// VisionState 能不能看图:yes|no|unknown。
	//
	// 【必须有 unknown 这一档】。把"这次没测出来"(限流、对方 5xx、超时)算成
	// "不支持",就会把一个好模型标成废的 —— 而用户看到"不能看图"只会去换模型,
	// 根本不会想到是刚才那一下网络抖了。三档各自的处置完全不同:
	//   yes     能驱动手机
	//   no      只能拿来写文案(接口明确拒绝图片)
	//   unknown 重测一次再说
	VisionState string `json:"visionState"`
	VisionMsg   string `json:"visionMessage,omitempty"`
}

// Probe 自检一个模型配置:先测文本对话,通了再测看图。
func Probe(ctx context.Context, cfg Config) ProbeResult {
	switch {
	case strings.TrimSpace(cfg.BaseURL) == "":
		return ProbeResult{Stage: "model", Message: "没填接口地址"}
	case strings.TrimSpace(cfg.Model) == "":
		return ProbeResult{Stage: "model", Message: "没填模型名"}
	case strings.TrimSpace(cfg.APIKey) == "":
		return ProbeResult{Stage: "auth", Message: "没填 API Key"}
	}

	// 60 秒:自检是人在界面上等着的,不能用正式请求那个 180 秒的上限 ——
	// 真等三分钟没人会认为它还在测,只会以为界面卡死了。
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	start := time.Now()
	reply, res := chatOnce(ctx, cfg, []any{
		map[string]any{"role": "user", "content": "回复两个字:好的"},
	})
	res.LatencyMS = time.Since(start).Milliseconds()
	if !res.OK {
		return res
	}
	// 专训模型(autoglm-phone 那类)拿到不符合它 prompt 格式的问题会自言自语几千字,
	// 原样塞进界面会把那一格撑爆。连通性只关心"有没有回",内容截一小段就够。
	res.Reply = trimReply(reply)
	res.Stage = "done"
	res.Message = fmt.Sprintf("连通,%d 毫秒", res.LatencyMS)

	// ---- 看图测试 ----
	visReply, visRes := chatOnce(ctx, cfg, []any{
		map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "text", "text": "这张图是什么颜色?只回答一个颜色词。"},
			map[string]any{"type": "image_url", "image_url": map[string]any{"url": redSquareDataURL()}},
		}},
	})
	switch {
	case visRes.OK && (strings.Contains(visReply, "红") || strings.Contains(strings.ToLower(visReply), "red")):
		res.VisionState = "yes"
		res.VisionMsg = "支持看图"
	case visRes.OK:
		// 【最隐蔽的一种】:接口收下了图,模型却没看 —— 纯文本模型的典型表现。
		// 不报错但也不能用来驱动手机,必须如实说出来。
		res.VisionState = "no"
		res.VisionMsg = "接受了图片但没看懂(回答:" + trimReply(visReply) + ")—— 多半不是多模态模型,不能用来操作手机"
	case visRes.Stage == "quota" || visRes.Stage == "server" || visRes.Stage == "reach":
		// 限流 / 对方 5xx / 超时:这次没测出来,不代表模型不行。
		res.VisionState = "unknown"
		res.VisionMsg = "这次没测出来(" + visRes.Message + ")—— 过一会儿再测一次"
	default:
		res.VisionState = "no"
		res.VisionMsg = "不支持图片输入(" + visRes.Message + ")"
	}
	switch res.VisionState {
	case "yes":
		res.Message += " · 支持看图"
	case "no":
		res.Message += " · 不能看图"
	default:
		res.Message += " · 看图能力没测出来"
	}
	return res
}

// chatOnce 发一轮最小请求并把失败分类。
//
// 不复用 openaiClient:那边把非 200 拼成一句字符串,状态码就丢了 ——
// 而这里的全部价值就在于区分 401 和 404。
func chatOnce(ctx context.Context, cfg Config, messages []any) (string, ProbeResult) {
	body, _ := json.Marshal(map[string]any{"model": cfg.Model, "messages": messages})
	url := strings.TrimRight(cfg.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", ProbeResult{Stage: "reach", Message: "地址不合法: " + err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))

	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ProbeResult{Stage: "reach", Message: "超时(60 秒没有响应)—— 地址对吗?服务器能出网吗?"}
		}
		return "", ProbeResult{Stage: "reach", Message: "连不上: " + err.Error()}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", classify(resp.StatusCode, data)
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content   any    `json:"content"`
				Reasoning string `json:"reasoning_content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", ProbeResult{Stage: "protocol",
			Message: "返回的不是 OpenAI 兼容格式 —— 接口地址填对了吗?(收到: " + snippet(data) + ")"}
	}
	if len(out.Choices) == 0 {
		return "", ProbeResult{Stage: "protocol", Message: "模型没有返回任何内容: " + snippet(data)}
	}
	// content 可能是字符串,也可能是分片数组;推理模型还可能把话全说在 reasoning_content 里。
	text := contentText(out.Choices[0].Message.Content)
	if text == "" {
		text = out.Choices[0].Message.Reasoning
	}
	return text, ProbeResult{OK: true}
}

// classify 把 HTTP 状态码翻成"怎么修"。
func classify(code int, body []byte) ProbeResult {
	switch {
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return ProbeResult{Stage: "auth",
			Message: fmt.Sprintf("鉴权失败(%d)—— API Key 错了、过期了,或者粘贴时带了空格。%s", code, snippet(body))}
	// 【模型名写错不一定是 404】。真机实测:智谱回的是 400 + "modelCode:不存在",
	// 只按状态码分的话它会落进兜底桶,用户看到的是一句原始 JSON —— 而"模型名拼错"
	// 恰恰是最高频的配置错误之一。所以这里还要看响应内容。
	case mentionsModel(body) && (code == http.StatusBadRequest || code == http.StatusNotFound):
		return ProbeResult{Stage: "model",
			Message: "模型名不对 —— 要和服务商平台上的名字完全一致(大小写、连字符都算)。" + snippet(body)}
	case code == http.StatusNotFound:
		return ProbeResult{Stage: "model",
			Message: "404 —— 接口地址或模型名不对。地址填到 /v1 或 /v4 这一层(不要带 /chat/completions),模型名要和平台上的完全一致。" + snippet(body)}
	case code == http.StatusBadRequest:
		return ProbeResult{Stage: "request", Message: "400 —— 请求被对方拒绝(参数不合它的要求)。" + snippet(body)}
	case code == http.StatusTooManyRequests:
		return ProbeResult{Stage: "quota",
			Message: "429 —— 被限流或余额不足,配置本身没问题。" + snippet(body)}
	case code >= 500:
		return ProbeResult{Stage: "server",
			Message: fmt.Sprintf("模型服务端出错(%d),稍后再试。%s", code, snippet(body))}
	default:
		return ProbeResult{Stage: "http", Message: fmt.Sprintf("返回 %d: %s", code, snippet(body))}
	}
}

// mentionsModel 响应里在说"模型"这件事吗。
//
// 各家措辞不同,但都绕不开 model 这个词:
//
//	智谱     {"error":{"code":"1214","message":"modelCode:不存在"}}
//	OpenAI   The model 'x' does not exist
//	阿里      Model not exist
//
// 所以按关键词认,而不是给每家写一套规则 —— 规则那种写法每接一个新服务商就要加一条,
// 而漏了的那家表现成"报了一句看不懂的 JSON"。
func mentionsModel(body []byte) bool {
	s := strings.ToLower(string(body))
	return strings.Contains(s, "model") || strings.Contains(s, "模型")
}

// contentText 把 content 摊成文本(字符串 / 分片数组两种形态都认)。
func contentText(v any) string {
	switch c := v.(type) {
	case string:
		return c
	case []any:
		var sb strings.Builder
		for _, p := range c {
			if m, ok := p.(map[string]any); ok {
				if s, ok := m["text"].(string); ok {
					sb.WriteString(s)
				}
			}
		}
		return sb.String()
	}
	return ""
}

// visionProbeSize 测试图的边长。
//
// 【不能用小图】。最早这里是 8×8,结果智谱直接回 500,而且错误文案是
// "网络错误,请稍后重试" —— 完全看不出是图的问题。于是一个能好好看手机截图的
// autoglm-phone 被判成"不能看图",而它其实是专门训练来看屏幕的。
// 真机验证过:同一把 key、同一个模型,8×8 → 500;224×224 → 200 并准确答出"红色"。
// 224 是视觉模型常见的输入边长,各家都不会嫌它小。
const visionProbeSize = 224

// redSquareDataURL 生成一张纯红方图的 data URI(JPEG)。
//
// 现画而不是硬编码一串 base64:硬编码的图没人能一眼看出它是什么颜色,
// 而这个测试的判据恰恰是"模型说的颜色对不对" —— 图和判据必须在同一处能对上。
//
// 用 JPEG 而不是 PNG:我们真正喂给模型的截图就是 JPEG,测试形态和实际形态一致,
// 免得出现"测试通过、真跑起来因为编码不认而失败"。
func redSquareDataURL() string {
	n := visionProbeSize
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			img.Set(x, y, color.RGBA{R: 220, G: 20, B: 30, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, nil)
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// snippet 截一小段响应体给人看。整段贴出来会把界面撑爆,而错误信息通常在最前面。
func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if s == "" {
		return ""
	}
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// trimReply 截断模型回复。
//
// 按【符文】切而不是字节:中文一个字三字节,按字节切会把最后一个字劈成半个,
// 前端拿到就是一个乱码方块 —— 而这一格本来就是给人扫一眼用的。
func trimReply(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(空)"
	}
	r := []rune(s)
	if len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}
