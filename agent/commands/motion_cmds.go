// Package commands 桥接层:把"命令名 → 能力调用"注册进 core。
// 每个文件一类能力;加命令只在这里加,不动 core / main。
package commands

import (
	"strconv"
	"strings"
	"time"

	"autogov1/agent/core"
	"autogov1/agent/device"
	"autogov1/agent/motion"
	"autogov1/agent/uiacc"
)

func init() {
	core.Register("tap", func(ctx *core.Ctx, c core.Cmd) { motion.Tap(c.X, c.Y) })
	core.Register("swipe", func(ctx *core.Ctx, c core.Cmd) { go motion.Swipe(c.X, c.Y, c.X2, c.Y2, c.Dur) })
	core.Register("key", func(ctx *core.Ctx, c core.Cmd) { motion.Key(c.Key) })
	core.Register("text", func(ctx *core.Ctx, c core.Cmd) { go inputText(ctx, c) })
	core.Register("touch", func(ctx *core.Ctx, c core.Cmd) {
		switch c.Action {
		case 0:
			motion.TouchDown(c.X, c.Y)
		case 2:
			motion.TouchMove(c.X, c.Y)
		case 1:
			motion.TouchUp()
		}
	})
	// 长按:x/y 归一化,dur 毫秒(默认 600)
	core.Register("long_press", func(ctx *core.Ctx, c core.Cmd) { go motion.LongPress(c.X, c.Y, c.Dur) })
	// 双指缩放:x/y=中心,x2=起始半径,y2=结束半径(均归一化,半径按屏宽),dur 毫秒。y2>x2 放大,y2<x2 缩小
	core.Register("pinch", func(ctx *core.Ctx, c core.Cmd) { go motion.Pinch(c.X, c.Y, c.X2, c.Y2, c.Dur) })
}

// inputText 输入文字并回真实结果(哪条通道生效,或为什么失败)。
//
// 坐标类动作(tap/swipe/key)点了就是点了,不必回执;但输入不同:没有输入焦点、
// 输入法被 ROM 拦、中文走 shell 丢字符,都会真的失败。以前一律当成功,
// 模型据此以为已经填好了,后面全错。
func inputText(ctx *core.Ctx, c core.Cmd) {
	// 第一梯队:ADBKeyBoard 输入法(用时临时切过去,用完切回,人工打字不受影响)。
	//
	// 【为什么排在桥前面】它走 commitText,和人打字同一条路径,联想/TextWatcher 都会触发;
	// 而桥的 ui.input(setText)在"要联想的搜索框"上经常塞进去却不触发后续。
	// 【为什么不常驻】它没可见键盘,设成默认人就打不了字了(养号机要人登录/验证码),
	// 所以 IMEInputText 内部是"记住当前输入法→切过去→广播→切回",每次多约 1 秒。
	// 只在装了它时试;失败(没焦点/切换超时/读不到当前输入法)自动退回桥,不把话说死。
	// ① 会话模式:ADBKeyBoard 已由 ime_on 切成当前输入法。直接【清空 + commitText】,
	// 【不切输入法】—— 评论框这类底部弹层就靠"不中途切"才不被收起(真机实测),联想也触发。
	if motion.IMEActive() {
		if err := motion.IMETypeInSession(c.Text); err == nil {
			time.Sleep(300 * time.Millisecond)
			if ok, _ := verifyInput(c.Text); ok {
				opResult(ctx, c.ID, true, "已输入(ADBKeyBoard 会话)", nil)
				return
			}
		}
		// 会话里 commitText 没落进框 → 退到粘贴(仍不切输入法)
	}

	// ② 剪贴板 + 粘贴(ACTION_PASTE),非破坏性。空文本跳过(清空交给下面 SET_TEXT 传空串)。
	if strings.TrimSpace(c.Text) != "" && pasteInput(c.Text) {
		time.Sleep(250 * time.Millisecond)
		if ok, _ := verifyInput(c.Text); ok {
			opResult(ctx, c.ID, true, "已输入(剪贴板粘贴)", nil)
			return
		}
	}

	// ③ 桥 ui.input(ACTION_SET_TEXT)→ shell input text(见 motion.Text)。也非破坏性。
	if via, err := motion.Text(c.Text); err == nil {
		time.Sleep(250 * time.Millisecond) // 等控件树反映出新文本
		if ok, _ := verifyInput(c.Text); ok {
			opResult(ctx, c.ID, true, "已输入("+via+")", nil)
			return
		}
	}

	// ④ 最后手段:临时切 IME(仅【非会话】时;整页顽固框才用得上,会砸底部弹层所以放最后)。
	if !motion.IMEActive() && motion.IMEInstalled() {
		if err := motion.IMEInputText(c.Text); err == nil {
			time.Sleep(300 * time.Millisecond)
			if ok, _ := verifyInput(c.Text); ok {
				opResult(ctx, c.ID, true, "已输入(ADBKeyBoard 临时)", nil)
				return
			}
		}
	}

	_, detail := verifyInput(c.Text)
	opResult(ctx, c.ID, false, "输入未生效(会话/粘贴/桥都没成):"+detail, nil)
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
		if strings.Contains(n.Text, want) {
			return true, ""
		}
		return false, "焦点输入框当前内容是 " + strconv.Quote(n.Text)
	}
	return false, "屏幕上没有获得焦点的输入框 —— 需要先点中目标输入框再输入"
}
