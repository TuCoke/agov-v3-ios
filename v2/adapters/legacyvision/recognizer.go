// Package automation 图片识别→点击 与 多步 GUI Agent(可插拔识别器 + LLM)。
// 依赖 hub(取截图/下发/打点)与 proto(类型)。
package automation

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// agentEndpoint 是多步 Agent 的决策端点(/act),由 AUTOGO_V2_LLM_URL 推导。
var agentEndpoint string

// Match 识别结果(坐标归一化 0..1)。
type Match struct {
	Found bool
	X, Y  float64
	Label string
}

// Recognizer 可插拔识别器:传截图(JPEG)+指令,返回命中点。
type Recognizer interface {
	Name() string
	Locate(jpeg []byte, instruction string) (Match, error)
}

var recognizers = map[string]Recognizer{}

func registerRecognizer(r Recognizer) { recognizers[r.Name()] = r }

func getRecognizer(name string) Recognizer {
	if r, ok := recognizers[name]; ok {
		return r
	}
	return recognizers["stub"]
}

func init() {
	registerRecognizer(&StubRecognizer{})
	if url := os.Getenv("AUTOGO_V2_LLM_URL"); url != "" {
		registerRecognizer(&LLMRecognizer{Endpoint: url, Token: os.Getenv("AUTOGO_V2_LLM_TOKEN")})
		log.Printf("已启用 LLM 识别器: %s", url)
		agentEndpoint = os.Getenv("AUTOGO_V2_AGENT_URL")
		if agentEndpoint == "" {
			agentEndpoint = strings.Replace(url, "/locate", "/act", 1)
		}
		log.Printf("已启用 AI 多步执行: %s", agentEndpoint)
	}
}

// ---------- Stub:测闭环用,返回屏幕中点 ----------

type StubRecognizer struct{}

func (s *StubRecognizer) Name() string { return "stub" }
func (s *StubRecognizer) Locate(jpeg []byte, instruction string) (Match, error) {
	w, h := jpegSize(jpeg)
	log.Printf("[stub识别] 指令=%q 截图=%dx%d(%d字节) -> 返回中点", instruction, w, h, len(jpeg))
	return Match{Found: true, X: 0.5, Y: 0.5, Label: "[stub]中点"}, nil
}

// ---------- 通用 LLM 识别器(模型无关对接位)----------

type LLMRecognizer struct {
	Endpoint string
	Token    string
}

func (l *LLMRecognizer) Name() string { return "llm" }

func (l *LLMRecognizer) Locate(jpeg []byte, instruction string) (Match, error) {
	w, h := jpegSize(jpeg)
	reqBody, _ := json.Marshal(map[string]any{
		"instruction": instruction,
		"image_b64":   base64.StdEncoding.EncodeToString(jpeg),
		"width":       w,
		"height":      h,
	})
	req, err := http.NewRequest(http.MethodPost, l.Endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return Match{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if l.Token != "" {
		req.Header.Set("Authorization", "Bearer "+l.Token)
	}
	cli := &http.Client{Timeout: 30 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return Match{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return Match{}, fmt.Errorf("识别服务返回 %d: %s", resp.StatusCode, string(body))
	}
	var out struct {
		Found bool    `json:"found"`
		X     float64 `json:"x"`
		Y     float64 `json:"y"`
		Label string  `json:"label"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return Match{}, fmt.Errorf("解析识别结果失败: %v", err)
	}
	return Match{Found: out.Found, X: out.X, Y: out.Y, Label: out.Label}, nil
}

// jpegSize 解码 JPEG 头拿宽高(失败返回 0,0)。
func jpegSize(data []byte) (int, int) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}
