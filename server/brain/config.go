// Package brain 是"脑":输入一句自然语言 → 模型(OpenAI 兼容)规划/决策/反思 →
// 经 MCP 调设备工具 → 真机执行。方案 B(规划/决策/反思 三角色,仿 Mobile-Agent-v2)。
//
// 分层:model(模型,换模型只动这里)· bridge(MCP 工具桥)· agents(三角色)· orchestrator(循环)。
// 与 server 的 automation/agentv2 并存,不替换;动作全走 MCP 标准工具。
package brain

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
)

// Config 运行配置:模型(OpenAI 兼容)+ MCP 端点。
type Config struct {
	APIKey   string // LLM_API_KEY
	BaseURL  string // LLM_BASE_URL(OpenAI 兼容,如 .../compatible-mode/v1)
	Model    string // LLM_MODEL(如 qwen3-vl-plus)
	MCPURL   string // MCP server 端点(默认 http://127.0.0.1:9091/mcp)
	MaxSteps int

	// Label 是这条配置在界面上的名字(「手机专训」之类),只用于日志和回执。
	// 日志里只写 API 模型名的话,同一个模型配了两条(不同 key/不同端点)就分不清用的哪条。
	Label string
}

// ModelRef 一个可用的模型端点。由注入方(main)查库后返回。
type ModelRef struct {
	ID      string
	Name    string
	APIKey  string
	BaseURL string
	Model   string
}

// ResolveModel 由 main 注入:按(租户, 模型 id)取配置。
//
// 【为什么是注入而不是直接 import store】:brain 是"脑",它只该关心模型怎么调,
// 不该知道配置存在 MySQL 里还是文件里。命令行版(cmd/brain)根本没有数据库,
// 直接依赖 store 会让它编不过。这和 agent 那边 core.EndpointsSnapshot 是同一个手法。
var ResolveModel func(tenantID, modelID string) (ModelRef, error)

// PickConfig 取一次任务该用的模型配置。
//
// 【点名的模型取不到时必须报错,绝不悄悄回落】。悄悄换一条的后果是:
// 用户在对话里选了 A、界面上显示 A、日志里写着 A,实际跑的是 B ——
// 效果对不上而毫无线索。宁可让这次任务失败在启动那一刻。
//
// 没点名(modelID 为空)才允许回落:注入方给不出默认模型时退回 llm.env,
// 这是为了让"没接数据库的本地开发 / 命令行版"照样能跑。
func PickConfig(tenantID, modelID string) (Config, error) {
	base := ConfigFromEnv() // MCPURL / MaxSteps 仍来自环境,它们不是"模型"的属性

	if ResolveModel != nil {
		ref, err := ResolveModel(tenantID, modelID)
		if err == nil {
			base.APIKey, base.BaseURL, base.Model, base.Label = ref.APIKey, ref.BaseURL, ref.Model, ref.Name
			return base, nil
		}
		if strings.TrimSpace(modelID) != "" {
			return Config{}, err
		}
		// 没点名 + 取不到 → 往下走 llm.env 兜底。err 在这里被吞掉是有意的:
		// 库里一条都没配时,回落成功比报"还没有配置任何模型"更有用。
	}

	if base.APIKey == "" || base.BaseURL == "" || base.Model == "" {
		return Config{}, errNoModel
	}
	if base.Label == "" {
		base.Label = base.Model
	}
	return base, nil
}

var errNoModel = errors.New("还没有配置可用的模型 —— 到「模型管理」里加一个,或在服务端放 llm.env")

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

// defaultMaxSteps 一个任务最多走多少步。
//
// 100 是照官方 Open-AutoGLM 来的(main.py:429 `os.getenv("PHONE_AGENT_MAX_STEPS", "100")`,
// agent.py:20 `max_steps: int = 100`)。
//
// 原来是 15,那是当初给通用模型(glm-4.6v)定的止损线 —— 它每步慢、又容易跑飞,
// 早点掐掉省钱。换成专训模型后这个值成了枷锁:真机上「搜索美食,下滑看 10 个视频
// 并看每个的热评」这种任务,每个视频光是"下滑+点评论+读+返回"就要 3~4 步,
// 10 个要 30~40 步,15 步连一半都到不了,日志里只留下一句
// "超过最大步数(15)未完成" —— 看着像模型不听话,其实是我们把闸门关小了。
const defaultMaxSteps = 100

// ConfigFromEnv 从环境变量拼配置。
func ConfigFromEnv() Config {
	c := Config{
		APIKey:   os.Getenv("LLM_API_KEY"),
		BaseURL:  os.Getenv("LLM_BASE_URL"),
		Model:    os.Getenv("LLM_MODEL"),
		MCPURL:   os.Getenv("MCP_URL"),
		MaxSteps: envInt("BRAIN_MAX_STEPS", defaultMaxSteps),
	}
	if c.MCPURL == "" {
		c.MCPURL = "http://127.0.0.1:9091/mcp"
	}
	return c
}

// envInt 读整数环境变量;没设或不是正整数就用默认值。
//
// 不接受 0 和负数:那种写法多半是笔误(或者 "" 被当成 0),
// 而 MaxSteps=0 会让任务一步都不走就"完成",这种失败最难查。
func envInt(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}
