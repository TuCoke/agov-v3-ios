// Package console 提供原生、触摸穿透的日志窗口。
package console

import (
	"fmt"
	"strings"

	"github.com/Dasongzi1366/AutoGo/core"
)

type Console struct{ window *core.NativeOverlayWindow }

// New 创建并显示日志窗口，默认样式由平台原生实现提供。
func New() *Console         { return &Console{window: core.NewNativeOverlay(core.NativeOverlayConsole)} }
func (c *Console) Destroy() { c.window.Destroy() }

// Println 追加日志，设置文字颜色只影响后续日志。
func (c *Console) Println(a ...any) {
	c.window.Command(core.NativeOverlayAppend, []string{strings.TrimSuffix(fmt.Sprintln(a...), "\n")})
}
func (c *Console) Clear()          { c.window.Command(core.NativeOverlayClear, []int{}) }
func (c *Console) Show()           { c.window.SetVisible(true) }
func (c *Console) Hide()           { c.window.SetVisible(false) }
func (c *Console) IsVisible() bool { return c.window.IsVisible() }

func (c *Console) SetWindowSize(width, height int) *Console {
	c.window.Command(core.NativeOverlaySize, []int{width, height})
	return c
}
func (c *Console) SetWindowPosition(x, y int) *Console {
	c.window.Command(core.NativeOverlayPosition, []int{x, y})
	return c
}
func (c *Console) SetWindowColor(color string) *Console {
	c.window.Command(core.NativeOverlayBackground, []string{color})
	return c
}
func (c *Console) SetTextColor(color string) *Console {
	c.window.Command(core.NativeOverlayTextColor, []string{color})
	return c
}
func (c *Console) SetTextSize(size int) *Console {
	c.window.Command(core.NativeOverlayTextSize, []int{size})
	return c
}
