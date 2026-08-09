package flows

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"autogov1/server/automation"
	"autogov1/server/hub"
	"autogov1/server/proto"
)

// Gate 是每一步开始前的闸门,供任务编排层控制回放进程:
//   - 返回非 nil:立即中止本次回放(人工接管 / 手动停止 / 整批取消)
//   - 内部阻塞:实现"暂停",恢复后返回 nil 继续
//
// 为什么要它:回放本身是个同步 for 循环,一旦开跑就只能等它跑完。
// "人一碰画面就暂停任务"这类需求必须能在**步与步之间**插入检查点。
// 传 nil 表示不设闸门(单台手动回放就是这种)。
type Gate func(step, total int) error

// Run 在一台设备上回放一个流程,params 提供变量槽的值(内容)。
// 确定性、不调 LLM;经 hub 下发。找字点(OCR)走 Query 等结果;其余即发。
// 每步进度经 h.Logf 打到「本机日志」(控制台可见)。
func Run(h *hub.Hub, f *Flow, deviceID string, params map[string]string, gate Gate) error {
	h.Logf(deviceID, "info", "▶ 回放「%s」(%d 步)", f.Name, len(f.Steps))
	for i, s := range f.Steps {
		if gate != nil {
			if err := gate(i, len(f.Steps)); err != nil {
				h.Logf(deviceID, "warn", "  [%d/%d] 回放中止: %v", i+1, len(f.Steps), err)
				return err
			}
		}
		if err := runStep(h, deviceID, s, params); err != nil {
			if s.Opt {
				h.Logf(deviceID, "warn", "  [%d/%d] %s 可选失败,跳过", i+1, len(f.Steps), s.Do)
				continue
			}
			h.Logf(deviceID, "err", "  [%d/%d] %s 失败: %v", i+1, len(f.Steps), s.Do, err)
			return err
		}
	}
	h.Logf(deviceID, "ok", "▶ 回放「%s」完成", f.Name)
	return nil
}

// value 取一步的实际值:有变量槽优先取 params[Var],否则用字面 Val。
func value(s Step, params map[string]string) string {
	if s.Var != "" {
		return params[s.Var]
	}
	return s.Val
}

func runStep(h *hub.Hub, id string, s Step, params map[string]string) error {
	sleep := func(sec float64) { time.Sleep(time.Duration(sec*1000) * time.Millisecond) }
	switch s.Do {
	case "亮屏":
		h.SendCmd(id, &proto.Cmd{Cmd: "wake"})
		sleep(0.6)
	case "强停App": // 冷启前先杀,保证从首页干净进入(不复用旧任务栈的中间页)
		if pkg, ok := automation.ResolveOnDevice(h, id, value(s, params)); ok {
			h.SendCmd(id, &proto.Cmd{Cmd: "app_stop", Pkg: pkg})
			sleep(0.8)
		}
	case "打开App":
		pkg, ok := automation.ResolveOnDevice(h, id, value(s, params))
		if !ok {
			return fmt.Errorf("无法识别应用 %q", value(s, params))
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "open_app", Pkg: pkg})
		sleep(1)
	case "点坐标":
		h.SendCmd(id, &proto.Cmd{Cmd: "tap", X: s.X, Y: s.Y})
		sleep(0.5)
	case "滑动坐标":
		dur := 300
		h.SendCmd(id, &proto.Cmd{Cmd: "swipe", X: s.X, Y: s.Y, X2: s.X2, Y2: s.Y2, Dur: dur})
		sleep(0.5)
	case "按键":
		key := 4 // back
		if value(s, params) == "home" {
			key = 3
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "key", Key: key})
		sleep(0.5)
	case "输入":
		h.SendCmd(id, &proto.Cmd{Cmd: "text", Text: value(s, params)})
		sleep(0.5)
	case "输入中文":
		txt := value(s, params)
		if strings.TrimSpace(txt) == "" {
			return nil // 空内容(如未填标题)→ 跳过,不粘空
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "set_clipboard", Text: txt})
		sleep(0.4)
		h.SendCmd(id, &proto.Cmd{Cmd: "ui_paste"})
		sleep(0.5)
	case "找字点", "找字并点":
		rep, err := h.Query(id, &proto.Cmd{Cmd: "find_text", Val: value(s, params), Tap: true}, 15*time.Second)
		if err != nil {
			return err
		}
		if !rep.OK {
			// 用 %s 包一层:rep.Msg 是设备回传的内容,里面若带 % 会被当成格式动词
			return fmt.Errorf("%s", rep.Msg)
		}
		// data: {found,cx,cy,text}
		var r struct {
			Found bool `json:"found"`
		}
		_ = json.Unmarshal(rep.Data, &r)
		if !r.Found {
			return fmt.Errorf("未找到文字 %q", value(s, params))
		}
		sleep(0.5)
	case "等":
		sleep(s.Sec)
	default:
		h.Logf(id, "warn", "  未知动作,跳过: %s", s.Do)
	}
	return nil
}
