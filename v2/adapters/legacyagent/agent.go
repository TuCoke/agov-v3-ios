package agentv2

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/protocol/compat"
)

// DefaultMaxSteps 单个任务最多步数。
const DefaultMaxSteps = 15

// RunV2 执行一次多智能体任务:规划 → [感知→决策→执行→反思→记忆] 循环 → done。
// 编排在服务端;手机只负责 截图/控件树/执行。每步经 hub.Logf 回传控制台。
func RunV2(h *hub.Hub, c *hub.Client, deviceID, task string, maxSteps int) {
	if maxSteps <= 0 {
		maxSteps = DefaultMaxSteps
	}
	// 先 Sprintf 再交给 Logf,消息里带 % 时不会被二次解释成格式动词
	log := func(f string, a ...any) { h.Logf(deviceID, "info", "%s", "🧠 "+fmt.Sprintf(f, a...)) }
	fail := func(f string, a ...any) { h.Logf(deviceID, "err", "%s", "🧠 "+fmt.Sprintf(f, a...)) }
	done := func(ok bool, msg string) {
		_ = c.Send(proto.ServerMsg{Type: "agentv2_result", DeviceID: deviceID, OK: ok, Msg: msg})
	}

	if !Enabled() {
		fail("agentV2 未启用(未配置 LLM_API_KEY)")
		done(false, "未启用")
		return
	}

	s := &State{Task: task}
	pl, err := plan(task)
	if err != nil {
		fail("规划失败: %v", err)
		done(false, "规划失败")
		return
	}
	s.Plan = pl
	log("规划: %s", strings.Join(pl, " → "))

	for s.Step = 1; s.Step <= maxSteps; s.Step++ {
		obs, err := perceive(h, deviceID)
		if err != nil {
			fail("第%d步 感知失败: %v", s.Step, err)
			done(false, "感知失败")
			return
		}
		act, err := decide(s, obs)
		if err != nil {
			fail("第%d步 决策失败: %v", s.Step, err)
			done(false, "决策失败")
			return
		}
		if act.Type == "done" {
			log("第%d步 判定完成: %s", s.Step, act.Reason)
			done(true, "完成: "+act.Reason)
			return
		}
		log("第%d步 %s — %s", s.Step, actionDesc(act, obs), act.Reason)
		execute(h, deviceID, act, obs)
		time.Sleep(1800 * time.Millisecond) // 等界面稳定

		// 反思(只需截图)
		if shot, e := h.CaptureScreenshot(deviceID, 8*time.Second); e == nil {
			ok, note := reflect(act, Observation{JPEG: shot})
			if ok {
				s.Correction = ""
			} else {
				s.Correction = note
				log("第%d步 反思:未达预期 — %s", s.Step, note)
			}
			s.Progress += fmt.Sprintf("[%d]%s→%s; ", s.Step, act.Type, okStr(ok))
			if note != "" {
				s.Memory = append(s.Memory, note)
			}
		}
	}
	log("到达最大步数 %d,停止", maxSteps)
	done(false, fmt.Sprintf("超过最大步数(%d)未完成", maxSteps))
}

// perceive 感知:截图 + 控件树。
func perceive(h *hub.Hub, deviceID string) (Observation, error) {
	jpeg, err := h.CaptureScreenshot(deviceID, 8*time.Second)
	if err != nil {
		return Observation{}, err
	}
	obs := Observation{JPEG: jpeg}
	if nodes, e := h.CaptureUITree(deviceID, 6*time.Second); e == nil {
		_ = json.Unmarshal(nodes, &obs.Elements)
	}
	return obs, nil
}

// execute 把动作映射到手机命令(经已有的 hub.SendCmd)。
func execute(h *hub.Hub, deviceID string, a Action, obs Observation) {
	switch a.Type {
	case "tap":
		x, y := a.X, a.Y
		if a.Target >= 0 && a.Target < len(obs.Elements) {
			x, y = obs.Elements[a.Target].CX, obs.Elements[a.Target].CY
		}
		h.SendCmd(deviceID, &proto.Cmd{Cmd: "tap", X: x, Y: y})
	case "text":
		h.SendCmd(deviceID, &proto.Cmd{Cmd: "text", Text: a.Text})
	case "key":
		h.SendCmd(deviceID, &proto.Cmd{Cmd: "key", Key: a.Key})
	case "back":
		h.SendCmd(deviceID, &proto.Cmd{Cmd: "key", Key: 4})
	case "swipe":
		h.SendCmd(deviceID, &proto.Cmd{Cmd: "swipe", X: a.X, Y: a.Y, X2: a.X2, Y2: a.Y2, Dur: 300})
	case "open_url":
		h.SendCmd(deviceID, &proto.Cmd{Cmd: "start_activity",
			Intent: &proto.Intent{Action: "android.intent.action.VIEW", Data: a.URL}})
	case "wait":
		// 只等界面稳定,不动作
	}
}

func actionDesc(a Action, obs Observation) string {
	switch a.Type {
	case "tap":
		if a.Target >= 0 && a.Target < len(obs.Elements) {
			lbl := obs.Elements[a.Target].Text
			if lbl == "" {
				lbl = obs.Elements[a.Target].Desc
			}
			return fmt.Sprintf("点击 #%d %q", a.Target, lbl)
		}
		return fmt.Sprintf("点击 (%.2f,%.2f)", a.X, a.Y)
	case "text":
		return fmt.Sprintf("输入 %q", a.Text)
	case "key":
		return "按键 " + proto.KeyName(a.Key)
	case "back":
		return "返回"
	case "swipe":
		return "滑动"
	case "open_url":
		return "打开 " + a.URL
	case "wait":
		return "等待"
	}
	return a.Type
}

func okStr(ok bool) string {
	if ok {
		return "OK"
	}
	return "FAIL"
}
