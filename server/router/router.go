// Package router 控制端命令路由(仿 agent 的 core 注册表)。
// main 只解析消息 → r.Dispatch;具体处理在 clientcmds.go 注册。加命令只加一条 route。
package router

import (
	"log"
	"sort"

	"autogov1/server/brain"
	"autogov1/server/hub"
	"autogov1/server/perm"
	"autogov1/server/proto"
	"autogov1/server/tasks"
)

type handler func(c *hub.Client, m *proto.ClientMsg)

// Router 持有 hub + brain/tasks 管理器,按消息类型分发到已注册的处理器。
type Router struct {
	h      *hub.Hub
	routes map[string]handler
	bm     *brain.Manager // MCP 执行(brain)任务的启动/停止/暂停
	tm     *tasks.Manager // 任务编排(脚本 × 内容 × 设备)
}

func New(h *hub.Hub) *Router {
	r := &Router{h: h, routes: map[string]handler{}, bm: brain.NewManager(), tm: tasks.New(h)}
	r.registerAll()
	r.checkPerms()
	return r
}

// checkPerms 启动时核对:每个 WS 命令都必须在 perm.WSCommand 里登记过。
//
// 【为什么要在启动时炸,而不是等运行时拒绝】。Dispatch 是默认拒绝的,
// 所以漏登记不会变成越权 —— 但会变成"这个功能点了没反应",
// 而且只有用户点到那一下才会发现。实测就这么漏了 14 个(yolo/findtap/
// flow_run/brain_* ...),是用户点 YOLO 时才暴露的。
//
// MCP 那一层早就有同样的自检(见 mcp/tools.go 的 add),WS 这层当时忘了加 ——
// 同一个道理只做了一半,漏的那一半就一定会出事。
func (r *Router) checkPerms() {
	var missing []string
	for name := range r.routes {
		if _, ok := perm.WSCommand[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		log.Fatalf("这些 WS 命令没有在 perm.WSCommand 里登记权限,加上再启动: %v\n"+
			"(不登记的话它们会被默认拒绝,表现为「点了没反应」)", missing)
	}
}

// TaskManager 供 main 接状态推送(OnChange → 广播给控制台)。
func (r *Router) TaskManager() *tasks.Manager { return r.tm }

// Dispatch 按 m.Type 分发,并在分发前做权限判断。
//
// 【这里是 WebSocket 这条路的执行点(PEP)】。三条入口各有一个:
// HTTP 在路由注册处、MCP 在工具中间件、WS 就是这里 —— 全都是"流量必经"的位置,
// 业务代码想绕也绕不过。
//
// 这条最容易被忽略:控制台上的点击、滑动、输入走的是 WebSocket,不走 HTTP。
// 只给 HTTP 加权限的话,只读角色在界面上照样能点手机 —— 前端把按钮禁用了没用,
// 按 F12 直接发一条 {"type":"cmd"} 就绕过去了。
func (r *Router) Dispatch(c *hub.Client, m *proto.ClientMsg) {
	fn := r.routes[m.Type]
	if fn == nil {
		return
	}
	id := c.Identity()

	// 【默认拒绝】:没在映射表里登记的命令一律不放行。
	// 新增命令时忘了登记,后果是"这个功能用不了"(有人会来报);
	// 反过来默认放行的话,后果是"谁都能用",而这个没人会发现。
	need, ok := perm.WSCommand[m.Type]
	if !ok {
		// 这条同时写服务端日志:未登记是【我们的疏漏】,得让运维看见,
		// 而不是只告诉那个碰巧撞上的用户。
		r.h.Logf(m.DeviceID, "warn", "命令 %q 未登记权限,已拒绝", m.Type)
		c.Deny(m.DeviceID, "这个操作还没有登记权限,已拒绝执行(%s)", m.Type)
		return
	}
	if !id.Can(need) {
		// 越权是用户自己的事,不抄送给同租户其他人,只回执给当事人。
		c.Deny(m.DeviceID, "你的角色(%s)没有这个权限:%s", perm.RoleName[id.Role], need)
		return
	}

	// 数据范围:能不能碰这些设备。批量命令里只要有一台不在范围内就整条拒绝 ——
	// 部分执行会让人以为全都发出去了,而实际漏了几台,这种偏差比直接失败更难发现。
	for _, dev := range append([]string{m.DeviceID}, m.DeviceIDs...) {
		if dev == "" {
			continue
		}
		if !r.canTouch(id, dev) {
			c.Deny(dev, "设备 %s 不在你的可操作范围内,整条命令已取消", dev)
			return
		}
	}
	fn(c, m)
}

// DeviceScope 由 main 注入:查设备的归属租户和分组,用于数据范围判断。
//
// 用回调而不是让 router 依赖 store —— router 是协议层,不该知道数据库长什么样;
// 这和 hub.TenantResolver、mcp.TenantGuard 是同一个做法。
var DeviceScope func(deviceID string) (tenantID, group string)

func (r *Router) canTouch(id perm.Identity, deviceID string) bool {
	if DeviceScope == nil {
		return false // 没接上解析器就一律拒绝,不留"忘了接线就全放行"的口子
	}
	tid, grp := DeviceScope(deviceID)
	return id.CanTouchDevice(tid, grp)
}

// fanout 把命令发给主设备 + 批量设备(每台复制一份)。返回下发台数。
func (r *Router) fanout(m *proto.ClientMsg, cmd *proto.Cmd) int {
	n := 0
	if m.DeviceID != "" {
		r.h.SendCmd(m.DeviceID, cmd)
		n++
	}
	for _, id := range m.DeviceIDs {
		if id == m.DeviceID { // 已发过,避免同一设备重复下发
			continue
		}
		cp := *cmd
		r.h.SendCmd(id, &cp)
		n++
	}
	return n
}
