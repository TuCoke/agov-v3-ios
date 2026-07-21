package main

import (
	"encoding/binary"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 低延迟触控:root 直写 /dev/input/eventX(多点协议 B)。
// 取代 `input tap/swipe`(每次 ~680ms app_process 启动开销),tap 降到亚毫秒、
// 滑动用真实 down/move/up 连续跟手。参考 scrcpy/minitouch 的做法。

const (
	evSyn = 0x00
	evKey = 0x01
	evAbs = 0x03

	synReport        = 0x00
	btnTouch         = 0x14a
	absMtSlot        = 0x2f
	absMtPositionX   = 0x35
	absMtPositionY   = 0x36
	absMtTrackingID  = 0x39
)

type Injector struct {
	f          *os.File
	maxX, maxY int
	mu         sync.Mutex
	tracking   int32
	down       bool
}

// openInjector 定位触摸屏设备并打开(需 root)。失败返回 nil。
func openInjector() *Injector {
	dev, mx, my := findTouchDevice()
	if dev == "" {
		return nil
	}
	f, err := os.OpenFile(dev, os.O_WRONLY, 0)
	if err != nil {
		return nil
	}
	if mx <= 0 {
		mx = 1080
	}
	if my <= 0 {
		my = 1920
	}
	return &Injector{f: f, maxX: mx, maxY: my}
}

// findTouchDevice 解析 getevent -pl,返回带 ABS_MT_POSITION_X 的设备路径及 X/Y 最大值。
func findTouchDevice() (string, int, int) {
	s, err := out("getevent", "-pl")
	if err != nil || s == "" {
		return "", 0, 0
	}
	var curPath, foundPath string
	var mx, my int
	hasX := false
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "/dev/input/event"); i >= 0 {
			// 新设备段;若上一段已确认是触摸屏则返回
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

func (in *Injector) emit(typ, code uint16, val int32) {
	var b [24]byte // 64-bit: timeval(16) + type(2) + code(2) + value(4)
	binary.LittleEndian.PutUint16(b[16:], typ)
	binary.LittleEndian.PutUint16(b[18:], code)
	binary.LittleEndian.PutUint32(b[20:], uint32(val))
	_, _ = in.f.Write(b[:])
}

func (in *Injector) dev(xn, yn float64) (int32, int32) {
	x := int32(xn * float64(in.maxX))
	y := int32(yn * float64(in.maxY))
	return x, y
}

// TouchDown/Move/Up 直接对应网页鼠标 down/move/up,实现连续跟手。
func (in *Injector) TouchDown(xn, yn float64) {
	in.mu.Lock()
	defer in.mu.Unlock()
	x, y := in.dev(xn, yn)
	in.tracking++
	if in.tracking > 65000 {
		in.tracking = 1
	}
	in.emit(evAbs, absMtSlot, 0)
	in.emit(evAbs, absMtTrackingID, in.tracking)
	in.emit(evKey, btnTouch, 1)
	in.emit(evAbs, absMtPositionX, x)
	in.emit(evAbs, absMtPositionY, y)
	in.emit(evSyn, synReport, 0)
	in.down = true
}

func (in *Injector) TouchMove(xn, yn float64) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if !in.down {
		return
	}
	x, y := in.dev(xn, yn)
	in.emit(evAbs, absMtSlot, 0)
	in.emit(evAbs, absMtPositionX, x)
	in.emit(evAbs, absMtPositionY, y)
	in.emit(evSyn, synReport, 0)
}

func (in *Injector) TouchUp() {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.emit(evAbs, absMtSlot, 0)
	in.emit(evAbs, absMtTrackingID, -1)
	in.emit(evKey, btnTouch, 0)
	in.emit(evSyn, synReport, 0)
	in.down = false
}

// Tap 快速点击(down+up)。
func (in *Injector) Tap(xn, yn float64) {
	in.TouchDown(xn, yn)
	time.Sleep(30 * time.Millisecond)
	in.TouchUp()
}

// Swipe 平滑滑动:down + 插值 move + up。
func (in *Injector) Swipe(x1, y1, x2, y2 float64, durMs int) {
	if durMs <= 0 {
		durMs = 300
	}
	steps := durMs / 16 // ~60fps
	if steps < 2 {
		steps = 2
	}
	in.TouchDown(x1, y1)
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		in.TouchMove(x1+(x2-x1)*t, y1+(y2-y1)*t)
		time.Sleep(time.Duration(durMs/steps) * time.Millisecond)
	}
	in.TouchUp()
}
