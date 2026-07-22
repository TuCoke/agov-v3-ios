package commands

import (
	"encoding/base64"
	"fmt"
	"log"

	"autogov1/agent/core"
	"autogov1/agent/motion"
	"autogov1/agent/uiacc"
)

func init() {
	core.Register("ui_click", func(ctx *core.Ctx, c core.Cmd) { go uiClick(ctx, c) })
	core.Register("ui_dump", func(ctx *core.Ctx, c core.Cmd) { go uiDump(ctx, c) })
	core.Register("ui_scroll", func(ctx *core.Ctx, c core.Cmd) { go uiScroll(ctx, c) })
	core.Register("ui_long_click", func(ctx *core.Ctx, c core.Cmd) { go uiLongClick(ctx, c) })
}

// uiLongClick 长按控件(UiAutomation ACTION_LONG_CLICK);桥不可用则读控件树 + 坐标长按兜底。
func uiLongClick(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "ui_result", "deviceId": ctx.ID, "ok": ok, "msg": msg})
	}
	if _, ok := motion.UtilsExec("ui.longclick " + c.By + " " + base64.StdEncoding.EncodeToString([]byte(c.Val))); ok {
		send(true, fmt.Sprintf("长按控件 [%s=%q]", c.By, c.Val))
		log.Printf("[uiacc] longclick %s=%q", c.By, c.Val)
		return
	}
	nodes, err := uiacc.Dump()
	if err != nil {
		send(false, "读控件树失败: "+err.Error())
		return
	}
	n, found := buildSelector(c.By, c.Val).FindOne(nodes)
	if !found {
		send(false, fmt.Sprintf("未找到控件 [%s=%q]", c.By, c.Val))
		return
	}
	motion.LongPress(float64(n.CenterX())/float64(ctx.W), float64(n.CenterY())/float64(ctx.H), 600)
	send(true, fmt.Sprintf("坐标长按 @(%d,%d)", n.CenterX(), n.CenterY()))
}

// buildSelector 按 By 类型构造选择器,默认按文字。
// 支持:text|textContains|textStartsWith|textMatches|desc|descContains|id|idContains|class。
func buildSelector(by, val string) *uiacc.Selector {
	s := uiacc.New()
	switch by {
	case "textContains":
		s.TextContains(val)
	case "textStartsWith":
		s.TextStartsWith(val)
	case "textMatches":
		s.TextMatches(val)
	case "desc":
		s.Desc(val)
	case "descContains":
		s.DescContains(val)
	case "id":
		s.ID(val)
	case "idContains":
		s.IDContains(val)
	case "class":
		s.Class(val)
	default:
		s.Text(val)
	}
	return s
}

// uiClick 读控件树 → 按选择器找控件 → 点其中心(无障碍选择器,分辨率无关)。
func uiClick(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "ui_result", "deviceId": ctx.ID, "ok": ok, "msg": msg})
	}
	// ① 优先 utils.dex 的 UiAutomation performAction(比"点中心"更准:处理可点父容器/ACTION_CLICK)。
	if _, ok := motion.UtilsExec("ui.click " + c.By + " " + base64.StdEncoding.EncodeToString([]byte(c.Val))); ok {
		send(true, fmt.Sprintf("performAction 点击 [%s=%q]", c.By, c.Val))
		log.Printf("[uiacc] performAction click %s=%q", c.By, c.Val)
		return
	}
	// ② 回退:读控件树 → 按选择器找 → 点中心
	nodes, err := uiacc.Dump()
	if err != nil {
		send(false, "读控件树失败: "+err.Error())
		return
	}
	n, found := buildSelector(c.By, c.Val).FindOne(nodes)
	if !found {
		send(false, fmt.Sprintf("未找到控件 [%s=%q](共 %d 个控件)", c.By, c.Val, len(nodes)))
		return
	}
	nx := float64(n.CenterX()) / float64(ctx.W)
	ny := float64(n.CenterY()) / float64(ctx.H)
	motion.Tap(nx, ny)
	label := n.Text
	if label == "" {
		label = n.Desc
	}
	send(true, fmt.Sprintf("点击 %q @(%d,%d) [%s]", label, n.CenterX(), n.CenterY(), n.Class))
	log.Printf("[uiacc] click %s=%q -> (%d,%d)", c.By, c.Val, n.CenterX(), n.CenterY())
}

// uiDump 读控件树 → 回传有意义的控件(有文字/描述/可点),归一化坐标,供控制台展示/挑选。
func uiDump(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string, nodes []map[string]any) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "ui_result", "deviceId": ctx.ID, "ok": ok, "msg": msg, "nodes": nodes})
	}
	all, err := uiacc.Dump()
	if err != nil {
		send(false, "读控件树失败: "+err.Error(), nil)
		return
	}
	out := make([]map[string]any, 0, len(all))
	for _, n := range all {
		if n.Text == "" && n.Desc == "" && !n.Clickable {
			continue // 跳过纯布局容器,减噪
		}
		out = append(out, map[string]any{
			"text": n.Text, "desc": n.Desc, "id": n.ID, "class": n.Class, "clickable": n.Clickable,
			"x": float64(n.X1) / float64(ctx.W), "y": float64(n.Y1) / float64(ctx.H),
			"w": float64(n.X2-n.X1) / float64(ctx.W), "h": float64(n.Y2-n.Y1) / float64(ctx.H),
			"cx": float64(n.CenterX()) / float64(ctx.W), "cy": float64(n.CenterY()) / float64(ctx.H),
		})
	}
	send(true, fmt.Sprintf("控件树 %d 个(有效 %d)", len(all), len(out)), out)
	log.Printf("[uiacc] dump %d nodes (%d 有效)", len(all), len(out))
}

// uiScroll 滚动:优先 utils.dex 的 UiAutomation ACTION_SCROLL(在可滚动容器上,比盲滑更稳);
// 不可用则回退整屏滑动。By/Val 可空(空=首个可滚动容器);Action:0=向前/下翻,1=向后/上翻。
func uiScroll(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "ui_result", "deviceId": ctx.ID, "ok": ok, "msg": msg})
	}
	by := c.By
	if by == "" {
		by = "-" // 占位:无选择器,滚首个可滚动容器
	}
	line := fmt.Sprintf("ui.scroll %s %s %d", by, base64.StdEncoding.EncodeToString([]byte(c.Val)), c.Action)
	if _, ok := motion.UtilsExec(line); ok {
		send(true, fmt.Sprintf("已滚动(action=%d)", c.Action))
		log.Printf("[uiacc] scroll by=%q val=%q dir=%d (UiAutomation)", c.By, c.Val, c.Action)
		return
	}
	// 回退:整屏滑动。向前/下翻=手指上滑(内容上移);向后/上翻=手指下滑。
	if c.Action == 1 {
		motion.Swipe(0.5, 0.35, 0.5, 0.7, 300)
	} else {
		motion.Swipe(0.5, 0.7, 0.5, 0.35, 300)
	}
	send(true, fmt.Sprintf("已滚动(整屏滑动 dir=%d)", c.Action))
	log.Printf("[uiacc] scroll dir=%d (swipe fallback)", c.Action)
}
