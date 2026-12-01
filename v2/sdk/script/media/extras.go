// 媒体/短信（对标 AutoGo media.PlayMP3 / SendSMS）。
package media

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"gomaton.dev/sdk/internal/dev"
)

// PlayMP3 用系统播放器打开一个音频文件。
func PlayMP3(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("media: audio path is not a regular file: %q", path)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	uri := url.URL{Scheme: "file", Path: absolute}
	_, err = dev.Shell("am start -a android.intent.action.VIEW -d " + shellQuote(uri.String()) + " -t audio/mpeg")
	return err
}

// SendSMS 打开短信界面并带上收件人与内容（不直接发送，避免越权）。
func SendSMSWithStatus(number, text string) bool {
	_, err := dev.Shell(fmt.Sprintf(
		"am start -a android.intent.action.SENDTO -d %s --es sms_body %s",
		shellQuote("sms:"+number), shellQuote(text)))
	return err == nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func SendSMS(number, text string) {
	SendSMSWithStatus(number, text)
}
