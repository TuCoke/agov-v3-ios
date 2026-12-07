//go:build android

package bridge

// #include "native_frames.h"
import "C"
import "unsafe"

// PullNativeFrame uses only frames owned by this script. Metadata and pixels are
// read under the native slot lock. No Java byte[] round trip on the direct path.
func PullNativeFrame(id int, seen uint64, pixels []byte, w, h int) (status, width, height int, sequence uint64) {
	if id < 0 || id > 0 && !LookupDisplay(id).IsCurrent() {
		return
	}
	if C.agov_frame_prepare(C.int(id)) == 0 {
		return
	}
	var info C.AGNativeFrameInfo
	var dst *C.uchar
	if w > 0 && h > 0 && uint64(w)*uint64(h)*4 <= uint64(len(pixels)) {
		dst = (*C.uchar)(unsafe.Pointer(&pixels[0]))
	}
	status = int(C.agov_frame_pull(C.int(id), C.uint64_t(seen), &info, dst, C.int(w), C.int(h)))
	if status < 0 {
		C.agov_frame_cooldown()
		status = 0
	}
	return status, int(info.width), int(info.height), uint64(info.sequence)
}
