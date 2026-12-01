package core

/*
#cgo LDFLAGS: -lm
#include "core.h"
#include "touch.h"
*/
import "C"
import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"image"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/Dasongzi1366/AutoGo/apkctl"
)

//go:embed floatwin_patch
var _floatwin_patch []byte

//go:embed libfloatwin_patch.so
var _floatwin_patch_so []byte

var appPid string
var alertResultChan chan int
var alertMutex sync.Mutex
var dir int
var touchInit bool
var isPatch bool

type LockManager struct {
	locks sync.Map // 存储 displayId 到锁的映射
}

// Lock 获取并锁定指定 displayId 的锁
// 如果锁不存在，会自动创建
func (m *LockManager) Lock(displayId int) {
	// 使用 LoadOrStore 确保每个 displayId 只创建一个锁实体
	entry, _ := m.locks.LoadOrStore(displayId, &lockEntry{
		mu: &sync.Mutex{},
	})
	lock := entry.(*lockEntry)
	lock.mu.Lock()
}

// Unlock 解锁指定 displayId 的锁
// 如果锁不存在，会返回错误
func (m *LockManager) Unlock(displayId int) {
	entry, _ := m.locks.Load(displayId)
	lock := entry.(*lockEntry)
	lock.mu.Unlock()
}

// lockEntry 内部结构，存储锁和初始化控制
type lockEntry struct {
	once sync.Once   // 确保锁只初始化一次
	mu   *sync.Mutex // 实际的互斥锁
}

var imageCallback func(img *image.NRGBA, displayId int)
var vdisplayImageCallback func(img *image.NRGBA, displayId int)
var h264StreamCallback func(displayId int, data []byte)
var audioStreamCallback func(data []byte, pts int64, isConfig bool)
var Mutex = &LockManager{}
var capimgMu sync.RWMutex
var Capimg = make(map[int]*image.NRGBA)
var lastW = make(map[int]int)
var lastH = make(map[int]int)
var motionIsInit bool
var SdkInt int
var imgerr int

func init() {
	if int(C.InitJni()) == 0 {
		panic("Jni初始化失败")
	}

	SdkInt = S2i(Shell("getprop ro.build.version.sdk"))

	cPath := C.CString("PATH")
	defer C.free(unsafe.Pointer(cPath))
	os.Setenv("PATH", C.GoString(C.getenv(cPath)))

	cAppPid := C.CString("APPPID")
	defer C.free(unsafe.Pointer(cAppPid))
	appPid = C.GoString(C.getenv(cAppPid))

	cRunPath := C.CString("APPRUNPATH")
	defer C.free(unsafe.Pointer(cRunPath))
	os.Args[0] = C.GoString(C.getenv(cRunPath))

	os.Chdir(filepath.Dir(os.Args[0]))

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

	Capimg[0] = image.NewNRGBA(image.Rect(0, 0, 1, 1))

	if appPid != "" {
		os.Setenv("APPPID", appPid)
		apkctl.SetPID(I2s(os.Getpid()))
		pkg := filepath.Base(filepath.Dir(os.Args[0]))
		//监听APP退出
		go func() {
			for {
				if strings.Contains(Shell("kill -0 "+appPid), "No such process") {
					Shell("am force-stop " + pkg)
					time.Sleep(time.Duration(200) * time.Millisecond)
					Shell("appops set " + pkg + " SYSTEM_ALERT_WINDOW allow")
					time.Sleep(time.Duration(300) * time.Millisecond)
					Shell("am start-foreground-service -n " + pkg + "/com.auto.go.overlay.FloatingBallService --ez script_running true --es script_pid " + I2s(os.Getpid()))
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

func WriteBitmap(displayId int, width int, height int, pixels unsafe.Pointer, length int) {
	// 验证数据长度
	expectedLength := width * height * 4
	if length != expectedLength {
		//fmt.Printf("数据长度不正确,需要%d,实际%d\n", expectedLength, length)
		return
	}

	Mutex.Lock(displayId)
	capimgMu.Lock()
	if width != lastW[displayId] || height != lastH[displayId] {
		Capimg[displayId] = image.NewNRGBA(image.Rect(0, 0, width, height))
		lastW[displayId], lastH[displayId] = width, height
	}
	img := Capimg[displayId]
	capimgMu.Unlock()

	pixelData := (*[1 << 30]byte)(pixels)[:length:length]

	// 检查 (10,10) 是否为透明色,某些手机会出现截图突然异常图像变为透明图全黑色
	if displayId == 0 && width > 11 && height > 11 {
		idx := (10*width + 10) * 4
		if pixelData[idx+3] == 0 {
			imgerr++
			if imgerr > 2 {
				imgerr = 0
				C.CallJavaSetProcessState(0)
				C.CallJavaSetProcessState(1)
			}
			Mutex.Unlock(displayId)
			return
		}
	}

	imgerr = 0

	copy(img.Pix, pixelData)
	Mutex.Unlock(displayId)
	if displayId > 0 && vdisplayImageCallback != nil {
		vdisplayImageCallback(img, displayId)
	}
	if imageCallback != nil {
		imageCallback(img, displayId)
	}
}

func GetCapimg(displayId int) *image.NRGBA {
	capimgMu.RLock()
	defer capimgMu.RUnlock()
	return Capimg[displayId]
}

func ImagesSetCallback(callback func(img *image.NRGBA, displayId int)) {
	imageCallback = callback
}

// 修复安卓14+ ROOT权限不能创建悬浮窗问题
func FloatwinPatch() {
	if !isPatch {
		isPatch = true
		Shell("rm -rf /data/local/tmp/libfloatwin_patch.so")
		Shell("rm -rf /data/local/tmp/floatwin_patch")
		os.WriteFile("/data/local/tmp/floatwin_patch", _floatwin_patch, 0755)
		os.WriteFile("/data/local/tmp/libfloatwin_patch.so", _floatwin_patch_so, 0755)
		Shell("chmod 755 /data/local/tmp/floatwin_patch")
		Shell("chmod 755 /data/local/tmp/libfloatwin_patch.so")
		Shell("chcon u:object_r:system_lib_file:s0 /data/local/tmp/libfloatwin_patch.so")
		Shell("/data/local/tmp/floatwin_patch " + I2s(os.Getpid()))
		Shell("rm -rf /data/local/tmp/libfloatwin_patch.so")
		Shell("rm -rf /data/local/tmp/floatwin_patch")
	}
}

func VdisplayImagesSetCallback(callback func(img *image.NRGBA, displayId int)) {
	vdisplayImageCallback = callback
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
}

func SetProcessState(state int) {
	if appPid != "" {
		C.CallJavaSetProcessState(C.int(state))
	}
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

func Alert(title, content, btn1Text, btn2Text string) int {
	var result int
	if appPid != "" {
		return apkctl.Alert(title, content, btn1Text, btn2Text)
	}
	if SdkInt < 34 || os.Getuid() == 0 {
		alertMutex.Lock()
		defer alertMutex.Unlock()

		cTitle := C.CString(title)
		defer C.free(unsafe.Pointer(cTitle))

		cContent := C.CString(content)
		defer C.free(unsafe.Pointer(cContent))

		cBtn1Text := C.CString(btn1Text)
		defer C.free(unsafe.Pointer(cBtn1Text))

		cBtn2Text := C.CString(btn2Text)
		defer C.free(unsafe.Pointer(cBtn2Text))

		C.CallJavaAlert(cTitle, cContent, cBtn1Text, cBtn2Text)

		// 阻塞等待回调触发
		alertResultChan = make(chan int, 1)
		result = <-alertResultChan
		// 关闭通道
		close(alertResultChan)
		alertResultChan = nil
	} else {
		fmt.Println("安卓14及以上需要root权限或者APK模式运行才可以使用Alert")
		result = 1
	}
	return result
}

func AlertCallback(i int) {
	if alertResultChan != nil {
		alertResultChan <- i
	}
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

func MotionTouchDown(x, y, fingerID, displayId int) {
	if displayId == 0 {
		if !motionIsInit {
			motionIsInit = true
			if SdkInt >= 26 && runtime.GOARCH == "arm64" && checkResolutionRatio(Shell("wm size")) && (fileexists("/dev/uinput") || fileexists("/dev/misc/uinput")) {
				model := Shell("getprop ro.product.model")
				if !strings.Contains(model, "SC-54B") && !strings.Contains(model, "SM-F711") && !strings.Contains(model, "SM-F721") && !strings.Contains(model, "SM-F731") && !strings.Contains(model, "SM-F916") && !strings.Contains(model, "SM-F926") && !strings.Contains(model, "SM-F936") {
					if Shell("getprop ro.groupcontrol.version") == "" {
						w, h, _, d := DeviceGetDisplayInfo(0)
						if d == 0 {
							touchInit = int(C.touch_init(C.int(w), C.int(h))) == 0
						} else {
							touchInit = int(C.touch_init(C.int(h), C.int(w))) == 0
						}
					}
				}
			}
		}
		if touchInit {
			_, _, _, dir = DeviceGetDisplayInfo(0)
			C.touch_down(C.int(x), C.int(y), C.int(fingerID), C.int(dir))
			return
		}
	}
	C.CallJavaMotionTouchDown(C.int(x), C.int(y), C.int(fingerID), C.int(displayId))
}

func MotionTouchMove(x, y, fingerID, displayId int) {
	if displayId == 0 && touchInit {
		C.touch_move(C.int(x), C.int(y), C.int(fingerID), C.int(dir))
	} else {
		C.CallJavaMotionTouchMove(C.int(x), C.int(y), C.int(fingerID), C.int(displayId))
	}
}

func MotionTouchUp(x, y, fingerID, displayId int) {
	if displayId == 0 && touchInit {
		C.touch_up(C.int(fingerID))
	} else {
		C.CallJavaMotionTouchUp(C.int(x), C.int(y), C.int(fingerID), C.int(displayId))
	}
}

func MotionSwipe(x1, y1, x2, y2, duration, fingerID, displayId int) {
	if displayId == 0 && touchInit {
		_, _, _, dir = DeviceGetDisplayInfo(0)
		C.touch_swipe(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(dir))
	} else {
		C.CallJavaMotionSwipe(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(displayId))
	}
}

func MotionSwipe2(x1, y1, x2, y2, duration, fingerID, displayId int) {
	if displayId == 0 && touchInit {
		_, _, _, dir = DeviceGetDisplayInfo(0)
		C.touch_swipe_bezier(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(dir))
	} else {
		C.CallJavaMotionSwipe2(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(fingerID), C.int(displayId))
	}
}

func MotionKeyAction(code, displayId int) {
	C.CallJavaMotionKeyAction(C.int(code), C.int(displayId))
}

func MotionKeyActionDown(code, displayId int) {
	C.CallJavaMotionKeyActionDown(C.int(code), C.int(displayId))
}

func MotionKeyActionUp(code, displayId int) {
	C.CallJavaMotionKeyActionUp(C.int(code), C.int(displayId))
}

func ImeGetClipText() string {
	return GoString(C.CallJavaImeGetClipText())
}

func ImeSetClipText(text string) bool {
	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))
	return int(C.CallJavaImeSetClipText(cText)) == 1
}

func VdisplayCreate(width, height, dpi int) int {
	displayId := int(C.CallJavaVdisplayCreate(C.int(width), C.int(height), C.int(dpi)))
	Mutex.Lock(displayId)
	capimgMu.Lock()
	Capimg[displayId] = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	capimgMu.Unlock()
	Mutex.Unlock(displayId)
	return displayId
}

func VdisplayDestroy(displayId int) {
	C.CallJavaVdisplayDestroy(C.int(displayId))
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

func Shell(cmd string) string {
	cCmd := C.CString(cmd)
	defer C.free(unsafe.Pointer(cCmd))
	return GoString(C.CallJavaShell(cCmd))
}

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
		min, max = max, min // 确保 min <= max
	}

	delta := max - min + 1 // 计算范围（包含 max）
	if delta <= 0 {
		return min // 当 min == max 时直接返回
	}

	// 生成 0 到 delta-1 的随机数
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(delta)))
	if err != nil {
		panic(err) // 处理错误（例如系统随机源不可用）
	}

	return min + int(nBig.Int64()) // 转换为 min ~ max 的范围
}

func I2s(i int) string {
	return strconv.Itoa(i)
}

func S2i(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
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

func checkResolutionRatio(shellOutput string) bool {
	// 1. 正则匹配所有 "数字x数字" 格式的分辨率
	reg := regexp.MustCompile(`(\d+)x(\d+)`)
	matches := reg.FindAllStringSubmatch(shellOutput, -1)

	// 提取到0组分辨率 → 返回false
	if len(matches) == 0 {
		return false
	}

	// 定义解析分辨率的内部函数（失败返回false）
	parseRes := func(match []string) (int, int, bool) {
		width, err := strconv.Atoi(match[1])
		if err != nil {
			return 0, 0, false
		}
		height, err := strconv.Atoi(match[2])
		if err != nil {
			return 0, 0, false
		}
		return width, height, true
	}

	// 2. 提取第一组分辨率（解析失败直接返回false）
	w1, h1, ok := parseRes(matches[0])
	if !ok {
		return false
	}

	// 3. 只有1组分辨率 → 默认一致，返回true
	if len(matches) == 1 {
		return true
	}

	// 4. 提取第二组分辨率（解析失败返回false）
	w2, h2, ok := parseRes(matches[1])
	if !ok {
		return false
	}

	// 5. 计算两组分辨率的最简比例并对比
	getRatio := func(w, h int) (int, int) {
		// 计算最大公约数
		gcd := func(a, b int) int {
			for b != 0 {
				a, b = b, a%b
			}
			return a
		}(w, h)
		return w / gcd, h / gcd
	}

	r1w, r1h := getRatio(w1, h1)
	r2w, r2h := getRatio(w2, h2)

	// 比例一致返回true，否则false
	return r1w == r2w && r1h == r2h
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
	output := Shell("ps -ef")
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

	output = Shell("ps")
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
