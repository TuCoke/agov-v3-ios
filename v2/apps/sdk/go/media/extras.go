// 媒体/短信（对标 AutoGo media.PlayMP3 / SendSMS）。
package media

import (
	"fmt"
	"strings"

	"gomaton.dev/sdk/internal/dev"
)

// PlayMP3 用系统播放器打开一个音频文件。
func PlayMP3(path string) bool {
	_, err := dev.Shell(fmt.Sprintf(
		"am start -a android.intent.action.VIEW -d %s -t audio/mpeg", shellQuote("file://"+path)))
	return err == nil
}

// SendSMS 打开短信界面并带上收件人与内容（不直接发送，避免越权）。
func SendSMS(number, text string) bool {
	_, err := dev.Shell(fmt.Sprintf(
		"am start -a android.intent.action.SENDTO -d %s --es sms_body %s",
		shellQuote("sms:"+number), shellQuote(text)))
	return err == nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
