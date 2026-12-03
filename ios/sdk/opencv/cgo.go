//go:build ios

package opencv

/*
#cgo CPPFLAGS: -I${SRCDIR}/include-ios

#cgo LDFLAGS: -L${SRCDIR}/../../../out/ios/vision -lagov_opencv -lc++
*/
import "C"
