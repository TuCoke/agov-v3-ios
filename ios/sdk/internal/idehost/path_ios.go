//go:build ios && cgo

package idehost

/*
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
static char *agovIDEResources(void) {
 CFBundleRef b=CFBundleGetMainBundle();if(!b)return NULL;
 CFURLRef url=CFBundleCopyBundleURL(b);if(!url)return NULL;
 char *p=malloc(8192);if(p&&!CFURLGetFileSystemRepresentation(url,true,(UInt8*)p,8192)){free(p);p=NULL;}CFRelease(url);return p;
}
*/
import "C"
import (
	"path/filepath"
	"unsafe"
)

func resourceDirectory() string {
	p := C.agovIDEResources()
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return filepath.Join(C.GoString(p), "resources")
}
