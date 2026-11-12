package router

import (
	"autogov1/v2/core/operation"
	"context"
	"fmt"
	"strings"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/legacyvision"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/workflow/engine"
	"autogov1/v2/protocol/compat"
)

// registerAll 注册所有控制端命令处理器。加命令只在这里加一条。
func (r *Router) registerAll() {
	h := r.h

	// 视频订阅
	r.routes["subscribe"] = func(c *hub.Client, m *proto.ClientMsg) { h.Subscribe(c, m.DeviceID) }
	r.routes["unsubscribe"] = func(c *hub.Client, m *proto.ClientMsg) { h.Unsubscribe(c, m.DeviceID) }

	// WebRTC 投屏信令(观看端腿):start 请求订阅、answer/ice 交换。
	// 发布端腿(agent)在 main 的 agent 读循环里处理。权限见 perm.WSCommand["webrtc_*"]=DeviceView。
	r.routes["webrtc_start"] = func(c *hub.Client, m *proto.ClientMsg) { h.WebRTCSubscribe(c, m.DeviceID) }
	r.routes["webrtc_stop"] = func(c *hub.Client, m *proto.ClientMsg) { h.WebRTCUnsubscribe(c, m.DeviceID) }
	r.routes["webrtc_answer"] = func(c *hub.Client, m *proto.ClientMsg) { h.WebRTCViewerAnswer(c, m.DeviceID, m.SDP) }
	r.routes["webrtc_ice"] = func(c *hub.Client, m *proto.ClientMsg) { h.WebRTCViewerICE(c, m.DeviceID, m.ICE) }
	// 观看端主动催关键帧:硬解 worker 按关键帧边界丢帧后,靠它快速恢复(见 videoWorker/DeviceDetail)。
	r.routes["webrtc_keyframe"] = func(c *hub.Client, m *proto.ClientMsg) { h.WebRTCRequestKeyFrame(c, m.DeviceID) }

	// 投屏参数(码率 / 画面宽度)。
	//
	// 权限不在这里判 —— 走 perm.WSCommand["video_cfg"] = DeviceControl,由 Dispatch 统一拦。
	// (在路由里各写一遍迟早漏一处,而漏在鉴权上就是越权。)
	r.routes["video_cfg"] = func(c *hub.Client, m *proto.ClientMsg) {
		h.SetVideoCfg(m.DeviceID, m.Bitrate, m.VWidth)
	}

	// 任务编排:脚本 × 内容池 × 设备集
	r.routes["task_create"] = func(c *hub.Client, m *proto.ClientMsg) {
		names := map[string]string{}
		for _, d := range h.Snapshot(c.Tenant()) {
			names[d.ID] = d.Name
		}
		if _, err := r.tm.CreateFor(c.Identity(), DeviceScope, m.Flow, m.VarName, m.DeviceIDs, m.Contents, names); err != nil {
			h.LogForIdentity(c.Identity(), "err", "任务派发失败: %v", err)
		}
	}
	r.routes["task_stop"] = func(c *hub.Client, m *proto.ClientMsg) {
		if !r.tm.CanAccess(c.Identity(), m.JobID, DeviceScope) {
			c.Deny("", "任务不存在或无权操作")
			return
		}
		r.tm.Stop(m.JobID)
	}
	r.routes["task_retry"] = func(c *hub.Client, m *proto.ClientMsg) {
		if !r.tm.CanAccess(c.Identity(), m.JobID, DeviceScope) {
			c.Deny("", "任务不存在或无权操作")
			return
		}
		r.tm.RetryOne(m.JobID, m.DeviceID)
	}
	r.routes["task_resume"] = func(c *hub.Client, m *proto.ClientMsg) { r.tm.Resume(m.DeviceID) }

	// 直接下发 / 群控
	r.routes["cmd"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Cmd != nil {
			if !allowInner(c, m.DeviceID, m.Cmd.Cmd) {
				return
			}
			// 人工优先:控制端直接操作设备 → 该设备上正在跑的任务立刻暂停。
			// 只认真正的操作类命令,别让订阅/截图这种旁路动作误伤任务。
			if isManualAction(m.Cmd.Cmd) {
				r.tm.TakeOver(m.DeviceID)
			}
			// 只有真正发出去的才记"下发"。原来无论成败都记,失败的命令在日志里
			// 和成功的长得一样,排查时会被引到设备侧去找一个根本没到设备的命令。
			if !r.sendClientCommand(c, m.DeviceID, m.Cmd) {
				return
			}
			// 手动拖动会高频发 touch 移动事件(action=2),不刷进日志,避免刷屏;其它命令照记。
			if m.Cmd.Cmd != "touch" || m.Cmd.Action != 2 {
				h.Logf(m.DeviceID, "info", "下发 %s", describeCmd(m.Cmd))
			}
		}
	}
	r.routes["batch"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Cmd != nil {
			if !allowInner(c, "", m.Cmd.Cmd) {
				return
			}
			for _, id := range m.DeviceIDs {
				cp := *m.Cmd
				r.sendClientCommand(c, id, &cp)
			}
			h.LogForIdentity(c.Identity(), "info", "群控下发 %s → %d 台", describeCmd(m.Cmd), len(m.DeviceIDs))
		}
	}

	// 自动化
	r.routes["task"] = func(c *hub.Client, m *proto.ClientMsg) {
		r.startLegacyVision(c, m)
	}
	r.routes["agent"] = func(c *hub.Client, m *proto.ClientMsg) {
		r.startLegacyAI(c, m, "agent_result", 10)
	}
	// agentV2:Mobile-Agent-v2 式(规划/决策/反思/记忆 + 控件级感知),服务端编排
	r.routes["agentv2"] = func(c *hub.Client, m *proto.ClientMsg) {
		r.startLegacyAI(c, m, "agentv2_result", 15)
	}
	// brain:MCP 执行 —— 自然语言 → 大模型(OpenAI 兼容)经 MCP 工具多步执行(规划/决策/反思)。
	// 支持 periodic(周期/持续)+ 暂停/继续/停止;与 agent/agentv2 并存;每步经 hub.Logf 打到「本机日志」。
	r.routes["brain"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Instruction == "" || m.DeviceID == "" {
			return
		}
		deviceID, instruction, periodic := m.DeviceID, m.Instruction, m.Periodic
		// 与定时任务入口使用同一平台约束，不能让聊天入口默认按安卓规划。
		for _, target := range h.Snapshot(c.Tenant()) {
			if target.ID == deviceID {
				instruction = brain.WithDeviceContext(instruction, target.Platform, target.OSVersion)
				break
			}
		}
		logStep := func(kind, msg string) {
			level := "info"
			switch kind {
			case "done", "resume":
				level = "ok"
			case "err", "pause":
				level = "warn"
			}
			h.Logf(deviceID, level, "🧠[%s] %s", kind, msg)
		}
		onDone := func(res brain.RunResult) {
			lvl := "ok"
			if !res.OK() {
				lvl = "warn"
			}
			h.Logf(deviceID, lvl, "🧠 %s", res.Human())
			// 【必须广播,不能只 c.Send】任务收尾要清所有标签页/重连后的"执行中"状态。
			// 只发给发起那条连接的话,浏览器一刷新/重连,完成信号就发进死连接,
			// 当前页面永远收不到 → 卡在"执行中"、停不掉(踩过)。带 DeviceID,hub 按租户过滤。
			// Outcome 带上"为什么停"(finished/stuck/max_steps/takeover/…),供通知/统计/前端分类。
			h.Broadcast(proto.ServerMsg{Type: "brain_result", DeviceID: deviceID,
				OK: res.OK(), Msg: res.Human(), Outcome: string(res.Outcome)})
		}
		// 选模型:m.Model 是「模型管理」里的 id,空 = 该租户的默认模型。
		// 解析失败就【当场停在这里】,不试着凑合跑 —— 用错模型的表现是
		// "每一步都点空",而那看起来完全像是设备的问题。
		cfg, err := brain.PickConfig(c.Tenant(), m.Model)
		if err != nil {
			h.Logf(deviceID, "err", "🧠 %s", err.Error())
			_ = c.Send(proto.ServerMsg{Type: "brain_result", DeviceID: deviceID, OK: false,
				Msg: err.Error(), Outcome: string(brain.OutcomeSetupFailed)})
			return
		}
		// c.Token():以【发起这次任务的用户】的身份去调 MCP。
		// 不传的话 brain 那条连接是无名的,严格模式下每一步都会被挡在 401。
		if err := r.bm.Start(deviceID, instruction, c.Token(), cfg, brain.RunOptions{Periodic: periodic, Principal: c.Identity().OperationPrincipal()}, logStep, onDone); err != nil {
			h.Logf(deviceID, "err", "🧠 %s", err.Error())
			_ = c.Send(proto.ServerMsg{Type: "brain_result", DeviceID: deviceID, OK: false,
				Msg: err.Error(), Outcome: string(brain.OutcomeSetupFailed)})
			return
		}
		note := ""
		if periodic {
			note = "(周期模式)"
		}
		// 把模型名写进日志:同一句话用不同模型效果差很远,事后回看必须知道当时用的哪个。
		h.Logf(deviceID, "info", "🧠 MCP 执行开始%s〔%s〕: %q", note, cfg.Label, instruction)
		// 广播:同租户其它标签页也要显示这台"执行中"(带 DeviceID,按租户过滤)。
		h.Broadcast(proto.ServerMsg{Type: "brain_state", DeviceID: deviceID, Msg: "running"})
	}
	r.routes["brain_stop"] = func(c *hub.Client, m *proto.ClientMsg) {
		if r.bm.Stop(m.DeviceID) {
			h.Logf(m.DeviceID, "warn", "🧠 收到停止指令")
		}
	}
	// brain_stop_all 全局急停 —— 不带 deviceId,不依赖前端知道谁在跑。
	//
	// 为什么需要它:控制台的运行状态存在浏览器的 useState 里,刷新一次就回到 idle,
	// 停止按钮跟着被 disabled 锁死,而后端任务还在调模型 —— 眼看着停不下来。
	// 这个闸门只问服务端"现在有谁在跑",一律掐掉。
	r.routes["brain_stop_all"] = func(c *hub.Client, m *proto.ClientMsg) {
		n := 0
		for _, device := range r.bm.Running() {
			if r.canTouch(c.Identity(), device) && r.bm.Stop(device) {
				n++
			}
		}
		h.LogForIdentity(c.Identity(), "warn", "🧠 全部停止:掐掉 %d 个任务", n)
		_ = c.Send(proto.ServerMsg{Type: "brain_running", Msg: ""}) // 空 = 现在没有在跑的
	}
	// brain_running 查询当前在跑的设备 —— 前端刷新后靠它恢复按钮状态。
	// 逗号分隔;空串表示一个都没有。
	r.routes["brain_running"] = func(c *hub.Client, m *proto.ClientMsg) {
		visible := []string{}
		for _, device := range r.bm.Running() {
			if r.canTouch(c.Identity(), device) {
				visible = append(visible, device)
			}
		}
		_ = c.Send(proto.ServerMsg{Type: "brain_running", Msg: strings.Join(visible, ",")})
	}
	r.routes["brain_pause"] = func(c *hub.Client, m *proto.ClientMsg) {
		if r.bm.Pause(m.DeviceID, true) {
			h.Broadcast(proto.ServerMsg{Type: "brain_state", DeviceID: m.DeviceID, Msg: "paused"})
		}
	}
	r.routes["brain_resume"] = func(c *hub.Client, m *proto.ClientMsg) {
		if r.bm.Pause(m.DeviceID, false) {
			h.Broadcast(proto.ServerMsg{Type: "brain_state", DeviceID: m.DeviceID, Msg: "running"})
		}
	}

	// 端上能力触发
	r.routes["yolo"] = func(c *hub.Client, m *proto.ClientMsg) {
		if n := r.fanout(c, m, &proto.Cmd{Cmd: "yolo", Thresh: m.Thresh}); n > 0 {
			h.Logf(m.DeviceID, "info", "下发 YOLO 检测 → %d 台", n)
		}
	}
	r.routes["findtap"] = func(c *hub.Client, m *proto.ClientMsg) {
		if n := r.fanout(c, m, &proto.Cmd{Cmd: "findtap", Tpl: m.Tpl, Thresh: m.Thresh, Tap: m.Tap}); n > 0 {
			h.Logf(m.DeviceID, "info", "下发端上找图(阈值%.2f)→ %d 台", m.Thresh, n)
		}
	}
	r.routes["ocr"] = func(c *hub.Client, m *proto.ClientMsg) {
		if n := r.fanout(c, m, &proto.Cmd{Cmd: "ocr"}); n > 0 {
			h.Logf(m.DeviceID, "info", "下发端上 OCR → %d 台", n)
		}
	}
	ui := func(c *hub.Client, m *proto.ClientMsg) {
		n := r.fanout(c, m, &proto.Cmd{Cmd: m.Type, By: m.By, Val: m.Val})
		if n == 0 {
			return
		}
		if m.Type == "ui_click" {
			h.Logf(m.DeviceID, "info", "下发 控件点击 [%s=%q] → %d 台", m.By, m.Val, n)
		} else {
			h.Logf(m.DeviceID, "info", "下发 读控件树 → %d 台", n)
		}
	}
	r.routes["ui_click"] = ui
	r.routes["ui_dump"] = ui

	// 按 Intent 打开指定 Activity/深链(am start)
	r.routes["start_activity"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Intent == nil {
			h.Logf(m.DeviceID, "warn", "start_activity 缺少 intent")
			return
		}
		if n := r.fanout(c, m, &proto.Cmd{Cmd: "start_activity", Intent: m.Intent}); n > 0 {
			h.Logf(m.DeviceID, "info", "start_activity %s → %d 台", m.Intent.Action, n)
		}
	}
	// 便捷:用默认应用打开 URL(Val 传 URL)
	r.routes["open_url"] = func(c *hub.Client, m *proto.ClientMsg) {
		it := &proto.Intent{Action: "android.intent.action.VIEW", Data: m.Val}
		if n := r.fanout(c, m, &proto.Cmd{Cmd: "start_activity", Intent: it}); n > 0 {
			h.Logf(m.DeviceID, "info", "打开链接 → %d 台", n)
		}
	}

	// 回放脚本模板(带变量槽):flow=模板名,params=变量值(内容),下发到主设备+批量设备
	r.routes["flow_run"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Flow == "" {
			return
		}
		f, err := flows.GetFor(c.Identity().TenantID, m.Flow)
		if err != nil {
			h.Logf(m.DeviceID, "err", "脚本「%s」读取失败: %v", m.Flow, err)
			return
		}
		ids := m.DeviceIDs
		if len(ids) == 0 && m.DeviceID != "" {
			ids = []string{m.DeviceID}
		}
		if r.Queue != nil {
			jobs := make([]dispatch.Job, 0, len(ids))
			for _, id := range ids {
				jobs = append(jobs, dispatch.Job{Revision: f.Revision, DeviceID: id, Title: f.Name, Steps: f.Steps, Params: m.Params})
			}
			if _, err := r.Queue.SubmitFor(c.Identity(), hub.DeviceScopeResolver, f.Name, jobs); err != nil {
				c.Deny(m.DeviceID, "流程创建失败: %v", err)
			}
			return
		}
		for _, id := range ids {
			ctx := operation.WithPrincipal(context.Background(), c.Identity().OperationPrincipal())
			go flows.RunContext(ctx, h, f, id, m.Params, nil)
		}
		h.LogForIdentity(c.Identity(), "info", "▶ 脚本「%s」下发回放 → %d 台", m.Flow, len(ids))
	}

	// 直接拉起 App
	r.routes["launch"] = func(c *hub.Client, m *proto.ClientMsg) {
		in := m.App
		if m.Pkg != "" {
			in = m.Pkg
		}
		// 按设备实际安装的应用解析(问设备要清单,按中文名匹配),静态表只作兜底
		pkg, ok := automation.ResolveOnDevice(h, m.DeviceID, in)
		if !ok {
			h.Logf(m.DeviceID, "warn", "打开应用:设备上没找到 %q(可直接填包名)", in)
			return
		}
		if n := r.fanout(c, m, &proto.Cmd{Cmd: "open_app", Pkg: pkg}); n > 0 {
			h.Logf(m.DeviceID, "info", "打开应用 %s (%s) → %d 台", in, pkg, n)
		}
	}
}

// describeCmd 把一条下发命令翻成人类可读描述(日志用)。
func describeCmd(c *proto.Cmd) string {
	switch c.Cmd {
	case "tap":
		return fmt.Sprintf("点击 @(%.3f,%.3f)", c.X, c.Y)
	case "swipe":
		return fmt.Sprintf("滑动 (%.3f,%.3f)→(%.3f,%.3f)", c.X, c.Y, c.X2, c.Y2)
	case "touch":
		return fmt.Sprintf("触摸 action=%d @(%.3f,%.3f)", c.Action, c.X, c.Y)
	case "text":
		return fmt.Sprintf("输入文本（%d个字符）", len([]rune(c.Text)))
	case "key":
		return "按键 " + proto.KeyName(c.Key)
	case "wake":
		return "唤醒/亮屏"
	case "sleep":
		return "熄屏"
	case "screenshot":
		return "截图"
	case "app_uninstall":
		return "卸载 " + c.Pkg
	case "app_clear":
		return "清数据 " + c.Pkg
	case "app_stop":
		return "强停 " + c.Pkg
	case "app_enable":
		return "启用 " + c.Pkg
	case "app_disable":
		return "禁用 " + c.Pkg
	case "app_install":
		return "安装 " + c.Path
	case "app_setting":
		return "打开详情页 " + c.Pkg
	case "app_list":
		return "列应用"
	case "app_info":
		return "应用信息 " + c.Pkg
	case "set_brightness":
		return fmt.Sprintf("设亮度 %d", c.Value)
	case "set_volume":
		return fmt.Sprintf("设音量 流%d=%d", c.Stream, c.Value)
	case "set_screen":
		if c.On {
			return "点亮屏幕"
		}
		return "熄屏"
	case "reboot":
		return "重启设备"
	case "vibrate":
		return fmt.Sprintf("震动 %dms", c.Value)
	case "device_info":
		return "设备信息"
	case "ui_scroll":
		if c.Action == 1 {
			return "上翻滚动"
		}
		return "下翻滚动"
	case "long_press":
		return fmt.Sprintf("长按 @(%.3f,%.3f)", c.X, c.Y)
	case "pinch":
		return "双指缩放"
	case "ui_long_click":
		return fmt.Sprintf("长按控件 [%s=%q]", c.By, c.Val)
	case "set_battery":
		return fmt.Sprintf("模拟电池 电量%d 状态%d", c.Value, c.Status)
	case "notifications":
		return "读通知"
	case "send_broadcast":
		return "发广播"
	case "start_service":
		return "起服务"
	case "proc_info":
		return "进程信息 " + c.Val
	default:
		return c.Cmd
	}
}

// allowInner 对【内层命令名】再判一次权限,只针对少数后果远超"操控"的命令。
//
// 【为什么必须补这一道】WS 的权限判定在 Dispatch 里,按的是信封类型:`cmd` → device:control。
// 内层那个 cmd 名字一个都不判 —— 对点击/滑动/输入没问题(它们就是 device:control 的内容),
// 但 self_uninstall(把我们自己从手机上卸干净)、reboot_device、restart_agent
// 挤在同一个信封里进来,后果完全不是一个量级。
// 也就是说:改之前,一个只有操控权限的操作员手写一条 WS 消息就能把设备清空。
//
// 名单外的命令默认拒绝；新增设备命令必须同时决定云端权限。
func allowInner(c *hub.Client, deviceID, inner string) bool {
	need, ok := perm.DeviceCommand[inner]
	if !ok {
		c.Deny(deviceID, "设备命令未登记或不允许透传: %s", inner)
		return false
	}
	if c.Identity().Can(need) {
		return true
	}
	c.Deny(deviceID, "「%s」需要更高权限:%s(你的角色是 %s)",
		inner, need, perm.RoleName[c.Identity().Role])
	return false
}

// isManualAction 判断一条命令是不是"人在直接操作设备"。
//
// 用于人工接管:控制端点画面/按键/输入时,该设备上正在跑的任务应立刻暂停(人优先)。
// 只认真正会改变设备状态的动作 —— 订阅视频、拉截图、取控件树这些旁路操作
// 不该误伤正在跑的任务,否则光是打开设备详情看一眼就把任务停了。
func isManualAction(cmd string) bool {
	switch cmd {
	case "touch", "tap", "swipe", "key", "text", "open_app", "app_stop",
		"ui_click", "ui_long_click", "ui_scroll", "ui_paste", "set_clipboard":
		return true
	}
	return false
}
