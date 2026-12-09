// Package ime 提供剪贴板、文本输入及输入法操作。
package ime

import "github.com/Dasongzi1366/AutoGo/core"

// 保留原 ime 包在 core 初始化完成后读取运行环境的时机。
func init() { core.ImePrepare() }

func GetClipText() string          { return core.ImeGetClipboard() }
func SetClipText(text string) bool { return core.ImeSetClipboard(text) }

// InputText 的 displayId 可选，默认 0（主屏幕）。
func InputText(text string, displayId ...int) {
	core.ImeSendText(text, core.ResolveDisplayID(displayId...))
}

// KeyAction 仅支持安卓；iOS 不执行。
func KeyAction(code int) { core.ImeKeyAction(code) }

// GetIMEList 仅支持安卓；iOS 返回 nil。
func GetIMEList() []string { return core.ImeGetList() }

// SetCurrentIME 仅支持安卓；iOS 不执行。
func SetCurrentIME(packageName string) { core.ImeSetCurrent(packageName) }
