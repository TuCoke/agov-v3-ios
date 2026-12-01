package imgui

import (
	"unsafe"
)

type (
	DrawCallback  func(parent_list *DrawList, cmd *DrawCmd)
	cDrawCallback func(parent_list *imguiNative_ImDrawList, cmd *imguiNative_ImDrawCmd)
)

func NewDrawCallbackFromC(cvalue *imguiNative_ImDrawCallback) *DrawCallback {
	var r0 *DrawCallback
	return r0
}

func (c DrawCallback) C() (imguiNative_ImDrawCallback, func()) {
	var r0 imguiNative_ImDrawCallback
	var r1 func()
	return r0, r1
}

func ClearDrawCallbackPool() {}

type (
	ContextHookCallback  func(ctx *Context, hook *ContextHook)
	cContextHookCallback func(ctx *imguiNative_ImGuiContext, hook *imguiNative_ImGuiContextHook)
)

func NewContextHookCallbackFromC(cvalue *imguiNative_ImGuiContextHookCallback) *ContextHookCallback {
	var r0 *ContextHookCallback
	return r0
}

func (c ContextHookCallback) C() (imguiNative_ImGuiContextHookCallback, func()) {
	var r0 imguiNative_ImGuiContextHookCallback
	var r1 func()
	return r0, r1
}

func ClearContextHookCallbackPool() {}

type (
	ErrorCallback  func(ctx *Context, user_data unsafe.Pointer, msg string)
	cErrorCallback func(ctx *imguiNative_ImGuiContext, user_data unsafe.Pointer, msg *imguiNative_char)
)

func NewErrorCallbackFromC(cvalue *imguiNative_ImGuiErrorCallback) *ErrorCallback {
	var r0 *ErrorCallback
	return r0
}

func (c ErrorCallback) C() (imguiNative_ImGuiErrorCallback, func()) {
	var r0 imguiNative_ImGuiErrorCallback
	var r1 func()
	return r0, r1
}

func ClearErrorCallbackPool() {}

type (
	MemAllocFunc  func(sz uint64, user_data unsafe.Pointer) unsafe.Pointer
	cMemAllocFunc func(sz imguiNative_size_t, user_data unsafe.Pointer) unsafe.Pointer
)

func NewMemAllocFuncFromC(cvalue *imguiNative_ImGuiMemAllocFunc) *MemAllocFunc {
	var r0 *MemAllocFunc
	return r0
}

func (c MemAllocFunc) C() (imguiNative_ImGuiMemAllocFunc, func()) {
	var r0 imguiNative_ImGuiMemAllocFunc
	var r1 func()
	return r0, r1
}

func ClearMemAllocFuncPool() {}

type (
	MemFreeFunc  func(ptr, user_data unsafe.Pointer)
	cMemFreeFunc func(ptr, user_data unsafe.Pointer)
)

func NewMemFreeFuncFromC(cvalue *imguiNative_ImGuiMemFreeFunc) *MemFreeFunc {
	var r0 *MemFreeFunc
	return r0
}

func (c MemFreeFunc) C() (imguiNative_ImGuiMemFreeFunc, func()) {
	var r0 imguiNative_ImGuiMemFreeFunc
	var r1 func()
	return r0, r1
}

func ClearMemFreeFuncPool() {}

type (
	SizeCallback  func(data *SizeCallbackData)
	cSizeCallback func(data *imguiNative_ImGuiSizeCallbackData)
)

func NewSizeCallbackFromC(cvalue *imguiNative_ImGuiSizeCallback) *SizeCallback {
	var r0 *SizeCallback
	return r0
}

func (c SizeCallback) C() (imguiNative_ImGuiSizeCallback, func()) {
	var r0 imguiNative_ImGuiSizeCallback
	var r1 func()
	return r0, r1
}

func ClearSizeCallbackPool() {}

type imguiNative_ImDrawList struct{}

type imguiNative_ImDrawCmd struct{}

type imguiNative_ImDrawCallback struct{}

type imguiNative_ImGuiContext struct{}

type imguiNative_ImGuiContextHook struct{}

type imguiNative_ImGuiContextHookCallback struct{}

type imguiNative_char uint8

type imguiNative_ImGuiErrorCallback struct{}

type imguiNative_size_t struct{}

type imguiNative_ImGuiMemAllocFunc struct{}

type imguiNative_ImGuiMemFreeFunc struct{}

type imguiNative_ImGuiSizeCallbackData struct{}

type imguiNative_ImGuiSizeCallback struct{}
