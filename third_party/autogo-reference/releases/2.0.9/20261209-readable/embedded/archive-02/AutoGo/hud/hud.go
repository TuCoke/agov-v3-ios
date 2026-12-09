package hud

type TextItem struct {
	TextColor string
	Text      string
}

type HUD struct{}

// New 创建一个新的 HUD 实例。
//
// 返回值：
// HUD 实例指针
func New() (r0 *HUD) { return }

// Destroy 销毁 HUD 实例，释放资源。
func (h *HUD) Destroy() {}

// SetText 设置 HUD 显示的文本内容（支持多色文本）。
//
// 参数：
//   - items：文本项数组，每个元素包含颜色和文本
//
// 返回值：
// HUD 实例指针
func (h *HUD) SetText(items []TextItem) (r0 *HUD) { return }

// SetPosition 设置 HUD 的位置和大小。
//
// 参数：
//   - x1：左上角横坐标
//   - y1：左上角纵坐标
//   - x2：右下角横坐标
//   - y2：右下角纵坐标
//
// 返回值：
// HUD 实例指针
func (h *HUD) SetPosition(x1, y1, x2, y2 int) (r0 *HUD) { return }

// SetBackgroundColor 设置 HUD 的背景颜色。
//
// 参数：
//   - color：背景颜色的十六进制字符串，格式如 "#2D2D30" 或 "#2D2D3080"（带透明度）
//
// 返回值：
// HUD 实例指针
func (h *HUD) SetBackgroundColor(color string) (r0 *HUD) { return }

// SetTextSize 设置 HUD 的字体大小。
//
// 参数：
//   - size：字体大小（推荐范围：30-60）
//
// 返回值：
// HUD 实例指针
func (h *HUD) SetTextSize(size int) (r0 *HUD) { return }

// Show 显示 HUD。
func (h *HUD) Show() {}

// Hide 隐藏 HUD。
func (h *HUD) Hide() {}

// IsVisible 检查 HUD 是否可见。
//
// 返回值：
// true 表示可见，false 表示隐藏
func (h *HUD) IsVisible() (r0 bool) { return }
