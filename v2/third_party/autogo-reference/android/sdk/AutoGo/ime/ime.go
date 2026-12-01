package ime

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Dasongzi1366/AutoGo/apkctl"
	"github.com/Dasongzi1366/AutoGo/core"
	"github.com/Dasongzi1366/AutoGo/motion"
)

var (
	appPid      = os.Getenv("APPPID")
	imeSwitchMu sync.Mutex
)

// GetClipText 获取剪切板内容。
func GetClipText() string {
	if result := sendToKeyboard(keyboardGetClip, ""); result.handled {
		return result.text
	}
	if appPid != "" && apkctl.IsIMEEnabled() {
		return apkctl.GetClipText()
	}
	return core.ImeGetClipText()
}

// SetClipText 设置剪切板内容。
func SetClipText(text string) bool {
	if result := sendToKeyboard(keyboardSetClip, text); result.handled {
		return result.ok
	}
	if appPid != "" && apkctl.IsIMEEnabled() {
		return apkctl.SetClipText(text)
	}
	return core.ImeSetClipText(text)
}

// KeyAction 在独立键盘上执行编辑器动作；APK 内置输入法路径仍发送按键。
func KeyAction(code int) {
	if result := sendToKeyboard(keyboardEditorAction, core.I2s(code)); result.handled {
		return
	}
	if appPid != "" && apkctl.IsIMEEnabled() {
		apkctl.KeyAction(code)
	}
}

// InputText 优先通过独立键盘的 Unix 或广播通道输入，再使用原有回退。
func InputText(text string) {
	if result := sendToKeyboard(keyboardText, text); result.handled {
		return
	}
	if appPid != "" && apkctl.IsIMEEnabled() {
		apkctl.InputText(text)
		return
	}
	core.ImeSetClipText(text)
	motion.KeyAction(279, 0)
	time.Sleep(200 * time.Millisecond)
	core.ImeSetClipText("")
}

func sendToKeyboard(kind byte, value string) keyboardResult {
	return dispatchKeyboard(getKeyboardConn, core.Shell, kind, value)
}

// GetIMEList 获取输入法列表
func GetIMEList() []string {
	shellOutput := core.Shell("ime list -a | grep mId")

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
func SetCurrentIME(packageName string) {
	imeSwitchMu.Lock()
	defer imeSwitchMu.Unlock()
	if packageName == "" && appPid != "" {
		dir := filepath.Dir(os.Args[0])
		packageName = filepath.Base(dir)
	}
	output := core.Shell("ime list -a")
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
		core.Shell("ime enable " + imeID)
		core.Shell("ime set " + imeID)
	}
}
