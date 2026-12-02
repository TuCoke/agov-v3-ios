package bridge

/*
#include <jni.h>
#include <stdlib.h>
static const char *agov_framework_path(void) { return getenv("AGOV_FRAMEWORK_DEX"); }
int agov_capture(jint, jint, jint, jint, jint, jlong);
int agov_display_info(jint id, jint out[4]);
*/
import "C"

func DisplayInfo(id int) (width, height, dpi, rotation int) {
	if id < 0 || int(int32(id)) != id {
		return
	}
	var values [4]C.jint
	if C.agov_display_info(C.jint(id), &values[0]) == 0 {
		return
	}
	return int(values[0]), int(values[1]), int(values[2]), int(values[3])
}

func frameworkDexPath() string { return C.GoString(C.agov_framework_path()) }
