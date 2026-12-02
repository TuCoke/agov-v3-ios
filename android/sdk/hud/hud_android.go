//go:build android

package hud

import (
	"errors"
	"gomaton.dev/sdk/apkctl"
	"strconv"
	"strings"
	"sync"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/imgui"
)

// ==================== 公共类型定义 ====================

// TextItem 表示一个文本项（用户API）
type TextItem struct {
	TextColor string // 文字颜色，十六进制格式，例如 "#FFFFFF"
	Text      string // 文本内容
}

// ==================== 内部类型定义 ====================

// textSegment 表示一个带颜色的文本片段（内部使用）
type textSegment struct {
	Text  string
	Color imgui.Vec4
}

// HUD 表示一个单独的HUD实例
type HUD struct {
	session   *apkctl.Session
	contextID string
	items     []TextItem
	destroyed bool
	mu        sync.Mutex

	id int // 唯一ID

	// 窗口属性
	x1, y1, x2, y2 float32
	bgColor        imgui.Vec4
	fontSize       float32

	// 内容
	segments  []textSegment
	isVisible bool
}

// ==================== 全局变量 ====================

var (
	hudMap = make(map[int]*HUD) // 存储所有活动的HUD实例
	nextID = 1                  // ID计数器
	mu     sync.Mutex           // 全局锁
)

// ==================== 公共API ====================

// New 创建一个新的HUD实例（使用默认参数）
//
// 默认参数：
//   - 位置: 屏幕底部（根据设备分辨率自动调整）
//   - 高度: 50像素
//   - 背景颜色: #2D2D30（深灰色）
//   - 字体大小: 45
//   - 自动显示: 是
//
// 可通过方法链式调用自定义，例如：
//
//	h := hud.New().
//		SetPosition(100, 200, 400, 250).
//		SetBackgroundColor("#FF0000").
//		SetText([]hud.TextItem{
//			{TextColor: "#FF0000", Text: "HP: "},
//			{TextColor: "#FFFFFF", Text: "100/100"},
//		})
func New() *HUD {
	mu.Lock()
	defer mu.Unlock()

	// 注册到当前或随后启动的 ImGui 渲染循环。

	// 获取设备分辨率，默认放在屏幕底部
	width, height := core.Size()
	if width <= 0 || height <= 0 {
		width, height = 800, 480
	}

	hud := &HUD{
		id:        nextID,
		x1:        0,
		y1:        float32(height - 50),
		x2:        float32(width),
		y2:        float32(height),
		bgColor:   hexToVec4("#2D2D30"),
		fontSize:  1.0, // 45 / 45.0
		segments:  []textSegment{},
		isVisible: true,
	}

	hudMap[nextID] = hud

	// 注册渲染回调
	hudID := nextID
	imgui.HudRegister(hudID, func() {
		renderHUD(hudID)
	})

	nextID++
	return hud
}

// Destroy 销毁HUD实例
func (h *HUD) Destroy() {
	h.mu.Lock()
	if h.destroyed {
		h.mu.Unlock()
		return
	}
	h.destroyed = true
	h.isVisible = false
	h.mu.Unlock()
	if h.session != nil {
		_ = h.session.Send("hud", h.contextID, "")
		return
	}
	mu.Lock()
	defer mu.Unlock()

	if _, exists := hudMap[h.id]; exists {
		imgui.HudUnregister(h.id)
		delete(hudMap, h.id)
	}
}

// SetText 设置HUD的文本内容（支持链式调用）
//
// 推荐使用此方法设置文本，提供类型安全和更好的代码可读性
//
// 示例：
//
//	h.SetText([]hud.TextItem{
//		{TextColor: "#FF0000", Text: "HP: "},
//		{TextColor: "#00FF00", Text: "100/100"},
//	})
func (h *HUD) SetText(items []TextItem) *HUD {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.items = append([]TextItem(nil), items...)
	h.segments = convertTextItems(items)
	return h
}

// SetPosition 更新HUD的位置和大小（支持链式调用）
//
// 参数：
//   - x1, y1: 左上角坐标
//   - x2, y2: 右下角坐标
func (h *HUD) SetPosition(x1, y1, x2, y2 int) *HUD {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.x1 = float32(x1)
	h.y1 = float32(y1)
	h.x2 = float32(x2)
	h.y2 = float32(y2)
	return h
}

// SetBackgroundColor 更新HUD的背景颜色（支持链式调用）
//
// 参数：
//   - color: 十六进制颜色字符串，例如 "#2D2D30" 或 "#FF000080"（带透明度）
func (h *HUD) SetBackgroundColor(color string) *HUD {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.bgColor = hexToVec4(color)
	return h
}

// SetTextSize 设置字体大小（支持链式调用）
//
// 参数：
//   - fontSize: 字体大小，建议值为 30-60
func (h *HUD) SetTextSize(size int) *HUD {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.fontSize = float32(size) / 45.0
	return h
}

// Show 显示HUD
func (h *HUD) Show() {
	_ = h.ShowWithError()
}

func (h *HUD) Hide() { _ = h.HideWithError() }

func NewForSession(s *apkctl.Session, id string) *HUD { return &HUD{session: s, contextID: id} }
func (h *HUD) ShowWithError() error                   { return h.setVisible(true) }
func (h *HUD) HideWithError() error                   { return h.setVisible(false) }
func (h *HUD) setVisible(visible bool) error {
	if h == nil {
		return errors.New("hud: missing HUD")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.destroyed {
		return errors.New("hud: HUD destroyed")
	}
	if h.id == 0 {
		if h.session == nil {
			return errors.New("hud: APK session required")
		}
		var lines []string
		if visible {
			for _, item := range h.items {
				if item.TextColor != "" {
					return errors.New("hud: per-item color unavailable in text session")
				}
				lines = append(lines, item.Text)
			}
		}
		if err := h.session.Send("hud", h.contextID, strings.Join(lines, "\n")); err != nil {
			return err
		}
	}
	h.isVisible = visible
	return nil
}

// IsVisible 检查HUD是否可见
func (h *HUD) IsVisible() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.isVisible
}

// ==================== 内部辅助函数 ====================

// convertTextItems 将 TextItem 数组转换为 textSegment 数组
func convertTextItems(items []TextItem) []textSegment {
	if len(items) == 0 {
		return []textSegment{}
	}

	segments := make([]textSegment, 0, len(items))
	for _, item := range items {
		// 跳过空文本
		if item.Text == "" {
			continue
		}

		segments = append(segments, textSegment{
			Text:  item.Text,
			Color: hexToVec4(item.TextColor),
		})
	}
	return segments
}

// ==================== 渲染函数 ====================

// renderHUD 渲染指定HUD（私有函数）
//
// 使用 ImGui DrawList 直接绘制，完全控制渲染过程：
//  1. 无边距 - 精确控制每个像素
//  2. 高性能 - 直接调用底层绘制API
//  3. 多颜色 - 支持每个文本段独立颜色
//
// 此函数由 imgui.Run 在每帧自动调用
func renderHUD(id int) {
	// 获取HUD实例（线程安全）
	mu.Lock()
	hud, exists := hudMap[id]
	if !exists {
		mu.Unlock()
		return
	}

	// 复制渲染所需数据，尽快释放锁以减少竞争
	hud.mu.Lock()
	if !hud.isVisible {
		hud.mu.Unlock()
		mu.Unlock()
		return
	}
	x1, y1, x2, y2 := hud.x1, hud.y1, hud.x2, hud.y2
	bgColor := hud.bgColor
	fontSize := hud.fontSize
	segments := make([]textSegment, len(hud.segments))
	copy(segments, hud.segments)
	hud.mu.Unlock()
	mu.Unlock()

	// 获取绘制列表
	drawList := imgui.ForegroundDrawListViewportPtr()

	// 绘制背景矩形
	bgColorU32 := imgui.ColorConvertFloat4ToU32(bgColor)
	drawList.AddRectFilled(
		imgui.Vec2{X: x1, Y: y1},
		imgui.Vec2{X: x2, Y: y2},
		bgColorU32,
	)

	// 如果没有文本内容，只显示背景
	if len(segments) == 0 {
		return
	}

	// 获取字体信息
	font := imgui.CurrentFont()
	baseFontSize := imgui.FontSize()
	actualFontSize := baseFontSize * fontSize

	// 从左上角开始绘制文本
	currentX := x1
	currentY := y1

	// 逐段绘制文本
	for _, segment := range segments {
		// 转换颜色格式
		textColorU32 := imgui.ColorConvertFloat4ToU32(segment.Color)

		// 绘制文本
		drawList.AddTextFontPtr(
			font,
			actualFontSize,
			imgui.Vec2{X: currentX, Y: currentY},
			textColorU32,
			segment.Text,
		)

		// 计算下一段文字的起始X坐标
		size := imgui.CalcTextSize(segment.Text)
		currentX += size.X * fontSize
	}
}

// hexToVec4 将十六进制颜色字符串转换为 ImGui Vec4
//
// 支持格式：
//   - "#RRGGBB" - RGB格式，Alpha默认为255
//   - "#RRGGBBAA" - RGBA格式
//   - "RRGGBB" - 不带#前缀也支持
//
// 示例：
//   - "#FF0000" => 红色
//   - "#00FF0080" => 50%透明的绿色
//
// 如果格式不正确，返回白色
func hexToVec4(hexColor string) imgui.Vec4 {
	// 移除 # 前缀
	hexColor = strings.TrimPrefix(hexColor, "#")

	// 检查格式是否正确
	if len(hexColor) < 6 {
		// 格式错误，返回白色
		return imgui.Vec4{X: 1.0, Y: 1.0, Z: 1.0, W: 1.0}
	}

	// 解析 RGB
	r, _ := strconv.ParseInt(hexColor[0:2], 16, 64)
	g, _ := strconv.ParseInt(hexColor[2:4], 16, 64)
	b, _ := strconv.ParseInt(hexColor[4:6], 16, 64)

	// 解析 Alpha（如果存在）
	a := int64(255)
	if len(hexColor) >= 8 {
		a, _ = strconv.ParseInt(hexColor[6:8], 16, 64)
	}

	// 转换为 0.0-1.0 范围
	return imgui.Vec4{
		X: float32(r) / 255.0,
		Y: float32(g) / 255.0,
		Z: float32(b) / 255.0,
		W: float32(a) / 255.0,
	}
}
