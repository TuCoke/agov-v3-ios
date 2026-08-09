package router

import (
	"fmt"

	"autogov1/server/agentv2"
	"autogov1/server/automation"
	"autogov1/server/brain"
	"autogov1/server/flows"
	"autogov1/server/hub"
	"autogov1/server/proto"
)

// registerAll 注册所有控制端命令处理器。加命令只在这里加一条。
func (r *Router) registerAll() {
	h := r.h

	// 视频订阅
	r.routes["subscribe"] = func(c *hub.Client, m *proto.ClientMsg) { h.Subscribe(c, m.DeviceID) }
	r.routes["unsubscribe"] = func(c *hub.Client, m *proto.ClientMsg) { h.Unsubscribe(c, m.DeviceID) }

	// 任务编排:脚本 × 内容池 × 设备集
	r.routes["task_create"] = func(c *hub.Client, m *proto.ClientMsg) {
		names := map[string]string{}
		for _, d := range h.Snapshot() {
			names[d.ID] = d.Name
		}
		if _, err := r.tm.Create(m.Flow, m.VarName, m.DeviceIDs, m.Contents, names); err != nil {
			h.Logf("", "err", "任务派发失败: %v", err)
		}
	}
	r.routes["task_stop"] = func(c *hub.Client, m *proto.ClientMsg) { r.tm.Stop(m.JobID) }
	r.routes["task_retry"] = func(c *hub.Client, m *proto.ClientMsg) { r.tm.RetryOne(m.JobID, m.DeviceID) }
	r.routes["task_resume"] = func(c *hub.Client, m *proto.ClientMsg) { r.tm.Resume(m.DeviceID) }

	// 直接下发 / 群控
	r.routes["cmd"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Cmd != nil {
			// 人工优先:控制端直接操作设备 → 该设备上正在跑的任务立刻暂停。
			// 只认真正的操作类命令,别让订阅/截图这种旁路动作误伤任务。
			if isManualAction(m.Cmd.Cmd) {
				r.tm.TakeOver(m.DeviceID)
			}
			h.SendCmd(m.DeviceID, m.Cmd)
			// 手动拖动会高频发 touch 移动事件(action=2),不刷进日志,避免刷屏;其它命令照记。
			if m.Cmd.Cmd != "touch" || m.Cmd.Action != 2 {
				h.Logf(m.DeviceID, "info", "下发 %s", describeCmd(m.Cmd))
			}
		}
	}
	r.routes["batch"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Cmd != nil {
			for _, id := range m.DeviceIDs {
				cp := *m.Cmd
				h.SendCmd(id, &cp)
			}
			h.Logf("", "info", "群控下发 %s → %d 台", describeCmd(m.Cmd), len(m.DeviceIDs))
		}
	}

	// 自动化
	r.routes["task"] = func(c *hub.Client, m *proto.ClientMsg) {
		go automation.RunTask(h, c, m.DeviceID, m.Instruction, m.Recognizer, m.Tap)
	}
	r.routes["agent"] = func(c *hub.Client, m *proto.ClientMsg) {
		go automation.RunAgent(h, c, m.DeviceID, m.Instruction, 10)
	}
	// agentV2:Mobile-Agent-v2 式(规划/决策/反思/记忆 + 控件级感知),服务端编排
	r.routes["agentv2"] = func(c *hub.Client, m *proto.ClientMsg) {
		go agentv2.RunV2(h, c, m.DeviceID, m.Instruction, 0)
	}
	// brain:MCP 执行 —— 自然语言 → 大模型(OpenAI 兼容)经 MCP 工具多步执行(规划/决策/反思)。
	// 支持 periodic(周期/持续)+ 暂停/继续/停止;与 agent/agentv2 并存;每步经 hub.Logf 打到「本机日志」。
	r.routes["brain"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Instruction == "" || m.DeviceID == "" {
			return
		}
		deviceID, instruction, periodic := m.DeviceID, m.Instruction, m.Periodic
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
		onDone := func(ok bool, msg string) {
			lvl := "ok"
			if !ok {
				lvl = "warn"
			}
			h.Logf(deviceID, lvl, "🧠 %s", msg)
			_ = c.Send(proto.ServerMsg{Type: "brain_result", DeviceID: deviceID, OK: ok, Msg: msg})
		}
		if err := r.bm.Start(deviceID, instruction, brain.RunOptions{Periodic: periodic}, logStep, onDone); err != nil {
			h.Logf(deviceID, "err", "🧠 %s", err.Error())
			_ = c.Send(proto.ServerMsg{Type: "brain_result", DeviceID: deviceID, OK: false, Msg: err.Error()})
			return
		}
		note := ""
		if periodic {
			note = "(周期模式)"
		}
		h.Logf(deviceID, "info", "🧠 MCP 执行开始%s: %q", note, instruction)
		_ = c.Send(proto.ServerMsg{Type: "brain_state", DeviceID: deviceID, Msg: "running"})
	}
	r.routes["brain_stop"] = func(c *hub.Client, m *proto.ClientMsg) {
		if r.bm.Stop(m.DeviceID) {
			h.Logf(m.DeviceID, "warn", "🧠 收到停止指令")
		}
	}
	r.routes["brain_pause"] = func(c *hub.Client, m *proto.ClientMsg) {
		if r.bm.Pause(m.DeviceID, true) {
			_ = c.Send(proto.ServerMsg{Type: "brain_state", DeviceID: m.DeviceID, Msg: "paused"})
		}
	}
	r.routes["brain_resume"] = func(c *hub.Client, m *proto.ClientMsg) {
		if r.bm.Pause(m.DeviceID, false) {
			_ = c.Send(proto.ServerMsg{Type: "brain_state", DeviceID: m.DeviceID, Msg: "running"})
		}
	}

	// 端上能力触发
	r.routes["yolo"] = func(c *hub.Client, m *proto.ClientMsg) {
		if n := r.fanout(m, &proto.Cmd{Cmd: "yolo", Thresh: m.Thresh}); n > 0 {
			h.Logf(m.DeviceID, "info", "下发 YOLO 检测 → %d 台", n)
		}
	}
	r.routes["findtap"] = func(c *hub.Client, m *proto.ClientMsg) {
		if n := r.fanout(m, &proto.Cmd{Cmd: "findtap", Tpl: m.Tpl, Thresh: m.Thresh, Tap: m.Tap}); n > 0 {
			h.Logf(m.DeviceID, "info", "下发端上找图(阈值%.2f)→ %d 台", m.Thresh, n)
		}
	}
	r.routes["ocr"] = func(c *hub.Client, m *proto.ClientMsg) {
		if n := r.fanout(m, &proto.Cmd{Cmd: "ocr"}); n > 0 {
			h.Logf(m.DeviceID, "info", "下发端上 OCR → %d 台", n)
		}
	}
	ui := func(c *hub.Client, m *proto.ClientMsg) {
		n := r.fanout(m, &proto.Cmd{Cmd: m.Type, By: m.By, Val: m.Val})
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
		if n := r.fanout(m, &proto.Cmd{Cmd: "start_activity", Intent: m.Intent}); n > 0 {
			h.Logf(m.DeviceID, "info", "start_activity %s %s → %d 台", m.Intent.Action, m.Intent.Data, n)
		}
	}
	// 便捷:用默认应用打开 URL(Val 传 URL)
	r.routes["open_url"] = func(c *hub.Client, m *proto.ClientMsg) {
		it := &proto.Intent{Action: "android.intent.action.VIEW", Data: m.Val}
		if n := r.fanout(m, &proto.Cmd{Cmd: "start_activity", Intent: it}); n > 0 {
			h.Logf(m.DeviceID, "info", "打开 URL %s → %d 台", m.Val, n)
		}
	}

	// 回放脚本模板(带变量槽):flow=模板名,params=变量值(内容),下发到主设备+批量设备
	r.routes["flow_run"] = func(c *hub.Client, m *proto.ClientMsg) {
		if m.Flow == "" {
			return
		}
		f, err := flows.Get(m.Flow)
		if err != nil {
			h.Logf(m.DeviceID, "err", "脚本「%s」读取失败: %v", m.Flow, err)
			return
		}
		ids := m.DeviceIDs
		if len(ids) == 0 && m.DeviceID != "" {
			ids = []string{m.DeviceID}
		}
		for _, id := range ids {
			go flows.Run(h, f, id, m.Params, nil) // 每台独立回放,互不阻塞;单台手动跑不设闸门
		}
		h.Logf("", "info", "▶ 脚本「%s」下发回放 → %d 台", m.Flow, len(ids))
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
		if n := r.fanout(m, &proto.Cmd{Cmd: "open_app", Pkg: pkg}); n > 0 {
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
		return fmt.Sprintf("输入文本 %q", c.Text)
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
