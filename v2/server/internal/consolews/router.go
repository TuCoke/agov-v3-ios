// Package router 控制端命令路由(仿 agent 的 core 注册表)。
// main 只解析消息 → r.Dispatch;具体处理在 clientcmds.go 注册。加命令只加一条 route。
package router

import (
	"context"
	"errors"
	"log"
	"sort"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/capability"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/execution/tasks"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"
)

type handler func(c *hub.Client, m *proto.ClientMsg)

// Router 持有 hub + brain/tasks 管理器,按消息类型分发到已注册的处理器。
type Router struct {
	// AuthorizeClient 在等待控制权之后重新核对连接身份，由云端装配注入。
	AuthorizeClient func(context.Context, *hub.Client) bool
	RecordRequest   func(context.Context, *hub.Client, *proto.ClientMsg) error
	// ClassOf 查能力的执行类别,由云端装配注入(读能力契约)。
	// 未注入或未登记时按旧规则推导,不能让新命令落到错误的通道上。
	ClassOf func(command string) capability.Class
	Queue   *dispatch.Queue
	h       *hub.Hub
	routes  map[string]handler
	bm      *brain.Manager // MCP 执行(brain)任务的启动/停止/暂停
	tm      *tasks.Manager // 任务编排(脚本 × 内容 × 设备)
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

func (r *Router) BrainManager() *brain.Manager { return r.bm }

// StopBackground 在服务关闭时停止后台编排；设备连接随后关闭以解除网络等待。
func (r *Router) StopBackground() {
	r.bm.StopAll()
	for _, job := range r.tm.Jobs() {
		r.tm.Stop(job.ID)
	}
}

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
	if manualMessage(m) && r.h.Controls != nil {
		if m.Cmd != nil && !allowInner(c, m.DeviceID, m.Cmd.Cmd) {
			return
		}
		ids := append([]string{m.DeviceID}, m.DeviceIDs...)
		for _, device := range ids {
			if device != "" {
				if r.Queue != nil {
					if err := r.Queue.CancelDeviceRequests(id, DeviceScope, device); err != nil {
						c.Deny(device, "设备任务取消失败，操作已取消")
						return
					}
				}
				r.bm.Stop(device)
				r.tm.TakeOver(device)
			}
		}
		owner := c.ControlID()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		release, err := r.h.Controls.Manual(ctx, ids, id.TenantID, owner, 2*time.Second)
		defer cancel()
		if err != nil {
			c.Deny(m.DeviceID, "设备正在结束原控制会话，请稍后重试")
			return
		}
		defer release()
		if r.AuthorizeClient != nil && !r.AuthorizeClient(ctx, c) {
			c.Close()
			return
		}
		for _, device := range ids {
			if device != "" && !r.canTouch(id, device) {
				c.Deny(device, "设备范围已变化，操作已取消")
				return
			}
		}
		r.invoke(fn, c, m)
		if m.Cmd != nil && m.Cmd.Cmd == "touch" && m.Cmd.Action == 1 {
			for _, device := range ids {
				r.h.Controls.EndManual(device, owner)
			}
		}
		return
	}
	r.invoke(fn, c, m)
}

func (r *Router) invoke(fn handler, c *hub.Client, m *proto.ClientMsg) {
	if r.RecordRequest != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := r.RecordRequest(ctx, c, m)
		cancel()
		if err != nil {
			if m.Cmd != nil && m.Cmd.Cmd == "touch" && m.Cmd.Action == 1 && (m.Type == "cmd" || m.Type == "batch") {
				// 审计故障不能让已经按下的触摸一直悬挂；只允许必要的释放，不启动新动作。
				seen := map[string]bool{}
				for _, device := range append([]string{m.DeviceID}, m.DeviceIDs...) {
					if device == "" || seen[device] || DeviceScope == nil {
						continue
					}
					seen[device] = true
					tenant, _ := DeviceScope(device)
					if tenant == c.Tenant() && r.canTouch(c.Identity(), device) {
						_ = r.h.SendCmdResult(device, m.Cmd)
					}
				}
				c.Deny(m.DeviceID, "审计暂不可写入，已尝试必要的触摸释放，其余操作停止")
				return
			}
			c.Deny(m.DeviceID, "操作记录暂不可写入，未开始新的操作")
			return
		}
		if need, ok := perm.WSCommand[m.Type]; ok && need != perm.DeviceView {
			// 审计写入可能等待数据库，不能继续沿用等待前的授权结果。
			guardCtx, guardCancel := context.WithTimeout(context.Background(), 2*time.Second)
			valid := r.AuthorizeClient == nil || r.AuthorizeClient(guardCtx, c)
			guardCancel()
			if !valid {
				c.Close()
				return
			}
			for _, device := range append([]string{m.DeviceID}, m.DeviceIDs...) {
				if device != "" && !r.canTouch(c.Identity(), device) {
					c.Deny(device, "设备范围已变化，未执行操作")
					return
				}
			}
		}
	}
	fn(c, m)
}

func manualMessage(m *proto.ClientMsg) bool {
	switch m.Type {
	case "cmd", "batch":
		if m.Cmd == nil {
			return false
		}
		need, known := perm.DeviceCommand[m.Cmd.Cmd]
		return known && need != perm.DeviceView
	case "ui_click", "launch", "open_url", "start_activity":
		return true
	case "findtap":
		return m.Tap
	}
	return false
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
func (r *Router) fanout(c *hub.Client, m *proto.ClientMsg, cmd *proto.Cmd) int {
	n := 0
	seen := map[string]bool{}
	for _, id := range append([]string{m.DeviceID}, m.DeviceIDs...) {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		if r.sendClientCommand(c, id, cmd) {
			n++
		}
	}
	return n
}

// sendClientCommand 按命令的执行类别分流:只读/信令直发,实时输入走输入通道,
// 业务动作接入统一 Operation。
//
// 【为什么不再用一串 if 判类型】类别是命令的固有属性,写在能力契约里
// (capability.Definition.Class),入口只负责按类别派发。以前这里同时判断权限点、
// 控制信号和观察命令,结果"触摸帧"落在哪条通道全靠这几个条件碰巧不命中 ——
// 触摸帧走了动作通道,抬起帧被前一个动作的目标独占挤掉,设备端就变成长按。
func (r *Router) sendClientCommand(c *hub.Client, device string, cmd *proto.Cmd) bool {
	if cmd == nil || !allowInner(c, device, cmd.Cmd) {
		return false
	}
	if err := protocol.ValidateCommand(*cmd); err != nil {
		c.Deny(device, "命令参数无效: %v", err)
		return false
	}
	switch r.classOf(cmd) {
	case capability.ClassObservation, capability.ClassControl:
		if err := r.h.SendCmdResult(device, cmd); err != nil {
			c.Deny(device, "设备下发失败")
			return false
		}
		return true
	case capability.ClassInput:
		return r.sendInput(c, device, cmd)
	}
	ctx, cancel := context.WithTimeout(operation.WithPrincipal(context.Background(), c.Identity().OperationPrincipal()), 150*time.Second)
	defer cancel()
	if r.h.Controls != nil {
		var err error
		ctx, err = r.h.Controls.ManualContext(ctx, device, c.Tenant(), c.ControlID())
		if err != nil {
			c.Deny(device, "人工控制会话已失效，操作未开始")
			return false
		}
	}
	if r.AuthorizeClient != nil && !r.AuthorizeClient(ctx, c) {
		c.Close()
		return false
	}
	if !r.canTouch(c.Identity(), device) {
		c.Deny(device, "设备范围已变化")
		return false
	}
	reply, err := r.h.CommandContext(ctx, device, cmd, 145*time.Second)
	if err != nil {
		// "结果未知"和"确定失败"必须分开说:前者要人去核对设备现场,
		// 后者只要看原因重试。混成一句"未确认完成"会让人对着已经明确的
		// 失败去怀疑设备状态。
		if errors.Is(err, hub.ErrExecutionUnknown) {
			c.Deny(device, "操作结果未知(需核对设备现场): %v", err)
		} else {
			c.Deny(device, "操作失败: %v", err)
		}
		return false
	}
	_ = c.Send(proto.ServerMsg{Type: "op_result", DeviceID: device, OK: reply.OK, Msg: reply.Msg, Data: reply.Data})
	return reply.OK
}

// classOf 取命令的执行类别。优先读能力契约(单一事实来源),未登记的按旧规则推导,
// 保证新增命令在分类表补齐之前不会走上错误的通道。
func (r *Router) classOf(cmd *proto.Cmd) capability.Class {
	if r.ClassOf != nil {
		if class := r.ClassOf(cmd.Cmd); class.Valid() {
			return class
		}
	}
	if point, ok := perm.DeviceCommand[cmd.Cmd]; !ok {
		return capability.ClassAction
	} else if point == perm.DeviceView {
		return capability.ClassObservation
	}
	if protocol.IsControlSignal(cmd.Cmd) || protocol.IsObservation(*cmd) {
		return capability.ClassControl
	}
	return capability.ClassAction
}

// sendInput 下发实时输入帧。
//
// 两道检查缺一不可:
//  1. 必须有该设备的人工控制会话 —— 输入帧绕过了 Operation,但绝不能绕过控制权,
//     否则 AI/流程正在跑的时候也能被注入触摸,"人工优先"就成了空话;
//  2. 只发帧、不建操作、不等回执 —— 帧没有回执语义,等回执等于把 60Hz 串行化。
//
// 控制会话已失效但设备上还留着按下的指针时,补发抬起:丢了抬起帧,下一次点击
// 就会被设备判成长按,而现象和原因完全对不上。
func (r *Router) sendInput(c *hub.Client, device string, cmd *proto.Cmd) bool {
	if r.h.Controls != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, err := r.h.Controls.ManualContext(ctx, device, c.Tenant(), c.ControlID())
		cancel()
		if err != nil {
			r.h.ReleaseInputs(device)
			c.Deny(device, "人工控制会话已失效，输入未发送")
			return false
		}
	}
	if err := r.h.SendInput(device, cmd); err != nil {
		c.Deny(device, "设备输入下发失败: %v", err)
		return false
	}
	return true
}