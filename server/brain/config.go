// Package brain 是"脑":输入一句自然语言 → 模型(OpenAI 兼容)规划/决策/反思 →
// 经 MCP 调设备工具 → 真机执行。方案 B(规划/决策/反思 三角色,仿 Mobile-Agent-v2)。
//
// 分层:model(模型,换模型只动这里)· bridge(MCP 工具桥)· agents(三角色)· orchestrator(循环)。
// 与 server 的 automation/agentv2 并存,不替换;动作全走 MCP 标准工具。
package brain

import (
	"bufio"
	"os"
	"strings"
)

// Config 运行配置:模型(OpenAI 兼容)+ MCP 端点。
type Config struct {
	APIKey   string // LLM_API_KEY
	BaseURL  string // LLM_BASE_URL(OpenAI 兼容,如 .../compatible-mode/v1)
	Model    string // LLM_MODEL(如 qwen3-vl-plus)
	MCPURL   string // MCP server 端点(默认 http://127.0.0.1:9091/mcp)
	MaxSteps int
}

// LoadEnvFile 读简单 KEY=VALUE 文件(如 llm.env)到环境变量;不覆盖已存在的。
func LoadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if _, exists := os.LookupEnv(k); !exists {
			_ = os.Setenv(k, v)
		}
	}
	return sc.Err()
}

// ConfigFromEnv 从环境变量拼配置。
func ConfigFromEnv() Config {
	c := Config{
		APIKey:   os.Getenv("LLM_API_KEY"),
		BaseURL:  os.Getenv("LLM_BASE_URL"),
		Model:    os.Getenv("LLM_MODEL"),
		MCPURL:   os.Getenv("MCP_URL"),
		MaxSteps: 15,
	}
	if c.MCPURL == "" {
		c.MCPURL = "http://127.0.0.1:9091/mcp"
	}
	return c
}
