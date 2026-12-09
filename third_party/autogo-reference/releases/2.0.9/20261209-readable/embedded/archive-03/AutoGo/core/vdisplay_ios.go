//go:build ios

package core

/*
#include "core_ios.h"
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	"runtime"
	"sync"
	"time"
	"unsafe"
)

// LockManager uses one stable mutex per display, matching the Android SDK.
type LockManager struct {
	locks sync.Map
}

func (m *LockManager) Lock(displayId int) {
	entry, _ := m.locks.LoadOrStore(displayId, &sync.Mutex{})
	entry.(*sync.Mutex).Lock()
}

func (m *LockManager) Unlock(displayId int) {
	entry, _ := m.locks.Load(displayId)
	entry.(*sync.Mutex).Unlock()
}

var Mutex = &LockManager{}

// VdisplayInfo describes a display owned by this process's host connection.
type VdisplayInfo struct {
	DisplayId  int    `json:"displayId"`
	TopPackage string `json:"topPackage"`
}

// LogE writes bridge and host failures to the process error log.
func LogE(label, message string) {
	log.Printf("[%s] %s", label, message)
}

func vdisplayRequest(operation string, parameters map[string]any, result any) bool {
	if parameters == nil {
		parameters = map[string]any{}
	}
	encoded, err := json.Marshal(parameters)
	if err != nil {
		LogE("AutoGoVdisplay", operation+": "+err.Error())
		return false
	}
	op := C.CString(operation)
	payload := C.CString(string(encoded))
	defer C.free(unsafe.Pointer(op))
	defer C.free(unsafe.Pointer(payload))
	var failure *C.char
	response := C.BridgeVdisplayRequest(op, payload, &failure)
	if failure != nil {
		defer C.free(unsafe.Pointer(failure))
	}
	if response == nil {
		message := "request failed"
		if failure != nil {
			message = C.GoString(failure)
		}
		LogE("AutoGoVdisplay", operation+": "+message)
		return false
	}
	defer C.free(unsafe.Pointer(response))
	responseJSON := []byte(C.GoString(response))
	var connection struct {
		Epoch uint64 `json:"_connectionEpoch"`
	}
	if json.Unmarshal(responseJSON, &connection) == nil {
		rawFrameObserveConnection(connection.Epoch)
	}
	if result != nil {
		if err := json.Unmarshal(responseJSON, result); err != nil {
			LogE("AutoGoVdisplay", operation+": invalid host result: "+err.Error())
			return false
		}
	}
	return true
}

// VdisplayCaptureNow waits for this request's snapshot media to reach the Go sink.
// The images acquisition path owns final cache publication; this never starts a worker.
func VdisplayCaptureNow(displayId int) bool {
	var result struct {
		Sequence         uint64  `json:"sequence"`
		PrepareMS        float64 `json:"prepareMS"`
		CaptureConvertMS float64 `json:"captureConvertMS"`
		NativeReadyMS    float64 `json:"nativeReadyMS"`
	}
	if !vdisplayRequest("capture-now", map[string]any{"displayId": displayId}, &result) || result.Sequence == 0 {
		return false
	}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		rawFrameMu.Lock()
		generation := rawFrameDisplays[displayId]
		if generation == nil {
			rawFrameMu.Unlock()
			return false
		}
		if generation.published >= result.Sequence {
			rawFrameMu.Unlock()
			return true
		}
		ready, retired := generation.ready, generation.retired
		rawFrameMu.Unlock()
		select {
		case <-ready:
		case <-retired:
			return false
		case <-timer.C:
			return false
		}
	}
}

// virtualCaptureTarget identifies the original scene, not its preview.
type virtualCaptureTarget struct {
	DisplayID         int     `json:"displayId"`
	ContextID         uint32  `json:"contextId"`
	SceneID           string  `json:"sceneId"`
	BundleID          string  `json:"bundleId"`
	Generation        uint64  `json:"generation"`
	Width             int     `json:"width"`
	Height            int     `json:"height"`
	Scale             float64 `json:"scale"`
	ContextSource     string  `json:"contextSource"`
	HostFrameSequence uint64  `json:"hostFrameSequence"`
	ConnectionEpoch   uint64  `json:"_connectionEpoch"`
}

// VirtualNodeTarget describes the current application in an owned virtual display.
// It shares the capture target protocol; node coordinates use source geometry.
type VirtualNodeTarget struct {
	DisplayID       int     `json:"displayId"`
	PID             int     `json:"pid"`
	Width           int     `json:"width"`
	Height          int     `json:"height"`
	Scale           float64 `json:"scale"`
	Generation      uint64  `json:"generation"`
	ConnectionEpoch uint64  `json:"_connectionEpoch"`
}

func VdisplayNodeTarget(displayId int) (VirtualNodeTarget, bool) {
	var target VirtualNodeTarget
	if displayId <= 0 || !vdisplayRequest("capture-target", map[string]any{"displayId": displayId}, &target) {
		return target, false
	}
	return target, target.DisplayID == displayId && target.PID > 1 && target.Width > 0 && target.Height > 0 &&
		target.Scale > 0 && target.Generation > 0 && target.ConnectionEpoch > 0
}

// VirtualCaptureInfo lets images distinguish unsupported capture from invalid targets.
type VirtualCaptureInfo struct {
	Status    int
	HasSource bool
}

// CaptureVirtualScreen synchronously captures independent source pixels.
// The source is verified before and after rendering; images owns caching and fallback.
func CaptureVirtualScreen(displayID int) (img *image.NRGBA, info VirtualCaptureInfo, err error) {
	info.Status = -1
	if displayID <= 0 || displayID > 1<<31-1 {
		return nil, info, fmt.Errorf("virtual capture requires a positive display ID")
	}
	parameters := map[string]any{"displayId": displayID}
	var target virtualCaptureTarget
	if !vdisplayRequest("capture-target", parameters, &target) {
		return nil, info, fmt.Errorf("source target unavailable for display %d", displayID)
	}
	info.HasSource = target.ContextID != 0
	if target.DisplayID != displayID || target.ContextID == 0 || target.SceneID == "" || target.ConnectionEpoch == 0 ||
		target.Width <= 0 || target.Height <= 0 || target.Width > 8192 || target.Height > 8192 || target.Width*target.Height > 33554432 {
		info.Status = -2
		return nil, info, fmt.Errorf("invalid virtual capture target: %+v", target)
	}
	if target.Scale != 3 {
		return nil, info, fmt.Errorf("virtual capture unsupported at scale %g", target.Scale)
	}
	img = image.NewNRGBA(image.Rect(0, 0, target.Width, target.Height))
	var native C.BridgeVirtualCaptureMetrics
	status := C.BridgeVirtualCaptureInto((*C.uint8_t)(unsafe.Pointer(&img.Pix[0])), C.size_t(len(img.Pix)),
		C.uint32_t(target.ContextID), C.int(target.Width), C.int(target.Height), C.double(target.Scale), &native)
	runtime.KeepAlive(img)
	info.Status = int(status)
	if status != 0 {
		return nil, info, fmt.Errorf("virtual render failed: status=%d", status)
	}
	var after virtualCaptureTarget
	if !vdisplayRequest("capture-target", parameters, &after) || after != target {
		info.Status = -5
		return nil, info, fmt.Errorf("source target changed during render")
	}
	return img, info, nil
}

// VdisplayPrepare probes host readiness asynchronously; it does not start a daemon.
func VdisplayPrepare() {
	go func() {
		var capabilities struct {
			Ready       *bool `json:"ready"`
			ManualTouch *bool `json:"manualTouch"`
		}
		if !vdisplayRequest("capabilities", nil, &capabilities) {
			return
		}
		if capabilities.Ready == nil || capabilities.ManualTouch == nil {
			LogE("AutoGoVdisplay", "capabilities: missing ready or manualTouch flag")
		} else if !*capabilities.Ready {
			LogE("AutoGoVdisplay", "Virtual display host is not ready")
		}
	}()
}

// VdisplayCreate creates a pixel-sized virtual display and returns -1 on failure.
// DPI 仅用于统一接口，iOS 创建虚拟屏时忽略该参数。
func VdisplayCreate(width, height, _ int) int {
	if width <= 0 || height <= 0 || width > 1<<31-1 || height > 1<<31-1 {
		LogE("AutoGoVdisplay", "create: width and height must be positive 32-bit pixel dimensions")
		return -1
	}
	var result struct {
		DisplayId int `json:"displayId"`
	}
	if !vdisplayRequest("create", map[string]any{"width": width, "height": height}, &result) {
		return -1
	}
	if result.DisplayId <= 0 || result.DisplayId > 1<<31-1 {
		LogE("AutoGoVdisplay", "create: host returned an invalid display ID")
		return -1
	}
	rawFrameRegisterDisplay(result.DisplayId, width, height)
	return result.DisplayId
}

func VdisplayGetList() []VdisplayInfo {
	var result struct {
		Displays *[]VdisplayInfo `json:"displays"`
	}
	if !vdisplayRequest("list", nil, &result) {
		return nil
	}
	if result.Displays == nil {
		LogE("AutoGoVdisplay", "list: host omitted the displays array")
		return nil
	}
	for _, display := range *result.Displays {
		if display.DisplayId <= 0 || display.DisplayId > 1<<31-1 {
			LogE("AutoGoVdisplay", "list: host returned an invalid display ID")
			return nil
		}
	}
	return *result.Displays
}

func vdisplayLaunch(bundleID string, displayID int) bool {
	if bundleID == "" {
		LogE("AutoGoVdisplay", "launch: bundle ID must not be empty")
		return false
	}
	return vdisplayRequest("launch", map[string]any{"displayId": displayID, "bundleId": bundleID}, nil)
}

// VdisplayPreview uses commands 1 show, 2 hide, 3 title, 4 size, 5 position.
func VdisplayPreview(displayId, command, a, b int, text string) bool {
	return vdisplayRequest("preview", map[string]any{
		"displayId": displayId, "command": command, "a": a, "b": b, "text": text,
	}, nil)
}

func VdisplayDestroy(displayId int) {
	if displayId <= 0 {
		LogE("AutoGoVdisplay", "destroy: display ID must be positive")
		return
	}
	rawFrameForgetDisplay(displayId)
	vdisplayRequest("destroy", map[string]any{"displayId": displayId}, nil)
}

var vdisplayCallbackMu sync.RWMutex
var vdisplayCallback func(displayId, action, x, y int)
var vdisplayCallbackOnce sync.Once

// VdisplayPreviewSetCallback observes optional host events. Remote interaction may
// not emit them. Callbacks execute in order, outside locks, and may issue requests.
func VdisplayPreviewSetCallback(callback func(displayId, action, x, y int)) {
	vdisplayCallbackMu.Lock()
	vdisplayCallback = callback
	vdisplayCallbackMu.Unlock()
	vdisplayCallbackOnce.Do(func() { C.BridgeVdisplaySetCallback() })
}

//export goVdisplayTouchCallback
func goVdisplayTouchCallback(displayId, action, x, y C.int) {
	vdisplayCallbackMu.RLock()
	callback := vdisplayCallback
	vdisplayCallbackMu.RUnlock()
	if callback != nil {
		callback(int(displayId), int(action), int(x), int(y))
	}
}
