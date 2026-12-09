package console

type Console struct{}

// New 创建一个新的控制台实例。
//
// 返回值：
// 控制台实例指针
func New() (r0 *Console) { return }

// Destroy 销毁控制台实例，释放资源。
func (c *Console) Destroy() {}

// Println 打印文本到控制台。
//
// 参数：
//   - a：要打印的参数，支持多个参数，行为类似 fmt.Println
func (c *Console) Println(a ...any) {}

// Clear 清空控制台内容。
func (c *Console) Clear() {}

// Show 显示控制台窗口。
func (c *Console) Show() {}

// Hide 隐藏控制台窗口。
func (c *Console) Hide() {}

// IsVisible 检查控制台是否可见。
//
// 返回值：
// true 表示可见，false 表示隐藏
func (c *Console) IsVisible() (r0 bool) { return }

// SetWindowSize 设置控制台窗口的宽高。
//
// 参数：
//   - width：控制台窗口的宽度
//   - height：控制台窗口的高度
//
// 返回值：
// 控制台实例指针
func (c *Console) SetWindowSize(width, height int) (r0 *Console) { return }

// SetWindowPosition 设置控制台窗口的位置。
//
// 参数：
//   - x：控制台窗口左上角的横坐标
//   - y：控制台窗口左上角的纵坐标
//
// 返回值：
// 控制台实例指针
func (c *Console) SetWindowPosition(x, y int) (r0 *Console) { return }

// SetWindowColor 设置控制台窗口的背景颜色。
//
// 参数：
//   - color：背景颜色的十六进制字符串，格式如 "#1E1F22"
//
// 返回值：
// 控制台实例指针
func (c *Console) SetWindowColor(color string) (r0 *Console) { return }

// SetTextColor 设置控制台文字颜色。
//
// 参数：
//   - color：文字颜色的十六进制字符串，格式如 "#FFFFFF"
//
// 返回值：
// 控制台实例指针
func (c *Console) SetTextColor(color string) (r0 *Console) { return }

// SetTextSize 设置控制台文字大小。
//
// 参数：
//   - size：文字大小
func (c *Console) SetTextSize(size int) (r0 *Console) { return }
