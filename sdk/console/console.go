//go:build ios

package console

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	"gomaton.dev/sdk/core"
)

type Console struct {
	mu        sync.Mutex
	id        int
	textColor [3]float32
	isVisible bool
}

var (
	nextID = 1
	mu     sync.Mutex
)

func New() *Console {
	mu.Lock()
	id := nextID
	nextID++
	mu.Unlock()

	core.ConsoleCreate(id)
	core.ConsoleShow(id)

	return &Console{
		id:        id,
		textColor: [3]float32{0, 0.9, 0},
		isVisible: true,
	}
}

func (c *Console) Destroy() {
	core.ConsoleDestroy(c.id)
}

func (c *Console) Println(a ...any) {
	c.mu.Lock()
	r, g, b := c.textColor[0], c.textColor[1], c.textColor[2]
	c.mu.Unlock()

	text := fmt.Sprintln(a...)
	text = strings.TrimSuffix(text, "\n")
	core.ConsoleLog(c.id, text, r, g, b)
}

func (c *Console) Clear() {
	core.ConsoleClear(c.id)
}

func (c *Console) Show() {
	c.mu.Lock()
	c.isVisible = true
	c.mu.Unlock()
	core.ConsoleShow(c.id)
}

func (c *Console) Hide() {
	c.mu.Lock()
	c.isVisible = false
	c.mu.Unlock()
	core.ConsoleHide(c.id)
}

func (c *Console) IsVisible() bool {
	return core.ConsoleIsVisible(c.id)
}

func (c *Console) SetWindowSize(width, height int) *Console {
	core.ConsoleSetSize(c.id, float32(width), float32(height))
	return c
}

func (c *Console) SetWindowPosition(x, y int) *Console {
	core.ConsoleSetPosition(c.id, float32(x), float32(y))
	return c
}

func (c *Console) SetWindowColor(color string) *Console {
	rgb := hexToRGBA(color)
	core.ConsoleSetBgColor(c.id, rgb[0], rgb[1], rgb[2], rgb[3])
	return c
}

func (c *Console) SetTextColor(color string) *Console {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.textColor = hexToRGB(color)
	return c
}

func (c *Console) SetTextSize(size int) *Console {
	core.ConsoleSetFontSize(c.id, float32(size))
	return c
}

func hexToRGB(hexColor string) [3]float32 {
	hexColor = strings.TrimPrefix(hexColor, "#")
	if len(hexColor) < 6 {
		return [3]float32{1, 1, 1}
	}
	r, _ := strconv.ParseInt(hexColor[0:2], 16, 64)
	g, _ := strconv.ParseInt(hexColor[2:4], 16, 64)
	b, _ := strconv.ParseInt(hexColor[4:6], 16, 64)
	return [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
}

func hexToRGBA(hexColor string) [4]float32 {
	hexColor = strings.TrimPrefix(hexColor, "#")
	if len(hexColor) < 6 {
		return [4]float32{1, 1, 1, 0.92}
	}
	r, _ := strconv.ParseInt(hexColor[0:2], 16, 64)
	g, _ := strconv.ParseInt(hexColor[2:4], 16, 64)
	b, _ := strconv.ParseInt(hexColor[4:6], 16, 64)
	a := int64(234)
	if len(hexColor) >= 8 {
		a, _ = strconv.ParseInt(hexColor[6:8], 16, 64)
	}
	return [4]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255, float32(a) / 255}
}
