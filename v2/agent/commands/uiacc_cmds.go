package commands

import (
	"encoding/base64"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/ui"
)

func init() {
	core.Register("ui_click", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiClick(ctx, c) }) })
	core.Register("ui_dump", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiDump(ctx, c) }) })
	core.Register("observe", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { observe(ctx, c) }) })
	core.Register("ui_scroll", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiScroll(ctx, c) }) })
	core.Register("ui_long_click", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiLongClick(ctx, c) }) })
	core.Register("ui_wait", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiWait(ctx, c) }) })
	// 节点动作 / 剪贴板配套(对标 AutoGo UiObject.Copy/Cut/Paste/Collapse/Expand/SetSelection)
	core.Register("ui_paste", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiActResult(ctx, c, "ui.paste", "粘贴") }) })
	core.Register("ui_copy", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiActResult(ctx, c, "ui.copy", "复制") }) })
	core.Register("ui_cut", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { uiActResult(ctx, c, "ui.cut", "剪切") }) })
	core.Register("ui_collapse", func(ctx *core.Ctx, c core.Cmd) {
		core.Go(ctx, func() { uiActResult(ctx, c, "ui.collapse "+c.By+" "+b64(c.Val), "折叠") })
	})
	core.Register("ui_expand", func(ctx *core.Ctx, c core.Cmd) {
		core.Go(ctx, func() { uiActResult(ctx, c, "ui.expand "+c.By+" "+b64(c.Val), "展开") })
	})
	core.Register("ui_setsel", func(ctx *core.Ctx, c core.Cmd) {
		// 选区起止复用 Value(start)/Dur(end);By/Val 空则作用于当前焦点输入框
		core.Go(ctx, func() {
			uiActResult(ctx, c, fmt.Sprintf("ui.setsel %s %s %d %d", by0(c.By), b64(c.Val), c.Value, c.Dur), "设选区")
		})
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
	reply, ok := motion.UtilsExec(line)
	if ok {
		opResult(ctx, c.ID, true, label+": 成功", nil)
		return
	}
	// 【把桥回的原因带出来】。原来这里一律报"失败(桥不可用 / 无匹配控件 / 无输入焦点)",
	// 三种可能并列摆着 —— 而它们的下一步完全不同(重启 agent / 换选择器 / 先点输入框)。
	// 真实事故:LLM 执行"输入中文"时报这一句,查了半天才能确定是哪一种。
	opResult(ctx, c.ID, false, label+": "+bridgeReason(reply), nil)
}

// bridgeReason 把桥的错误码翻成"接下来该做什么"。
//
// 【为什么错误文案值得写这么细】报错的读者不只是人:LLM 拿到回执后要自己决定下一步
// (再点一次输入框?换逐字输入?还是这台机器有问题该放弃?)。一句含糊的"失败"
// 只会让它原地重试到超时。空回执和有回执是两回事 —— 前者是【传输层】断了(桥没起来),
// 后者说明桥活着、只是这个动作做不成,后一种重启 agent 完全没用。
func bridgeReason(reply string) string {
	code := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(reply), "err"))
	switch {
	case strings.TrimSpace(reply) == "":
		// 空回执 = 连接已废且重连后仍然没送出去(motion 那边已经自动重试过一次)。
		return "桥连不上(重连也没成功;看 agent 日志里的 [utils] 行)"
	case strings.HasPrefix(code, "no_bridge"):
		return "utils 桥起不来(app_process/dex 有问题;看 agent 日志的 [utils] 行)"
	case strings.HasPrefix(code, "bridge_lost"):
		// 【不能自动重试的那一种】:命令已经发到桥里了,回执丢了 ——
		// 它可能已经执行完、执行了一半、或者压根没执行。重试会造成重复粘贴/重复点击,
		// 所以这里如实说"状态不确定",让人(或模型)自己看一眼屏幕再决定。
		return "桥在执行过程中断开,这一步是否生效不确定(先看一眼屏幕,别直接重试)"
	case strings.HasPrefix(code, "no_uiautomation"):
		return "控件树服务连不上 —— 桥活着但 UiAutomation 没连上(多半被别的进程占着),重启 agent"
	case strings.HasPrefix(code, "no_window"):
		return "取不到当前窗口(锁屏 / 黑屏 / 正在切窗口),亮屏解锁后重试"
	case strings.HasPrefix(code, "no_focus"):
		return "当前没有输入焦点 —— 先点一下输入框,再输入"
	case strings.HasPrefix(code, "refused"):
		// 带上焦点控件的类名和 editable(桥给的),这两个值基本能认出是哪种输入框。
		return "焦点控件拒绝了这个动作(" + code + ")—— WebView 里的输入框常不支持粘贴,可改逐字输入;剪贴板为空也会这样"
	case code == "":
		return "失败(没找到匹配控件,或该控件不支持这个动作)"
	default:
		return "失败(桥回:" + strings.TrimSpace(reply) + ")"
	}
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

// tryTouchUIAction 让控件点击/长按/滚动遵循同一触摸策略；读树与输入法仍可用Java。
func tryTouchUIAction(line string) (bool, error) {
	if motion.CFirst() && motion.HasInjector() {
		return false, nil
	}
	ack, ok := motion.UtilsExec(line)
	command, _, _ := strings.Cut(line, " ")
	log.Printf("[input] command=%s backend=java_ui ok=%t", command, ok)
	if ack == "err bridge_lost" {
		return false, &motion.InputError{Backend: "java_ui", Stage: "ack"}
	}
	return ok, nil
}

// uiLongClick 长按控件；C优先时读控件树后走坐标长按，否则优先Java控件动作。
func uiLongClick(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		// 动作回执走标准 op_result 并回填 id:原来发的是无 id 的 ui_result,
		// 一来服务端按 id 配不上对(调用方只能不等结果、拿一句假的"已点击"),
		// 二来和 ui_dump 挤同一条通道,一旦带 id 就会被控件树的等待者误消费。
		opResult(ctx, c.ID, ok, msg, nil)
	}
	if ok, err := tryTouchUIAction("ui.longclick " + c.By + " " + base64.StdEncoding.EncodeToString([]byte(c.Val))); inputFailure(ctx, c, err) {
		return
	} else if ok {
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
	if inputFailure(ctx, c, motion.LongPressChecked(float64(n.CenterX())/float64(ctx.W), float64(n.CenterY())/float64(ctx.H), 600)) {
		return
	}
	send(true, fmt.Sprintf("坐标长按 @(%d,%d)", n.CenterX(), n.CenterY()))
}

// buildSelector 按 By 类型构造单条件选择器,默认按文字。全量对标 AutoGo uiacc 选择器:
//
//	文本/描述/id/类:{text|desc|id|class}{|Contains|StartsWith|EndsWith|Matches}(desc/id/class 无 StartsWith)+ pkg
//	状态位:clickable|longClickable|checkable|checked|scrollable|editable|enabled|selected|focusable|focused|password
//	        (val 为 "false" 表示要求该状态=false,否则=true)
//	层级:index(val 为整数)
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
	// 动作间隔:距上一次交互动作按配置等一段(默认 300~1200ms,见 actiongap 包)。
	// 不判断这次点的是什么 —— 只保证"动作之间像人一样有停顿"。
	actionGapLog("ui_click", actionGap(ctx, c.DeadlineAt))
	if !inputMayStart(ctx, c) {
		return
	}
	// C可用且优先C时跳过performAction，改为读树定位后走统一触摸通道。
	if ok, err := tryTouchUIAction("ui.click " + c.By + " " + base64.StdEncoding.EncodeToString([]byte(c.Val))); inputFailure(ctx, c, err) {
		return
	} else if ok {
		actionGapDone()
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
	// 落点在控件矩形内部随机取(不永远点几何中心):偏移限制在 1/5 尺寸、至多 12px,
	// 窄于 24px 的方向不偏 —— 既不像机器,又不会点到控件外面。
	tx, ty, err := motion.TapInsideChecked(n.X1, n.Y1, n.X2, n.Y2)
	actionGapDone()
	if inputFailure(ctx, c, err) {
		return
	}
	label := n.Text
	if label == "" {
		label = n.Desc
	}
	send(true, fmt.Sprintf("点击 %q @(%d,%d) [%s]", label, tx, ty, n.Class))
	log.Printf("[uiacc] click %s=%q 控件[%d,%d][%d,%d] 落点(%d,%d) 中心(%d,%d)",
		c.By, c.Val, n.X1, n.Y1, n.X2, n.Y2, tx, ty, n.CenterX(), n.CenterY())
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

// uiScroll 滚动：C优先时在容器内部滑动，否则优先Java控件滚动；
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
	if ok, err := tryTouchUIAction(line); inputFailure(ctx, c, err) {
		return
	} else if ok {
		send(true, fmt.Sprintf("已滚动(action=%d)", c.Action))
		log.Printf("[uiacc] scroll by=%q val=%q dir=%d (UiAutomation)", c.By, c.Val, c.Action)
		return
	}
	// C优先时在指定容器内部滑动，不能把指定控件滚动悄悄变成整屏操作。
	x, y1, y2 := 0.5, 0.7, 0.35
	if motion.CFirst() && motion.HasInjector() {
		nodes, err := uiacc.Dump()
		if err != nil {
			send(false, "读滚动容器失败: "+err.Error())
			return
		}
		selector := uiacc.New().Scrollable(true)
		if c.By != "" {
			selector = buildSelector(c.By, c.Val)
		}
		n, found := selector.FindOne(nodes)
		if !found {
			send(false, "未找到滚动容器，动作未执行")
			return
		}
		left, top := max(0, n.X1), max(0, n.Y1)
		right, bottom := min(ctx.W, n.X2), min(ctx.H, n.Y2)
		if right <= left || bottom <= top {
			send(false, "滚动容器不在屏幕内，动作未执行")
			return
		}
		x = float64(left+right) / 2 / float64(ctx.W)
		y1 = float64(top+(bottom-top)*3/4) / float64(ctx.H)
		y2 = float64(top+(bottom-top)/4) / float64(ctx.H)
	}
	if c.Action == 1 {
		y1, y2 = y2, y1
	}
	if inputFailure(ctx, c, motion.SwipeChecked(x, y1, x, y2, 300)) {
		return
	}
	send(true, fmt.Sprintf("滚动手势已返回(dir=%d)，效果待验证", c.Action))
	log.Printf("[uiacc] scroll dir=%d (touch policy=%s)", c.Action, motion.InputBackend)
}

// observe 产出【可操作元素清单】—— 给 LLM 看的精简视图,不是给人看的全树。
//
// 为什么单开一个命令而不复用 ui_dump:ui_dump 是"全量诊断视图",一台真机实测
// 返回 300 个节点、10 万字符 —— 直接喂给模型既烧 token,又让它在一堆布局容器里
// 找目标(前几十条全是 ScreenView/RelativeLayout 这种没有任何可辨识信息的壳)。
//
// 这里按三条规则筛到只剩"真能点的东西",实测 300 → 39 个、10 万字符 → 1.5k:
//  1. 在屏幕内   —— 控件树里有大量负坐标/越界的离屏节点
//  2. 可交互     —— clickable/editable/scrollable/checkable,不可交互的看了也没用
//  3. 可辨识     —— 有 text/desc/id,否则模型无法指认是哪个
//
// 再去掉父子重复(容器和内部 TextView 常常同位置同文字,只留最可能被点的那个)。
//
// 输出刻意用极短字段名(i/t/x/y/k),这份数据每一轮决策都要进上下文,省一个字是一个。
func observe(ctx *core.Ctx, c core.Cmd) {
	all, err := uiacc.Dump()
	if err != nil {
		opResult(ctx, c.ID, false, "读控件树失败: "+err.Error(), nil)
		return
	}
	type el struct {
		I int     `json:"i"`
		T string  `json:"t"`
		X float64 `json:"x"`
		Y float64 `json:"y"`
		K string  `json:"k"`
	}
	seen := map[string]bool{}
	out := make([]el, 0, 40)
	for _, n := range all {
		if !n.Enabled {
			continue
		}
		// 「可交互 或 有文字」都要 —— 只留 clickable 是不够的:
		// 实测小米设置页里 WLAN/蓝牙/移动网络 全是 clickable=false(点击由父容器处理),
		// 只按 clickable 过滤会把整页列表项滤光,只剩 3 个壳,模型什么也点不了。
		// 这类文字项直接点它的坐标是有效的(父容器覆盖该区域)。
		interactive := n.Clickable || n.Editable || n.Scrollable || n.Checkable || n.LongClickable
		if !interactive && n.Text == "" && n.Desc == "" {
			continue
		}
		cx := float64(n.CenterX()) / float64(ctx.W)
		cy := float64(n.CenterY()) / float64(ctx.H)
		if cx < 0 || cx > 1 || cy < 0 || cy > 1 {
			continue // 离屏元素
		}
		label := n.Text
		if label == "" {
			label = n.Desc
		}
		if label == "" && n.ID != "" {
			if i := strings.LastIndexByte(n.ID, '/'); i >= 0 {
				label = n.ID[i+1:] // com.pkg:id/btn_send -> btn_send
			} else {
				label = n.ID
			}
			if meaninglessID(label) {
				label = "" // 混淆过的资源名,等于没有
			}
		}
		if label == "" {
			continue // 无从指认,跳过(纯图标按钮靠截图/OCR 补,见 MCP 侧说明)
		}
		if len([]rune(label)) > 30 {
			label = string([]rune(label)[:30]) + "…"
		}
		// 父子去重:同文字 + 中心点几乎重合的,只留第一个(树是从外往内遍历,
		// 外层容器通常才是真正接收点击的那个)
		key := fmt.Sprintf("%s|%.2f|%.2f", label, cx, cy)
		if seen[key] {
			continue
		}
		seen[key] = true

		// k 让模型知道这是什么、能不能点:btn=明确可点,text=文字项(多半也能点,由父容器接管)
		kind := "text"
		switch {
		case n.Editable:
			kind = "input"
		case n.Checkable:
			kind = "check"
		case n.Scrollable:
			kind = "list"
		case n.Clickable || n.LongClickable:
			kind = "btn"
		}
		out = append(out, el{I: len(out) + 1, T: label, X: round3(cx), Y: round3(cy), K: kind})
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("可操作元素 %d 个(全树 %d)", len(out), len(all)), out)
	log.Printf("[observe] %d/%d 个可操作元素", len(out), len(all))
}

func round3(v float64) float64 { return float64(int(v*1000+0.5)) / 1000 }

// meaninglessID 判断这个从控件 id 派生出来的名字是不是纯噪声。
//
// 小红书这类 App 会做资源名混淆,控件 id 全是 "0_resource_name_obfuscated" ——
// 它不为空,于是躲过了"无从指认就跳过"那一关,却让清单里冒出一堆长得一模一样的条目。
// 后果比没有标签更糟:模型以为这是能区分的标识,照着点,真机上因此在
// 「点 #1 → 返回 → 点 #1」之间来回振荡了九步。宁可不给,也不能给假线索。
func meaninglessID(s string) bool {
	l := strings.ToLower(s)
	return strings.Contains(l, "obfuscated") || strings.Contains(l, "resource_name")
}
