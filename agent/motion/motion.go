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
	"encoding/base64"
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
	x, y := px(nx, ny)
	if utilsTap(x, y) { // ① injectInputEvent(utils.dex,AutoGo 方案,首选)
		return
	}
	if haveInj { // ② /dev/input
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		time.Sleep(30 * time.Millisecond)
		C.inj_up()
		injMu.Unlock()
		return
	}
	_ = shell.Run("input tap " + strconv.Itoa(x) + " " + strconv.Itoa(y)) // ③ 兜底
}

// Swipe 归一化滑动(整段原子)。
func Swipe(x1, y1, x2, y2 float64, durMs int) {
	if durMs <= 0 {
		durMs = 300
	}
	ax, ay := px(x1, y1)
	bx, by := px(x2, y2)
	if utilsSwipe(ax, ay, bx, by, durMs) { // ① injectInputEvent(utils.dex,首选)
		return
	}
	if haveInj { // ② /dev/input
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
	_ = shell.Run("input swipe " + itoa(ax, ay, bx, by, durMs)) // ③ 兜底
}

// TouchDown/Move/Up 供网页鼠标事件连续跟手。按手势起始选定一层,后续 Move/Up 走同一层:
//   - ① utils(injectInputEvent):真·逐事件触摸(首选,AutoGo 方案)。
//   - ② /dev/input(C 注入器):真·逐事件触摸。
//   - ③ input 命令:无 down/move/up 原语,累积 down→(move)→up,抬起合成一次 tap/swipe(单段直线)。
var (
	tMu       sync.Mutex
	tActive   bool
	tsx, tsy  float64 // 起点(归一化)
	tlx, tly  float64 // 最新点(归一化)
	tst       time.Time
	touchTier int // 本次手势用哪层:1=utils 2=/dev/input 3=input累积
	uLastX    int // utils 层最近像素点(TouchUp 用,因 TouchUp 无坐标)
	uLastY    int
)

func TouchDown(nx, ny float64) {
	x, y := px(nx, ny)
	if utilsPointer("d", 0, x, y) { // ① utils 真按下
		touchTier, uLastX, uLastY = 1, x, y
		return
	}
	if haveInj { // ② /dev/input
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		injMu.Unlock()
		touchTier = 2
		return
	}
	touchTier = 3 // ③ input 累积
	tMu.Lock()
	tActive = true
	tsx, tsy, tlx, tly = nx, ny, nx, ny
	tst = time.Now()
	tMu.Unlock()
}
func TouchMove(nx, ny float64) {
	switch touchTier {
	case 1:
		x, y := px(nx, ny)
		uLastX, uLastY = x, y
		utilsPointer("m", 0, x, y)
	case 2:
		injMu.Lock()
		C.inj_move(C.double(nx), C.double(ny))
		injMu.Unlock()
	default:
		tMu.Lock()
		tlx, tly = nx, ny
		tMu.Unlock()
	}
}
func TouchUp() {
	switch touchTier {
	case 1:
		utilsPointer("u", 0, uLastX, uLastY)
		touchTier = 0
		return
	case 2:
		injMu.Lock()
		C.inj_up()
		injMu.Unlock()
		touchTier = 0
		return
	}
	touchTier = 0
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

// LongPress 归一化长按(默认 600ms)。① utils 按下→保持→抬起;② /dev/input;③ input 同点长 swipe。
func LongPress(nx, ny float64, durMs int) {
	if durMs <= 0 {
		durMs = 600
	}
	x, y := px(nx, ny)
	if utilsPointer("d", 0, x, y) { // ① utils(injectInputEvent),按下后必须走同层抬起
		time.Sleep(time.Duration(durMs) * time.Millisecond)
		utilsPointer("u", 0, x, y)
		return
	}
	if haveInj { // ② /dev/input
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		time.Sleep(time.Duration(durMs) * time.Millisecond)
		C.inj_up()
		injMu.Unlock()
		return
	}
	_ = shell.Run("input swipe " + itoa(x, y, x, y, durMs)) // ③ 同点长 swipe = 长按
}

// Pinch 双指缩放:两指沿水平轴从 中心±fromR 移到 中心±toR(半径按屏宽比例)。
// toR<fromR=捏合缩小,toR>fromR=张开放大。仅 utils(多指 injectInputEvent)可用;
// 无 utils 返回 false(input/dev-input 单指兜底不支持真多点触控)。
func Pinch(cnx, cny, fromR, toR float64, durMs int) bool {
	if durMs <= 0 {
		durMs = 300
	}
	cx, cy := px(cnx, cny)
	fr := int(fromR * float64(scrW))
	tr := int(toR * float64(scrW))
	if !utilsPointer("d", 0, cx-fr, cy) { // 首指按下失败=无 utils,放弃
		return false
	}
	utilsPointer("d", 1, cx+fr, cy)
	steps := durMs / 16
	if steps < 4 {
		steps = 4
	}
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		r := int(float64(fr) + (float64(tr)-float64(fr))*t)
		utilsPointer("m", 0, cx-r, cy)
		utilsPointer("m", 1, cx+r, cy)
		time.Sleep(time.Duration(durMs/steps) * time.Millisecond)
	}
	utilsPointer("u", 0, cx-tr, cy)
	utilsPointer("u", 1, cx+tr, cy)
	return true
}

// Key 按键。**系统/物理键**(导航 HOME/BACK/最近任务、电源、音量、静音、相机、菜单)由系统策略层
// (PhoneWindowManager)处理,injectInputEvent 常"返回成功却不生效"——实测 MI5X:HOME/电源/音量
// 注入无反应,且因注入"返回成功"→ 不再回退 → 彻底失效(控制台 音量/电源/亮屏 键点了没反应就是这个坑,
// socket 桥修稳后暴露)。故这些键直接走 `input keyevent`(实测有效、跨 ROM 稳:input keyevent 26 真切屏)。
// 其它键(字母/回车/媒体等)走 injectInputEvent 快,失败回退 input。
func Key(code int) {
	switch code {
	case 3, 4, 187, // HOME / BACK / 最近任务
		24, 25, 164, // 音量+ / 音量- / 静音
		26, // 电源
		27, // 相机
		82: // 菜单
		_ = shell.Run("input keyevent " + strconv.Itoa(code))
		return
	default:
		if utilsCmd("k " + strconv.Itoa(code)) {
			return
		}
		_ = shell.Run("input keyevent " + strconv.Itoa(code))
	}
}

// Text 输入文本。① 优先 utils.dex 的 UiAutomation ACTION_SET_TEXT(写当前焦点输入框,
// 支持中文/任意字符);② 回退 `input text`(仅 ASCII:空格转 %s,单引号包裹防注入)。
func Text(s string) {
	if utilsCmd("ui.input " + base64.StdEncoding.EncodeToString([]byte(s))) {
		return
	}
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
