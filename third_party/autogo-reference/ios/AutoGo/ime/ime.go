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

// InputText 向当前焦点控件输入文本
func InputText(text string) {
	core.ImeInputText(text)
}
