//go:build ios && cgo

// primitives_ios.go:设备侧原语的真实现(仅 iOS + cgo 交叉编译参与)。
//
// ⚠️ 参考实现:触摸走私有 IOKit HID 事件 API(C 级函数,参考 AutoGo/Ailin iOS 真身)。
// 私有符号签名、数字化仪坐标是否归一化、eventMask/options 标志位等需在真机对照 AutoGo 源码核对;
// 截图(CARenderServer+IOSurface)与起 App(FBSSystemService)需 Objective-C 桥,标注为 TODO。
// 本文件在 Windows/Linux 上不参与构建,故不影响仓库本机编译。
package onagent

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <stdint.h>

// 私有 IOKit HID 事件 API(iOS SDK 不公开,自行声明)。
typedef void* IOHIDEventRef;
typedef void* IOHIDEventSystemClientRef;

extern IOHIDEventSystemClientRef IOHIDEventSystemClientCreate(CFAllocatorRef allocator);
extern IOHIDEventRef IOHIDEventCreateDigitizerFingerEvent(
    CFAllocatorRef allocator, uint64_t timeStamp,
    uint32_t index, uint32_t identity, uint32_t eventMask,
    double x, double y, double z, double tipPressure, double twist,
    uint8_t range, uint8_t touch, uint32_t options);
extern void IOHIDEventSystemClientDispatchEvent(IOHIDEventSystemClientRef client, IOHIDEventRef event);

static IOHIDEventSystemClientRef _client = 0;

static int agov_ensure_client(void) {
    if (_client == 0) {
        _client = IOHIDEventSystemClientCreate(kCFAllocatorDefault);
    }
    return _client != 0;
}

// agov_inject_finger 注入一次数字化仪手指事件。x,y 为归一化坐标(0..1),touch 表示是否接触。
// 注意:cgo 注释块内不能再出现嵌套块注释(会提前闭合),参数含义用行注释说明。
// 参数顺序:allocator, timeStamp, index, identity, eventMask, x, y, z, tipPressure, twist, range, touch, options
static int agov_inject_finger(double x, double y, int touch) {
    if (!agov_ensure_client()) return -1;
    uint32_t mask = touch ? 1 : 0;        // 事件掩码:接触时置 touch 位(具体值需真机核对)
    double pressure = touch ? 1.0 : 0.0;  // 触压
    uint8_t on = (uint8_t)(touch ? 1 : 0);
    IOHIDEventRef ev = IOHIDEventCreateDigitizerFingerEvent(
        kCFAllocatorDefault, 0,
        1, 2, mask,
        x, y, 0.0, pressure, 0.0,
        on, on, 0);
    if (ev == 0) return -2;
    IOHIDEventSystemClientDispatchEvent(_client, ev);
    CFRelease((CFTypeRef)ev);
    return 0;
}
*/
import "C"

import (
	"errors"
	"sync"
)

// 屏幕尺寸(用于把绝对像素坐标换算成数字化仪的归一化坐标)。真机启动时应从显示信息填入。
var (
	scrMu      sync.RWMutex
	scrW, scrH = 1170.0, 2532.0 // 占位默认(iPhone 逻辑尺寸级别),需按真机覆盖
)

// SetScreenSize 设置屏幕尺寸,用于坐标归一化。
func SetScreenSize(w, h int) {
	scrMu.Lock()
	scrW, scrH = float64(w), float64(h)
	scrMu.Unlock()
}

func normXY(x, y int) (float64, float64) {
	scrMu.RLock()
	w, h := scrW, scrH
	scrMu.RUnlock()
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	return float64(x) / w, float64(y) / h
}

// InjectTouch 注入一次触摸(phase = PhaseDown/PhaseMove/PhaseUp)。
func InjectTouch(phase, x, y int) error {
	nx, ny := normXY(x, y)
	touch := 0
	if phase == PhaseDown || phase == PhaseMove {
		touch = 1
	}
	rc := C.agov_inject_finger(C.double(nx), C.double(ny), C.int(touch))
	if rc != 0 {
		return errors.New("onagent: IOHID finger inject failed")
	}
	return nil
}

// CaptureScreen 抓屏并编码 PNG。TODO:需 Objective-C 桥(CARenderServerRenderDisplay → IOSurface → ImageIO)。
func CaptureScreen() ([]byte, error) {
	return nil, errors.New("onagent: CaptureScreen 需接 CARenderServer/IOSurface ObjC 桥(TODO)")
}

// LaunchApp 拉起 App。TODO:需 Objective-C 桥(FBSSystemService/SpringBoardServices)。
func LaunchApp(bundleID string) error {
	return errors.New("onagent: LaunchApp 需接 FBSSystemService ObjC 桥(TODO)")
}
