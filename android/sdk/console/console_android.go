//go:build android

// Package console displays native, touch-through Android log panels.
package console

import (
	"fmt"
	"gomaton.dev/sdk/internal/nativeoverlay"
	"strings"
)

type Console struct{ window *nativeoverlay.Window }

// New shows a native panel with system-scaled text, theme colors and fixed initial geometry.
// At most 100 entries/64 KiB of text are retained. No ImGui initialization is required.
func New() *Console         { return &Console{window: nativeoverlay.New(nativeoverlay.Console)} }
func (c *Console) Destroy() { c.window.Destroy() }

// Println appends in call order. Explicit text color affects subsequent entries only.
func (c *Console) Println(a ...any) {
	text := fmt.Sprintln(a...)
	fmt.Print(text)
	c.window.Command(nativeoverlay.Append, []string{nativeoverlay.Bounded(strings.TrimSuffix(text, "\n"), 8192)})
}
func (c *Console) Clear()          { c.window.Command(nativeoverlay.Clear, []int{}) }
func (c *Console) Show()           { c.window.SetVisible(true) }
func (c *Console) Hide()           { c.window.SetVisible(false) }
func (c *Console) IsVisible() bool { return c.window.IsVisible() }

// SetWindowSize uses physical pixels. Non-positive dimensions restore the initial screen-proportional defaults.
func (c *Console) SetWindowSize(width, height int) *Console {
	c.window.Command(nativeoverlay.Size, []int{width, height})
	return c
}
func (c *Console) SetWindowPosition(x, y int) *Console {
	c.window.Command(nativeoverlay.Position, []int{x, y})
	return c
}

// SetWindowColor accepts RRGGBB or RRGGBBAA; an empty color restores the system theme.
func (c *Console) SetWindowColor(color string) *Console {
	c.window.Command(nativeoverlay.Background, []string{color})
	return c
}
func (c *Console) SetTextColor(color string) *Console {
	c.window.Command(nativeoverlay.TextColor, []string{color})
	return c
}

// SetTextSize explicitly overrides the default with pixels, not sp. Non-positive resets to 14sp.
func (c *Console) SetTextSize(size int) *Console {
	c.window.Command(nativeoverlay.TextSize, []int{size})
	return c
}
