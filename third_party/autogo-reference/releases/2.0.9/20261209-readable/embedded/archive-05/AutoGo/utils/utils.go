package utils

// LogI 记录一条 INFO 级别的 Logcat 日志。仅支持安卓。
//
// 参数：
//   - label：日志标签，用于标识日志类别。
//   - message：日志消息，描述具体的日志内容。
func LogI(label string, message ...any) {}

// LogE 记录一条 ERROR 级别的 Logcat 日志。仅支持安卓。
//
// 参数：
//   - label：日志标签，用于标识日志类别。
//   - message：日志消息，描述具体的日志内容。
func LogE(label string, message ...any) {}

// Shell 执行 shell 命令并返回输出。仅支持安卓。
//
// 参数：
//   - cmd：要执行的命令。
func Shell(cmd string) (r0 string) { return }

// Toast 显示 Toast 提示信息。
//
// 参数：
//   - message：要显示的提示信息。
//   - x：在界面上显示的 X 坐标（传递-1使用默认坐标）。
//   - y：在界面上显示的 Y 坐标（传递-1使用默认坐标）。
//   - duration：提示显示的持续时间，单位为毫秒（传递-1使用默认2000毫秒）。
func Toast(message string, x, y, duration int) {}

// Alert 显示带标题、内容和按钮的弹窗，阻塞等待用户点击后返回按钮索引。
//
// 参数：
//   - title：弹窗标题。
//   - content：弹窗内容。
//   - btn1Text：第一个按钮的文字(通常为"取消")，输入空字符串默认不显示该按钮。
//   - btn2Text：第二个按钮的文字(通常为"确定")。
func Alert(title, content, btn1Text, btn2Text string) (r0 int) { return }

// InputAlert 弹出带输入框的对话框，阻塞等待用户操作。安卓仅支持 APK 安装模式；iOS 支持直接调用。
//
// 参数：
//   - title：弹窗标题。
//   - content：说明文字。
//   - placeholder：输入框占位提示。
//   - defaultText：输入框默认文本。
//   - btn1Text：取消类按钮文字。
//   - btn2Text：确认类按钮文字；为空不显示。两个按钮均为空时显示“确定”。
//
// 返回值：
// (string, bool)：点击确认返回 (输入内容, true)，点击取消返回 ("", false)。
func InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text string) (r0 string, r1 bool) {
	return
}

// Random 返回指定范围内的真随机整数，包含最小值和最大值。
//
// 参数：
//   - min：最小值。
//   - max：最大值。
func Random(min, max int) (r0 int) { return }

// Sleep 让当前线程暂停执行指定的时间。
//
// 参数：
//   - i：暂停时间（毫秒）。
func Sleep(i int) {}

// I2s 将整数转换为字符串。
//
// 参数：
//   - i：要转换的整数。
func I2s(i int) (r0 string) { return }

// S2i 将字符串转换为整数。
//
// 参数：
//   - s：要转换的字符串。
func S2i(s string) (r0 int) { return }

// F2s 将浮点数转换为字符串。
//
// 参数：
//   - f：要转换的浮点数。
func F2s(f float64) (r0 string) { return }

// S2f 将字符串转换为浮点数。如果转换失败返回 0.0。
//
// 参数：
//   - s：要转换的字符串。
func S2f(s string) (r0 float64) { return }

// B2s 将布尔值转换为字符串 ("true" 或 "false")。
//
// 参数：
//   - b：要转换的布尔值。
func B2s(b bool) (r0 string) { return }

// S2b 将字符串转换为布尔值。如果无法转换则返回 false。
//
// 参数：
//   - s：要转换的字符串。
func S2b(s string) (r0 bool) { return }

// ExecBinary 后台启动二进制并返回子进程 PID，未能提交启动时返回 -1。
//
// 参数：
//   - path：二进制文件路径
//   - args：可选，逐个传入的启动参数
func ExecBinary(path string, args ...string) (r0 int) { return }
