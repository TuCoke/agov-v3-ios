//go:build android

package core

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Dasongzi1366/AutoGo/apkctl"
)

var (
	imeAppPid      string
	imePrepareOnce sync.Once
	imeSwitchMu    sync.Mutex
)

// GetClipText 获取剪切板内容。
func ImeGetClipboard() string {
	if result := imeSendToKeyboard(keyboardGetClip, ""); result.handled {
		return result.text
	}
	if imeAppPid != "" && apkctl.IsIMEEnabled() {
		return apkctl.GetClipText()
	}
	return ImeGetClipText()
}

// SetClipText 设置剪切板内容。
func ImeSetClipboard(text string) bool {
	if result := imeSendToKeyboard(keyboardSetClip, text); result.handled {
		return result.ok
	}
	if imeAppPid != "" && apkctl.IsIMEEnabled() {
		return apkctl.SetClipText(text)
	}
	return ImeSetClipText(text)
}

// KeyAction 在独立键盘上执行编辑器动作；APK 内置输入法路径仍发送按键。
func ImeKeyAction(code int) {
	if result := imeSendToKeyboard(keyboardEditorAction, I2s(code)); result.handled {
		return
	}
	if imeAppPid != "" && apkctl.IsIMEEnabled() {
		apkctl.KeyAction(code)
	}
}

// InputText 的 displayId 可选，默认 0（主屏幕）。
// 虚拟屏只走 Java 按键输入，任何结果均不回落到主屏输入法或剪贴板。
func ImeSendText(text string, displayId int) {
	id := displayId
	if id < 0 {
		return
	}
	if id > 0 {
		ImeInputTextByKeys(text, id)
		return
	}
	if result := imeSendToKeyboard(keyboardText, text); result.handled {
		return
	}
	if imeAppPid != "" && apkctl.IsIMEEnabled() {
		apkctl.InputText(text)
		return
	}
	imeInputTextFallback(text, os.Getuid())
}

func imeInputTextFallback(text string, uid int) {
	if text == "" || ImeInputTextByKeys(text, 0) != KeyTextUnmappable {
		return // Success, injection failure, and unknown results must never be replayed.
	}
	if uid != 0 && uid != 2000 {
		return
	}
	if !ImeSetClipText(text) {
		return // Never paste stale clipboard contents after a failed write.
	}
	WaitIfPaused()
	MotionKeyAction(279, 0)
	// Never read back or clear the clipboard as part of text input.
}

func imeSendToKeyboard(kind byte, value string) keyboardResult {
	return dispatchKeyboard(getKeyboardConn, Shell, kind, value)
}

// GetIMEList 获取输入法列表
func ImeGetList() []string {
	shellOutput := Shell("ime list -a | grep mId")

	var imeList []string

	scanner := bufio.NewScanner(strings.NewReader(shellOutput))
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "mId=") {
			mId := strings.SplitN(line, " ", 2)[0]
			mId = strings.TrimPrefix(mId, "mId=")
			imeList = append(imeList, mId)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil
	}

	return imeList
}

// SetCurrentIME 设置当前输入法
func ImeSetCurrent(packageName string) {
	imeSwitchMu.Lock()
	defer imeSwitchMu.Unlock()
	if packageName == "" && imeAppPid != "" {
		dir := filepath.Dir(os.Args[0])
		packageName = filepath.Base(dir)
	}
	output := Shell("ime list -a")
	lines := strings.Split(output, "\n")
	imeID := ""
	currentID := ""
	matchedPackage := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if strings.HasSuffix(trimmed, ":") && strings.Contains(trimmed, "/") && !strings.Contains(trimmed, " ") {
			currentID = strings.TrimSuffix(trimmed, ":")
			matchedPackage = strings.HasPrefix(currentID, packageName+"/")
			continue
		}

		if matchedPackage && strings.Contains(trimmed, "permission=android.permission.BIND_INPUT_METHOD") {
			imeID = currentID
			break
		}
	}

	if imeID != "" {
		Shell("ime enable " + imeID)
		Shell("ime set " + imeID)
	}
}

// ImePrepare 在 ime 包初始化时读取 APK 环境，不借用会变化的 core.appPid。
// 此处不连接键盘；Unix 连接仍由首次输入或剪贴板操作按需建立。
func ImePrepare() {
	imePrepareOnce.Do(func() { imeAppPid = os.Getenv("APPPID") })
}
