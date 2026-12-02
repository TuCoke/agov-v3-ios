// Code generated from Android ARM64 Go export data. DO NOT EDIT.
package imgui

import pkg1 "unsafe"

func ClearContextHookCallbackPool() { panic("Android SDK") }
func ClearDrawCallbackPool()        { panic("Android SDK") }
func ClearErrorCallbackPool()       { panic("Android SDK") }
func ClearMemAllocFuncPool()        { panic("Android SDK") }
func ClearMemFreeFuncPool()         { panic("Android SDK") }
func ClearSizeCallbackPool()        { panic("Android SDK") }

type ContextHookCallback func(ctx *Context, hook *ContextHook)

func (ContextHookCallback) C() (_Ctype_ImGuiContextHookCallback, func()) { panic("Android SDK") }

type DrawCallback func(parent_list *DrawList, cmd *DrawCmd)

func (DrawCallback) C() (_Ctype_ImDrawCallback, func()) { panic("Android SDK") }

type ErrorCallback func(ctx *Context, user_data pkg1.Pointer, msg string)

func (ErrorCallback) C() (_Ctype_ImGuiErrorCallback, func()) { panic("Android SDK") }

type MemAllocFunc func(sz uint64, user_data pkg1.Pointer) pkg1.Pointer

func (MemAllocFunc) C() (_Ctype_ImGuiMemAllocFunc, func()) { panic("Android SDK") }

type MemFreeFunc func(ptr pkg1.Pointer, user_data pkg1.Pointer)

func (MemFreeFunc) C() (_Ctype_ImGuiMemFreeFunc, func()) { panic("Android SDK") }
func NewContextHookCallbackFromC(cvalue *_Ctype_ImGuiContextHookCallback) *ContextHookCallback {
	panic("Android SDK")
}
func NewDrawCallbackFromC(cvalue *_Ctype_ImDrawCallback) *DrawCallback       { panic("Android SDK") }
func NewErrorCallbackFromC(cvalue *_Ctype_ImGuiErrorCallback) *ErrorCallback { panic("Android SDK") }
func NewMemAllocFuncFromC(cvalue *_Ctype_ImGuiMemAllocFunc) *MemAllocFunc    { panic("Android SDK") }
func NewMemFreeFuncFromC(cvalue *_Ctype_ImGuiMemFreeFunc) *MemFreeFunc       { panic("Android SDK") }
func NewSizeCallbackFromC(cvalue *_Ctype_ImGuiSizeCallback) *SizeCallback    { panic("Android SDK") }

type SizeCallback func(data *SizeCallbackData)

func (SizeCallback) C() (_Ctype_ImGuiSizeCallback, func()) { panic("Android SDK") }
