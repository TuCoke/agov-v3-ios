// Package commands 桥接层:把"命令名 → 能力调用"注册进 core。
// 每个文件一类能力;加命令只在这里加,不动 core / main。
package commands

import (
	"log"
	"strconv"
	"strings"
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/info"
	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/ui"
)

func init() {
	// 每个"会改变界面"的动作都先过一次动作间隔(actiongap),再执行、再记一笔。
	// 只跟手的 touch(down/move/up)不算 —— 那是一个手势内部的连续事件,插间隔会改变手势本身。
	core.Register("tap", func(ctx *core.Ctx, c core.Cmd) {
		actionGapLog("tap", actionGap(ctx, c.DeadlineAt))
		if !inputMayStart(ctx, c) {
			return
		}
		err := motion.TapChecked(c.X, c.Y)
		actionGapDone()
		if inputFailure(ctx, c, err) {
			return
		}
		actionReturned(ctx, c)
	})
	core.Register("swipe", func(ctx *core.Ctx, c core.Cmd) {
		core.Go(ctx, func() {
			actionGapLog("swipe", actionGap(ctx, c.DeadlineAt))
			if !inputMayStart(ctx, c) {
				return
			}
			err := motion.SwipeChecked(c.X, c.Y, c.X2, c.Y2, c.Dur)
			actionGapDone()
			if inputFailure(ctx, c, err) {
				return
			}
			actionReturned(ctx, c)
		})
	})
	core.Register("key", func(ctx *core.Ctx, c core.Cmd) {
		actionGapLog("key", actionGap(ctx, c.DeadlineAt))
		motion.Key(c.Key)
		actionGapDone()
		actionReturned(ctx, c)
	})
	core.Register("text", func(ctx *core.Ctx, c core.Cmd) {
		core.Go(ctx, func() {
			actionGapLog("text", actionGap(ctx, c.DeadlineAt))
			inputText(ctx, c)
			actionGapDone()
		})
	})
	core.Register("touch", func(ctx *core.Ctx, c core.Cmd) {
		if len(c.Frames) > 0 {
			if inputFailure(ctx, c, motion.TouchFrameChecked(c.Frames[0])) {
				return
			}
			actionReturned(ctx, c)
			return
		}
		var err error
		switch c.Action {
		case 0:
			err = motion.TouchDownChecked(c.X, c.Y)
		case 2:
			err = motion.TouchMoveChecked(c.X, c.Y)
		case 1:
			err = motion.TouchUpChecked()
		default:
			if c.ID != "" {
				opResult(ctx, c.ID, false, "触摸阶段无效", nil)
			}
			return
		}
		if inputFailure(ctx, c, err) {
			return
		}
		actionReturned(ctx, c)
	})
	// 长按:x/y 归一化,dur 毫秒(默认 600)
	core.Register("long_press", func(ctx *core.Ctx, c core.Cmd) {
		core.Go(ctx, func() {
			actionGapLog("long_press", actionGap(ctx, c.DeadlineAt))
			if !inputMayStart(ctx, c) {
				return
			}
			err := motion.LongPressChecked(c.X, c.Y, c.Dur)
			actionGapDone()
			if inputFailure(ctx, c, err) {
				return
			}
			actionReturned(ctx, c)
		})
	})
	// 双指缩放:x/y=中心,x2=起始半径,y2=结束半径(均归一化,半径按屏宽),dur 毫秒。y2>x2 放大,y2<x2 缩小
	core.Register("pinch", func(ctx *core.Ctx, c core.Cmd) {
		core.Go(ctx, func() {
			actionGapLog("pinch", actionGap(ctx, c.DeadlineAt))
			if !inputMayStart(ctx, c) {
				return
			}
			err := motion.PinchChecked(c.X, c.Y, c.X2, c.Y2, c.Dur)
			actionGapDone()
			if inputFailure(ctx, c, err) {
				return
			}
			actionReturned(ctx, c)
		})
	})
	core.Register("gesture", func(ctx *core.Ctx, c core.Cmd) {
		core.Go(ctx, func() {
			actionGapLog("gesture", actionGap(ctx, c.DeadlineAt))
			if !inputMayStart(ctx, c) {
				return
			}
			err := motion.GestureChecked(actionContext(ctx), c.Frames)
			actionGapDone()
			if inputFailure(ctx, c, err) {
				return
			}
			actionReturned(ctx, c)
		})
	})
	core.Register("input_reset", func(ctx *core.Ctx, c core.Cmd) {
		if inputFailure(ctx, c, motion.ResetInput(c.On)) {
			return
		}
		actionReturned(ctx, c)
	})
	core.Register("input_info", func(ctx *core.Ctx, c core.Cmd) { opResult(ctx, c.ID, true, "输入通道能力", motion.InputInfo()) })

}

// inputMayStart 在动作间隔等待结束后再次检查取消和截止时间。
func inputMayStart(ctx *core.Ctx, c core.Cmd) bool {
	if err := actionContext(ctx).Err(); err != nil {
		opResult(ctx, c.ID, false, "会话已结束，动作未开始", nil)
		return false
	}
	if c.DeadlineAt > 0 && time.Now().UnixMilli() >= c.DeadlineAt {
		opResult(ctx, c.ID, false, "命令已过期，动作未开始", nil)
		return false
	}
	return true
}

// inputFailure 将注入错误与命令关联；已经落指的失败上报未知，防止服务器重复动作。
func inputFailure(ctx *core.Ctx, c core.Cmd, err error) bool {
	if err == nil {
		return false
	}
	log.Printf("[input] command_id=%s command=%s error=%v", c.ID, c.Cmd, err)
	if c.ID != "" {
		if motion.InputUncertain(err) {
			ctx.ReplyUnknown(c.ID, err.Error(), nil)
		} else {
			opResult(ctx, c.ID, false, err.Error(), nil)
		}
	} else if motion.InputUncertain(err) && ctx.Conn != nil {
		// 实时跟手没有命令回执，出错后断开本次输入连接，让控制端停止继续发送旧手势。
		ctx.Conn.Close()
	}
	return true
}

// actionReturned 只确认动作函数已返回，不伪称页面效果或业务结果已验证。
func actionReturned(ctx *core.Ctx, c core.Cmd) {
	if c.ID != "" {
		opResult(ctx, c.ID, true, "动作函数已返回，效果待验证", nil)
	}
}

// inputText 输入文字并回真实结果(哪条通道生效,或为什么失败)。
//
// 坐标类动作(tap/swipe/key)点了就是点了,不必回执;但输入不同:没有输入焦点、
// 输入法被 ROM 拦、中文走 shell 丢字符,都会真的失败。以前一律当成功,
// 模型据此以为已经填好了,后面全错。
func inputText(ctx *core.Ctx, c core.Cmd) {
	// 先按四条输入路径试一次(每条都回读校验、防假成功,见 tryInputOnce)。
	if via, ok := tryInputOnce(c.Text); ok {
		opResult(ctx, c.ID, true, "已输入("+via+")", nil)
		return
	}

	// 没成时,最常见的原因是【屏幕上根本没有获得焦点的输入框】—— 上一步"点输入框"漏了、
	// 点偏了、或点了假成功(ui_click 爬祖先报 ok 却没真聚焦)。这一层自动补一次点击:
	// 找到最可能的输入框、点中让它聚焦,再把四路重试一遍。
	// 【点错也不会假成功】:重试后仍由 verifyInput 校验聚焦框内容,不含目标文本照样报失败。
	if !hasFocusedEditable() {
		focused, err := focusLikelyInput(ctx)
		if inputFailure(ctx, c, err) {
			return
		}
		if focused {
			time.Sleep(300 * time.Millisecond) // 等焦点稳定
			if via, ok := tryInputOnce(c.Text); ok {
				opResult(ctx, c.ID, true, "已输入(自动聚焦+"+via+")", nil)
				return
			}
		}
	}
	_, detail := verifyInput(c.Text)
	opResult(ctx, c.ID, false, "输入未生效(会话/粘贴/桥都没成):"+detail, nil)
}

// tryInputOnce 依次试四条输入路径,任一路径回读校验通过就返回 (路径名, true)。
// 各路径的取舍(为什么 IME 会话排桥前、为什么保留粘贴老路、临时切 IME 为何放最后)见分支注释。
func tryInputOnce(text string) (string, bool) {
	// ① 会话模式:ADBKeyBoard 已由 ime_on 切成当前输入法。直接【清空 + commitText】,
	// 【不切输入法】—— 评论框这类底部弹层靠"不中途切"才不被收起(真机实测),联想也触发。
	// 走 commitText 和人打字同一条路径(TextWatcher/联想都触发),比桥的 setText 更像真人。
	if motion.IMEActive() {
		if err := motion.IMETypeInSession(text); err == nil {
			time.Sleep(300 * time.Millisecond)
			if ok, _ := verifyInput(text); ok {
				return "ADBKeyBoard 会话", true
			}
		}
		// 会话里 commitText 没落进框 → 退到粘贴(仍不切输入法)
	}

	// ② 剪贴板 + 粘贴(ACTION_PASTE),非破坏性。空文本跳过(清空交给下面 SET_TEXT 传空串)。
	if strings.TrimSpace(text) != "" && pasteInput(text) {
		time.Sleep(250 * time.Millisecond)
		if ok, _ := verifyInput(text); ok {
			return "剪贴板粘贴", true
		}
	}

	// ③ 桥 ui.input(ACTION_SET_TEXT)→ shell input text(见 motion.Text)。也非破坏性。
	if via, err := motion.Text(text); err == nil {
		time.Sleep(250 * time.Millisecond) // 等控件树反映出新文本
		if ok, _ := verifyInput(text); ok {
			return via, true
		}
	}

	// ④ 最后手段:临时切 IME(仅【非会话】时;整页顽固框才用得上,会砸底部弹层所以放最后)。
	// 它没可见键盘、设成默认人就打不了字,所以 IMEInputText 内部是"记住→切过去→广播→切回"。
	if !motion.IMEActive() && motion.IMEInstalled() {
		if err := motion.IMEInputText(text); err == nil {
			time.Sleep(300 * time.Millisecond)
			if ok, _ := verifyInput(text); ok {
				return "ADBKeyBoard 临时", true
			}
		}
	}
	return "", false
}

// hasFocusedEditable 控件树里是否已经有获得焦点的可编辑框。
// 读不到控件树时返回 true(=别乱点:和 verifyInput 一样,宁可不动也不误伤)。
func hasFocusedEditable() bool {
	nodes, err := uiacc.Dump()
	if err != nil {
		return true
	}
	for _, n := range nodes {
		if n.Focused && n.Editable {
			return true
		}
	}
	return false
}

// focusLikelyInput 屏幕上没聚焦框时,自动点中"最可能是目标输入框"的可编辑控件让它聚焦。
//
// 选框:唯一的 Editable 直接点(发布/搜索页几乎都是这种);多个时选【面积最大】的 ——
// 主输入框通常比账号/验证码那种小框大。找不到可编辑框(WebView 摊平成一片)返回 false,
// 由上层保留原报错(那种得靠上游给坐标)。归一化坐标同"点控件":像素 / ctx.W(H)。
func focusLikelyInput(ctx *core.Ctx) (bool, error) {
	nodes, err := uiacc.Dump()
	if err != nil {
		return false, nil
	}
	var best *uiacc.Node
	bestArea := 0
	for i := range nodes {
		n := &nodes[i]
		if !n.Editable {
			continue
		}
		area := (n.X2 - n.X1) * (n.Y2 - n.Y1)
		if area <= 0 {
			continue
		}
		if best == nil || area > bestArea {
			best, bestArea = n, area
		}
	}
	if best == nil {
		return false, nil
	}
	_, _, err = motion.TapInsideChecked(best.X1, best.Y1, best.X2, best.Y2)
	return err == nil, err
}

// pasteInput 走"清空焦点框 → 写系统剪贴板 → ACTION_PASTE"这条老路(全程 utils 桥)。
//
// 【为什么单独保留这条】它是 MCP/flow 历史上输入中文的路径,和 SET_TEXT 不是一回事:
// 有的输入框(尤其 WebView / 自绘框)只认粘贴、不认 setText,反过来也有。作为兜底两条都在,
// 覆盖面才够。返回"动作是否发出去了",到底落没落进框由调用方回读控件树确认。
func pasteInput(text string) bool {
	// 先清空:ACTION_PASTE 是往光标处插入,不清会和框里旧内容拼成"旧+新"。
	// 空 b64 → 命令行是 "ui.input "(尾部空串),桥解析出空文本 = 清空焦点框。
	_, _ = motion.UtilsExec("ui.input ")
	if !device.SetClip(text) {
		return false // 剪贴板都没写进去就别粘 —— 否则会把上次剩在剪贴板里的内容粘出去,还报成功
	}
	_, ok := motion.UtilsExec("ui.paste")
	return ok
}

// verifyInput 回读控件树,确认文字真的落进了输入框。
//
// 为什么非回读不可:shell 的 `input text` 在【没有输入焦点】时既不报错也不生效
// (exit 0),桥路径同样可能落空。只看命令返回就会给出一句假的"已输入",
// 模型据此继续往下走 —— 实测踩过:点击输入框那步失败了,下一步照样"输入成功",
// 整轮搜索全白跑。
func verifyInput(want string) (bool, string) {
	nodes, err := uiacc.Dump()
	if err != nil {
		return true, "" // 读不到控件树就不拦:宁可放过,也别把本来成功的判成失败
	}
	for _, n := range nodes {
		if !n.Focused || !n.Editable {
			continue
		}
		if n.Password {
			return true, "" // 密码框拿不到明文,无从校验
		}
		if got := normInput(n.Text); got != "" && (strings.Contains(got, normInput(want)) || strings.HasSuffix(got, normInput(want))) {
			return true, ""
		}
		return false, "焦点输入框里是别的内容（当前 " + strconv.Itoa(len([]rune(n.Text))) + " 个字符，开头：\"" + previewText(n.Text, 24) + "\"），要输入的「" + previewText(want, 24) + "」没出现在其中"
	}

	// 【没有"获得焦点的可编辑节点"≠ 输入失败】
	//
	// 自绘 / WebView 的输入框在无障碍树里常常就不是 editable 节点(闲鱼发布页的
	// 描述框是个 FrameLayout,editable=false),对它们这条判据永远不成立 ——
	// 真机上 commitText 明明已经把字打进去了、屏幕上看得见,却一路报
	// "屏幕上没有获得焦点的输入框",引擎判失败、重试三次、整条流程中止。
	//
	// 所以退一步:整棵树里只要有节点【显示着】这段文字,就认成功。
	// 这比"有没有焦点框"更贴近我们真正想确认的事 —— 字到底进没进去。
	// 仍然拦得住真失败:压根没输进去时,树里不会凭空出现这段文字。
	if shown := textShownAnywhere(nodes, want); shown {
		return true, ""
	}
	return false, "屏幕上没有获得焦点的输入框,页面上也找不到这段文字 —— 多半是上一步没点中输入框"
}

// textShownAnywhere 整棵控件树里有没有节点显示着 want(text 或 desc)。
//
// 只在"找不到焦点输入框"时当兜底判据用。截断比较:输入框常有字数上限或
// 自动折行,长文本可能只显示前一截,拿整段去 Contains 会误判成失败。
func textShownAnywhere(nodes []uiacc.Node, want string) bool {
	r := []rune(want)
	if len(r) > 12 {
		r = r[:12] // 取开头一小段做指纹,够区分"输进去了"和"压根没输"
	}
	probe := string(r)
	if strings.TrimSpace(probe) == "" {
		return false
	}
	for _, n := range nodes {
		if strings.Contains(n.Text, probe) || strings.Contains(n.Desc, probe) {
			return true
		}
	}
	return false
}

// normInput 去掉所有空白后再比较。
//
// 【为什么必须去空白】输入框会自己重排文本：换行、缩进、markdown 里的 `**` 前后空格
// 都可能在控件树里和模型给的原串不一致。真机踩过：笔记明明写进去了（屏幕上看得见
// "**当前日期：2026年11月2日**"），控件树里却是 "** 当前日期：2026年11月2日**"，
// 于是一路判"输入未生效"，模型重试把已经写好的内容搅乱。
// 对用户来说这是同一段文字，判据就应该按"去掉空白后一致"来算。
func normInput(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case ' ', '\t', '\n', '\r', '\u3000', '\u00a0':
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// previewText 截取开头 n 个字符，用于把"框里到底是什么"写进错误信息。
// 只报"当前 N 个字符"没法排查 —— 看到 334 个字，谁也不知道那是笔记正文还是搜索框。
func previewText(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}
