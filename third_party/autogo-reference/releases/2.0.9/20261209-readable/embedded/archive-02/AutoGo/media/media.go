package media

// ScanFile 扫描指定文件，将其加入媒体库中。 iOS 将图片或视频复制到系统相册，源文件不变；重复调用会重复导入，不支持将音频加入音乐库。
//
// 参数：
//   - path：要扫描的文件路径。
func ScanFile(path string) {}

// PlayMP3 播放指定路径的 MP3 音频文件，播放完成后返回，失败时返回错误。
//
// 参数：
//   - path：要播放的 MP3 文件路径。
func PlayMP3(path string) (r0 error) { return }

// SendSMS 向指定手机号发送短信。iOS 和安卓非 root 模式打开短信编辑界面，由用户确认发送；安卓 root 模式尝试通过系统接口发送。
//
// 参数：
//   - number：接收短信的目标手机号。
//   - message：要发送的短信内容。
func SendSMS(number, message string) {}
