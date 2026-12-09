package opencv

/*
#cgo android,arm64 LDFLAGS: -lopencv_core -lopencv_imgproc -lopencv_imgcodecs
#cgo android,amd64 LDFLAGS: -lopencv_core -lopencv_imgproc -lopencv_imgcodecs
#cgo android,386 LDFLAGS: -lopencv_core -lopencv_imgproc -lopencv_imgcodecs
#cgo ios,arm64 LDFLAGS: -L${SRCDIR}/../../../out/ios/vision -lagov_opencv -lc++
*/
import "C"
