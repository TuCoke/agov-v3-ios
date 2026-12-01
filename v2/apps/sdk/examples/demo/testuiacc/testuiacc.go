// Package testuiacc 测试 uiacc 包(控件树 / UiAutomation)。
// 依赖桥 + 当前界面有控件;测试前会打开系统设置。
package testuiacc

import (
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("uiacc —— 控件树 / UiAutomation")

	app.Launch("com.android.settings", 0)
	utils.Sleep(1500)

	nodes := uiacc.Dump()
	tk.V("Dump() 节点数", len(nodes))
	if len(nodes) == 0 {
		tk.N("控件树为空 —— 桥可能没起或被占用,后续跳过")
		return
	}

	// 统计各类控件
	tv := uiacc.New(0).ClassName("android.widget.TextView").Find()
	tk.V("TextView 数量", len(tv))
	clickable := uiacc.New(0).Clickable(true).Find()
	tk.V("可点击控件数量", len(clickable))

	// 读第一个 TextView 的属性
	if o := uiacc.New(0).ClassName("android.widget.TextView").FindOnce(); o != nil {
		tk.V("首个 TextView.GetText", o.GetText())
		r := o.GetBounds()
		tk.V("  GetBounds", utils.Sprintf("[%d,%d,%d,%d] center(%d,%d)", r.Left, r.Top, r.Right, r.Bottom, r.CenterX, r.CenterY))
		tk.V("  GetClassName", o.GetClassName())
		tk.V("  GetClickable", o.GetClickable())
		tk.V("  GetChildCount", o.GetChildCount())
	} else {
		tk.N("没找到 TextView")
	}

	// 树导航:根节点 / 子节点
	root := nodes[0]
	tk.V("nodes[0].IsRoot", root.IsRoot())
	tk.V("nodes[0] 直接子节点数", len(uiacc.ChildrenOf(nodes, root)))

	// 选择器命中判断
	tk.V("Exists(TextContains 设置)", uiacc.New(0).TextContains("设置").Exists())

	// 滚动:找一个可滚动容器滚一下
	if sc := uiacc.New(0).Scrollable(true).FindOnce(); sc != nil {
		tk.A("ScrollForward", sc.ScrollForward())
		utils.Sleep(500)
		tk.A("ScrollBackward", sc.ScrollBackward())
	} else {
		tk.N("没找到可滚动容器,跳过滚动")
	}
}
