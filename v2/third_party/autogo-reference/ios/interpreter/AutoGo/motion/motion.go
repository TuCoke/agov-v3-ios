package motion

// TouchDown 模拟触摸屏按下操作。
// 参数:
//
//	x: 触摸点的 X 坐标。
//	y: 触摸点的 Y 坐标。
//	fingerID: 触摸点的指针 ID（0-9）。
func TouchDown(x, y, fingerID int) {

}

// TouchMove 模拟触摸屏移动操作。
// 参数:
//
//	x: 移动到的 X 坐标。
//	y: 移动到的 Y 坐标。
//	fingerID: 触摸点的指针 ID（0-9）。
func TouchMove(x, y, fingerID int) {

}

// TouchUp 模拟触摸屏抬起操作。
// 参数:
//
//	x: 抬起点的 X 坐标。
//	y: 抬起点的 Y 坐标。
//	fingerID: 触摸点的指针 ID（0-9）。
func TouchUp(x, y, fingerID int) {

}

// Click 模拟单击操作。
// 参数:
//
//	x: 单击点的 X 坐标。
//	y: 单击点的 Y 坐标。
//	fingerID: 触摸点的指针 ID（0-9）。
func Click(x, y, fingerID int) {

}

// LongClick 模拟长按操作。
// 参数:
//
//	x: 长按点的 X 坐标。
//	y: 长按点的 Y 坐标。
//	duration: 长按持续时间（毫秒）。
//	fingerID: 触摸点的指针 ID（0-9）。
func LongClick(x, y, duration, fingerID int) {

}

// Swipe 模拟滑动操作。
// 参数:
//
//	x1: 起始点的 X 坐标。
//	y1: 起始点的 Y 坐标。
//	x2: 结束点的 X 坐标。
//	y2: 结束点的 Y 坐标。
//	duration: 滑动持续时间（毫秒）。
//	fingerID: 触摸点的指针 ID（0-9）。
func Swipe(x1, y1, x2, y2, duration, fingerID int) {

}

// Swipe2 使用贝塞尔曲线方式进行滑动。
// 参数:
//
//	x1: 起始点的 X 坐标。
//	y1: 起始点的 Y 坐标。
//	x2: 结束点的 X 坐标。
//	y2: 结束点的 Y 坐标。
//	duration: 滑动持续时间（毫秒）。
//	fingerID: 触摸点的指针 ID（0-9）。
func Swipe2(x1, y1, x2, y2, duration, fingerID int) {

}

// Home 模拟按下 Home 键。
func Home() {

}

// Recents 显示最近任务。
func Recents() {

}

// VolumeUp 按下音量上键。
func VolumeUp() {

}

// VolumeDown 按下音量下键。
func VolumeDown() {

}

// KeyAction 模拟按键，code值参考KEYCODE_开头常量。
// 参数:
//
//	code: 按键代码。
func KeyAction(code int) {

}
