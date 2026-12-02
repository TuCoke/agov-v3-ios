//go:build android

// Package dev —— SDK 内部胶水:执行 shell、raw 截屏解码、屏幕尺寸。纯 Go(+ 系统 screencap)。
package dev

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 进程启动即清 LD_LIBRARY_PATH:本二进制的 .so 在 exec 时已由动态链接器加载完毕,
// 之后 exec 的 app_process(monkey/am/pm/input/settings/wm…)若继承 LD_LIBRARY_PATH=libs,
// 会误加载我们的 libc++_shared 等致其崩掉。对齐 agent 的做法(见 ldlibrarypath-appprocess-trap)。
func init() { _ = os.Unsetenv("LD_LIBRARY_PATH") }

// Shell 执行 sh -c,返回合并输出。
func Shell(cmd string) (string, error) {
	b, err := exec.Command("sh", "-c", cmd).CombinedOutput()
	return string(b), err
}

// ShellTimeout 带超时。
func ShellTimeout(cmd string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	b, err := exec.CommandContext(ctx, "sh", "-c", cmd).CombinedOutput()
	return string(b), err
}

// Run 执行,忽略输出。
func Run(cmd string) error {
	// 设备上个别 ROM 的 input/am 会卡住；给上限，超时按失败返回。
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "sh", "-c", cmd).Run()
}

var (
	szOnce sync.Once
	sw, sh int
)

// Size 屏幕物理尺寸(缓存);优先 wm size,回退 screencap 头。
func Size() (int, int) {
	szOnce.Do(func() {
		if out, err := Shell("wm size"); err == nil {
			// "Physical size: 1080x1920"(可能还有 Override size)
			for _, ln := range strings.Split(out, "\n") {
				if i := strings.LastIndex(ln, ":"); i >= 0 && strings.Contains(ln, "size") {
					if w, h, ok := parseWxH(ln[i+1:]); ok {
						sw, sh = w, h
					}
				}
			}
		}
		if sw == 0 || sh == 0 {
			if _, w, h, err := ScreencapRGB(); err == nil {
				sw, sh = w, h
			}
		}
	})
	return sw, sh
}

func parseWxH(s string) (int, int, bool) {
	s = strings.TrimSpace(s)
	i := strings.IndexByte(s, 'x')
	if i < 0 {
		return 0, 0, false
	}
	w, e1 := strconv.Atoi(strings.TrimSpace(s[:i]))
	h, e2 := strconv.Atoi(strings.TrimSpace(s[i+1:]))
	if e1 != nil || e2 != nil {
		return 0, 0, false
	}
	return w, h, true
}

// ScreencapRGB 执行 raw screencap,解析头,返回紧凑 RGB(w*h*3)、宽、高。免 root。
func ScreencapRGB() ([]byte, int, int, error) {
	rgba, w, h, err := ScreencapRGBA()
	if err != nil {
		return nil, 0, 0, err
	}
	rgb := make([]byte, w*h*3)
	for i := 0; i < w*h; i++ {
		copy(rgb[i*3:i*3+3], rgba[i*4:i*4+3])
	}
	return rgb, w, h, nil
}

func ScreencapRGBA() ([]byte, int, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "/system/bin/screencap").Output()
	if err != nil || len(raw) < 12 {
		return nil, 0, 0, fmt.Errorf("screencap 失败: %v", err)
	}
	le := func(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 | int(b[3])<<24 }
	w, h := le(raw[0:4]), le(raw[4:8])
	for _, hdr := range []int{16, 12} { // 新版 16 字节头含 colorspace
		if len(raw) >= hdr && w > 0 && h > 0 && w <= (len(raw)-hdr)/4/h && len(raw)-hdr == w*h*4 {
			return raw[hdr:], w, h, nil
		}
	}
	return nil, 0, 0, fmt.Errorf("raw 截图头解析失败(len=%d)", len(raw))
}

// ScreencapGray RGB → 灰度(找图用)。
func ScreencapGray() (gray []byte, w, h int, err error) {
	rgb, w, h, err := ScreencapRGB()
	if err != nil {
		return nil, 0, 0, err
	}
	gray = make([]byte, w*h)
	for i := 0; i < w*h; i++ {
		r, g, b := int(rgb[i*3]), int(rgb[i*3+1]), int(rgb[i*3+2])
		gray[i] = byte((r*299 + g*587 + b*114) / 1000)
	}
	return gray, w, h, nil
}

// Screenshot 截图转 JPEG。targetW<=0 原始宽;quality 1..100。
func Screenshot(targetW, quality int) []byte {
	rgb, w, h, err := ScreencapRGB()
	if err != nil {
		return nil
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4] = rgb[i*3]
		img.Pix[i*4+1] = rgb[i*3+1]
		img.Pix[i*4+2] = rgb[i*3+2]
		img.Pix[i*4+3] = 255
	}
	if quality <= 0 || quality > 100 {
		quality = 80
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil
	}
	return buf.Bytes()
}
