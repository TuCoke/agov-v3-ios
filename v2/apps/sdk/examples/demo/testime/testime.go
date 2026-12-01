// Package testime 测试 ime 包(剪贴板 / 文本输入 / 输入法)。
package testime

import (
	"gomaton.dev/sdk/ime"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("ime —— 剪贴板 / 输入法")

	// ---- 剪贴板(确定性) ----
	const clip = "autogov-剪贴板-测试"
	tk.A("SetClipText", ime.SetClipText(clip))
	utils.Sleep(300)
	got := ime.GetClipText()
	tk.V("GetClipText", got)
	tk.V("剪贴板往返一致", got == clip)

	// ---- 输入法列表 / 当前 ----
	tk.V("GetCurrentIME", ime.GetCurrentIME())
	list := ime.GetIMEList()
	tk.V("GetIMEList 数量", len(list))
	for _, id := range list {
		tk.N("  IME: %s", id)
	}

	// ---- 文本输入:需焦点输入框,这里只发命令看是否被接受 ----
	tk.A("InputText(需焦点框)", ime.InputTextWithStatus("hello"))
	tk.A("PasteText(需焦点框)", ime.PasteText("world"))
	tk.N("InputText/PasteText 真实效果要有焦点输入框才可见;这里只验证命令通道")
}
