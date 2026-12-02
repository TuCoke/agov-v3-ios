//go:build android

package imgui

// #cgo CPPFLAGS: -DCIMGUI_DEFINE_ENUMS_AND_STRUCTS -DIMGUI_USE_WCHAR32
// #cgo LDFLAGS: -lagov_script_imgui
import "C"
