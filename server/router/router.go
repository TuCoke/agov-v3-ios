// Package router 控制端命令路由(仿 agent 的 core 注册表)。
// main 只解析消息 → r.Dispatch;具体处理在 clientcmds.go 注册。加命令只加一条 route。
package router

import (
	"autogov1/server/brain"
	"autogov1/server/hub"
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
	return r
}

// TaskManager 供 main 接状态推送(OnChange → 广播给控制台)。
func (r *Router) TaskManager() *tasks.Manager { return r.tm }

// Dispatch 按 m.Type 分发;未注册的类型忽略。
func (r *Router) Dispatch(c *hub.Client, m *proto.ClientMsg) {
	if fn := r.routes[m.Type]; fn != nil {
		fn(c, m)
	}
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
