// Package motion 触控与按键注入(仿 AutoGo motion 包)。坐标一律归一化 0..1。
// 事件注入的真正实现在 inject.c(C:struct input_event 大小随架构自动正确);
// Go 只经 cgo 调用。找不到可用注入器时回退 `input` 命令(通用兜底)。
package motion

/*
#include <stdlib.h>
int  inj_open(const char* dev, int mx, int my);
int  inj_probe(void);
int  inj_down(double nx, double ny);
int  inj_move(double nx, double ny);
int  inj_up(void);
void inj_close(void);
*/
import "C"

import (
	"log"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"autogov1/agent/shell"
)

var (
	scrW, scrH = 1080, 1920
	haveInj    bool       // C 注入器可用(打开且探针写成功)
	injMu      sync.Mutex // 串行化注入器访问:C inj_* 用全局状态,并发手势会交错错乱
)

// Init 记录屏幕尺寸,打开并探测 /dev/input 注入器。返回是否拿到低延迟注入器。
func Init(screenW, screenH int) bool {
	if screenW > 0 && screenH > 0 {
		scrW, scrH = screenW, screenH
	}
	dev, mx, my := findTouchDevice()
	if dev != "" {
		cdev := C.CString(dev)
		ok := C.inj_open(cdev, C.int(mx), C.int(my)) == 0 && C.inj_probe() == 0
		C.free(unsafe.Pointer(cdev))
		if ok {
			haveInj = true
			log.Printf("[motion] /dev/input 注入器就绪 (%s max %dx%d)", dev, mx, my)
			return true
		}
		C.inj_close()
	}
	log.Printf("[motion] /dev/input 不可用,回退 input 命令")
	return false
}

// HasInjector 是否有低延迟注入器。
func HasInjector() bool { return haveInj }

func px(nx, ny float64) (int, int) { return int(nx * float64(scrW)), int(ny * float64(scrH)) }

// Tap 归一化点击(整个点击原子:down+抬起间不容其它手势插入)。
func Tap(nx, ny float64) {
	if haveInj {
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		time.Sleep(30 * time.Millisecond)
		C.inj_up()
		injMu.Unlock()
		return
	}
	x, y := px(nx, ny)
	_ = shell.Run("input tap " + strconv.Itoa(x) + " " + strconv.Itoa(y))
}

// Swipe 归一化滑动(整段原子)。
func Swipe(x1, y1, x2, y2 float64, durMs int) {
	if durMs <= 0 {
		durMs = 300
	}
	if haveInj {
		steps := durMs / 16
		if steps < 2 {
			steps = 2
		}
		injMu.Lock()
		C.inj_down(C.double(x1), C.double(y1))
		for i := 1; i <= steps; i++ {
			t := float64(i) / float64(steps)
			C.inj_move(C.double(x1+(x2-x1)*t), C.double(y1+(y2-y1)*t))
			time.Sleep(time.Duration(durMs/steps) * time.Millisecond)
		}
		C.inj_up()
		injMu.Unlock()
		return
	}
	ax, ay := px(x1, y1)
	bx, by := px(x2, y2)
	_ = shell.Run("input swipe " + itoa(ax, ay, bx, by, durMs))
}

// TouchDown/Move/Up 供网页鼠标事件连续跟手。
//   - 有注入器(/dev/input):真·连续触摸,逐事件跟手。
//   - 无注入器(免 root /dev/input 被 SELinux 封):`input` 命令没有 down/move/up 原语,
//     故累积 down→(move)→up,抬起时合成一次 `input tap`(几乎没动)或 `input swipe`(移动了,单段直线)。
//     否则控制台点屏(发的是 touch 事件)在免 root 下会静默无反应。
var (
	tMu      sync.Mutex
	tActive  bool
	tsx, tsy float64 // 起点(归一化)
	tlx, tly float64 // 最新点(归一化)
	tst      time.Time
)

func TouchDown(nx, ny float64) {
	if haveInj {
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		injMu.Unlock()
		return
	}
	tMu.Lock()
	tActive = true
	tsx, tsy, tlx, tly = nx, ny, nx, ny
	tst = time.Now()
	tMu.Unlock()
}
func TouchMove(nx, ny float64) {
	if haveInj {
		injMu.Lock()
		C.inj_move(C.double(nx), C.double(ny))
		injMu.Unlock()
		return
	}
	tMu.Lock()
	tlx, tly = nx, ny
	tMu.Unlock()
}
func TouchUp() {
	if haveInj {
		injMu.Lock()
		C.inj_up()
		injMu.Unlock()
		return
	}
	tMu.Lock()
	if !tActive {
		tMu.Unlock()
		return
	}
	tActive = false
	sx, sy, lx, ly, st := tsx, tsy, tlx, tly, tst
	tMu.Unlock()
	ax, ay := px(sx, sy)
	bx, by := px(lx, ly)
	dx := ax - bx
	if dx < 0 {
		dx = -dx
	}
	dy := ay - by
	if dy < 0 {
		dy = -dy
	}
	if dx < 12 && dy < 12 { // 几乎没动 = 点击
		_ = shell.Run("input tap " + strconv.Itoa(ax) + " " + strconv.Itoa(ay))
		return
	}
	dur := int(time.Since(st) / time.Millisecond) // 移动了 = 滑动(起点→终点直线)
	if dur < 50 {
		dur = 50
	}
	_ = shell.Run("input swipe " + itoa(ax, ay, bx, by, dur))
}

// Key 按键(keyevent)。
func Key(code int) { _ = shell.Run("input keyevent " + strconv.Itoa(code)) }

// Text 输入文本。空格转 %s;整体单引号包裹防 shell 注入/破坏($ ; & ` () 等),
// 单引号本身用 '\'' 转义。(中文仍受 `input text` 限制,需 IME/剪贴板方案,见 TODO。)
func Text(s string) {
	arg := strings.ReplaceAll(s, " ", "%s")
	arg = "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
	_ = shell.Run("input text " + arg)
}

func itoa(v ...int) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, " ")
}
