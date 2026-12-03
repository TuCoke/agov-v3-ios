//go:build ios

package core

/*
#include "core.h"
#include <stdlib.h>
#include <notify.h>
#cgo LDFLAGS: -framework ImageIO -framework NetworkExtension -framework CoreGraphics -framework QuartzCore -framework CoreMedia -framework CoreVideo -framework VideoToolbox -framework UIKit -framework Foundation
*/
import "C"
import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"image"
	"math"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"gomaton.dev/sdk/internal/framebuffer"
	"gomaton.dev/sdk/internal/framebus"
	"gomaton.dev/sdk/internal/vdisplayhost"
)

var screenshotMu sync.Mutex

// ScreenshotRaw returns an owned BGRA snapshot including native row padding.
// Its stride is len(data)/height when a frame is available.
func ScreenshotRaw() (data []byte, width, height int) {
	return screenshotRaw(nil)
}

func screenshotRaw(rotation *C.int) ([]byte, int, int) {
	screenshotMu.Lock()
	defer screenshotMu.Unlock()
	var outW, outH, outBPR C.int
	ptr := C.BridgeScreenshotRaw(&outW, &outH, &outBPR, rotation)
	defer C.free(ptr)
	w, h, stride := int(outW), int(outH), int(outBPR)
	if ptr == nil || framebuffer.SourceSize(w, h, stride) == 0 || h > math.MaxInt/stride {
		return nil, 0, 0
	}
	return bytes.Clone(unsafe.Slice((*byte)(ptr), stride*h)), w, h
}

// MainCaptureInfo describes the pixels and rotation of a single capture.
type MainCaptureInfo struct{ Width, Height, Stride, Rotation int }

func CaptureMainScreen() (*image.NRGBA, MainCaptureInfo, error) {
	var rotation C.int
	data, w, h := screenshotRaw(&rotation)
	if h == 0 {
		return nil, MainCaptureInfo{}, errors.New("iOS main display returned no pixels")
	}
	stride := len(data) / h
	framebuffer.BGRAToNRGBA(data, w, h, stride)
	mainRenders.Add(1)
	return &image.NRGBA{Pix: data, Stride: stride, Rect: image.Rect(0, 0, w, h)}, MainCaptureInfo{w, h, stride, int(rotation)}, nil
}

// Toast 显示系统级 Toast
func Toast(message string, x, y, duration int) {
	cs := C.CString(message)
	defer C.free(unsafe.Pointer(cs))
	C.BridgeShowToast(cs, C.float(x), C.float(y), C.int(duration))
}

// AppLaunch 启动应用
func AppLaunch(packageName string, displayId ...int) bool {
	if id := vdisplayhost.Target(displayId); id != 0 {
		return id > 0 && vdisplayhost.AppLaunch(packageName, id)
	}

	cs := C.CString(packageName)
	defer C.free(unsafe.Pointer(cs))
	return C.BridgeOpenApp(cs) != 0
}

// DeviceGetDisplayInfo 获取屏幕信息
func DeviceGetDisplayInfo(displayId ...int) (width, height int, scale float64, rotation int) {
	if id := vdisplayhost.Target(displayId); id != 0 {
		return vdisplayhost.Geometry(id)
	}
	var w, h C.double
	C.BridgeNativeSize(&w, &h)
	rotQ := int(C.BridgeScreenOrientation()) // 0=portrait, 1=landscapeLeft, 2=upsideDown, 3=landscapeRight
	return int(w), int(h), float64(C.BridgeScreenScale()), rotQ * 90
}

// MotionTouchDown 手指按下
func MotionTouchDown(x, y, fingerID int, displayId ...int) {
	if id := vdisplayhost.Target(displayId); id != 0 {
		vdisplayhost.Touch(id, 0, fingerID, x, y)
		return
	}

	C.BridgeTouchDownFinger(C.double(x), C.double(y), C.int(fingerID))
}

// MotionTouchMove 手指移动
func MotionTouchMove(x, y, fingerID int, displayId ...int) {
	if id := vdisplayhost.Target(displayId); id != 0 {
		vdisplayhost.Touch(id, 2, fingerID, x, y)
		return
	}

	C.BridgeTouchMoveFinger(C.double(x), C.double(y), C.int(fingerID))
}

// MotionTouchUp 手指弹起
func MotionTouchUp(x, y, fingerID int, displayId ...int) {
	if id := vdisplayhost.Target(displayId); id != 0 {
		vdisplayhost.Touch(id, 1, fingerID, x, y)
		return
	}

	C.BridgeTouchUpFinger(C.double(x), C.double(y), C.int(fingerID))
}

// MotionSwipe 线性滑动
func MotionSwipe(x1, y1, x2, y2, duration, fingerID int, displayId ...int) {
	MotionTouchDown(x1, y1, fingerID, displayId...)
	dx := float64(x2 - x1)
	dy := float64(y2 - y1)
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
		MotionTouchMove(x1+int(stepX*float64(i+1)), y1+int(stepY*float64(i+1)), fingerID, displayId...)
	}
	MotionTouchUp(x2, y2, fingerID, displayId...)
}

// MotionSwipe2 贝塞尔曲线滑动（更拟人）
func MotionSwipe2(x1, y1, x2, y2, duration, fingerID int, displayId ...int) {
	MotionTouchDown(x1, y1, fingerID, displayId...)

	steps := duration / 10
	if steps < 1 {
		steps = 1
	}
	sleepNs := int64(duration) * 1_000_000 / int64(steps)

	dx := float64(x2 - x1)
	dy := float64(y2 - y1)
	length := math.Sqrt(dx*dx + dy*dy)
	maxOffset := math.Min(length, 200) * 0.4
	angle := math.Atan2(dy, dx) + math.Pi/2

	randVal := 0.0
	if n, err := rand.Int(rand.Reader, big.NewInt(1000)); err == nil {
		randVal = (float64(n.Int64())/1000.0 - 0.5) * maxOffset
	}
	controlX := float64(x1+x2)/2 + randVal*math.Cos(angle)
	controlY := float64(y1+y2)/2 + randVal*math.Sin(angle)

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
		MotionTouchMove(int(bx), int(by), fingerID, displayId...)
	}
	MotionTouchUp(x2, y2, fingerID, displayId...)
}

// MotionKeyAction 按键操作
// 3=HOME, 24=VOLUME_UP, 25=VOLUME_DOWN, 26=POWER
func MotionKeyAction(code int, displayId ...int) {
	if id := vdisplayhost.Target(displayId); id != 0 {
		vdisplayhost.LogE("motion", "targeted key unavailable")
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

// ImeInputText serializes input to the requested display.
func ImeInputText(text string, displayId ...int) {
	id := vdisplayhost.Target(displayId)
	if id < 0 {
		vdisplayhost.LogE("AutoGoIme", "expected at most one nonnegative display ID")
		return
	}
	imeInputMutex.Lock()
	defer imeInputMutex.Unlock()
	if id != 0 {
		vdisplayhost.InputText(id, text)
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
	name := C.CString(msg)
	defer C.free(unsafe.Pointer(name))
	C.notify_post(name)
}

// ─── H264 Video Streaming ───

var h264Mu sync.RWMutex
var h264StreamCallback func([]byte)

// H264StreamSetCallback 注册 H264 编码数据回调
func H264StreamSetCallback(callback func([]byte)) {
	h264Mu.Lock()
	h264StreamCallback = callback
	h264Mu.Unlock()
	C.BridgeH264SetCallback()
}

func deliverIOSPacket(data unsafe.Pointer, length C.int) {
	h264Mu.RLock()
	cb := h264StreamCallback
	h264Mu.RUnlock()
	if cb != nil && data != nil && length > 0 {
		cb(C.GoBytes(data, length))
	}
}

//export goH264DataCallback
func goH264DataCallback(data unsafe.Pointer, length C.int) { deliverIOSPacket(data, length) }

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

var mainEpoch, mainRenders, backgroundRenders, virtualRenders atomic.Uint64
var backgroundActive atomic.Bool

type MainScreenState struct {
	Geometry                                                 [4]int
	Dirty, Epoch, Renders, BackgroundRenders, VirtualRenders uint64
	BackgroundActive, HasDirty, Ready                        bool
}

func MainCaptureState() MainScreenState {
	w, h, _, rot := DeviceGetDisplayInfo()
	return MainScreenState{Geometry: [4]int{w, h, w * 4, rot}, Epoch: mainEpoch.Load(), Renders: mainRenders.Load(), BackgroundRenders: backgroundRenders.Load(), VirtualRenders: virtualRenders.Load(), Ready: w > 0 && h > 0, BackgroundActive: backgroundActive.Load()}
}
func RawFrameGeneration(id int) <-chan struct{} { return framebus.Generation(id) }
func RawFrameSetSink(prepare func([]byte, int, int, int, int) func()) {
	framebus.SetSink(prepare)
	C.BridgeRawFrameSetCallback()
}
func RawFrameSetCallback(cb func([]byte, int, int, int)) {
	framebus.SetCallback(cb)
	C.BridgeRawFrameSetCallback()
}

type VirtualCaptureInfo struct {
	Status    int
	HasSource bool
}

func CaptureVirtualScreen(displayID int) (*image.NRGBA, VirtualCaptureInfo, error) {
	before := framebus.Generation(displayID)
	if displayID <= 0 || before == nil {
		return nil, VirtualCaptureInfo{Status: -2}, errors.New("invalid virtual display")
	}
	img, err := vdisplayhost.Capture(displayID)
	if before != framebus.Generation(displayID) {
		return nil, VirtualCaptureInfo{Status: -5, HasSource: true}, errors.New("virtual display changed during capture")
	}
	if err != nil {
		return nil, VirtualCaptureInfo{Status: -1, HasSource: true}, err
	}
	virtualRenders.Add(1)
	return img, VirtualCaptureInfo{HasSource: true}, nil
}
func VdisplayCaptureNow(id int) bool { _, _, err := CaptureVirtualScreen(id); return err == nil }

//export goRawFrameCallback
func goRawFrameCallback(data unsafe.Pointer, width, height, stride C.int) {
	w, h, s := int(width), int(height), int(stride)
	n := framebuffer.SourceSize(w, h, s)
	if data == nil || n == 0 {
		return
	}
	backgroundRenders.Add(1)
	if work := framebus.Prepare(unsafe.Slice((*byte)(data), n), w, h, s, 0, 0); work != nil {
		work()
	}
}
func RawFrameStart() {
	backgroundActive.Store(true)
	C.BridgeRawFrameStart()
}

func RawFrameStop() {
	C.BridgeRawFrameStop()
	backgroundActive.Store(false)
	mainEpoch.Add(1)
	framebus.Register(0)
}
