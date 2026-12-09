package images

/*
void AGInvalidateCaptureImage(void);
*/
import "C"
import "gomaton.dev/sdk/internal/templatecache"

func invalidateCachedFrame(id int) {
	capMu.Lock()
	if id < 0 {
		clear(capImages)
	} else {
		delete(capImages, id)
		if id > 0 {
			delete(capImages, 0)
		}
	}
	capMu.Unlock()
	if id < 0 {
		templatecache.Default.Clear()
	}
	C.AGInvalidateCaptureImage()
}
