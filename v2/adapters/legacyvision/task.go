package automation

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/protocol/compat"
)

// RunTask 执行一次「图片识别→点击」。结果通过 task_result 发回请求的客户端。
func RunTask(h *hub.Hub, c *hub.Client, deviceID, instruction, recName string, doTap bool) {
	send := func(ok bool, msg string, m Match) {
		_ = c.Send(proto.ServerMsg{
			Type: "task_result", DeviceID: deviceID,
			OK: ok, Msg: msg, X: m.X, Y: m.Y, Label: m.Label,
		})
	}

	rec := getRecognizer(recName)
	h.Logf(deviceID, "info", "识别任务[%s] 指令=%q,截图中…", rec.Name(), instruction)

	img, err := h.CaptureScreenshot(deviceID, 8*time.Second)
	if err != nil {
		h.Logf(deviceID, "err", "识别任务 截图失败: %v", err)
		send(false, "截图失败: "+err.Error(), Match{})
		return
	}

	m, err := rec.Locate(img, instruction)
	if err != nil {
		h.Logf(deviceID, "err", "识别任务[%s] 失败: %v", rec.Name(), err)
		send(false, "识别失败: "+err.Error(), Match{})
		return
	}
	if !m.Found {
		h.Logf(deviceID, "warn", "识别任务[%s] 未找到目标: %s", rec.Name(), instruction)
		send(false, "未找到目标: "+instruction, Match{})
		return
	}

	if doTap {
		h.SendCmd(deviceID, &proto.Cmd{Cmd: "tap", X: m.X, Y: m.Y})
	}
	tapNote := "(仅识别)"
	if doTap {
		tapNote = "→已点击"
	}
	h.Logf(deviceID, "ok", "识别任务[%s] 命中 %s @(%.3f,%.3f) %s", rec.Name(), m.Label, m.X, m.Y, tapNote)
	send(true, fmt.Sprintf("命中 %s @(%.3f,%.3f) [%s]", m.Label, m.X, m.Y, rec.Name()), m)
}

// ============================================================
// 多步 GUI Agent:目标 → 循环(截图→大模型决策→执行)→ 直到 done
// ============================================================

type agentAction struct {
	Action string  `json:"action"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	X2     float64 `json:"x2"`
	Y2     float64 `json:"y2"`
	Text   string  `json:"text"`
	Key    int     `json:"key"`
	Reason string  `json:"reason"`
}

func callAct(goal string, jpeg []byte, w, h int, history []string) (agentAction, error) {
	reqBody, _ := json.Marshal(map[string]any{
		"instruction": goal,
		"image_b64":   base64.StdEncoding.EncodeToString(jpeg),
		"width":       w, "height": h,
		"history": history,
	})
	req, err := http.NewRequest(http.MethodPost, agentEndpoint, bytes.NewReader(reqBody))
	if err != nil {
		return agentAction{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	cli := &http.Client{Timeout: 40 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return agentAction{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return agentAction{}, fmt.Errorf("决策服务返回 %d: %s", resp.StatusCode, string(body))
	}
	var a agentAction
	if err := json.Unmarshal(body, &a); err != nil {
		return agentAction{}, fmt.Errorf("解析动作失败: %v", err)
	}
	return a, nil
}

// RunAgent 反复 截图→决策→执行,直到 done 或到步数上限。每步 hub.Logf 打点。
func RunAgent(h *hub.Hub, c *hub.Client, deviceID, goal string, maxSteps int) {
	done := func(ok bool, msg string) {
		_ = c.Send(proto.ServerMsg{Type: "agent_result", DeviceID: deviceID, OK: ok, Msg: msg})
	}
	if agentEndpoint == "" {
		h.Logf(deviceID, "err", "AI 执行未启用(未配置 AUTOGO_V2_LLM_URL)")
		done(false, "AI 执行未启用")
		return
	}
	h.Logf(deviceID, "info", "🤖 AI 任务开始: %q", goal)
	history := make([]string, 0, maxSteps)
	lastAct := ""
	var lastX, lastY float64
	stuck := 0

	for step := 1; step <= maxSteps; step++ {
		img, err := h.CaptureScreenshot(deviceID, 8*time.Second)
		if err != nil {
			h.Logf(deviceID, "err", "🤖 第%d步 截图失败: %v", step, err)
			done(false, "截图失败")
			return
		}
		w, ih := jpegSize(img)
		act, err := callAct(goal, img, w, ih, history)
		if err != nil {
			h.Logf(deviceID, "err", "🤖 第%d步 决策失败: %v", step, err)
			done(false, "决策失败: "+err.Error())
			return
		}

		// 卡死检测:连续点几乎同一位置(±0.04)判卡住
		if act.Action == lastAct && (act.Action == "tap" || act.Action == "swipe") &&
			math.Abs(act.X-lastX) < 0.04 && math.Abs(act.Y-lastY) < 0.04 {
			stuck++
		} else {
			stuck = 0
		}
		if stuck >= 2 {
			h.Logf(deviceID, "warn", "🤖 连续 3 次点击几乎同一位置且无进展,判定卡住,停止")
			done(false, "检测到重复无效动作(卡住),已停止")
			return
		}
		lastAct, lastX, lastY = act.Action, act.X, act.Y

		switch act.Action {
		case "done":
			h.Logf(deviceID, "ok", "🤖 第%d步 判定完成: %s", step, act.Reason)
			done(true, "完成: "+act.Reason)
			return
		case "tap":
			h.Logf(deviceID, "info", "🤖 第%d步 点击(%.3f,%.3f) — %s", step, act.X, act.Y, act.Reason)
			h.SendCmd(deviceID, &proto.Cmd{Cmd: "tap", X: act.X, Y: act.Y})
		case "text":
			h.Logf(deviceID, "info", "🤖 第%d步 输入 %q — %s", step, act.Text, act.Reason)
			h.SendCmd(deviceID, &proto.Cmd{Cmd: "text", Text: act.Text})
		case "key":
			h.Logf(deviceID, "info", "🤖 第%d步 按键 %s — %s", step, proto.KeyName(act.Key), act.Reason)
			h.SendCmd(deviceID, &proto.Cmd{Cmd: "key", Key: act.Key})
		case "swipe":
			h.Logf(deviceID, "info", "🤖 第%d步 滑动(%.2f,%.2f)→(%.2f,%.2f) — %s", step, act.X, act.Y, act.X2, act.Y2, act.Reason)
			h.SendCmd(deviceID, &proto.Cmd{Cmd: "swipe", X: act.X, Y: act.Y, X2: act.X2, Y2: act.Y2, Dur: 300})
		default:
			h.Logf(deviceID, "warn", "🤖 第%d步 未知动作 %q,停止", step, act.Action)
			done(false, "未知动作: "+act.Action)
			return
		}
		var hist string
		switch act.Action {
		case "tap":
			hist = fmt.Sprintf("tap(%.2f,%.2f) %s", act.X, act.Y, act.Reason)
		case "swipe":
			hist = fmt.Sprintf("swipe(%.2f,%.2f->%.2f,%.2f) %s", act.X, act.Y, act.X2, act.Y2, act.Reason)
		case "text":
			hist = fmt.Sprintf("text(%q) %s", act.Text, act.Reason)
		case "key":
			hist = fmt.Sprintf("key(%s) %s", proto.KeyName(act.Key), act.Reason)
		default:
			hist = act.Action + " " + act.Reason
		}
		history = append(history, hist)
		time.Sleep(1800 * time.Millisecond)
	}
	h.Logf(deviceID, "warn", "🤖 到达最大步数 %d,停止", maxSteps)
	done(false, fmt.Sprintf("超过最大步数(%d)未完成", maxSteps))
}
