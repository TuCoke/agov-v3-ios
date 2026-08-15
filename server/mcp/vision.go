package mcp

import (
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

// ResolveVision 由 main 注入:从模型库里取一套可用的视觉模型配置。
//
// 【为什么是注入】:mcp 是工具层,不该知道配置存在数据库里 —— 那会让它
// 反向依赖持久层。没注入(或库里没配)时回落到 LLM_* 环境变量,
// 本地开发和命令行版照样能用。
//
// 【局限】:这里拿不到"这次是哪个租户在调",所以取的是公共/首个模型,
// 而不是各租户自己配的那个。要按租户分,得把身份从 MCP 会话一路传进工具实现。
var ResolveVision func() (base, key, model string, ok bool)

// visionLocate 用 OpenAI 兼容多模态模型(如 qwen3-vl)在截图里定位 target,
// 返回归一化坐标(0..1)。found=false 表示模型认为屏幕上没有该目标。
func visionLocate(ctx context.Context, jpeg []byte, target string) (found bool, x, y float64, err error) {
	var base, key, model string
	if ResolveVision != nil {
		if b, k, m, ok := ResolveVision(); ok {
			base, key, model = b, k, m
		}
	}
	if base == "" || key == "" || model == "" {
		base, key, model = os.Getenv("LLM_BASE_URL"), os.Getenv("LLM_API_KEY"), os.Getenv("LLM_MODEL")
	}
	if base == "" || key == "" || model == "" {
		return false, 0, 0, fmt.Errorf("还没有配置可用的模型 —— 到控制台「模型」页里加一个")
	}
	base = strings.TrimRight(base, "/")
	const sys = `你是精准的手机界面定位助手。给你一张手机截图和一个目标描述,请找到目标在截图中的中心位置。
只输出一行 JSON:{"found":true,"x":0.xx,"y":0.xx},坐标为归一化 0..1(x=距左边比例,y=距顶端比例)。
若截图里确实没有该目标,输出 {"found":false}。不要输出任何多余内容。`

	dataURL := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpeg)
	reqBody, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []any{
			map[string]any{"role": "system", "content": sys},
			map[string]any{"role": "user", "content": []any{
				map[string]any{"type": "text", "text": "目标:" + target},
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": dataURL}},
			}},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(reqBody))
	if err != nil {
		return false, 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := (&http.Client{Timeout: 40 * time.Second}).Do(req)
	if err != nil {
		return false, 0, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return false, 0, 0, fmt.Errorf("视觉模型返回 %d: %s", resp.StatusCode, string(data))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if e := json.Unmarshal(data, &out); e != nil || len(out.Choices) == 0 {
		return false, 0, 0, fmt.Errorf("解析视觉响应失败")
	}
	return parseLocate(out.Choices[0].Message.Content)
}

var jsonObjRe = regexp.MustCompile(`\{[^{}]*\}`)

// parseLocate 从模型输出里抠出 {found,x,y}(容忍 ```json 包裹或前后废话);
// 对偶发的 0..1000 量纲做一次归一化兜底。
func parseLocate(s string) (bool, float64, float64, error) {
	m := jsonObjRe.FindString(s)
	if m == "" {
		return false, 0, 0, fmt.Errorf("视觉输出无 JSON: %s", strings.TrimSpace(s))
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
