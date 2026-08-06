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
