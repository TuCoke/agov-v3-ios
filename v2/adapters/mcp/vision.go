package mcp

import (
	"autogov1/v2/adapters/agentws"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// ResolveVision 仅供没有租户上下文的本地程序使用。
var ResolveVision func() (base, key, model string, ok bool)

// ResolveVisionContext 按本次可信身份解析模型；配置后禁止回落到全局凭据。
var ResolveVisionContext func(context.Context) (base, key, model string, ok bool)

// LocateTarget 供兼容入口复用同一套租户模型解析和视觉定位，不另读全局模型配置。
func LocateTarget(ctx context.Context, jpeg []byte, target string) (bool, float64, float64, error) {
	if strings.TrimSpace(target) == "" {
		return false, 0, 0, fmt.Errorf("识别目标不能为空")
	}
	return visionLocate(ctx, jpeg, target)
}

// visionAsk 发一次「截图 + 系统提示 + 用户文本」给 OpenAI 兼容多模态模型(如 qwen3-vl),
// 返回原始 content。定位 / 弹窗判断都复用它,HTTP 组装只写一遍。
// DeviceVisionAsk 在服务端启动时装配；传入设备 ID，不把图片带回服务器。
var DeviceVisionAsk func(context.Context, string, string, string) (string, error)

func visionScreenshot(ctx context.Context, h *hub.Hub, id string) ([]byte, error) {
	if DeviceVisionAsk != nil {
		return nil, nil
	}
	return h.CaptureScreenshot(id, 8*time.Second)
}
func LocateDeviceTarget(ctx context.Context, device, target string) (bool, float64, float64, error) {
	if DeviceVisionAsk == nil {
		return false, 0, 0, fmt.Errorf("手机模型通道未装配")
	}
	return visionLocate(ctx, nil, target, device)
}
func visionAsk(ctx context.Context, jpeg []byte, sys, user string, device ...string) (string, error) {
	if len(device) > 0 && DeviceVisionAsk != nil {
		return DeviceVisionAsk(ctx, device[0], sys, user)
	}
	var base, key, model string
	if ResolveVisionContext != nil {
		var ok bool
		base, key, model, ok = ResolveVisionContext(ctx)
		if !ok || base == "" || key == "" || model == "" {
			return "", fmt.Errorf("当前身份没有可用的视觉模型")
		}
	} else if ResolveVision != nil {
		if b, k, m, ok := ResolveVision(); ok {
			base, key, model = b, k, m
		}
	}
	if ResolveVisionContext == nil && (base == "" || key == "" || model == "") {
		base, key, model = os.Getenv("LLM_BASE_URL"), os.Getenv("LLM_API_KEY"), os.Getenv("LLM_MODEL")
	}
	if base == "" || key == "" || model == "" {
		return "", fmt.Errorf("还没有配置可用的模型 —— 到控制台「模型」页里加一个")
	}
	base = strings.TrimRight(base, "/")
	dataURL := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpeg)
	reqBody, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []any{
			map[string]any{"role": "system", "content": sys},
			map[string]any{"role": "user", "content": []any{
				map[string]any{"type": "text", "text": user},
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": dataURL}},
			}},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(reqBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := (&http.Client{Timeout: 40 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("视觉模型返回 HTTP %d", resp.StatusCode)
	}
	const maxResponse = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil || len(data) > maxResponse {
		return "", fmt.Errorf("视觉模型响应读取失败或超过限制")
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if e := json.Unmarshal(data, &out); e != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("解析视觉响应失败")
	}
	return out.Choices[0].Message.Content, nil
}

// visionLocate 在截图里定位 target,返回归一化坐标(0..1)。
// found=false 表示模型认为屏幕上没有该目标。
func visionLocate(ctx context.Context, jpeg []byte, target string, device ...string) (found bool, x, y float64, err error) {
	// 【为什么允许它先说话】原本写的是"不要输出任何多余内容",模型不听 ——
	// 真机上它回"我需要先关闭这个弹窗…我应该点击「暂不升级」",判断完全正确,
	// 却一个 JSON 都没有,兜底当场失效。这类模型(GLM 系尤其)天生要先解释再给答案,
	// 硬压格式压不住。照 Open-AutoGLM 的做法:让它想,但【最后一行必须是 JSON】,
	// 我们用正则从末尾取 —— 顺着模型的习惯走,比跟它较劲可靠。
	const sys = `你是精准的手机界面定位助手。给你一张手机截图和一个目标描述,请找到目标在截图中的中心位置。

可以先简短说明你的判断,但【最后一行必须是一个 JSON】,格式二选一:
{"found":true,"x":0.xx,"y":0.xx}   ← 找到了,坐标归一化 0..1(x=距左边比例,y=距顶端比例)
{"found":false}                    ← 截图里确实没有这个目标

最后一行只放 JSON 本身,不要加反引号、不要加解释。`
	content, err := visionAsk(ctx, jpeg, sys, "目标:"+target, device...)
	if err != nil {
		return false, 0, 0, err
	}
	return parseLocate(content)
}

// visionBlocker 判断截图上有没有【与当前任务无关的】弹窗/插屏挡住了操作;
// 有就返回它的关闭按钮归一化坐标(found=true)。这是 AI 兜底的第一道:先清障。
//
// 【只认"关闭/稍后"类按钮,不碰任务本身的对话框】—— 任务相关的框(如"从相册选择"
// 底部弹层、给相册授权)有的是"确定/允许"这类前进按钮,不该被当弹窗关掉;
// 提示词只让它找「稍后再说/以后再说/取消/关闭/我知道了/跳过/×」这类【放弃】按钮,
// 天然避开了任务对话框。
func visionBlocker(ctx context.Context, jpeg []byte, goal string, device ...string) (found bool, x, y float64, err error) {
	const sys = `你是手机自动化的"弹窗守卫"。看这张截图,判断有没有【与当前任务无关的】东西挡住了操作 ——
比如:版本更新提示、广告/活动插屏、评分引导、"开启通知"引导、与任务无关的推广浮层等。
判定只认这一类【可以直接放弃掉】的干扰,它们通常带这样的按钮:
「稍后再说」「以后再说」「取消」「关闭」「跳过」「我知道了」「×」。
注意:任务本身的对话框(如相册选择、给应用授权照片访问)【不算】无关弹窗,不要去关它。

可以先简短说明你看到了什么,但【最后一行必须是一个 JSON】,格式二选一:
{"found":true,"x":0.xx,"y":0.xx}   ← 有无关弹窗,坐标是它那个【放弃类按钮】的中心,归一化 0..1
{"found":false}                    ← 没有无关弹窗(屏幕就是任务该有的界面,
                                      即使我要找的目标此刻不在,也算"没有无关弹窗")

最后一行只放 JSON 本身,不要加反引号、不要加解释。`
	content, err := visionAsk(ctx, jpeg, sys, "当前任务:"+goal, device...)
	if err != nil {
		return false, 0, 0, err
	}
	return parseLocate(content)
}

var jsonObjRe = regexp.MustCompile(`\{[^{}]*\}`)

// parseLocate 从模型输出里抠出 {found,x,y}(容忍 ```json 包裹或前后废话);
// 对偶发的 0..1000 量纲做一次归一化兜底。
func parseLocate(s string) (bool, float64, float64, error) {
	// 取【最后一个】JSON,不是第一个。
	//
	// 模型被允许先思考再给答案,而思考里常常会复述一遍格式示例
	// ("我应该输出 {"found":false} 还是…"),取第一个就会把示例当成答案。
	// 约定是"最后一行才是结论",解析也照这个约定来。
	all := jsonObjRe.FindAllString(s, -1)
	m := ""
	if len(all) > 0 {
		m = all[len(all)-1]
	}
	if m == "" {
		// 【必须截断】模型不守格式时会回一整段自然语言独白(真机上见过好几百字),
		// 这段原文会顺着错误一路进设备日志、再推到控制台的日志流里 ——
		// 一次失败刷掉半屏,后面真正有用的步骤日志全被挤没了。
		// 留个开头够判断"它到底回了什么"就行。
		return false, 0, 0, fmt.Errorf("视觉输出无 JSON: %s", ellipsis(strings.TrimSpace(s), 120))
	}
	var r struct {
		Found bool    `json:"found"`
		X     float64 `json:"x"`
		Y     float64 `json:"y"`
	}
	if err := json.Unmarshal([]byte(m), &r); err != nil {
		return false, 0, 0, err
	}
	if r.X > 1 {
		r.X /= 1000
	}
	if r.Y > 1 {
		r.Y /= 1000
	}
	r.X = clamp01(r.X)
	r.Y = clamp01(r.Y)
	return r.Found, r.X, r.Y, nil
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ellipsis 按【字符】而不是字节截断,超出补省略号。
//
// 必须按字符切:模型回的是中文,按字节切会把一个 UTF-8 字符劈成两半,
// 日志里出现乱码方块 —— 本来就是在排查"模型回了什么",再糊一层就没法看了。
func ellipsis(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
