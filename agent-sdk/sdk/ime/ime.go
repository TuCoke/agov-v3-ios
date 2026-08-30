// Package ime 剪贴板、文本输入与输入法(胶水:框架桥 + shell)。
package ime

import (
	"encoding/base64"
	"strings"

	"autogov.dev/sdk/internal/bridge"
	"autogov.dev/sdk/internal/dev"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// GetClipText 读系统剪贴板文本。
func GetClipText() string {
	reply, ok := bridge.Exec("dev.clipget")
	if !ok {
		return ""
	}
	f := strings.Fields(reply) // "ok <b64>"
	if len(f) < 2 {
		return ""
	}
	b, err := base64.StdEncoding.DecodeString(f[1])
	if err != nil {
		return ""
	}
	return string(b)
}

// SetClipText 写系统剪贴板。
func SetClipText(text string) bool { _, ok := bridge.Exec("dev.clipset " + b64(text)); return ok }

// InputText 往当前焦点输入框输入文字(中文可用)。
func InputText(text string) bool { _, ok := bridge.Exec("ui.input " + b64(text)); return ok }

// PasteText 写剪贴板再粘贴到焦点输入框。
func PasteText(text string) bool {
	if !SetClipText(text) {
		return false
	}
	_, ok := bridge.Exec("ui.paste")
	return ok
}

// GetIMEList 已安装输入法 ID 列表。
func GetIMEList() []string {
	out, _ := dev.Shell("ime list -s -a")
	var res []string
	for _, ln := range strings.Split(out, "\n") {
		if ln = strings.TrimSpace(ln); ln != "" {
			res = append(res, ln)
		}
	}
	return res
}

// GetCurrentIME 当前输入法 ID。
func GetCurrentIME() string {
	out, _ := dev.Shell("settings get secure default_input_method")
	return strings.TrimSpace(out)
}

// SetCurrentIME 切换输入法(需已启用)。
func SetCurrentIME(imeID string) error { return dev.Run("ime enable " + imeID + "; ime set " + imeID) }
