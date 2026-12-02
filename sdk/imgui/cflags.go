//go:build ios

package imgui

// #cgo CPPFLAGS: -DCIMGUI_DEFINE_ENUMS_AND_STRUCTS -DIMGUI_USE_WCHAR32
// #cgo LDFLAGS: -L${SRCDIR}/../../../out/ios/imgui -lagov_imgui -lc++ -framework Metal -framework MetalKit -framework UIKit -framework QuartzCore -framework Foundation
import "C"
