package vdisplayhost

/*
#include "host.h"
#include <stdlib.h>
#include <pthread.h>
*/
import "C"

import (
	"context"
	"encoding/json"
	"fmt"
	"gomaton.dev/sdk/internal/framebus"
	"gomaton.dev/sdk/internal/frameview"
	"log"
	"sync"
	"time"
	"unsafe"
)

type VdisplayInfo struct {
	DisplayId  int    `json:"displayId"`
	TopPackage string `json:"topPackage"`
}

func PreviewFrames(id int) (uint64, error) {
	var result struct {
		Frames uint64 `json:"frames"`
	}
	if !vdisplayRequest("preview-stats", map[string]any{"displayId": id}, &result) {
		return 0, fmt.Errorf("preview statistics unavailable for %d", id)
	}
	return result.Frames, nil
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
	if json.Unmarshal(responseJSON, &connection) == nil && connection.Epoch != 0 {
		captures.Lock()
		live := captures.observe(connection.Epoch)
		captures.Unlock()
		if !live {
			return false
		}
	}
	if result != nil {
		if err := json.Unmarshal(responseJSON, result); err != nil {
			LogE("AutoGoVdisplay", operation+": invalid host result: "+err.Error())
			return false
		}
	}
	return true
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
func VdisplayCreate(width, height int) int {
	if width <= 0 || height <= 0 || width > 1<<31-1 || height > 1<<31-1 {
		LogE("AutoGoVdisplay", "create: width and height must be positive 32-bit pixel dimensions")
		return -1
	}
	var result struct {
		Epoch     uint64 `json:"_connectionEpoch"`
		DisplayId int    `json:"displayId"`
	}
	if !vdisplayRequest("create", map[string]any{"width": width, "height": height}, &result) {
		return -1
	}
	if result.DisplayId <= 0 || result.DisplayId > 1<<31-1 {
		LogE("AutoGoVdisplay", "create: host returned an invalid display ID")
		return -1
	}

	captures.Lock()
	defer captures.Unlock()
	if captures.disconnected || captures.epoch != result.Epoch {
		return -1
	}
	framebus.RegisterDisplay(result.DisplayId, width, height)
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

func AppLaunch(bundleID string, displayID int) bool {
	if bundleID == "" {
		LogE("AutoGoVdisplay", "launch: bundle ID must not be empty")
		return false
	}
	var reply struct {
		Source     launchSource
		Generation uint64
	}
	if !vdisplayRequest("launch", map[string]any{"displayId": displayID, "bundleId": bundleID}, &reply) {
		return false
	}
	ready, err := reply.Source.readiness(bundleID)
	if err != nil {
		LogE("AutoGoVdisplay", "launch: "+err.Error())
		return false
	}
	if !ready {
		parameters := map[string]any{"displayId": displayID, "bundleId": bundleID, "generation": reply.Generation}
		finish := func(reason string) bool {
			parameters["text"] = reason
			return vdisplayRequest("launch-finish", parameters, nil)
		}
		if C.pthread_main_np() != 0 {
			finish("LaunchApp must run on the script thread while UIKit connects the remote scene")
			LogE("AutoGoVdisplay", "launch: cannot wait for a remote scene on the UIKit thread")
			return false
		}
		if !vdisplayRequest("launch-prepare", parameters, nil) {
			finish("Could not attach the remote presenter for initialization")
			return false
		}
		// Native launch: at most 3s old-process exit + 15s initialization.
		// Leave transport headroom so the host reports its actual failing stage.
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := waitLaunchSource(ctx, bundleID, reply.Generation, 25*time.Millisecond, func() (launchSource, error) {
			var source launchSource
			if !vdisplayRequest("capture-target", map[string]any{"displayId": displayID}, &source) {
				return source, fmt.Errorf("launch source transport failed")
			}
			return source, nil
		})
		if err != nil {
			finish(err.Error())
			LogE("AutoGoVdisplay", "launch: "+err.Error()+"; failed launch rolled back; no automatic second restart")
			return false
		}
		if !finish("") {
			return false
		}
	}
	return true
}

// VdisplayPreview uses commands 1 show, 2 hide, 3 title, 4 size, 5 position.
func VdisplayPreview(displayId, command, a, b int, text string) bool {
	ok := vdisplayRequest("preview", map[string]any{
		"displayId": displayId, "command": command, "a": a, "b": b, "text": text,
	}, nil)
	if ok && command == 1 {
		tracePreviewSource(displayId)
	} else if command == 2 {
		stopPreviewSourceTrace(displayId)
	}
	return ok
}

func VdisplayDestroy(displayId int) {
	stopPreviewSourceTrace(displayId)
	if displayId <= 0 {
		LogE("AutoGoVdisplay", "destroy: display ID must be positive")
		return
	}

	captures.retire(displayId)
	framebus.Forget(displayId)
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
	frameview.Invalidate(int(displayId))
	vdisplayCallbackMu.RLock()
	callback := vdisplayCallback
	vdisplayCallbackMu.RUnlock()
	if callback != nil {
		callback(int(displayId), int(action), int(x), int(y))
	}
}

// Target resolves the optional final display argument used by legacy v3 callers.
func Target(ids []int) int {
	if len(ids) == 0 {
		return 0
	}
	if len(ids) != 1 {
		return -1
	}
	return ids[0]
}

func Touch(display, action, finger, x, y int) bool {
	if display <= 0 || finger < 0 || finger >= 10 {
		return false
	}
	args := map[string]any{"displayId": display, "action": action, "fingerId": finger}
	if action == 0 || action == 1 || action == 2 {
		args["x"], args["y"] = x, y
	}
	return vdisplayRequest("touch", args, nil)
}

func InputText(display int, text string) bool {
	return display > 0 && vdisplayRequest("input-text", map[string]any{"displayId": display, "text": text}, nil)
}

// ReadNodes binds one snapshot to the content installed by the host.
// NodeSource is internal runtime metadata, never an SDK facade API.
type NodeSource struct {
	ContextID                                   uint32
	PID                                         int
	ContextSource, BundleID, SceneID, NodeToken string
	Generation                                  uint64
	Scale                                       float64
	Width, Height, DisplayID                    int
}

func LookupNodeSource(display int) (NodeSource, bool) {
	var s NodeSource
	ok := vdisplayRequest("capture-target", map[string]any{"displayId": display}, &s)
	return s, ok && s.DisplayID == display && s.ContextID != 0
}

func ReadNodes(display int, nodes any) (string, error) {
	var result struct {
		Token string
		Nodes json.RawMessage
	}
	if !vdisplayRequest("nodes", map[string]any{"displayId": display}, &result) {
		return "", fmt.Errorf("display %d: node request failed", display)
	}
	if result.Token == "" {
		return "", fmt.Errorf("display %d: node snapshot missing page token", display)
	}
	if len(result.Nodes) == 0 || string(result.Nodes) == "null" {
		return "", fmt.Errorf("display %d: missing node array", display)
	}
	if err := json.Unmarshal(result.Nodes, nodes); err != nil {
		return "", fmt.Errorf("display %d: decode node snapshot: %w", display, err)
	}
	return result.Token, nil
}

func ClickNode(display int, token string, x, y int) bool {
	return token != "" && vdisplayRequest("node-click", map[string]any{"displayId": display, "token": token, "x": x, "y": y}, nil)
}

func NodeAction(display int, token, key, action, text string, start, end int) bool {
	return token != "" && key != "" && vdisplayRequest("node-action", map[string]any{"displayId": display, "token": token, "nodeKey": key, "action": action, "text": text, "start": start, "end": end}, nil)
}

func PrimaryNodeAction(bundle, id, action, text string, start, end int) bool {
	return id != "" && bundle != "" && vdisplayRequest("primary-node-action", map[string]any{"bundle": bundle, "identifier": id, "action": action, "text": text, "start": start, "end": end}, nil)
}
