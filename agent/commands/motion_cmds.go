// Package commands 桥接层:把"命令名 → 能力调用"注册进 core。
// 每个文件一类能力;加命令只在这里加,不动 core / main。
package commands

import (
	"strconv"
	"strings"
	"time"

	"autogov1/agent/core"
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
	if motion.IMEInstalled() {
		if err := motion.IMEInputText(c.Text); err == nil {
			time.Sleep(300 * time.Millisecond)
			if ok, _ := verifyInput(c.Text); ok {
				opResult(ctx, c.ID, true, "已输入(ADBKeyBoard)", nil)
				return
			}
			// 广播发了但没落进框:可能没焦点,也可能这个框不认。退回桥再试一次。
		}
	}

	via, err := motion.Text(c.Text)
	if err != nil {
		opResult(ctx, c.ID, false, "输入失败: "+err.Error(), nil)
		return
	}
	time.Sleep(250 * time.Millisecond) // 等控件树反映出新文本
	if ok, detail := verifyInput(c.Text); !ok {
		opResult(ctx, c.ID, false, "输入未生效("+via+"):"+detail, nil)
		return
	}
	opResult(ctx, c.ID, true, "已输入("+via+")", nil)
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
