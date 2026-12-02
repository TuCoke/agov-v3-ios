//go:build android

package console

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/imgui"
)

// logLine 日志行结构
type logLine struct {
	Text  string
	Color imgui.Vec4
}

// Console 控制台实例
type Console struct {
	mu sync.Mutex

	id int // 唯一ID

	// 窗口属性
	x, y, width, height float32
	bgColor             imgui.Vec4
	textColor           imgui.Vec4
	fontSize            float32

	// 日志内容
	logs      []logLine
	maxLogs   int
	isVisible bool
	destroyed bool
}

var (
	consoleMap = make(map[int]*Console) // 存储所有Console实例
	nextID     = 1                      // ID计数器
	mu         sync.Mutex               // 全局锁
)

// New 创建一个新的Console实例（使用默认参数）
// 默认参数：
//   - 位置: (50, 100)
//   - 大小: 700x500
//   - 背景颜色: #1E1F22（深灰色）
//   - 文字颜色: #00FF00（绿色）
//   - 字体大小: 45
//   - 最大日志数: 100
//
// 可通过方法链式调用自定义，例如：
//
//	c := console.New().SetWindowPosition(100, 200).SetTextColor("#FF0000")
func New() *Console {
	mu.Lock()
	defer mu.Unlock()

	width, height := core.Size()
	if width <= 0 || height <= 0 {
		width, height = 800, 480
	}
	w := intMin(width, height)
	h := intMax(width, height)
	var fontSize_, x_, y_, w_, h_ int
	if w < 1080 {
		fontSize_ = 35
	} else if h > 1920 {
		fontSize_ = 50
	} else {
		fontSize_ = 45
	}
	scale := float32(1080) / float32(w)
	x_, y_ = 25, int(float32(50)/scale)
	if width > height {
		w_, h_ = int(float32(800)/scale), int(float32(520)/scale)
	} else {
		w_, h_ = int(float32(520)/scale), int(float32(800)/scale)
	}

	console := &Console{
		id:        nextID,
		x:         float32(x_),
		y:         float32(y_),
		width:     float32(w_),
		height:    float32(h_),
		bgColor:   hexToVec4("#1E1F22"),
		textColor: hexToVec4("#E0E0E0"),
		fontSize:  float32(fontSize_) / 45, // 45 / 45.0
		logs:      []logLine{},
		maxLogs:   100,
		isVisible: true,
	}

	consoleMap[nextID] = console

	// 注册渲染回调
	consoleID := nextID
	imgui.ConsoleRegister(consoleID, func() {
		renderConsole(consoleID)
	})

	nextID++
	return console
}

// Destroy 销毁Console实例
func (c *Console) Destroy() {
	mu.Lock()
	defer mu.Unlock()

	if _, exists := consoleMap[c.id]; exists {
		c.mu.Lock()
		c.isVisible = false
		c.destroyed = true
		c.mu.Unlock()
		imgui.ConsoleUnregister(c.id)
		delete(consoleMap, c.id)
	}
}

// Println 打印一行文本
func (c *Console) Println(a ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 格式化输出
	text := fmt.Sprintln(a...)
	fmt.Print(text)
	text = strings.TrimSuffix(text, "\n")

	// 添加日志行
	logLine := logLine{
		Text:  text,
		Color: c.textColor,
	}
	c.logs = append(c.logs, logLine)

	// 限制日志数量
	if len(c.logs) > c.maxLogs {
		c.logs = c.logs[len(c.logs)-c.maxLogs:]
	}
}

// Clear 清空所有日志
func (c *Console) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.logs = []logLine{}
}

// Show 显示Console
func (c *Console) Show() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.isVisible = !c.destroyed
}

// Hide 隐藏Console
func (c *Console) Hide() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.isVisible = false
}

// IsVisible 检查Console是否可见
func (c *Console) IsVisible() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.isVisible
}

// SetWindowSize 设置窗口大小（支持链式调用）
func (c *Console) SetWindowSize(width, height int) *Console {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.width = float32(width)
	c.height = float32(height)
	return c
}

// SetWindowPosition 设置窗口位置（支持链式调用）
func (c *Console) SetWindowPosition(x, y int) *Console {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.x = float32(x)
	c.y = float32(y)
	return c
}

// SetWindowColor 设置背景颜色（支持链式调用）
func (c *Console) SetWindowColor(color string) *Console {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bgColor = hexToVec4(color)
	return c
}

// SetTextColor 设置文字颜色（支持链式调用）
func (c *Console) SetTextColor(color string) *Console {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.textColor = hexToVec4(color)
	return c
}

// SetTextSize 设置文字大小（支持链式调用）
func (c *Console) SetTextSize(size int) *Console {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fontSize = float32(size) / 45.0
	return c
}

// renderConsole 渲染指定Console（私有函数）- 使用ImGui窗口系统
func renderConsole(id int) {
	mu.Lock()
	console, exists := consoleMap[id]
	if !exists {
		mu.Unlock()
		return
	}

	// 复制需要的数据，减少锁持有时间
	console.mu.Lock()
	if !console.isVisible {
		console.mu.Unlock()
		mu.Unlock()
		return
	}
	x := console.x
	y := console.y
	width := console.width
	height := console.height
	bgColor := console.bgColor
	fontSize := console.fontSize
	logs := make([]logLine, len(console.logs))
	copy(logs, console.logs)
	console.mu.Unlock()
	mu.Unlock()

	// 设置窗口位置和大小
	imgui.SetNextWindowPosV(imgui.Vec2{X: x, Y: y}, imgui.CondAlways, imgui.Vec2{X: 0, Y: 0})
	imgui.SetNextWindowSizeV(imgui.Vec2{X: width, Y: height}, imgui.CondAlways)
	imgui.SetNextWindowBgAlpha(0.9) // 90% 不透明度

	// 设置背景颜色
	imgui.PushStyleColorVec4(imgui.ColWindowBg, bgColor)

	// 窗口标志：无标题、不可移动、不可调整大小、无滚动条、无用户交互
	windowFlags := imgui.WindowFlagsNoTitleBar |
		imgui.WindowFlagsNoResize |
		imgui.WindowFlagsNoMove |
		imgui.WindowFlagsNoCollapse |
		imgui.WindowFlagsNoSavedSettings |
		imgui.WindowFlagsNoScrollbar |
		imgui.WindowFlagsNoScrollWithMouse |
		imgui.WindowFlagsNoInputs

	// 创建唯一的窗口ID
	windowName := fmt.Sprintf("##Console_%d", id)

	if imgui.BeginV(windowName, nil, windowFlags) {
		// 设置字体缩放
		imgui.SetWindowFontScale(fontSize)

		// 打印所有日志，使用 TextWrapped 自动换行
		for i := range logs {
			imgui.PushStyleColorVec4(imgui.ColText, logs[i].Color)
			imgui.PushTextWrapPos()
			imgui.TextUnformattedV(logs[i].Text)
			imgui.PopTextWrapPos()
			imgui.PopStyleColor()
		}

		// 强制滚动到底部（显示最新日志）
		imgui.SetScrollHereYV(1.0)

		// 恢复字体缩放
		imgui.SetWindowFontScale(1.0)
	}
	imgui.End()

	imgui.PopStyleColor()
}

// hexToVec4 将十六进制颜色字符串转换为Vec4
func hexToVec4(hexColor string) imgui.Vec4 {
	hexColor = strings.TrimPrefix(hexColor, "#")

	if len(hexColor) < 6 {
		return imgui.Vec4{X: 1.0, Y: 1.0, Z: 1.0, W: 1.0}
	}

	r, _ := strconv.ParseInt(hexColor[0:2], 16, 64)
	g, _ := strconv.ParseInt(hexColor[2:4], 16, 64)
	b, _ := strconv.ParseInt(hexColor[4:6], 16, 64)

	a := int64(255)
	if len(hexColor) >= 8 {
		a, _ = strconv.ParseInt(hexColor[6:8], 16, 64)
	}

	return imgui.Vec4{
		X: float32(r) / 255.0,
		Y: float32(g) / 255.0,
		Z: float32(b) / 255.0,
		W: float32(a) / 255.0,
	}
}

func intMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func intMax(a, b int) int {
	if a < b {
		return b
	}
	return a
}
