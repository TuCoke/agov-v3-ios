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
	"context"
	"net/http"
	"sync"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"autogov1/v2/adapters/agentws"
)

// Authorize 由 main 注入:判断当前身份能不能调这个工具、能不能碰这台设备。
//
// 用回调而不是让 mcp 包直接依赖 perm/store —— 本包是【门面】,
// 它只该知道"有个地方能回答允不允许",不该知道权限矩阵和数据库长什么样。
// 这和 TenantGuard、hub.TenantResolver 是同一个路子。
//
// 返回 (false, 原因) 时,原因会原样回给调用方,所以措辞要经得起外传:
// 不能泄露"这台设备确实存在"这类信息。
var Authorize func(ctx context.Context, toolName, deviceID string) (bool, string)

// authMiddleware 是【MCP 这条路上唯一的授权执行点(PEP)】。
//
// 所有工具调用都经过它,包括那些没有包 withDevice 的 —— 这正是它存在的意义。
// 改造前 77 个工具里有 76 个包了守卫、tap_by_vision 漏了,于是任何人猜中
// device_id 就能截图并点击别人的手机。靠"记得加"必然会再漏第二次;
// 放在这里之后,新工具想绕都绕不过。
//
// 没注入 Authorize 时【一律拒绝】,不留"忘了接线就全放行"的口子。
func authMiddleware(next mcpserver.ToolHandlerFunc) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if Authorize == nil {
			return mcp.NewToolResultError("服务端未就绪"), nil
		}
		ok, why := Authorize(ctx, r.Params.Name, r.GetString("device_id", ""))
		if !ok {
			return mcp.NewToolResultError(why), nil
		}
		return next(ctx, r)
	}
}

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
			// 授权拦在【框架层】,不靠每个工具自己包一层守卫。
			//
			// 这条不是洁癖:改之前 77 个工具里有 76 个包了 withDevice、tap_by_vision
			// 漏了,于是任何人只要猜中 device_id 就能截图并点击别人的手机
			// (device id 是手机序列号,xiaomi14 这种本来就好猜)。
			// 靠"记得加"必然会再漏第二次 —— 放在这里,新工具想绕都绕不过。
			mcpserver.WithToolHandlerMiddleware(func(next mcpserver.ToolHandlerFunc) mcpserver.ToolHandlerFunc {
				return authMiddleware(capabilityMiddleware(h)(controlMiddleware(h)(next)))
			}),
		)
		registerTools(func(tool mcp.Tool, handler mcpserver.ToolHandlerFunc) { s.AddTool(tool, handler) }, h, wantedGroups(key))
		// 无状态模式(WithStateLess):每个请求独立,便于自研 client 与 curl 冒烟;
		// 若某宿主必须用会话,去掉 WithStateLess(true) 即可,其余不动。
		sv := mcpserver.NewStreamableHTTPServer(s,
			mcpserver.WithEndpointPath("/mcp"),
			mcpserver.WithStateLess(true),
		)
		servers[key] = sv
		// 当前处理器为无状态模式，缓存淘汰不影响正在处理的请求。
		if len(servers) > 64 {
			for cached := range servers {
				if cached != key {
					delete(servers, cached)
					break
				}
			}
		}
		return sv
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("tools")
		if len(query) > 4096 {
			http.Error(w, "工具集参数过长", http.StatusBadRequest)
			return
		}
		get(canonicalToolset(query)).ServeHTTP(w, r)
	})
}
