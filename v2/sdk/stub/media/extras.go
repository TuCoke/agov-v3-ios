// 媒体/短信（对标 AutoGo media.PlayMP3 / SendSMS）。
package media

// PlayMP3 用系统播放器打开一个音频文件。
func PlayMP3(path string) error { var r0 error; return r0 }

// SendSMS 打开短信界面并带上收件人与内容（不直接发送，避免越权）。
func SendSMSWithStatus(number, text string) bool { var r0 bool; return r0 }

func SendSMS(number, text string) {}
