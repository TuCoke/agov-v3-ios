package ime

import (
	"github.com/Dasongzi1366/AutoGo/core"
)

// GetClipText 获取剪贴板内容
func GetClipText() string {
	return core.ImeGetClipText()
}

// SetClipText 设置剪贴板内容
func SetClipText(text string) bool {
	return core.ImeSetClipText(text)
}

// InputText 向指定屏幕上已点击的编辑框输入文本，主屏 displayId 为 0。
// 虚拟屏输入串行执行并恢复该屏编辑框和选区；失败时记录错误，不回落到主屏。
func InputText(text string, displayId int) {
	core.ImeInputText(text, displayId)
}
