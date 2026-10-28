package app

import (
	_ "embed"
	"encoding/base64"
	"log"
	"os"
	"time"

	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/system/shell"
)

// ADBKeyBoard 输入法(开源,com.android.adbkeyboard)内嵌进内核二进制。
//
// 【为什么单机版更需要它】用户说一句"发一条内容是…的笔记",模型要往输入框里打中文。
// 而安卓的 shell 只能发 ASCII 键码 —— 中文只能走剪贴板粘贴或走一个能收
// commitText 的输入法。粘贴在很多搜索框里不触发联想/搜索按钮,所以必须有这条 IME 路。
// 【为什么内核自己装,而不靠 APK 去装】APK 是普通应用,装不了别的 APK(要用户手点);
// 而内核是 shell 身份,pm install 直接就能装。让它启动时自查自装 —— 用户什么都不用做。
//
//go:embed resources/ADBKeyboard.apk
var adbKeyboardAPK []byte

const adbKeyboardTmp = "/data/local/tmp/autogov2/ADBKeyboard.apk"

// ensureADBKeyBoard 保证 ADBKeyBoard 已安装。已装则跳过;没装就释放内嵌 APK 并安装。
//
// 【MIUI/HyperOS 的坑:pm install 会弹"USB安装提示"确认框】(按钮"继续安装",带倒计时自动"拒绝")。
// 自动化没人点 → 倒计时到就 INSTALL_FAILED_USER_RESTRICTED、装不上。所以这里【一边装、一边用
// UiAutomation 自己把"继续安装"点掉】—— agent 本来就有点控件的能力,拿来点系统弹框正好。
//
// 【装法:on-device `pm install`,不是 `adb install`】-i com.android.shell 冒充系统 shell 安装源;
// -r 允许覆盖。【只 ime enable,不 ime set 默认】让它"可被切到"即可,默认输入法仍是用户的。
// 全程失败不致命:input_text 会自动退回粘贴。
func ensureADBKeyBoard() {
	if len(adbKeyboardAPK) == 0 {
		return // 构建时未内嵌(理论不会)
	}
	if motion.IMEInstalled() {
		return // 已装,跳过
	}
	if err := os.WriteFile(adbKeyboardTmp, adbKeyboardAPK, 0644); err != nil {
		log.Printf("[ime] 释放内嵌 ADBKeyboard.apk 失败: %v", err)
		return
	}

	// 并发点掉 MIUI"USB安装"确认框,直到 pm install 结束。
	stop := make(chan struct{})
	go autoConfirmInstall(stop)

	out, err := shell.Out("pm install -r -i com.android.shell " + adbKeyboardTmp)
	close(stop)
	if err != nil {
		log.Printf("[ime] 安装 ADBKeyBoard 失败(input_text 将走粘贴兜底): %v %s", err, out)
		return
	}
	_, _ = shell.Out("ime enable com.android.adbkeyboard/.AdbIME") // 只 enable,不设默认
	log.Printf("[ime] ADBKeyBoard 已自动安装并启用(%d 字节内嵌 APK)", len(adbKeyboardAPK))
}

// autoConfirmInstall 在 pm install 期间,反复找 MIUI/HyperOS 安装弹框的"继续安装"按钮点掉。
// 弹框没出来时点不到(ui.click 返回失败,无害);出来了就点中,install 随即继续。
// 到 stop(pm install 结束)就退出。
func autoConfirmInstall(stop chan struct{}) {
	// 不同 ROM/语言按钮文案略有出入,都试一遍;"继续安装"是这台 HyperOS 实测的那个。
	labels := []string{"继续安装", "安装", "确定"}
	for {
		select {
		case <-stop:
			return
		default:
		}
		for _, s := range labels {
			if _, ok := motion.UtilsExec("ui.click text " + base64.StdEncoding.EncodeToString([]byte(s))); ok {
				log.Printf("[ime] 已自动点掉安装确认框:%s", s)
			}
		}
		time.Sleep(400 * time.Millisecond)
	}
}
