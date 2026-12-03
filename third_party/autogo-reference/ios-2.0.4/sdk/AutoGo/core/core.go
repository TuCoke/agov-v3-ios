package core

/*
#include "core.h"
#include <stdlib.h>
#include <notify.h>
#cgo LDFLAGS: -L${SRCDIR} -lSTKit
*/
import "C"
import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"math/big"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

// ScreenshotRaw 截取屏幕原始 BGRA 像素数据（零拷贝）
func ScreenshotRaw() (data []byte, width, height int) {
	var outW, outH, outBPR C.int
	ptr := C.BridgeScreenshotRaw(&outW, &outH, &outBPR)
	if ptr == nil {
		return nil, 0, 0
	}
	length := int(outBPR) * int(outH)
	return unsafe.Slice((*byte)(ptr), length), int(outW), int(outH)
}

// Toast 显示系统级 Toast
func Toast(message string, x, y, duration int) {
	cs := C.CString(message)
	defer C.free(unsafe.Pointer(cs))
	C.BridgeShowToast(cs, C.float(x), C.float(y), C.int(duration))
}

// AppLaunch opens an app on the main screen, or on the optional virtual display.
func AppLaunch(packageName string, displayId ...int) bool {
	if len(displayId) > 1 || (len(displayId) == 1 && displayId[0] < 0) {
		LogE("AutoGoVdisplay", "AppLaunch accepts at most one nonnegative display ID")
		return false
	}
	if len(displayId) == 1 && displayId[0] > 0 {
		return vdisplayLaunch(packageName, displayId[0])
	}
	cs := C.CString(packageName)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeOpenApp(cs) != 0
}

// DeviceGetDisplayInfo 获取屏幕信息
func DeviceGetDisplayInfo(displayId int) (width, height int, scale float64, rotation int) {
	if displayId < 0 {
		return 0, 0, 0, 0
	}
	if displayId > 0 {
		rawFrameMu.Lock()
		size, exists := rawFrameSizes[displayId]
		rawFrameMu.Unlock()
		if !exists {
			return 0, 0, 0, 0
		}
		return size[0], size[1], 3, 0
	}
	var w, h C.double
	C.BridgeNativeSize(&w, &h)
	rotQ := int(C.BridgeScreenOrientation()) // 0=portrait, 1=landscapeLeft, 2=upsideDown, 3=landscapeRight
	return int(w), int(h), float64(C.BridgeScreenScale()), rotQ * 90
}

const (
	motionActionDown   = 0
	motionActionUp     = 1
	motionActionMove   = 2
	motionActionCancel = 3
)

// motionTouch keeps virtual-display coordinates in source pixels. UP and CANCEL
// use the host's cached contact coordinates, regardless of the public x/y values.
func motionTouch(action, x, y, fingerID, displayId int) bool {
	if displayId < 0 || fingerID < 0 || fingerID >= 10 {
		LogE("AutoGoTouch", "touch: display ID must be nonnegative and finger ID must be between 0 and 9")
		return false
	}
	if displayId > 0 {
		parameters := map[string]any{
			"displayId": displayId, "action": action, "fingerId": fingerID,
		}
		if action == motionActionDown || action == motionActionMove {
			parameters["x"], parameters["y"] = x, y
		}
		return vdisplayRequest("touch", parameters, nil)
	}
	switch action {
	case motionActionDown:
		C.BridgeTouchDownFinger(C.double(x), C.double(y), C.int(fingerID))
	case motionActionMove:
		C.BridgeTouchMoveFinger(C.double(x), C.double(y), C.int(fingerID))
	case motionActionUp:
		C.BridgeTouchUpFinger(C.double(x), C.double(y), C.int(fingerID))
	default:
		LogE("AutoGoTouch", "touch: unsupported main-display action")
		return false
	}
	return true
}

// MotionTouchDown presses a finger on the selected display; 0 is the main display.
func MotionTouchDown(x, y, fingerID, displayId int) {
	motionTouch(motionActionDown, x, y, fingerID, displayId)
}

// MotionTouchMove moves a finger on the selected display.
func MotionTouchMove(x, y, fingerID, displayId int) {
	motionTouch(motionActionMove, x, y, fingerID, displayId)
}

// MotionTouchUp releases a finger on the selected display.
func MotionTouchUp(x, y, fingerID, displayId int) {
	motionTouch(motionActionUp, x, y, fingerID, displayId)
}

func motionDurationValid(duration int) bool {
	if duration < 0 || duration > 60_000 {
		LogE("AutoGoTouch", "swipe: duration must be between 0 and 60000 milliseconds")
		return false
	}
	return true
}

// MotionSwipe performs a linear swipe on the selected display.
func MotionSwipe(x1, y1, x2, y2, duration, fingerID, displayId int) {
	if !motionDurationValid(duration) || !motionTouch(motionActionDown, x1, y1, fingerID, displayId) {
		return
	}
	dx := float64(x2) - float64(x1)
	dy := float64(y2) - float64(y1)
	steps := duration / 10
	if steps < 1 {
		steps = 1
	}
	stepX := dx / float64(steps)
	stepY := dy / float64(steps)
	sleepNs := int64(duration) * 1_000_000 / int64(steps)
	startTime := time.Now()
	for i := 0; i < steps; i++ {
		elapsed := time.Since(startTime).Nanoseconds()
		toNext := int64(i+1)*sleepNs - elapsed
		if toNext > 0 {
			time.Sleep(time.Duration(toNext))
		}
		if !motionTouch(motionActionMove, x1+int(stepX*float64(i+1)), y1+int(stepY*float64(i+1)), fingerID, displayId) {
			motionTouch(motionActionCancel, 0, 0, fingerID, displayId)
			return
		}
	}
	if !motionTouch(motionActionUp, x2, y2, fingerID, displayId) {
		motionTouch(motionActionCancel, 0, 0, fingerID, displayId)
	}
}

// MotionSwipe2 performs a Bezier swipe on the selected display.
func MotionSwipe2(x1, y1, x2, y2, duration, fingerID, displayId int) {
	if !motionDurationValid(duration) || !motionTouch(motionActionDown, x1, y1, fingerID, displayId) {
		return
	}

	steps := duration / 10
	if steps < 1 {
		steps = 1
	}
	sleepNs := int64(duration) * 1_000_000 / int64(steps)

	dx := float64(x2) - float64(x1)
	dy := float64(y2) - float64(y1)
	length := math.Sqrt(dx*dx + dy*dy)
	maxOffset := math.Min(length, 200) * 0.4
	angle := math.Atan2(dy, dx) + math.Pi/2

	randVal := 0.0
	if n, err := rand.Int(rand.Reader, big.NewInt(1000)); err == nil {
		randVal = (float64(n.Int64())/1000.0 - 0.5) * maxOffset
	}
	controlX := (float64(x1)+float64(x2))/2 + randVal*math.Cos(angle)
	controlY := (float64(y1)+float64(y2))/2 + randVal*math.Sin(angle)

	startTime := time.Now()
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		bx := (1-t)*(1-t)*float64(x1) + 2*t*(1-t)*controlX + t*t*float64(x2)
		by := (1-t)*(1-t)*float64(y1) + 2*t*(1-t)*controlY + t*t*float64(y2)

		elapsed := time.Since(startTime).Nanoseconds()
		toNext := int64(i+1)*sleepNs - elapsed
		if toNext > 0 {
			time.Sleep(time.Duration(toNext))
		}
		if !motionTouch(motionActionMove, int(bx), int(by), fingerID, displayId) {
			motionTouch(motionActionCancel, 0, 0, fingerID, displayId)
			return
		}
	}
	if !motionTouch(motionActionUp, x2, y2, fingerID, displayId) {
		motionTouch(motionActionCancel, 0, 0, fingerID, displayId)
	}
}

// MotionKeyAction injects keys only on the main display.
// 3=HOME, 24=VOLUME_UP, 25=VOLUME_DOWN, 26=POWER
func MotionKeyAction(code, displayId int) {
	if displayId < 0 {
		LogE("AutoGoTouch", "key: display ID must be nonnegative")
		return
	}
	if displayId > 0 {
		LogE("AutoGoTouch", "key: targeted key injection is unsupported for virtual displays")
		return
	}
	switch code {
	case 3: // HOME
		C.BridgePressHome()
	case 19: // DPAD_UP
		C.BridgePressKey(0x07, 0x52)
	case 20: // DPAD_DOWN
		C.BridgePressKey(0x07, 0x51)
	case 21: // DPAD_LEFT
		C.BridgePressKey(0x07, 0x50)
	case 22: // DPAD_RIGHT
		C.BridgePressKey(0x07, 0x4F)
	case 24: // VOLUME_UP
		C.BridgePressKey(0x0C, 0xE9)
	case 25: // VOLUME_DOWN
		C.BridgePressKey(0x0C, 0xEA)
	case 26: // POWER
		C.BridgePressKey(0x0C, 0x30)
	case 61: // TAB
		C.BridgePressKey(0x07, 0x2B)
	case 62: // SPACE
		C.BridgePressKey(0x07, 0x2C)
	case 66, 84: // ENTER / SEARCH
		C.BridgePressKey(0x07, 0x28)
	case 67: // DEL (Backspace)
		C.BridgePressKey(0x07, 0x2A)
	case 111: // ESCAPE
		C.BridgePressKey(0x07, 0x29)
	case 112: // FORWARD_DEL
		C.BridgePressKey(0x07, 0x4C)
	case 187: // KEYCODE_APP_SWITCH
		C.BridgePressHome()
		time.Sleep(20 * time.Millisecond)
		C.BridgePressHome()
	}
}

// ImeGetClipText 获取剪贴板文本
func ImeGetClipText() string {
	cs := C.BridgeGetClipboard()
	if cs == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

// ImeSetClipText 设置剪贴板文本
func ImeSetClipText(text string) bool {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.BridgeSetClipboard(cs)
	return true
}

var imeInputMutex sync.Mutex

// ImeInputText 串行向指定屏幕输入，不将虚拟屏失败回落到全局输入。
func ImeInputText(text string, displayId int) {
	if displayId < 0 {
		LogE("AutoGoIme", "displayId must be non-negative")
		return
	}
	imeInputMutex.Lock()
	defer imeInputMutex.Unlock()
	if displayId > 0 {
		vdisplayRequest("input-text", map[string]any{"displayId": displayId, "text": text}, nil)
		return
	}
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.BridgeInputText(cs)
}

// ─── Console ───

func ConsoleCreate(id int) {
	C.BridgeConsoleCreate(C.int(id))
}

func ConsoleDestroy(id int) {
	C.BridgeConsoleDestroy(C.int(id))
}

func ConsoleShow(id int) {
	C.BridgeConsoleShow(C.int(id))
}

func ConsoleHide(id int) {
	C.BridgeConsoleHide(C.int(id))
}

func ConsoleIsVisible(id int) bool {
	return C.BridgeConsoleIsVisible(C.int(id)) != 0
}

func ConsoleLog(id int, text string, r, g, b float32) {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.BridgeConsoleLog(C.int(id), cs, C.float(r), C.float(g), C.float(b))
}

func ConsoleClear(id int) {
	C.BridgeConsoleClear(C.int(id))
}

func ConsoleSetPosition(id int, x, y float32) {
	C.BridgeConsoleSetPosition(C.int(id), C.float(x), C.float(y))
}

func ConsoleSetSize(id int, width, height float32) {
	C.BridgeConsoleSetSize(C.int(id), C.float(width), C.float(height))
}

func ConsoleSetFontSize(id int, size float32) {
	C.BridgeConsoleSetFontSize(C.int(id), C.float(size))
}

func ConsoleSetBgColor(id int, r, g, b, a float32) {
	C.BridgeConsoleSetBgColor(C.int(id), C.float(r), C.float(g), C.float(b), C.float(a))
}

// ─── Device ───

func DeviceModel() string {
	cs := C.BridgeDeviceModel()
	if cs == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

func SystemVersion() string {
	cs := C.BridgeSystemVersion()
	if cs == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

func SerialNumber() string {
	cs := C.BridgeSerialNumber()
	if cs == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

func BatteryLevel() int {
	return int(C.BridgeBatteryLevel())
}

func BatteryState() int {
	return int(C.BridgeBatteryState())
}

func IsScreenOn() bool {
	return C.BridgeIsScreenOn() != 0
}

func IsScreenLocked() bool {
	return C.BridgeIsScreenLocked() != 0
}

func ScreenBrightness() float32 {
	return float32(C.BridgeScreenBrightness())
}

func TotalMemory() uint64 {
	return uint64(C.BridgeTotalMemory())
}

func AvailableMemory() uint64 {
	return uint64(C.BridgeAvailableMemory())
}

func KeepScreenOn() {
	C.BridgeKeepScreenOn()
}

func WakeUp() {
	C.BridgeWakeUp()
}

func GetPidByName(name string) int {
	cs := C.CString(name)
	defer C.free(unsafe.Pointer(cs))
	return int(C.BridgeGetPidByName(cs))
}

func GetMemoryUsageKB(pid int) int {
	return int(C.BridgeGetMemoryUsageKB(C.int(pid)))
}

func GetCpuUsage(pid int) float64 {
	return float64(C.BridgeGetCpuUsage(C.int(pid)))
}

func Reboot() {
	C.BridgeReboot()
}

func VpnStatus() bool {
	return C.BridgeVpnStatus() != 0
}

func SetVPNEnabled(enabled bool) bool {
	flag := C.int(0)
	if enabled {
		flag = 1
	}
	return C.BridgeSetVPNEnabled(flag) != 0
}

func SetWiFiEnabled(enabled bool) bool {
	flag := C.int(0)
	if enabled {
		flag = 1
	}
	return C.BridgeSetWiFiEnabled(flag) != 0
}

func Alert(title, message, btn1, btn2 string) int {
	ct := C.CString(title)
	cm := C.CString(message)
	cb1 := C.CString(btn1)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cm))
	defer C.free(unsafe.Pointer(cb1))

	var cb2 *C.char
	if btn2 != "" {
		cb2 = C.CString(btn2)
		defer C.free(unsafe.Pointer(cb2))
	}
	return int(C.BridgeAlert(ct, cm, cb1, cb2))
}

// InputAlert 弹出带输入框的系统对话框，阻塞等待用户输入。
// 点击 btn1 返回输入内容，点击 btn2(取消) 返回 ("", false)。
func InputAlert(title, message, placeholder, defaultText, btn1, btn2 string) (string, bool) {
	ct := C.CString(title)
	cm := C.CString(message)
	cp := C.CString(placeholder)
	cd := C.CString(defaultText)
	cb1 := C.CString(btn1)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cm))
	defer C.free(unsafe.Pointer(cp))
	defer C.free(unsafe.Pointer(cd))
	defer C.free(unsafe.Pointer(cb1))

	var cb2 *C.char
	if btn2 != "" {
		cb2 = C.CString(btn2)
		defer C.free(unsafe.Pointer(cb2))
	}

	result := C.BridgeInputAlert(ct, cm, cp, cd, cb1, cb2)
	if result == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(result))
	return C.GoString(result), true
}

// ─── App Management ───

// AppKill 关闭应用
func AppKill(bundleID string) bool {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeKillApp(cs) != 0
}

// AppFrontmost 获取前台应用 bundleID
func AppFrontmost() string {
	cs := C.BridgeFrontmostApp()
	if cs == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

// AppOpenURL 用系统默认方式打开 URL
func AppOpenURL(url string) bool {
	cs := C.CString(url)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeOpenURL(cs) != 0
}

// AppGetListJSON 获取已安装应用列表的 JSON 字符串
func AppGetListJSON(includeSystem bool) string {
	flag := C.int(0)
	if includeSystem {
		flag = 1
	}
	cs := C.BridgeGetAppList(flag)
	if cs == nil {
		return "[]"
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

// AppGetName 获取应用显示名称
func AppSelfBundleID() string {
	result := C.BridgeSelfBundleID()
	if result == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(result))
	return C.GoString(result)
}

func AppGetName(bundleID string) string {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	result := C.BridgeGetAppName(cs)
	if result == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(result))
	return C.GoString(result)
}

// AppGetVersion 获取应用版本号
func AppGetVersion(bundleID string) string {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	result := C.BridgeGetAppVersion(cs)
	if result == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(result))
	return C.GoString(result)
}

// AppGetBundlePath 获取应用安装包(.app)路径
func AppGetBundlePath(bundleID string) string {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	result := C.BridgeGetAppBundlePath(cs)
	if result == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(result))
	return C.GoString(result)
}

// AppGetDataPath 获取应用数据目录路径
func AppGetDataPath(bundleID string) string {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	result := C.BridgeGetAppDataPath(cs)
	if result == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(result))
	return C.GoString(result)
}

// AppIsInstalled 判断应用是否已安装
func AppIsInstalled(bundleID string) bool {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeIsAppInstalled(cs) != 0
}

// AppGetIcon 获取应用图标（PNG 数据）
func AppGetIcon(bundleID string) []byte {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	var outLen C.int
	ptr := C.BridgeGetAppIcon(cs, &outLen)
	if ptr == nil || outLen <= 0 {
		return nil
	}
	defer C.free(ptr)
	return C.GoBytes(ptr, outLen)
}

// AppUninstall 卸载应用
func AppUninstall(bundleID string) bool {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeUninstallApp(cs) != 0
}

// AppInstall 安装 IPA
func AppInstall(ipaPath string) bool {
	cs := C.CString(ipaPath)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeInstallApp(cs) != 0
}

// AppClearData 清除应用数据
func AppClearData(bundleID string) bool {
	cs := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeClearAppData(cs) != 0
}

// ExecBinary 以 root 权限启动二进制文件，返回子进程 PID，失败返回 -1。
func ExecBinary(path string, args ...string) int {
	if strings.TrimSpace(path) == "" {
		return -1
	}

	encodedArgs, err := json.Marshal(args)
	if err != nil {
		return -1
	}

	cPath := C.CString(path)
	cArgs := C.CString(string(encodedArgs))
	defer C.free(unsafe.Pointer(cPath))
	defer C.free(unsafe.Pointer(cArgs))

	return int(C.BridgeSpawnRootBinary(cPath, cArgs))
}

// ─── HUD ───

func HudCreate(id int) {
	C.BridgeHudCreate(C.int(id))
}

func HudDestroy(id int) {
	C.BridgeHudDestroy(C.int(id))
}

func HudShow(id int) {
	C.BridgeHudShow(C.int(id))
}

func HudHide(id int) {
	C.BridgeHudHide(C.int(id))
}

func HudIsVisible(id int) bool {
	return C.BridgeHudIsVisible(C.int(id)) != 0
}

func HudSetPosition(id int, x1, y1, x2, y2 float32) {
	C.BridgeHudSetPosition(C.int(id), C.float(x1), C.float(y1), C.float(x2), C.float(y2))
}

func HudSetBgColor(id int, r, g, b, a float32) {
	C.BridgeHudSetBgColor(C.int(id), C.float(r), C.float(g), C.float(b), C.float(a))
}

func HudSetFontSize(id int, size float32) {
	C.BridgeHudSetFontSize(C.int(id), C.float(size))
}

func HudSetText(id int, packed string) {
	cs := C.CString(packed)
	defer C.free(unsafe.Pointer(cs))
	C.BridgeHudSetText(C.int(id), cs)
}

// ─── 工具函数 ───

func GoString(cStr *C.char) string {
	if cStr == nil {
		return ""
	}
	goStr := C.GoString(cStr)
	C.free(unsafe.Pointer(cStr))
	return goStr
}

func Random(min, max int) int {
	if min > max {
		min, max = max, min
	}
	delta := max - min + 1
	if delta <= 0 {
		return min
	}
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(delta)))
	if err != nil {
		panic(err)
	}
	return min + int(nBig.Int64())
}

func I2s(i int) string {
	return strconv.Itoa(i)
}

func S2i(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}

func NotifyPost(msg string) {
	C.notify_post(C.CString(msg))
}

// ─── H264 Video Streaming ───

var h264StreamCallback func([]byte)

// H264StreamSetCallback 注册 H264 编码数据回调
func H264StreamSetCallback(callback func([]byte)) {
	h264StreamCallback = callback
	C.BridgeH264SetCallback()
}

//export goH264DataCallback
func goH264DataCallback(data unsafe.Pointer, length C.int) {
	if h264StreamCallback == nil || length <= 0 || data == nil {
		return
	}
	goData := C.GoBytes(data, length)
	h264StreamCallback(goData)
}

// SetEncoderParams 设置编码器参数（分辨率/码率/帧率）
func SetEncoderParams(resolution, bitrate, fps int) {
	C.BridgeH264SetEncoderParams(C.int(resolution), C.int(bitrate), C.int(fps))
}

// StartEncoding 启动 H264 编码（阻塞式，在 goroutine 中调用）
func StartEncoding() {
	C.BridgeH264StartEncoding()
}

// StopEncoding 停止 H264 编码
func StopEncoding() {
	C.BridgeH264StopEncoding()
}

// ─── Raw Frame Capture ───

// Lifecycle changes and sink preparation share this lock. Pixel copies and
// backpressure use a separate delivery gate that queries and teardown never take.
var rawFrameMu sync.Mutex
var rawFrameDelivery = make(chan struct{}, 1)
var rawFrameCallback func(data []byte, width, height, displayId int)
var rawFramePrepare func(data []byte, width, height, stride, displayId int) func()

type rawFrameDisplay struct {
	sequence  uint64
	published uint64
	ready     chan struct{}
	retired   chan struct{}
}

func newRawFrameDisplay(sequence uint64) *rawFrameDisplay {
	return &rawFrameDisplay{sequence: sequence, retired: make(chan struct{}), ready: make(chan struct{})}
}

var rawFrameMain = newRawFrameDisplay(0)
var rawFrameDisplays = make(map[int]*rawFrameDisplay)
var rawFrameSizes = make(map[int][2]int)
var rawFrameConnectionEpoch atomic.Uint64

func rawFrameClearDisplayLocked(displayId int) {
	if rawFramePrepare != nil {
		rawFramePrepare(nil, 0, 0, 0, displayId)
	} else if rawFrameCallback != nil {
		rawFrameCallback(nil, 0, 0, displayId)
	}
}

func rawFrameClearVirtualLocked() {
	for id, generation := range rawFrameDisplays {
		close(generation.retired)
		delete(rawFrameDisplays, id)
		delete(rawFrameSizes, id)
		rawFrameClearDisplayLocked(id)
	}
}

func rawFrameObserveConnection(epoch uint64) {
	if epoch == 0 || epoch <= rawFrameConnectionEpoch.Load() {
		return
	}
	rawFrameMu.Lock()
	defer rawFrameMu.Unlock()
	if epoch > rawFrameConnectionEpoch.Load() {
		rawFrameClearVirtualLocked()
		// Publish only after all caches and ownership have been invalidated.
		rawFrameConnectionEpoch.Store(epoch)
	}
}

func RawFrameSetCallback(cb func(data []byte, width, height, displayId int)) {
	rawFrameMu.Lock()
	rawFrameCallback = cb
	rawFramePrepare = nil
	rawFrameMu.Unlock()
	C.BridgeVdisplaySetReceiver()
}

// RawFrameSetSink is the internal two-phase handoff used by images. Prepare runs
// under the lifecycle lock and must not block. A nil frame must invalidate its
// generation synchronously and return nil. For pixels, the returned work runs
// outside that lock and must validate its captured generation before publishing.
// Work completes before the borrowed native pixels are released. User callbacks
// must run on another goroutine; work may wait for bounded queue capacity.
func RawFrameSetSink(prepare func(data []byte, width, height, stride, displayId int) func()) {
	rawFrameMu.Lock()
	rawFrameCallback = nil
	rawFramePrepare = prepare
	rawFrameMu.Unlock()
	C.BridgeVdisplaySetReceiver()
}

func rawFrameRegisterDisplay(displayId, width, height int) {
	rawFrameMu.Lock()
	defer rawFrameMu.Unlock()
	if previous := rawFrameDisplays[displayId]; previous != nil {
		close(previous.retired)
	}
	rawFrameDisplays[displayId] = newRawFrameDisplay(0)
	rawFrameSizes[displayId] = [2]int{width, height}
	rawFrameClearDisplayLocked(displayId)
}

func rawFrameForgetDisplay(displayId int) {
	rawFrameMu.Lock()
	defer rawFrameMu.Unlock()
	if previous := rawFrameDisplays[displayId]; previous != nil {
		close(previous.retired)
	}
	delete(rawFrameDisplays, displayId)
	delete(rawFrameSizes, displayId)
	rawFrameClearDisplayLocked(displayId)
}

func deliverRawFrame(data unsafe.Pointer, width, height, stride, displayId int, sequence uint64, kind int) {
	var generation *rawFrameDisplay
	if displayId >= 0 && kind == 0 {
		rawFrameMu.Lock()
		generation = rawFrameMain
		if displayId > 0 {
			generation = rawFrameDisplays[displayId]
		}
		rawFrameMu.Unlock()
		if generation == nil {
			return
		}
		// Only pixel deliveries take this gate. Invalidation can cancel both a
		// producer waiting for queue space and frames waiting to enter the gate.
		select {
		case rawFrameDelivery <- struct{}{}:
			defer func() { <-rawFrameDelivery }()
		case <-generation.retired:
			return
		}
	}
	var work func()
	rawFrameMu.Lock()
	defer func() {
		rawFrameMu.Unlock()
		if work != nil {
			work()
			if displayId > 0 {
				rawFrameMu.Lock()
				if rawFrameDisplays[displayId] == generation && generation != nil {
					generation.published = sequence
					close(generation.ready)
					generation.ready = make(chan struct{})
				}
				rawFrameMu.Unlock()
			}
		}
	}()
	if displayId == -1 {
		// A delayed disconnect must not clear a newer connection's displays.
		epoch := rawFrameConnectionEpoch.Load()
		if sequence != 0 && sequence < epoch {
			return
		}
		rawFrameClearVirtualLocked()
		if sequence > epoch {
			rawFrameConnectionEpoch.Store(sequence)
		}
		return
	}
	if displayId < 0 {
		return
	}
	if displayId > 0 {
		current := rawFrameDisplays[displayId]
		if current == nil || sequence <= current.sequence || (kind == 0 && generation != current) {
			return
		}
		current.sequence = sequence
	} else if kind == 0 && generation != rawFrameMain {
		return
	}
	if kind != 0 {
		// A scene can relaunch under the same ID; replace its generation while
		// retaining sequence ordering. Disconnect and Destroy retire ownership.
		if displayId > 0 {
			close(rawFrameDisplays[displayId].retired)
			rawFrameDisplays[displayId] = newRawFrameDisplay(sequence)
		} else if rawFrameMain != nil {
			close(rawFrameMain.retired)
			rawFrameMain = newRawFrameDisplay(0)
		}
		rawFrameClearDisplayLocked(displayId)
		return
	}
	if (rawFrameCallback == nil && rawFramePrepare == nil) || data == nil || width <= 0 || height <= 0 ||
		width > 8192 || height > 8192 || int64(width)*int64(height) > 33554432 || stride < width*4 || stride > 8192*4 {
		return
	}
	src := unsafe.Slice((*byte)(data), stride*height)
	if rawFramePrepare != nil {
		work = rawFramePrepare(src, width, height, stride, displayId)
		return
	}
	if stride != width*4 {
		packed := make([]byte, width*height*4)
		for row := 0; row < height; row++ {
			copy(packed[row*width*4:(row+1)*width*4], src[row*stride:row*stride+width*4])
		}
		src = packed
	}
	rawFrameCallback(src, width, height, displayId)
}

//export goVdisplayFrameCallback
func goVdisplayFrameCallback(data unsafe.Pointer, width, height, stride, displayId C.int, sequence C.ulonglong, kind C.int) {
	deliverRawFrame(data, int(width), int(height), int(stride), int(displayId), uint64(sequence), int(kind))
}

// RawFrameStart is a legacy compatibility no-op; no native push capture exists.
func RawFrameStart() {}

// MainScreenState contains metadata only. Dirty is valid for the LCD, never a hidden scene.
// Cache keys must exclude render counters and use the state sampled BEFORE rendering.
type MainScreenState struct {
	Geometry                                                 [4]int
	Dirty, Epoch, Renders, BackgroundRenders, VirtualRenders uint64
	BackgroundActive, HasDirty, Ready                        bool
}

func MainCaptureState() MainScreenState {
	var geometry [4]C.int
	var counters [7]C.uint64_t
	ready := C.BridgeMainCaptureState(&geometry[0], &counters[0])
	return MainScreenState{
		Geometry: [4]int{int(geometry[0]), int(geometry[1]), int(geometry[2]), int(geometry[3])},
		Dirty:    uint64(counters[0]), Epoch: uint64(counters[1]), Renders: uint64(counters[2]),
		BackgroundRenders: uint64(counters[3]), BackgroundActive: counters[4] != 0,
		HasDirty: counters[5] != 0, Ready: ready != 0, VirtualRenders: uint64(counters[6]),
	}
}

// RawFrameGeneration is retired synchronously on teardown or scene invalidation.
// It does not initiate capture or reconnect a missing display.
func RawFrameGeneration(displayID int) <-chan struct{} {
	rawFrameMu.Lock()
	defer rawFrameMu.Unlock()
	g := rawFrameDisplays[displayID]
	if displayID == 0 {
		g = rawFrameMain
	}
	if g == nil {
		return nil
	}
	return g.retired
}

// MainCaptureInfo identifies the geometry of the pixels returned by CaptureMainScreen.
type MainCaptureInfo struct {
	Width, Height, Stride, Rotation int
}

// CaptureMainScreen writes native pixels directly into independently owned Go memory.
// Geometry changes are reported as errors; caching is handled by images.
func CaptureMainScreen() (*image.NRGBA, MainCaptureInfo, error) {
	var info MainCaptureInfo
	var expected [4]C.int
	ready := C.BridgeMainCaptureGeometry(&expected[0])
	w, h, stride := int(expected[0]), int(expected[1]), int(expected[2])
	if ready == 0 || w <= 0 || h <= 0 || w > math.MaxInt/4 || stride != w*4 || h > math.MaxInt/stride {
		return nil, info, fmt.Errorf("capture geometry unavailable or invalid: %dx%d stride=%d", w, h, stride)
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	var native C.BridgeMainCaptureMetrics
	status := C.BridgeMainCaptureInto((*C.uint8_t)(unsafe.Pointer(&img.Pix[0])),
		C.size_t(len(img.Pix)), &expected[0], &native)
	runtime.KeepAlive(img)
	info = MainCaptureInfo{Width: int(native.geometry[0]), Height: int(native.geometry[1]),
		Stride: int(native.geometry[2]), Rotation: int(native.geometry[3]) * 90}
	if status != 0 {
		return nil, info, fmt.Errorf("capture rejected: status=%d expected=%v actual=%v", status, expected, native.geometry)
	}
	return img, info, nil
}

func RawFrameStop() {
	// Cancel main-screen queue waits before native stop waits for capture work.
	rawFrameMu.Lock()
	if rawFrameMain != nil {
		close(rawFrameMain.retired)
	}
	rawFrameMain = nil
	rawFrameClearDisplayLocked(0)
	rawFrameMu.Unlock()
	C.BridgeRawFrameStop()
}
