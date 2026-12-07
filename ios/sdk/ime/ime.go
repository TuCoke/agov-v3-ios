//go:build ios

package ime

import (
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/internal/displayid"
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
func InputText(text string, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	core.ImeInputText(text, displayId)
}

// Android input-method management has no iOS counterpart in the unified SDK.
func KeyAction(code int)               {}
func GetIMEList() []string             { return nil }
func SetCurrentIME(packageName string) {}
