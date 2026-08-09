// Package mcp 用 mark3labs/mcp-go 把服务端已有的设备能力暴露成 MCP 工具,
// 供任意 MCP 宿主(Claude Desktop / Cline / OpenClaw / 自研 client)+ 任意模型调用。
//
// 定位:这是「加的第二套入口」,与 router 的 task/agent/agentv2 并存,互不替换。
// 执行仍在手机;本包只是门面:把工具调用翻成 hub 已公开的方法
// (SendCmd / CaptureScreenshot / CaptureUITree / Devices),不触碰结果回流与状态逻辑。
// 协议与传输(版本协商 / 会话 / SSE / CORS / OAuth 元数据)全部交给 mcp-go;
// 换模型 = 换宿主/换模型,本包一行不用动。
package mcp

import (
	"net/http"
	"sync"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"autogov1/server/hub"
)

// Handler 建 MCP StreamableHTTP 处理器,挂到已有 mux 的 /mcp 即可用。
//
// 工具集按 ?tools= 动态选择,同一个进程同时服务不同需求的调用方:
//
//	/mcp                      全量 76 个(默认,既有调用方行为不变)
//	/mcp?tools=core           只 8 个核心
//	/mcp?tools=agent          core+app+vision(brain 用这个)
//	/mcp?tools=core,device    组名可自由组合
//
// 为什么要分:实测全量工具定义是 43KB / 约 16,500 token,而且**每轮决策都要重发**。
// 业界结论是接 MCP 平均让效果降约 9.5%,主因就是上下文被工具定义吃掉、注意力被稀释;
// MCP 官方客户端最佳实践也建议工具定义超过上下文 1%~5% 就切换策略。
//
// 每种组合的 server 懒建 + 缓存:注册一次可复用,不会每个请求都重建 76 个工具。
func Handler(h *hub.Hub) http.Handler {
	var (
		mu      sync.Mutex
		servers = map[string]http.Handler{}
	)
	get := func(key string) http.Handler {
		mu.Lock()
		defer mu.Unlock()
		if sv, ok := servers[key]; ok {
			return sv
		}
		s := mcpserver.NewMCPServer("autogov-mcp", "0.1.0",
			mcpserver.WithToolCapabilities(true),
			mcpserver.WithRecovery(),
		)
		registerTools(s, h, wantedGroups(key))
		// 无状态模式(WithStateLess):每个请求独立,便于自研 client 与 curl 冒烟;
		// 若某宿主必须用会话,去掉 WithStateLess(true) 即可,其余不动。
		sv := mcpserver.NewStreamableHTTPServer(s,
			mcpserver.WithEndpointPath("/mcp"),
			mcpserver.WithStateLess(true),
		)
		servers[key] = sv
		return sv
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		get(r.URL.Query().Get("tools")).ServeHTTP(w, r)
	})
}
