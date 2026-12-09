package core

import "sync"

const (
	NativeOverlayConsole    = 1
	NativeOverlayHUD        = 2
	NativeOverlayCreate     = 1
	NativeOverlayDestroy    = 2
	NativeOverlayVisible    = 3
	NativeOverlayAppend     = 4
	NativeOverlayClear      = 5
	NativeOverlaySize       = 6
	NativeOverlayPosition   = 7
	NativeOverlayBackground = 8
	NativeOverlayTextColor  = 9
	NativeOverlayTextSize   = 10
	NativeOverlayHUDText    = 11
	NativeOverlayHUDRect    = 12
)

// NativeOverlayWindow 串行管理诊断窗口，不经过脚本业务暂停检查点。
type NativeOverlayWindow struct {
	mu              sync.Mutex
	kind, id        int
	visible, closed bool
	state           nativeOverlayState
}

func NewNativeOverlay(kind int) *NativeOverlayWindow {
	w := &NativeOverlayWindow{kind: kind}
	if kind == NativeOverlayConsole || kind == NativeOverlayHUD {
		w.id = w.platformOverlayCommand(NativeOverlayCreate, []int{})
		w.visible = w.id > 0
	}
	return w
}

func (w *NativeOverlayWindow) Command(op int, args any) {
	if w == nil {
		return
	}
	// 创建、销毁和可见性必须走对应方法，避免绕过生命周期状态。
	if op == NativeOverlayCreate || op == NativeOverlayDestroy || op == NativeOverlayVisible {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.id <= 0 {
		return
	}
	w.platformOverlayCommand(op, args)
}

func (w *NativeOverlayWindow) SetVisible(visible bool) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.id <= 0 {
		return
	}
	value := 0
	if visible {
		value = 1
	}
	if w.platformOverlayCommand(NativeOverlayVisible, []int{value}) > 0 {
		w.visible = visible
	}
}

func (w *NativeOverlayWindow) IsVisible() bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.id <= 0 {
		return false
	}
	return w.platformOverlayIsVisible()
}

func (w *NativeOverlayWindow) Destroy() {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.closed = true
	w.visible = false
	if w.id > 0 {
		w.platformOverlayCommand(NativeOverlayDestroy, []int{})
	}
}

// SetHUDText 同步读取文本，不保存 read；平台后端负责文本限额及原生编码。
// 逐项读取可避免 Android 在截断前复制全部输入，也不限制 iOS 原有的文本数量。
func (w *NativeOverlayWindow) SetHUDText(count int, read func(int) (text, color string)) {
	if w == nil || count < 0 || read == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.id <= 0 || w.kind != NativeOverlayHUD {
		return
	}
	w.platformOverlayHUDText(count, read)
}
