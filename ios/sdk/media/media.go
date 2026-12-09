// Package media 提供媒体文件入库、音频播放和短信操作。
package media

// ScanFile 将媒体文件加入媒体库；iOS 将图片或视频复制到相册。
func ScanFile(path string) { mediaScanFile(path) }

// PlayMP3 播放本地 MP3，播放结束或出错后返回。
func PlayMP3(path string) error { return mediaPlayMP3(path) }

// SendSMS 执行平台短信操作；iOS 预填短信编辑页，由用户确认发送。
func SendSMS(number, message string) { mediaSendSMS(number, message) }
