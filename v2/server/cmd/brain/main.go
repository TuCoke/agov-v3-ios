// 命令行版"脑":读 llm.env → 连 MCP → 输入一句话 → 规划/决策/反思循环驱动真机。
// 用法: go run ./cmd/brain -device <设备id> [-env llm.env] [-mcp http://127.0.0.1:9091/mcp]
package main

import (
	_ "autogov1/v2/adapters/models"
	_ "autogov1/v2/business/workflows"
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"autogov1/v2/core/ai"
)

func main() {
	envPath := flag.String("env", "../llm.env", "模型配置文件(KEY=VALUE)")
	mcpURL := flag.String("mcp", "", "MCP 端点(默认取 MCP_URL 或 http://127.0.0.1:9091/mcp)")
	deviceID := flag.String("device", "", "目标设备 id(骨架阶段必填)")
	// 连本地宽松模式的服务端可以不填;连公网(AUTOGO_V2_STRICT=1)必须填,
	// 否则 MCP 每个工具都会以"设备不存在或无权访问"回绝 —— 那台设备不属于"匿名"。
	token := flag.String("token", "", "身份 token(公网/严格模式必填;本地宽松模式可留空)")
	flag.Parse()

	if err := brain.LoadEnvFile(*envPath); err != nil {
		fmt.Fprintf(os.Stderr, "警告:读取 %s 失败: %v(改从环境变量取)\n", *envPath, err)
	}
	cfg := brain.ConfigFromEnv()
	if *mcpURL != "" {
		cfg.MCPURL = *mcpURL
	}
	if cfg.APIKey == "" || cfg.BaseURL == "" || cfg.Model == "" {
		fmt.Fprintln(os.Stderr, "缺少 LLM_API_KEY / LLM_BASE_URL / LLM_MODEL(检查 llm.env)")
		os.Exit(1)
	}
	if *deviceID == "" {
		fmt.Fprintln(os.Stderr, "请用 -device 指定设备 id(骨架阶段;以后自动选在线设备)")
		os.Exit(1)
	}

	ctx := context.Background()
	bridge, err := brain.NewMCPBridge(ctx, cfg.MCPURL, *token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "连接 MCP 失败: %v\n", err)
		os.Exit(1)
	}
	defer bridge.Close()

	model := brain.NewOpenAIClient(cfg.BaseURL, cfg.APIKey, cfg.Model)
	b := brain.New(cfg, model, bridge, func(kind, msg string) { fmt.Printf("  [%s] %s\n", kind, msg) })

	fmt.Printf("已连接 MCP %s,设备 %s。输入任务(空行退出):\n", cfg.MCPURL, *deviceID)
	sc := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !sc.Scan() {
			break
		}
		goal := strings.TrimSpace(sc.Text())
		if goal == "" {
			break
		}
		if err := b.Run(ctx, brain.Task{Goal: goal, DeviceID: *deviceID}); err != nil {
			fmt.Printf("任务结束: %v\n", err)
		} else {
			fmt.Println("任务完成 ✅")
		}
	}
}
