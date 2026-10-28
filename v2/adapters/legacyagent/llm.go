package agentv2

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// 服务端直接调 LLM(OpenAI 兼容 /chat/completions),读 env:
//
//	LLM_API_KEY / LLM_BASE_URL(如 .../compatible-mode/v1)/ LLM_MODEL
func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// Enabled 报告是否配置了 LLM(未配则 agentv2 不可用)。
func Enabled() bool { return os.Getenv("LLM_API_KEY") != "" }

// chat 发一次(可带截图的)对话补全,返回文本。jpeg 为空则纯文本(规划用)。
func chat(system, user string, jpeg []byte) (string, error) {
	apiKey := os.Getenv("LLM_API_KEY")
	baseURL := strings.TrimRight(env("LLM_BASE_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1"), "/")
	model := env("LLM_MODEL", "qwen3-vl-plus")
	if apiKey == "" {
		return "", fmt.Errorf("未配置 LLM_API_KEY")
	}

	content := []any{}
	if jpeg != nil {
		content = append(content, map[string]any{
			"type":      "image_url",
			"image_url": map[string]any{"url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpeg)},
		})
	}
	content = append(content, map[string]any{"type": "text", "text": user})

	msgs := []any{}
	if system != "" {
		msgs = append(msgs, map[string]any{"role": "system", "content": system})
	}
	msgs = append(msgs, map[string]any{"role": "user", "content": content})

	body, _ := json.Marshal(map[string]any{"model": model, "temperature": 0, "messages": msgs})
	req, err := http.NewRequest(http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := (&http.Client{Timeout: 40 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("解析 LLM 响应失败")
	}
	return out.Choices[0].Message.Content, nil
}

// extractJSON 从模型输出里抠出第一个 {...} 或 [...](去 markdown 围栏)。
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	lb, la := strings.Index(s, "{"), strings.Index(s, "[")
	start := lb
	if la >= 0 && (lb < 0 || la < lb) {
		start = la
	}
	if start < 0 {
		return s
	}
	open, close := byte('{'), byte('}')
	if s[start] == '[' {
		open, close = '[', ']'
	}
	depth := 0
	for i := start; i < len(s); i++ {
		if s[i] == open {
			depth++
		} else if s[i] == close {
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s[start:]
}
