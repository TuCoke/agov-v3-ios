// Package mcp 用 mark3labs/mcp-go 把服务端已有的设备能力暴露成 MCP 工具,
// 供任意 MCP 宿主(Claude Desktop / Cline / 自研 client)+ 任意模型调用。
//
// 定位:这是「加的第二套入口」,与 router 的 task/agent/agentv2 并存,互不替换。
// 执行仍在手机;本包只是门面:把工具调用翻成 hub 已公开的方法
// (SendCmd / CaptureScreenshot / CaptureUITree / Devices),不触碰结果回流与状态逻辑。
// 协议与传输(版本协商 / 会话 / SSE / CORS / OAuth 元数据)全部交给 mcp-go;
// 换模型 = 换宿主/换模型,本包一行不用动。
package mcp

import (
	"net/http"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"autogov1/server/hub"
)

// Handler 建一个 MCP StreamableHTTP 处理器,挂到已有 mux 的 /mcp 即可用。
//
// 无状态模式(WithStateLess):每个请求独立,便于自研 client 与 curl 冒烟;
// 若某宿主必须用会话,去掉 WithStateLess(true) 即可,其余不动。
func Handler(h *hub.Hub) http.Handler {
	s := mcpserver.NewMCPServer("autogov-mcp", "0.1.0",
		mcpserver.WithToolCapabilities(true),
		mcpserver.WithRecovery(),
	)
	registerTools(s, h)
	return mcpserver.NewStreamableHTTPServer(s,
		mcpserver.WithEndpointPath("/mcp"),
		mcpserver.WithStateLess(true),
	)
}
