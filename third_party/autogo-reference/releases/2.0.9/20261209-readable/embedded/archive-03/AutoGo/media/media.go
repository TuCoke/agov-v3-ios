// Package media 提供媒体文件入库、音频播放和短信操作。
package media

import "github.com/Dasongzi1366/AutoGo/core"

// ScanFile 将媒体文件加入媒体库；iOS 将图片或视频复制到相册。
func ScanFile(path string) { core.MediaScanFile(path) }

// PlayMP3 播放本地 MP3，播放结束或出错后返回。
func PlayMP3(path string) error { return core.MediaPlayMP3(path) }

// SendSMS 执行平台短信操作；iOS 预填短信编辑页，由用户确认发送。
func SendSMS(number, message string) { core.MediaSendSMS(number, message) }
