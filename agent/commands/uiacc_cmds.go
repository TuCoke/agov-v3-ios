package commands

import (
	"encoding/base64"
	"fmt"
	"log"
	"strconv"
	"time"

	"autogov1/agent/core"
	"autogov1/agent/motion"
	"autogov1/agent/uiacc"
)

func init() {
	core.Register("ui_click", func(ctx *core.Ctx, c core.Cmd) { go uiClick(ctx, c) })
	core.Register("ui_dump", func(ctx *core.Ctx, c core.Cmd) { go uiDump(ctx, c) })
	core.Register("ui_scroll", func(ctx *core.Ctx, c core.Cmd) { go uiScroll(ctx, c) })
	core.Register("ui_long_click", func(ctx *core.Ctx, c core.Cmd) { go uiLongClick(ctx, c) })
	core.Register("ui_wait", func(ctx *core.Ctx, c core.Cmd) { go uiWait(ctx, c) })
	// 节点动作 / 剪贴板配套(对标 AutoGo UiObject.Copy/Cut/Paste/Collapse/Expand/SetSelection)
	core.Register("ui_paste", func(ctx *core.Ctx, c core.Cmd) { go uiActResult(ctx, c, "ui.paste", "粘贴") })
	core.Register("ui_copy", func(ctx *core.Ctx, c core.Cmd) { go uiActResult(ctx, c, "ui.copy", "复制") })
	core.Register("ui_cut", func(ctx *core.Ctx, c core.Cmd) { go uiActResult(ctx, c, "ui.cut", "剪切") })
	core.Register("ui_collapse", func(ctx *core.Ctx, c core.Cmd) {
		go uiActResult(ctx, c, "ui.collapse "+c.By+" "+b64(c.Val), "折叠")
	})
	core.Register("ui_expand", func(ctx *core.Ctx, c core.Cmd) {
		go uiActResult(ctx, c, "ui.expand "+c.By+" "+b64(c.Val), "展开")
	})
	core.Register("ui_setsel", func(ctx *core.Ctx, c core.Cmd) {
		// 选区起止复用 Value(start)/Dur(end);By/Val 空则作用于当前焦点输入框
		go uiActResult(ctx, c, fmt.Sprintf("ui.setsel %s %s %d %d", by0(c.By), b64(c.Val), c.Value, c.Dur), "设选区")
	})
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// by0:选择器类型为空时占位 "-"(utils.dex 侧空 val 会走焦点框)。
func by0(by string) string {
	if by == "" {
		return "-"
	}
	return by
}

// uiActResult 发一条 utils.dex 动作命令,把成败作为 ui_result 回(动作类,和 ui_click 同信封)。
func uiActResult(ctx *core.Ctx, c core.Cmd, line, label string) {
	_, ok := motion.UtilsExec(line)
	msg := "成功"
	if !ok {
		msg = "失败(桥不可用 / 无匹配控件 / 无输入焦点)"
	}
	opResult(ctx, c.ID, ok, label+": "+msg, nil) // 同上:动作回执统一 op_result,ui_result 只留给控件树
}

// uiWait 轮询等待控件出现(对标 AutoGo uiacc.WaitFor)。By/Val 为选择器,Value=超时 ms(默认 5000)。
// 查询类:回 op_result,data={found, cx, cy(归一化), text/desc/id}。
func uiWait(ctx *core.Ctx, c core.Cmd) {
	to := c.Value
	if to <= 0 {
		to = 5000
	}
	n, ok := uiacc.WaitFor(buildSelector(c.By, c.Val), time.Duration(to)*time.Millisecond)
	if !ok {
		opResult(ctx, c.ID, false, fmt.Sprintf("等待超时(%dms): [%s=%q]", to, c.By, c.Val), map[string]any{"found": false})
		return
	}
	opResult(ctx, c.ID, true,
		fmt.Sprintf("控件已出现 [%s=%q] @(%d,%d)", c.By, c.Val, n.CenterX(), n.CenterY()),
		map[string]any{
			"found": true,
			"cx":    float64(n.CenterX()) / float64(ctx.W),
			"cy":    float64(n.CenterY()) / float64(ctx.H),
			"text":  n.Text, "desc": n.Desc, "id": n.ID,
		})
}

// uiLongClick 长按控件(UiAutomation ACTION_LONG_CLICK);桥不可用则读控件树 + 坐标长按兜底。
func uiLongClick(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		// 动作回执走标准 op_result 并回填 id:原来发的是无 id 的 ui_result,
		// 一来服务端按 id 配不上对(调用方只能不等结果、拿一句假的"已点击"),
		// 二来和 ui_dump 挤同一条通道,一旦带 id 就会被控件树的等待者误消费。
		opResult(ctx, c.ID, ok, msg, nil)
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

// buildSelector 按 By 类型构造单条件选择器,默认按文字。全量对标 AutoGo uiacc 选择器:
//   文本/描述/id/类:{text|desc|id|class}{|Contains|StartsWith|EndsWith|Matches}(desc/id/class 无 StartsWith)+ pkg
//   状态位:clickable|longClickable|checkable|checked|scrollable|editable|enabled|selected|focusable|focused|password
//           (val 为 "false" 表示要求该状态=false,否则=true)
//   层级:index(val 为整数)
func buildSelector(by, val string) *uiacc.Selector {
	s := uiacc.New()
	tb := val != "false" // 状态位:除显式 "false" 外都当 true(便于 by=scrollable 直接用)
	switch by {
	case "text":
		s.Text(val)
	case "textContains":
		s.TextContains(val)
	case "textStartsWith":
		s.TextStartsWith(val)
	case "textEndsWith":
		s.TextEndsWith(val)
	case "textMatches":
		s.TextMatches(val)
	case "desc":
		s.Desc(val)
	case "descContains":
		s.DescContains(val)
	case "descEndsWith":
		s.DescEndsWith(val)
	case "descMatches":
		s.DescMatches(val)
	case "id":
		s.ID(val)
	case "idContains":
		s.IDContains(val)
	case "idEndsWith":
		s.IDEndsWith(val)
	case "idMatches":
		s.IDMatches(val)
	case "class":
		s.Class(val)
	case "classEndsWith":
		s.ClassEndsWith(val)
	case "classMatches":
		s.ClassMatches(val)
	case "pkg":
		s.Pkg(val)
	case "clickable":
		s.Clickable(tb)
	case "longClickable":
		s.LongClickable(tb)
	case "checkable":
		s.Checkable(tb)
	case "checked":
		s.Checked(tb)
	case "scrollable":
		s.Scrollable(tb)
	case "editable":
		s.Editable(tb)
	case "enabled":
		s.Enabled(tb)
	case "selected":
		s.Selected(tb)
	case "focusable":
		s.Focusable(tb)
	case "focused":
		s.Focused(tb)
	case "password":
		s.Password(tb)
	case "index":
		if i, e := strconv.Atoi(val); e == nil {
			s.Index(i)
		}
	default:
		s.Text(val)
	}
	return s
}

// uiClick 读控件树 → 按选择器找控件 → 点其中心(无障碍选择器,分辨率无关)。
func uiClick(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		// 动作回执走标准 op_result 并回填 id:原来发的是无 id 的 ui_result,
		// 一来服务端按 id 配不上对(调用方只能不等结果、拿一句假的"已点击"),
		// 二来和 ui_dump 挤同一条通道,一旦带 id 就会被控件树的等待者误消费。
		opResult(ctx, c.ID, ok, msg, nil)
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
	// 回填 c.ID:server 的 CaptureUITree 下发 ui_dump 时带唯一 id,这里原样带回,
	// 让 server 按 id 精确配对回执(避免与动作类 ui_result 串味)。控制台/MCP 主动 dump 时 id 为空 → 走广播。
	send := func(ok bool, msg string, nodes []map[string]any) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "ui_result", "deviceId": ctx.ID, "id": c.ID, "ok": ok, "msg": msg, "nodes": nodes})
	}
	all, err := uiacc.Dump()
	if err != nil {
		send(false, "读控件树失败: "+err.Error(), nil)
		return
	}
	out := make([]map[string]any, 0, len(all))
	for _, n := range all {
		// 保留"可交互/有信息"的控件:有文字/描述,或可点/可滚/可编辑/可勾选(无文字容器也可能是滚动区/开关)
		if n.Text == "" && n.Desc == "" && !n.Clickable && !n.Scrollable && !n.Editable && !n.Checkable {
			continue // 跳过纯布局容器,减噪
		}
		out = append(out, map[string]any{
			"text": n.Text, "desc": n.Desc, "id": n.ID, "class": n.Class,
			// 状态位(LLM 据此判断控件性质:可点/可滚/勾选框/密码框/开关…)。parent/index 为全树语义,
			// 过滤子集里会失真,故不放这里(树导航用 agent 侧 uiacc 全树 API)。
			"clickable": n.Clickable, "scrollable": n.Scrollable, "checkable": n.Checkable,
			"checked": n.Checked, "editable": n.Editable, "selected": n.Selected,
			"focused": n.Focused, "enabled": n.Enabled, "password": n.Password,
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
		// 动作回执走标准 op_result 并回填 id:原来发的是无 id 的 ui_result,
		// 一来服务端按 id 配不上对(调用方只能不等结果、拿一句假的"已点击"),
		// 二来和 ui_dump 挤同一条通道,一旦带 id 就会被控件树的等待者误消费。
		opResult(ctx, c.ID, ok, msg, nil)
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
