package imgui

// #cgo CPPFLAGS: -DCIMGUI_DEFINE_ENUMS_AND_STRUCTS -DIMGUI_USE_WCHAR32
// #cgo android CPPFLAGS: -DIMGUI_IMPL_OPENGL_ES3
// #cgo android,arm64 LDFLAGS: -L../../resources/libs/arm64-v8a -limgui
// #cgo android,amd64 LDFLAGS: -L../../resources/libs/x86_64 -limgui
// #cgo android,386 LDFLAGS: -L../../resources/libs/x86 -limgui
// #cgo ios LDFLAGS: -L../../resources/libs/ios -limgui
import "C"
