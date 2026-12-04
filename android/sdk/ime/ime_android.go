//go:build android

// Package ime 剪贴板、文本输入与输入法(胶水:框架桥 + shell)。
//
// 能力总览:
//   - 剪贴板:GetClipText / SetClipText 读写系统剪贴板。
//   - 文本输入:InputText 往焦点输入框提交文本(走 commitText,能过联想/搜索框)、
//     PasteText 置剪贴板再粘贴。
//   - 输入法:GetCurrentIME / SetCurrentIME 查/切当前输入法、GetIMEList 列已装输入法。
//     惯例是「用时切、用完切回」,不设默认,免挡人工打字。
package ime

import (
	"context"
	"encoding/base64"
	"gomaton.dev/sdk/internal/displayid"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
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
func InputTextWithStatus(text string) bool { _, ok := bridge.Exec("ui.input " + b64(text)); return ok }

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
func SetCurrentIMEWithError(imeID string) error {
	return dev.Run("ime enable " + imeID + "; ime set " + imeID)
}

func InputText(text string, displayIDs ...int) {
	id := displayid.First(displayIDs)
	if id == 0 {
		InputTextWithStatus(text)
		return
	}
	if id < 0 || text == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, "/system/bin/input", "-d", strconv.Itoa(id), "text", text).Run()
}

func SetCurrentIME(imeID string) {
	SetCurrentIMEWithError(imeID)
}
