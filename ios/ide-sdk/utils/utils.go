package utils

// Toast 显示 Toast 提示信息。
// 参数:
//
//	message: 要显示的提示信息。
//	x: 在界面上显示的 X 坐标（传递-1使用默认坐标）
//	y: 在界面上显示的 Y 坐标（传递-1使用默认坐标）
//	duration: 提示显示的持续时间，单位为毫秒（传递-1使用默认2000毫秒）
func Toast(message string, x, y, duration int) {

}

// Alert 显示带标题、内容和按钮的弹窗，阻塞等待用户点击后返回按钮索引。
// 参数:
//
//	title: 弹窗标题。
//	content: 弹窗内容。
//	btn1Text: 第一个按钮的文字，输入空字符串默认不显示该按钮。
//	btn2Text: 第二个按钮的文字。
//
// 返回:
//
//	int: 用户点击的按钮索引，点击第一个按钮返回 0，点击第二个按钮返回 1。
func Alert(title, content, btn1Text, btn2Text string) int {
	return 0
}

// InputAlert 弹出带输入框的系统级对话框，阻塞等待用户输入。
// 参数:
//
//	title: 弹窗标题。
//	content: 弹窗内容。
//	placeholder: 输入框提示文字。
//	defaultText: 输入框默认文本
//	btn1Text: 第一个按钮的文字，输入空字符串默认不显示该按钮。
//	btn2Text: 第二个按钮的文字。
//
// 返回:
//
//	string: 用户输入的内容。
//	bool: 点击确认按钮返回 true，点击取消返回 false。
func InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text string) (string, bool) {
	return "", false
}

// ExecBinary 以 root 权限执行指定路径的二进制可执行文件
// 参数:
//   path: 二进制文件的完整路径
//   args: 传递给二进制文件的命令行参数
//
// 返回:
//
//   int: 成功返回子进程的 PID，执行失败返回 -1
func ExecBinary(path string, args ...string) int {
	return 0
}

// Random 返回指定范围内的随机整数，包含最小值和最大值。
// 参数:
//
//	min: 最小值。
//	max: 最大值。
//
// 返回:
//
//	int: 随机整数，范围为 [min, max]。
func Random(min, max int) int {
	return 0
}

// Sleep 暂停当前线程指定的毫秒数。
// 参数:
//
//	i: 暂停的时间，单位为毫秒。
func Sleep(i int) {

}

// I2s 将整数转换为字符串。
// 参数:
//
//	i: 要转换的整数。
//
// 返回:
//
//	string: 转换后的字符串。
func I2s(i int) string {
	return ""
}

// S2i 将字符串转换为整数。
// 参数:
//
//	s: 要转换的字符串。
//
// 返回:
//
//	int: 转换后的整数。如果转换失败，返回 0。
func S2i(s string) int {
	return 0
}

// F2s 将浮点数转换为字符串。
// 参数:
//
//	f: 要转换的浮点数。
//
// 返回:
//
//	string: 转换后的字符串。
func F2s(f float64) string {
	return ""
}

// S2f 将字符串转换为浮点数。
// 参数:
//
//	s: 要转换的字符串。
//
// 返回:
//
//	float64: 转换后的浮点数。如果转换失败，返回 0.0。
func S2f(s string) float64 {
	return 0
}

// B2s 将布尔值转换为字符串 ("true" 或 "false")。
// 参数:
//
//	b: 要转换的布尔值。
//
// 返回:
//
//	string: 转换后的字符串。
func B2s(b bool) string {
	return ""
}

// S2b 将字符串转换为布尔值。
// 参数:
//
//	s: 要转换的字符串。
//
// 返回:
//
//	bool: 转换后的布尔值。如果无法转换，返回 false。
func S2b(s string) bool {
	return false
}

func LogI(label string, message ...any) {}
func LogE(label string, message ...any) {}
func Shell(cmd string) string           { return "" }
