//go:build android

package core

/*
#cgo android LDFLAGS: -lm
#include "core_android.h"
#define AUTOGO_TOUCH_DISPLAY_QUERY CallJavaTouchDisplayInfo
#define AUTOGO_TOUCH_DISPLAY_BIND CallJavaTouchDisplayBinding
#define AUTOGO_TOUCH_DEVICE_DISPLAY CallJavaTouchDeviceDisplay
#include "touch.h"
*/
import "C"
import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/Dasongzi1366/AutoGo/apkctl"
	"github.com/Dasongzi1366/AutoGo/core/runtimeenv"
)

var appPid string

var h264StreamCallback func(displayId int, data []byte)
var audioStreamCallback func(data []byte, pts int64, isConfig bool)
var SdkInt int

func init() {
	if int(C.InitJni()) == 0 {
		panic("Jni初始化失败")
	}

	SdkInt = S2i(shellUnpaused("getprop ro.build.version.sdk"))

	cPath := C.CString("PATH")
	defer C.free(unsafe.Pointer(cPath))
	os.Setenv("PATH", C.GoString(C.getenv(cPath)))

	cAppPid := C.CString("APPPID")
	defer C.free(unsafe.Pointer(cAppPid))
	appPid = C.GoString(C.getenv(cAppPid))

	cRunPath := C.CString("APPRUNPATH")
	defer C.free(unsafe.Pointer(cRunPath))
	if err := runtimeenv.Prepare(C.GoString(C.getenv(cRunPath))); err != nil {
		panic(err)
	}

	// 解析从C程序传入的额外参数
	cAppArgs := C.CString("APPARGS")
	defer C.free(unsafe.Pointer(cAppArgs))
	appArgsStr := C.GoString(C.getenv(cAppArgs))

	if appArgsStr != "" {
		// 使用ASCII 31字符(Unit Separator)分割参数
		extraArgs := strings.Split(appArgsStr, string(rune(31)))
		if len(extraArgs) > 0 {
			os.Args = append(os.Args, extraArgs...)
		}
	}

	if appPid != "" {
		os.Setenv("APPPID", appPid)
		apkctl.SetPID(I2s(os.Getpid()))
		pkg := filepath.Base(filepath.Dir(os.Args[0]))
		//监听APP退出
		go func() {
			for {
				if strings.Contains(shellUnpaused("kill -0 "+appPid), "No such process") {
					shellUnpaused("am force-stop " + pkg)
					time.Sleep(time.Duration(200) * time.Millisecond)
					shellUnpaused("appops set " + pkg + " SYSTEM_ALERT_WINDOW allow")
					time.Sleep(time.Duration(300) * time.Millisecond)
					shellUnpaused("am start-foreground-service -n " + pkg + "/com.auto.go.overlay.FloatingBallService --ez script_running true --es script_pid " + I2s(os.Getpid()))
					time.Sleep(2 * time.Second)
					appPid = I2s(getPid(pkg))
					if appPid == "-1" {
						os.Exit(0)
					}
					os.Setenv("APPPID", appPid)
				}
				time.Sleep(2 * time.Second)
			}
		}()
	}
}

func SetEncoderParams(size, bit, fps int) {
	C.CallJavaSetEncoderParams(C.int(size), C.int(bit), C.int(fps))
}

func StartEncoding(displayId int) {
	C.CallJavaStartEncoding(C.int(displayId))
}

func StopEncoding(displayId int) {
	C.CallJavaStopEncoding(C.int(displayId))
}

func WriteH264Stream(displayId int, data unsafe.Pointer, length int) {
	if h264StreamCallback != nil {
		goData := (*[1 << 30]byte)(data)[:length:length]
		h264StreamCallback(displayId, goData)
	}
}

func H264StreamSetCallback(callback func(displayId int, data []byte)) {
	h264StreamCallback = callback
}

// ========== 音频流相关函数 ==========

func WriteAudioStream(data unsafe.Pointer, length int, pts int64, isConfig bool) {
	if audioStreamCallback != nil {
		goData := (*[1 << 30]byte)(data)[:length:length]
		audioStreamCallback(goData, pts, isConfig)
	}
}

func AudioStreamSetCallback(callback func(data []byte, pts int64, isConfig bool)) {
	audioStreamCallback = callback
}

func StartAudioEncoding() {
	if SdkInt > 29 {
		C.CallJavaStartAudioEncoding()
	}
}

func StopAudioEncoding() {
	if SdkInt > 29 {
		C.CallJavaStopAudioEncoding()
	}
}

func ImagesInit() {
	C.CallJavaImagesInit()
	_ = os.Setenv("IMAGESINIT", "1")
}

func Toast(message string, x, y, duration int) {
	if appPid != "" {
		apkctl.Toast(message, x, y, duration)
	} else {
		cMessage := C.CString(message)
		defer C.free(unsafe.Pointer(cMessage))
		C.CallJavaToast(cMessage, C.int(x), C.int(y), C.int(duration))
	}
}

// Alert uses the shared Java window host in shell mode on every supported Android version.
func Alert(title, content, btn1Text, btn2Text string) int {
	if appPid != "" {
		return apkctl.Alert(title, content, btn1Text, btn2Text)
	}
	return waitForNativeAlert(func() {
		cTitle := C.CString(title)
		defer C.free(unsafe.Pointer(cTitle))
		cContent := C.CString(content)
		defer C.free(unsafe.Pointer(cContent))
		cBtn1Text := C.CString(btn1Text)
		defer C.free(unsafe.Pointer(cBtn1Text))
		cBtn2Text := C.CString(btn2Text)
		defer C.free(unsafe.Pointer(cBtn2Text))
		C.CallJavaAlert(cTitle, cContent, cBtn1Text, cBtn2Text)
	})
}

func RhingInit(dexPath string) {
	cDexPath := C.CString(dexPath)
	defer C.free(unsafe.Pointer(cDexPath))
	C.CallJavaRhinoInit(cDexPath)
}

func RhingEval(contextId, script string) string {
	if script == "" {
		return ""
	}
	if contextId == "" {
		contextId = "__TEMP__"
	}
	cContextId := C.CString(contextId)
	defer C.free(unsafe.Pointer(cContextId))
	cScript := C.CString(script)
	defer C.free(unsafe.Pointer(cScript))
	return GoString(C.CallJavaRhinoEval(cContextId, cScript))
}

func AppLaunch(packageName string, displayId int) bool {
	cPackageName := C.CString(packageName)
	defer C.free(unsafe.Pointer(cPackageName))
	return int(C.CallJavaAppLaunch(cPackageName, C.int(displayId))) == 1
}

func AppGetIcon(packageName string) []byte {
	cPackageName := C.CString(packageName)
	defer C.free(unsafe.Pointer(cPackageName))

	var cLength C.size_t
	cData := C.CallJavaAppGetIcon(cPackageName, &cLength)
	if cData == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(cData))

	length := int(cLength)
	if length == 0 {
		return nil
	}

	result := make([]byte, length)
	copy(result, (*[1 << 30]byte)(unsafe.Pointer(cData))[:length:length])

	return result
}

func DeviceGetDisplayInfo(displayId int) (width, height, dpi, rotation int) {
	cArray := C.CallJavaGetDisplayInfo(C.int(displayId))
	if cArray != nil {
		length := 4
		result := make([]int, length)

		for i := 0; i < length; i++ {
			result[i] = int(*(*C.int)(unsafe.Pointer(uintptr(unsafe.Pointer(cArray)) + uintptr(i)*unsafe.Sizeof(*cArray))))
		}

		C.free(unsafe.Pointer(cArray))
		width, height, dpi, rotation = result[0], result[1], result[2], result[3]
	}
	return
}

func DeviceSetDisplayPower(on bool) {
	if on {
		C.CallJavaDeviceSetDisplayPower(1)
	} else {
		C.CallJavaDeviceSetDisplayPower(0)
	}
}

// A gesture's backend is selected before DOWN and pinned through UP. Never replay
// a partially submitted native gesture via Java. Display/finger IDs remain public API.
type motionRoute struct {
	native   bool
	rotation int
	swipe    bool
}
type motionContact struct{ display, finger int }
type motionDisplayState struct {
	sync.Mutex
	routes map[motionContact]motionRoute
}

var motionDisplayStates sync.Map

func motionState(id int) *motionDisplayState {
	s, _ := motionDisplayStates.LoadOrStore(id, &motionDisplayState{routes: make(map[motionContact]motionRoute)})
	return s.(*motionDisplayState)
}

// All contacts in one display gesture use the same input device/backend.
// The caller holds state.Mutex; selecting again mid-gesture could split a pinch.
func (state *motionDisplayState) routeForDown(displayId int) motionRoute {
	for _, route := range state.routes {
		route.swipe = false
		return route
	}
	return prepareMotion(displayId)
}

var mainMotionOnce sync.Once
var mainMotionNative bool

func prepareMotion(displayId int) motionRoute {
	// Only ARM64 on Android 10+ may use uinput; other devices use Java.
	if displayId < 0 || runtime.GOARCH != "arm64" || SdkInt < 29 {
		return motionRoute{}
	}
	if displayId == 0 {
		mainMotionOnce.Do(func() {
			// Keep the remaining main-screen capability policy, including shell support.
			if (fileexists("/dev/uinput") || fileexists("/dev/misc/uinput")) && shellUnpaused("getprop ro.groupcontrol.version") == "" {
				status := int(C.touch_initialize(0))
				mainMotionNative = status == 0
				if !mainMotionNative {
					LogE("AutoGoTouch", "uinput init failed; errno="+I2s(-status)+"; using Java for main screen")
				}
			}
		})
		if mainMotionNative {
			_, _, _, r := DeviceGetDisplayInfo(0)
			return motionRoute{native: true, rotation: r}
		}
		return motionRoute{}
	}
	// Never register an input device after an app has started on this display.
	return motionRoute{native: C.touch_virtual_ready(C.int(displayId)) != 0}
}

// ReleaseInputDevices is used by the SDK exit path before os.Exit bypasses Java hooks.
func ReleaseInputDevices() { C.touch_cleanup() }

func nativeMotionResult(op string, displayId int, rc C.int) {
	if rc != 0 {
		LogE("AutoGoTouch", op+" failed; display="+I2s(displayId)+"; gesture not replayed")
	}
}
func javaMotionAllowed(displayId int) bool { return displayId == 0 || displayId > 0 && SdkInt >= 29 }
func MotionTouchDown(x, y, fingerID, displayId int) {
	if displayId < 0 || fingerID < 0 || fingerID >= 10 {
		return
	}
	state := motionState(displayId)
	state.Lock()
	defer state.Unlock()
	key := motionContact{displayId, fingerID}
	if _, exists := state.routes[key]; exists {
		return
	}
	route := state.routeForDown(displayId)
	state.routes[key] = route
	if route.native {
		nativeMotionResult("down", displayId, C.touch_down_on(C.int(x), C.int(y), C.int(fingerID), C.int(route.rotation), C.int(displayId)))
	} else if javaMotionAllowed(displayId) {
		C.CallJavaMotionTouchDown(C.int(x), C.int(y), C.int(fingerID), C.int(displayId))
	}
}
func MotionTouchMove(x, y, fingerID, displayId int) {
	if displayId < 0 || fingerID < 0 || fingerID >= 10 {
		return
	}
	state := motionState(displayId)
	state.Lock()
	defer state.Unlock()
	route, ok := state.routes[motionContact{displayId, fingerID}]
	if !ok || route.swipe {
		return
	}
	if route.native {
		nativeMotionResult("move", displayId, C.touch_move_on(C.int(x), C.int(y), C.int(fingerID), C.int(route.rotation), C.int(displayId)))
	} else if javaMotionAllowed(displayId) {
		C.CallJavaMotionTouchMove(C.int(x), C.int(y), C.int(fingerID), C.int(displayId))
	}
}
func MotionTouchUp(x, y, fingerID, displayId int) {
	if displayId < 0 || fingerID < 0 || fingerID >= 10 {
		return
	}
	state := motionState(displayId)
	state.Lock()
	defer state.Unlock()
	key := motionContact{displayId, fingerID}
	route, ok := state.routes[key]
	if !ok || route.swipe {
		return
	}
	delete(state.routes, key)
	if route.native {
		nativeMotionResult("up", displayId, C.touch_up_on(C.int(fingerID), C.int(displayId)))
	} else if javaMotionAllowed(displayId) {
		C.CallJavaMotionTouchUp(C.int(x), C.int(y), C.int(fingerID), C.int(displayId))
	}
}
func motionSwipe(x1, y1, x2, y2, duration, fingerID, displayId int, bezier bool) {
	if displayId < 0 || fingerID < 0 || fingerID >= 10 {
		return
	}
	state := motionState(displayId)
	state.Lock()
	key := motionContact{displayId, fingerID}
	if _, exists := state.routes[key]; exists {
		state.Unlock()
		return
	}
	route := state.routeForDown(displayId)
	route.swipe = true
	state.routes[key] = route
	state.Unlock()
	defer func() { state.Lock(); delete(state.routes, key); state.Unlock() }()
	if route.native {
		if bezier {
			nativeMotionResult("swipe2", displayId, C.touch_swipe_bezier_on(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(route.rotation), C.int(displayId)))
		} else {
			nativeMotionResult("swipe", displayId, C.touch_swipe_on(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(route.rotation), C.int(displayId)))
		}
	} else if javaMotionAllowed(displayId) {
		if bezier {
			C.CallJavaMotionSwipe2(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(displayId))
		} else {
			C.CallJavaMotionSwipe(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(displayId))
		}
	}
}
func MotionSwipe(x1, y1, x2, y2, duration, fingerID, displayId int) {
	motionSwipe(x1, y1, x2, y2, duration, fingerID, displayId, false)
}
func MotionSwipe2(x1, y1, x2, y2, duration, fingerID, displayId int) {
	motionSwipe(x1, y1, x2, y2, duration, fingerID, displayId, true)
}

func MotionKeyAction(code, displayId int) {
	if !javaMotionAllowed(displayId) {
		LogE("AutoGoTouch", "Targeted key injection is unavailable before Android 10; display="+I2s(displayId))
		return
	}
	C.CallJavaMotionKeyAction(C.int(code), C.int(displayId))
}

func MotionKeyActionDown(code, displayId int) {
	if !javaMotionAllowed(displayId) {
		LogE("AutoGoTouch", "Targeted key injection is unavailable before Android 10; display="+I2s(displayId))
		return
	}
	C.CallJavaMotionKeyActionDown(C.int(code), C.int(displayId))
}

func MotionKeyActionUp(code, displayId int) {
	if !javaMotionAllowed(displayId) {
		LogE("AutoGoTouch", "Targeted key injection is unavailable before Android 10; display="+I2s(displayId))
		return
	}
	C.CallJavaMotionKeyActionUp(C.int(code), C.int(displayId))
}

func ImeGetClipText() string {
	return GoString(C.CallJavaImeGetClipText())
}

const (
	KeyTextUnmappable = 0 // No event was injected; a different backend is safe.
	KeyTextInjected   = 1
	KeyTextFailed     = -1 // Delivery may be partial; never replay the text.
)

func ImeInputTextByKeys(text string, displayId int) int {
	if displayId < 0 || displayId > 0 && SdkInt < 29 {
		return KeyTextFailed
	}
	chars := utf16.Encode([]rune(text))
	var data *C.jchar
	if len(chars) != 0 {
		data = (*C.jchar)(unsafe.Pointer(&chars[0]))
	}
	return int(C.CallJavaImeInputTextByKeys(data, C.jint(len(chars)), C.jint(displayId)))
}

func ImeSetClipText(text string) bool {
	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))
	return int(C.CallJavaImeSetClipText(cText)) == 1
}

var vdisplayGameAssistantOnce sync.Once

// VdisplayPrepare prepares Android virtual displays before applications launch.
// core.init has already initialized JNI before dependent packages call this.
func VdisplayPrepare() {
	if SdkInt < 29 {
		return
	}
	vdisplayGameAssistantOnce.Do(func() {
		// 仅关闭游戏助手功能，避免触摸合并将虚拟屏 uinput 事件送到主屏；不禁用应用。
		shellUnpaused("settings put secure oplus_games_game_assistant_switch_key 0 >/dev/null 2>&1")
	})
	if os.Getuid() == 0 {
		C.CallJavaVdisplayPrepare()
	}
}

// Serialize display lifetimes, including shutdown, without blocking main-screen input.
var displayLifecycle sync.Mutex

func VdisplayCreate(width, height, dpi int) int {
	if SdkInt < 29 {
		return -1
	}
	displayLifecycle.Lock()
	defer displayLifecycle.Unlock()
	id := int(C.CallJavaVdisplayCreate(C.int(width), C.int(height), C.int(dpi)))
	if id > 0 && runtime.GOARCH == "arm64" {
		// Adding a touchscreen changes Android's configuration and can restart an
		// already running Activity. Finish registration before exposing the ID.
		if status := int(C.touch_initialize(C.int(id))); status != 0 {
			LogE("AutoGoTouch", "uinput init failed; display="+I2s(id)+"; errno="+I2s(-status)+"; using Java for this display")
		}
	}
	return id
}

func VdisplayDestroy(displayId int) {
	displayLifecycle.Lock()
	defer displayLifecycle.Unlock()
	// Keep the input device until Java finishes moving tasks off the display.
	C.CallJavaVdisplayDestroy(C.int(displayId))
	C.touch_release_virtual(C.int(displayId))
	motionDisplayStates.Range(func(key, _ any) bool {
		id := key.(int)
		if id > 0 && (displayId < 0 || id == displayId) {
			motionDisplayStates.Delete(key)
		}
		return true
	})
}

// VdisplayInfo 虚拟屏幕信息
type VdisplayInfo struct {
	DisplayId  int    // 屏幕ID
	TopPackage string // 顶层应用包名（可能为空）
}

// VdisplayGetList 获取所有 autogo 创建的虚拟屏幕信息
func VdisplayGetList() []VdisplayInfo {
	cStr := C.CallJavaVdisplayGetList()
	if cStr == nil {
		return nil
	}
	str := C.GoString(cStr)
	C.free(unsafe.Pointer(cStr))

	if str == "" {
		return nil
	}

	var result []VdisplayInfo
	lines := strings.Split(strings.TrimSpace(str), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) >= 1 {
			displayId := S2i(parts[0])
			topPackage := ""
			if len(parts) >= 2 {
				topPackage = parts[1]
			}
			result = append(result, VdisplayInfo{DisplayId: displayId, TopPackage: topPackage})
		}
	}
	return result
}

func LogI(label, message string) {
	cLabel := C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))
	cMessage := C.CString(message)
	defer C.free(unsafe.Pointer(cMessage))
	C.logI(cLabel, cMessage)
}

func LogE(label, message string) {
	cLabel := C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))
	cMessage := C.CString(message)
	defer C.free(unsafe.Pointer(cMessage))
	C.logE(cLabel, cMessage)
}

func shellUnpaused(cmd string) string {
	cCmd := C.CString(cmd)
	defer C.free(unsafe.Pointer(cCmd))
	return GoString(C.CallJavaShell(cCmd))
}

// Notification 通知信息结构体
type Notification struct {
	PackageName string // 包名
	ID          string // ID(字符串)
	Tag         string // Tag
	Title       string // 标题
	Text        string // 内容
}

// GetNotification 获取通知列表
func GetNotification() []Notification {
	cResult := C.CallJavaGetNotification()
	if cResult == nil {
		return nil
	}
	defer C.FreeNotificationResult(cResult)

	if cResult.count == 0 {
		return nil
	}

	// 转换C结构体数组为Go结构体数组
	result := make([]Notification, int(cResult.count))
	for i := 0; i < int(cResult.count); i++ {
		notif := (*C.NotificationInfo)(unsafe.Pointer(uintptr(unsafe.Pointer(cResult.notifications)) + uintptr(i)*unsafe.Sizeof(C.NotificationInfo{})))

		// 使用C.GoString转换C字符串为Go字符串（标准库函数，自动处理NULL指针）
		result[i] = Notification{
			PackageName: C.GoString(notif.packageName),
			ID:          C.GoString(notif.id),
			Tag:         C.GoString(notif.tag),
			Title:       C.GoString(notif.title),
			Text:        C.GoString(notif.content),
		}
	}

	return result
}

// AppInfo 应用信息结构体
type AppInfo struct {
	PackageName string // 包名
	AppName     string // 应用显示名称
	VersionName string // 版本名称
	VersionCode string // 版本代码
	IsSystemApp bool   // 是否系统应用
	Enabled     bool   // 是否启用
}

// AppGetList 获取应用列表
func AppGetList(includeSystemApps bool) []AppInfo {
	var includeSystemAppsInt int
	if includeSystemApps {
		includeSystemAppsInt = 1
	} else {
		includeSystemAppsInt = 0
	}

	cResult := C.CallJavaAppGetList(C.int(includeSystemAppsInt))
	if cResult == nil {
		return nil
	}
	defer C.FreeAppListResult(cResult)

	if cResult.count == 0 {
		return nil
	}

	// 转换C结构体数组为Go结构体数组
	result := make([]AppInfo, int(cResult.count))
	for i := 0; i < int(cResult.count); i++ {
		app := (*C.AppInfo)(unsafe.Pointer(uintptr(unsafe.Pointer(cResult.apps)) + uintptr(i)*unsafe.Sizeof(C.AppInfo{})))

		// 使用C.GoString转换C字符串为Go字符串（标准库函数，自动处理NULL指针）
		result[i] = AppInfo{
			PackageName: C.GoString(app.packageName),
			AppName:     C.GoString(app.appName),
			VersionName: C.GoString(app.versionName),
			VersionCode: C.GoString(app.versionCode),
			IsSystemApp: C.GoString(app.isSystemApp) == "true",
			Enabled:     C.GoString(app.enabled) == "true",
		}
	}

	return result
}

func fileexists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func getPid(processName string) int {
	if processName == "" {
		return os.Getpid()
	}
	var err error
	pid := 0
	output := shellUnpaused("ps -ef")
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasSuffix(line, processName) {
			fields := strings.Fields(line)
			pid, err = strconv.Atoi(fields[1])
			if err == nil {
				return pid
			}
			break
		}
	}

	output = shellUnpaused("ps")
	lines = strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasSuffix(line, processName) {
			fields := strings.Fields(line)
			pid, err = strconv.Atoi(fields[1])
			if err == nil {
				return pid
			}
			return -1
		}
	}
	return -1
}

var previewCallbackMu sync.RWMutex
var previewCallback func(displayId, action, x, y int)

func VdisplayPreviewSetCallback(callback func(displayId, action, x, y int)) {
	previewCallbackMu.Lock()
	previewCallback = callback
	previewCallbackMu.Unlock()
}

// EmitVdisplayPreviewEvent must remain nonblocking: called on the Java UI thread.
func EmitVdisplayPreviewEvent(displayId, action, x, y int) {
	previewCallbackMu.RLock()
	callback := previewCallback
	previewCallbackMu.RUnlock()
	if callback != nil {
		callback(displayId, action, x, y)
	}
}

func VdisplayPreview(displayId, command, a, b int, text string) bool {
	chars := utf16.Encode([]rune(text))
	var data *C.jchar
	if len(chars) != 0 {
		data = (*C.jchar)(unsafe.Pointer(&chars[0]))
	}
	return C.CallJavaVdisplayPreview(C.int(displayId), C.int(command), C.int(a), C.int(b), data, C.int(len(chars))) != 0
}

// NativeOverlayCommand admits state updates without waiting for the Java UI or business resume.
func NativeOverlayCommand(kind, id, op int, payload string) int {
	chars := utf16.Encode([]rune(payload))
	var data *C.jchar
	if len(chars) > 0 {
		data = (*C.jchar)(unsafe.Pointer(&chars[0]))
	}
	result := int(C.CallJavaNativeOverlay(C.int(kind), C.int(id), C.int(op), data, C.int(len(chars))))
	if result <= 0 {
		LogE("AutoGoOverlay", "Native overlay command rejected: "+I2s(op))
	}
	return result
}

func requestScreenRestart() { C.CallJavaRestartScreenCapture() }
