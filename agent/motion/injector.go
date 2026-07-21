package motion

// 触摸设备查找(纯 Go:解析 getevent)。真正的事件注入在 inject.c(C),见 motion.go。

import (
	"strconv"
	"strings"

	"autogov1/agent/shell"
)

// findTouchDevice 解析 getevent -pl,返回带 ABS_MT_POSITION_X 的设备路径及 X/Y 最大值。
func findTouchDevice() (string, int, int) {
	s, err := shell.Out("getevent -pl")
	if err != nil || s == "" {
		return "", 0, 0
	}
	var curPath, foundPath string
	var mx, my int
	hasX := false
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "/dev/input/event"); i >= 0 {
			if hasX && foundPath != "" {
				return foundPath, mx, my
			}
			curPath = strings.TrimSpace(line[i:])
			hasX = false
			mx, my = 0, 0
		}
		if strings.Contains(line, "ABS_MT_POSITION_X") {
			hasX = true
			foundPath = curPath
			mx = parseMax(line)
		}
		if strings.Contains(line, "ABS_MT_POSITION_Y") {
			my = parseMax(line)
		}
	}
	if hasX && foundPath != "" {
		return foundPath, mx, my
	}
	return "", 0, 0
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
