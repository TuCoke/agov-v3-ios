package motion

// 触摸设备查找(纯 Go:解析 getevent)。真正的事件注入在 inject.c(C),见 motion.go。

import (
	"strconv"
	"strings"

	"autogov1/v2/device/android/system/shell"
)

// findTouchDevice 解析 getevent -pl,返回带 ABS_MT_POSITION_X 的设备路径、X/Y 最大值,
// 以及压力/接触面积轴的 raw max(ABS_MT_PRESSURE / ABS_MT_TOUCH_MAJOR;0 = 该设备不声明该轴)。
// 压力/面积交给 inject.c 逐帧仿真 —— 但【仅在设备真声明该轴时】才发,免造出设备本没有的信号。
func findTouchDevice() (path string, mx, my, pmax, mmax int) {
	s, err := shell.Out("getevent -pl")
	if err != nil || s == "" {
		return "", 0, 0, 0, 0
	}
	var curPath string
	var cmx, cmy, cpmax, cmmax int // 当前设备块累积的轴
	hasX, hasSlot := false, false
	// C注入实现使用Type-B的slot；只接受坐标轴完整且声明slot的设备，其他设备交给Java回退。
	finalize := func() bool {
		if hasX && hasSlot && cmx > 0 && cmy > 0 && curPath != "" {
			path, mx, my, pmax, mmax = curPath, cmx, cmy, cpmax, cmmax
			return true
		}
		return false
	}
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "/dev/input/event"); i >= 0 {
			if finalize() { // 上一个块就是触摸屏 → 用它(轴都在块内,读全了才返回)
				return
			}
			curPath = strings.TrimSpace(line[i:])
			hasX, hasSlot = false, false
			cmx, cmy, cpmax, cmmax = 0, 0, 0, 0
			continue
		}
		switch {
		case strings.Contains(line, "ABS_MT_SLOT"):
			hasSlot = true
		case strings.Contains(line, "ABS_MT_POSITION_X"):
			hasX = true
			cmx = parseMax(line)
		case strings.Contains(line, "ABS_MT_POSITION_Y"):
			cmy = parseMax(line)
		case strings.Contains(line, "ABS_MT_PRESSURE"):
			cpmax = parseMax(line)
		case strings.Contains(line, "ABS_MT_TOUCH_MAJOR"):
			cmmax = parseMax(line)
		}
	}
	finalize() // 最后一个块(无后继设备行触发)
	return
}

func parseMax(line string) int {
	if i := strings.Index(line, "max "); i >= 0 {
		rest := line[i+4:]
		end := strings.IndexAny(rest, ", ")
		if end < 0 {
			end = len(rest)
		}
		if v, err := strconv.Atoi(strings.TrimSpace(rest[:end])); err == nil {
			return v
		}
	}
	return 0
}
