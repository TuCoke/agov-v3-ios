//go:build ios && cgo

package vdisplayhost

import (
	"context"
	"fmt"
	"sync"
	"time"
)

var sourceTrace = struct {
	sync.Mutex
	active map[int]context.CancelFunc
}{active: make(map[int]context.CancelFunc)}

func stopPreviewSourceTrace(id int) {
	sourceTrace.Lock()
	if cancel := sourceTrace.active[id]; cancel != nil {
		cancel()
		delete(sourceTrace.active, id)
	}
	sourceTrace.Unlock()
}

// This is private diagnostic state, not a new public SDK API. A successful
// launch request does not mean the asynchronously connected app has pixels.
func tracePreviewSource(id int) {
	ctx, cancel := context.WithCancel(context.Background())
	sourceTrace.Lock()
	if previous := sourceTrace.active[id]; previous != nil {
		previous()
	}
	sourceTrace.active[id] = cancel
	sourceTrace.Unlock()
	go func() {
		defer cancel()
		type sourceState struct {
			launchSource
			Width    *float64    `json:"presentationWidth"`
			Height   *float64    `json:"presentationHeight"`
			Attached *sourceFlag `json:"presentationAttached"`
		}
		var source sourceState
		var expectedBundle string
		for _, delay := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second} {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			source = sourceState{}
			if !vdisplayRequest("capture-target", map[string]any{"displayId": id}, &source) {
				return
			}
			if source.ContextSource != "frontboard" {
				return
			}
			if expectedBundle == "" {
				expectedBundle = source.BundleID
			}
			ready, err := source.launchSource.readiness(expectedBundle)
			if err != nil {
				LogE("副屏来源", fmt.Sprintf("displayId=%d，场景连接失败：%s", id, err))
				return
			}
			if !ready {
				continue
			}
			if source.Attached != nil && !bool(*source.Attached) {
				continue
			}
			if source.Width != nil && source.Height != nil {
				if *source.Width <= 0 || *source.Height <= 0 {
					continue
				}
				LogE("副屏来源", fmt.Sprintf("displayId=%d，contextId=%d，展示区域=%.0f×%.0f；已连接渲染来源，实际画面仍需检查", id, source.ContextID, *source.Width, *source.Height))
			} else {
				LogE("副屏来源", fmt.Sprintf("displayId=%d，contextId=%d；宿主未返回展示尺寸，实际画面仍需检查", id, source.ContextID))
			}
			return
		}
		LogE("副屏来源", fmt.Sprintf("displayId=%d，预览等待超时：contextId=%d pending=%v；目标 App 场景尚未形成可展示来源，请保留此前日志", id, source.ContextID, source.Pending))
	}()
}
