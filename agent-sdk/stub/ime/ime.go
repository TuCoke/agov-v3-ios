// Package ime 剪贴板、文本输入与输入法(胶水:框架桥 + shell)。
package ime

// GetClipText 读系统剪贴板文本。
func GetClipText() string { var r0 string; return r0 }

// "ok <b64>"

// SetClipText 写系统剪贴板。
func SetClipText(text string) bool { var r0 bool; return r0 }

// InputText 往当前焦点输入框输入文字(中文可用)。
func InputText(text string) bool { var r0 bool; return r0 }

// PasteText 写剪贴板再粘贴到焦点输入框。
func PasteText(text string) bool { var r0 bool; return r0 }

// GetIMEList 已安装输入法 ID 列表。
func GetIMEList() []string { var r0 []string; return r0 }

// GetCurrentIME 当前输入法 ID。
func GetCurrentIME() string { var r0 string; return r0 }

// SetCurrentIME 切换输入法(需已启用)。
func SetCurrentIME(imeID string) error { var r0 error; return r0 }
