package motion

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"autogov1/agent/shell"
)

// ADBKeyBoard —— 自动化输入法(第三方开源,com.android.adbkeyboard),【用时临时切、用完切回】。
//
// 【为什么要它】ui.input(UiAutomation ACTION_SET_TEXT)是从外面把文本塞进焦点框,
// 很多框会拒收或收了不触发 TextWatcher —— 典型就是"要联想的搜索框":塞进去了,
// 但联想不弹、也不当成真的输入。ADBKeyBoard 走 InputConnection.commitText,
// 是从输入框【内部】敲进去,和人打字同一条路径,联想/校验全正常。
// 真机实测(小红书搜索框):setText 常挂,ADBKeyBoard 输入 + 联想都对。
//
// 【为什么不常驻默认】它没有可见键盘 —— 一旦设成默认,人在这台机上就打不了字了。
// 养号机还要人做登录/验证码,所以不能把它焊成默认。做法:输入前记住当前输入法、
// 临时切到 ADBKeyBoard、广播输入、【用完立刻切回】用户原来的输入法。代价是每次多约 1 秒。
//
// 【和 AutoGo 的区别】读过 AutoGo 源码(ime/ime.go):它中文走剪贴板+粘贴(keycode 279),
// 并不切输入法(切输入法是 ADBKeyBoard 社区的用法)。我们要的是"顽固联想框也能触发联想"
// (commitText),剪贴板+粘贴给不了,才用它;又不想毁掉人工输入,所以用完切回。
//
// 装机时只 pm install + ime enable(让它【可被切到】),不 ime set —— 默认输入法仍是用户的。
const (
	adbIMEPkg = "com.android.adbkeyboard"
	adbIMEID  = "com.android.adbkeyboard/.AdbIME"
)

// IMEInstalled ADBKeyBoard 是否已装(装了才谈得上切过去)。
// 用 `ime list -a`(列全部输入法),包名在就算装了。读不到当次就当没装,退回桥。
func IMEInstalled() bool {
	out, err := shell.Out("ime list -a")
	if err != nil {
		return false
	}
	return strings.Contains(out, adbIMEPkg)
}

// IMECurrent 当前默认输入法的 id(形如 com.xxx/.Yyy)。
func IMECurrent() (string, error) {
	out, err := shell.Out("settings get secure default_input_method")
	return strings.TrimSpace(out), err
}

// IMEActive 当前默认输入法是不是 ADBKeyBoard。切过去后靠它确认切成功。
func IMEActive() bool {
	cur, err := IMECurrent()
	if err != nil {
		return false
	}
	return strings.Contains(cur, adbIMEPkg)
}

// IMEInputText 用 ADBKeyBoard 输入文本:记住当前输入法 → 切到 ADBKeyBoard → 广播输入 → 切回。
//
// 失败(没装 / 读不到当前输入法 / 切换超时 / 广播失败)都返回 error,由调用方退回桥。
// 注意:只保证"广播发出去了",不保证"落进了框"——后者要有输入焦点,由调用方回读控件树确认。
func IMEInputText(s string) error {
	if !IMEInstalled() {
		return fmt.Errorf("ADBKeyBoard 未安装")
	}
	prev, err := IMECurrent()
	if err != nil || prev == "" {
		// 读不到当前输入法就【不敢切】—— 万一切过去切不回来,人就在这台机上打不了字了。
		return fmt.Errorf("读不到当前输入法,不切: %v", err)
	}

	if !strings.Contains(prev, adbIMEPkg) {
		_, _ = shell.Out("ime enable " + adbIMEID) // 幂等,确保能切过去(装机一般已 enable)
		if out, err := shell.Out("ime set " + adbIMEID); err != nil {
			return fmt.Errorf("切到 ADBKeyBoard 失败: %v %s", err, strings.TrimSpace(out))
		}
		// 无论后面成不成、panic 与否,都要切回用户原来的输入法。
		defer func() { _, _ = shell.Out("ime set " + prev) }()
		// ime set 是异步的:要等它真正成为当前输入法并绑定到焦点框,广播才有人接。
		if !waitIMEReady(1500 * time.Millisecond) {
			return fmt.Errorf("ADBKeyBoard 切换后未就绪")
		}
	}

	if err := IMEType(s); err != nil {
		return err
	}
	// 等 commitText 落进焦点框,再触发 defer 切回 —— 太早切走会让 AdbIME 丢掉 InputConnection、字没敲完。
	time.Sleep(250 * time.Millisecond)
	return nil
}

// waitIMEReady 轮询等 ADBKeyBoard 真正成为当前输入法(ime set 异步)。
func waitIMEReady(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if IMEActive() {
			time.Sleep(200 * time.Millisecond) // 再给它绑定到焦点框的时间
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// IMEType 通过 ADBKeyBoard 输入文本(中文走 base64,免 shell 转义丢字符)。
// 前提:当前默认输入法已是 ADBKeyBoard(由 IMEInputText 负责切换)。
func IMEType(s string) error {
	b64 := base64.StdEncoding.EncodeToString([]byte(s))
	out, err := shell.Out("am broadcast -a ADB_INPUT_B64 --es msg " + b64)
	if err != nil {
		return fmt.Errorf("广播失败: %v %s", err, strings.TrimSpace(out))
	}
	if !strings.Contains(out, "Broadcast completed") {
		return fmt.Errorf("广播未完成: %s", strings.TrimSpace(out))
	}
	return nil
}

// IMEClear 清空当前焦点框(ADB_CLEAR_TEXT)。重填前用,免得和旧内容拼在一起。
func IMEClear() error {
	_, err := shell.Out("am broadcast -a ADB_CLEAR_TEXT")
	return err
}
