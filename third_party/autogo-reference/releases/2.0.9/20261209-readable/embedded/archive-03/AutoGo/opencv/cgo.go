package opencv

/*
#cgo android,arm64 LDFLAGS: -L../../resources/libs/arm64-v8a -lopencv_core -lopencv_imgproc -lopencv_imgcodecs
#cgo android,amd64 LDFLAGS: -L../../resources/libs/x86_64 -lopencv_core -lopencv_imgproc -lopencv_imgcodecs
#cgo android,386 LDFLAGS: -L../../resources/libs/x86 -lopencv_core -lopencv_imgproc -lopencv_imgcodecs
#cgo ios,arm64 LDFLAGS: -L../../resources/libs/ios -lopencv_core -lopencv_imgproc -lopencv_imgcodecs
*/
import "C"
