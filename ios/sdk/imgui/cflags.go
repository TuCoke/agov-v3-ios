package imgui

// #cgo CPPFLAGS: -DCIMGUI_DEFINE_ENUMS_AND_STRUCTS -DIMGUI_USE_WCHAR32
// #cgo android CPPFLAGS: -DIMGUI_IMPL_OPENGL_ES3
// #cgo android,arm64 LDFLAGS: -limgui
// #cgo android,amd64 LDFLAGS: -limgui
// #cgo android,386 LDFLAGS: -limgui
// #cgo ios LDFLAGS: -L${SRCDIR}/../../../out/ios/imgui -lagov_imgui -lc++
import "C"
