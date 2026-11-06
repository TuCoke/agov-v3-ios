package motion

import (
	"autogov1/v2/device/android/layout"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"autogov1/v2/device/android/system/shell"
)

// imePrevFile 记住"会话开始前的原输入法",落盘是为了【崩溃兜底】——
// 会话中 agent 挂了,重启时能据它把输入法切回去,不然人对着无键盘的 ADBKeyBoard 打不了字。
var imePrevFile = layout.File("autogov-ime-prev")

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

	// 先清空焦点框:commitText 是往【光标处追加】的(和人打字一样),不清会和框里
	// 原有内容拼成"旧+新"。它替代的粘贴路径本就先清([tools.go input_text] 那段说明)。
	// 此刻 AdbIME 已是当前输入法并绑定到焦点框,ADB_CLEAR_TEXT 才有人接;清不掉不拦(空框也没啥可清)。
	_ = IMEClear()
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
		if IMEActive() || imeActiveByDumpsys() {
			time.Sleep(200 * time.Millisecond) // 再给它绑定到焦点框的时间
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// imeActiveByDumpsys 直接问 InputMethodManagerService "现在的输入法是谁"。
//
// 【为什么不能只看 secure setting】
// IMEActive 读的是 `settings get secure default_input_method`，那是【持久化的那一份】，
// 有些 ROM 上它不跟着 ime set 更新。实测（雷电 Android 9 与部分 MIUI）：
//
//	$ ime set com.android.adbkeyboard/.AdbIME
//	Input method ... selected                       ← 切成功
//	$ dumpsys input_method | grep mCurMethodId
//	mCurMethodId=com.android.adbkeyboard/.AdbIME    ← 系统已经认了
//	$ settings get secure default_input_method
//	com.android.inputmethod.pinyin/.InputService    ← 这个值 4.8 秒都没变
//
// 于是 IMEBegin 判"切换后未就绪"，会话永远开不起来，日志里只剩一句
// "IME 会话未开(可能没装 ADBKeyBoard)" —— 而 ADBKeyBoard 明明装着、也启用着，
// 用户看到这句话只会去重装输入法，永远修不好。
// 这里补一问：dumpsys 认了就算切成功。
func imeActiveByDumpsys() bool {
	out, err := shell.Out("dumpsys input_method")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "mCurMethodId") && strings.Contains(line, adbIMEPkg) {
			return true
		}
	}
	return false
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

// ---- 会话式 IME(整段自动化期间常驻 ADBKeyBoard,开头切、结尾切回)----
//
// 【为什么要会话,而不是每次输入临时切】小红书评论框这类【底部弹层输入条】,
// 在它【已经打开】之后再 `ime set` 切输入法,那一下键盘重建会让弹层失焦、直接收起,
// 文字全丢(真机实测)。但如果【开框之前】ADBKeyBoard 就已是当前输入法,框会正常打开、
// commitText 照进(评论/搜索/正文通吃)。所以正解:任务开始切一次、结束切回一次,
// 期间所有框都在 ADBKeyBoard 下打开,不再中途切换。代价从"每次 +1 秒"降到"整段 +2 次"。

// IMEBegin 开启 IME 会话:记住当前输入法(落盘,崩溃可恢复)→ 切到 ADBKeyBoard。
// 幂等:已经是 ADBKeyBoard 就直接返回,不覆盖已记的原输入法。
func IMEBegin() error {
	if !IMEInstalled() {
		return fmt.Errorf("ADBKeyBoard 未安装")
	}
	cur, err := IMECurrent()
	if err != nil || cur == "" {
		return fmt.Errorf("读不到当前输入法,不切: %v", err)
	}
	if strings.Contains(cur, adbIMEPkg) {
		return nil // 已经是它了(会话已开),幂等返回
	}
	// 先把原输入法记到文件,再切 —— 顺序反了的话切完崩溃就找不回原值
	if err := os.WriteFile(imePrevFile, []byte(cur), 0o644); err != nil {
		return fmt.Errorf("记录原输入法失败: %v", err)
	}
	_, _ = shell.Out("ime enable " + adbIMEID) // 幂等,确保能切过去
	if out, err := shell.Out("ime set " + adbIMEID); err != nil {
		return fmt.Errorf("切到 ADBKeyBoard 失败: %v %s", err, strings.TrimSpace(out))
	}
	// 【给足时间 + 兜底写法】切输入法后系统要把 ADBKeyBoard 的 InputService 拉起来,
	// 首次切换(刚开机、刚拉起 App、模拟器负载高)经常需要一两秒。
	//
	// 更麻烦的是:某些 ROM(实测雷电模拟器 Android 9)上 `ime set` 会打印
	// "Input method ... selected",但 secure 设置根本没变 —— 命令报成功、状态没生效,
	// 只靠等永远等不到。所以这里先等,等不到就改用直接写 secure 设置(实测立即生效)。
	if waitIMEReady(2 * time.Second) {
		return nil
	}
	if _, err := shell.Out("settings put secure default_input_method " + adbIMEID); err == nil {
		if waitIMEReady(2 * time.Second) {
			return nil
		}
	}
	return fmt.Errorf("ADBKeyBoard 切换后未就绪(ime set 与 settings put 均未生效)")
}

// IMEEnd 保留已有无返回值接口；需要回报真实结果的命令使用IMEEndChecked。
func IMEEnd() {
	if err := IMEEndChecked(); err != nil {
		log.Printf("[输入法] 恢复未确认，保留恢复记录: %v", err)
	}
}

// IMEEndChecked 只有读回原输入法后才清掉恢复标记，失败留待接管或重启恢复。
func IMEEndChecked() error {
	b, err := os.ReadFile(imePrevFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("读取输入法恢复记录失败: %w", err)
	}
	prev := strings.TrimSpace(string(b))
	if prev == "" || strings.Contains(prev, adbIMEPkg) {
		return fmt.Errorf("输入法恢复记录无效，未删除记录")
	}
	if err := restoreIME(prev, func(command string) (string, error) {
		return shell.OutCtx(command, 1500*time.Millisecond)
	}); err != nil {
		return err
	}
	if err := os.Remove(imePrevFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("输入法已恢复，清理恢复记录失败: %w", err)
	}
	return nil
}

// restoreIME 不用“当前是否仍是ADBKeyBoard”作为跳过校验的条件。
// ime set可能假成功，必须核对目标值；两条路径都失败时绝不报成功。
func restoreIME(previous string, run func(string) (string, error)) error {
	quoted := "'" + strings.ReplaceAll(previous, "'", "'\\''") + "'"
	_, _ = run("ime set " + quoted)
	if current, err := run("settings get secure default_input_method"); err == nil && strings.TrimSpace(current) == previous {
		return nil
	}
	_, _ = run("settings put secure default_input_method " + quoted)
	current, err := run("settings get secure default_input_method")
	if err != nil {
		return fmt.Errorf("核对恢复后的输入法失败: %w", err)
	}
	if strings.TrimSpace(current) != previous {
		return fmt.Errorf("系统未恢复原输入法，保留恢复记录")
	}
	return nil
}

// IMERestoreIfInterrupted agent 启动时调:若上次会话没正常结束(标记文件还在),
// 把输入法切回原值。防"会话中崩溃 → 重启后人对着 ADBKeyBoard 打不了字"。
func IMERestoreIfInterrupted() {
	IMEEnd()
}

// IMETypeInSession 会话中输入:ADBKeyBoard 已是当前输入法,直接【清空 + commitText】,
// 不切输入法(所以不会收起底部弹层)。前提由 IMEBegin 保证;调用方(inputText)先用
// IMEActive() 判断在不在会话里。
func IMETypeInSession(s string) error {
	_ = IMEClear() // 清残留(评论草稿等),免得和新内容拼一起
	return IMEType(s)
}
