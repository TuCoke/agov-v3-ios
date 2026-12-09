//go:build ios

package core

func ImePrepare()                            {}
func ImeGetClipboard() string                { return ImeGetClipText() }
func ImeSetClipboard(text string) bool       { return ImeSetClipText(text) }
func ImeSendText(text string, displayId int) { ImeInputText(text, displayId) }

// 以下三个接口仅支持安卓，iOS 保留声明但不执行。
func ImeKeyAction(code int)            {}
func ImeGetList() []string             { return nil }
func ImeSetCurrent(packageName string) {}
