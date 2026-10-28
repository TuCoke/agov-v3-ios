package app

import (
	"autogov1/v2/adapters/localdevice"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/legacyvision"
	"autogov1/v2/adapters/mcp"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/workflow/engine"
)

// kernel 本地内核的服务侧:hub + MCP + 给 APK 的本地 API。
//
// 三个东西都是【云控版原封不动的包】,这里只做装配和放行:
// 单机版只有一台设备、一个用户,不需要租户/权限那一套,把注入点填成"全放行"即可。
type kernel struct {
	deviceID string
	hubAddr  string
	apiAddr  string
	apiToken string

	h      *hub.Hub
	brain  *brain.Manager
	events *eventHub
}

func newKernel(deviceID, hubAddr, apiAddr, apiToken string) *kernel {
	return &kernel{
		deviceID: deviceID,
		hubAddr:  hubAddr,
		apiAddr:  apiAddr,
		apiToken: apiToken,
		h:        hub.New(),
		brain:    brain.NewManager(),
		events:   newEventHub(),
	}
}

func (k *kernel) start() error {
	if len(k.apiToken) < 16 {
		return fmt.Errorf("单机口令至少需要 16 个字符，拒绝匿名设备及 MCP 接入")
	}
	flows.ResolveApplication = func(ctx context.Context, device, input string) (string, bool) {
		return automation.ResolveOnDeviceContext(ctx, k.h, device, input)
	}
	// —— 放行:单机版没有租户和权限 ——
	//
	// 这些注入点在云控版由 store/perm 填(查库判归属);单机版就这一台设备、
	// 一个用户,填成全放行。【故意不去掉这些注入点】—— 它们是 hub/mcp 的对外契约,
	// 保持一致才能让这两个包在两个产品里是同一份源码。
	principal := localdevice.Principal(k.deviceID)
	mcp.Authorize = func(ctx context.Context, tool, device string) (bool, string) {
		p, ok := operation.PrincipalFromContext(ctx)
		need, known := perm.Tool[tool]
		return ok && known && p.TenantID == principal.TenantID && p.Can(string(need)) && (device == "" || device == k.deviceID), "单机身份或设备范围无效"
	}
	mcp.TenantGuard = func(ctx context.Context, device string) bool {
		p, ok := operation.PrincipalFromContext(ctx)
		return ok && p.TenantID == principal.TenantID && device == k.deviceID
	}
	mcp.TenantFromCtx = func(ctx context.Context) string { p, _ := operation.PrincipalFromContext(ctx); return p.TenantID }
	hub.TenantResolver = func(device string) string {
		if device == k.deviceID {
			return principal.TenantID
		}
		return ""
	}
	hub.DeviceScopeResolver = func(device string) (string, string) { return hub.TenantResolver(device), "" }

	// brain 的模型配置由 APK 随任务下发(见 api.go 的 /task),不查库、不落盘 ——
	// 内核是 shell 身份,读不到 App 私有目录;而把用户的 Key 写到 shell 能读的
	// 地方就等于半公开。所以这里【不注入 ResolveModel】,让 PickConfig 永远走
	// "调用方给全配置"那条路。
	brain.ResolveModel = nil

	mux := http.NewServeMux()
	// 设备腿:本机的 core.Session 连上来。
	mux.HandleFunc("/agent", k.handleAgent)
	// MCP:brain 通过它调设备能力。?tools=agent 只挂 agent 组(全量工具定义 43KB /
	// 约 16500 token,每轮决策都要重发,手机上更要省)。
	mcpHandler := mcp.Handler(k.h)
	mux.HandleFunc("/mcp", k.guard(func(w http.ResponseWriter, r *http.Request) { mcpHandler.ServeHTTP(w, r) }))

	ln, err := listenLoopback(k.hubAddr)
	if err != nil {
		return err
	}
	go func() {
		if err := http.Serve(ln, mux); err != nil {
			log.Printf("[hub] 本地 hub 退出: %v", err)
		}
	}()
	log.Printf("[hub] 本地 hub/MCP 已监听 %s", k.hubAddr)

	// 给 APK 的本地 API(状态/发任务/暂停/停止/事件流)
	api, err := listenLoopback(k.apiAddr)
	if err != nil {
		return err
	}
	go func() {
		if err := http.Serve(api, k.apiMux()); err != nil {
			log.Printf("[api] 本地 API 退出: %v", err)
		}
	}()
	log.Printf("[api] 本地 API 已监听 %s(token=%v)", k.apiAddr, k.apiToken != "")
	return nil
}

// mcpURL brain 要用的 MCP 端点。
//
// 只挂 agent 组:工具定义每轮决策都要重发,组越小上下文越省(业界结论是
// 工具定义超过上下文 1%~5% 就该切策略)。
func (k *kernel) mcpURL() string {
	return "http://" + k.hubAddr + "/mcp?tools=agent"
}

// listenLoopback 只绑回环。
//
// 【绝不绑 0.0.0.0】这个 API 能发任务、能拿截图。绑到全网就等于把这台手机
// 交给同一个 WiFi 下的任何人 —— 咖啡厅的 WiFi 里谁都能操作你的手机。
func listenLoopback(addr string) (net.Listener, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return nil, fmt.Errorf("单机服务必须绑定显式回环地址")
	}
	return net.Listen("tcp", addr)
}

// online 设备连上来了没有(APK 的 /status 用它判"内核就绪")。
func (k *kernel) online() bool {
	for _, d := range k.h.Snapshot("") {
		if d.ID == k.deviceID && d.Online {
			return true
		}
	}
	return false
}

// waitOnline 等自己的 session 连上本地 hub。
//
// 【为什么要等】发任务时 brain 第一步就要截图,而那要设备在线。启动后 APK 可能
// 立刻就发任务过来(用户点得快),这时 session 可能还在建。等一小会儿比直接
// 报"设备不在线"好 —— 后者会让用户以为激活失败。
func (k *kernel) waitOnline(d time.Duration) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if k.online() {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return k.online()
}
