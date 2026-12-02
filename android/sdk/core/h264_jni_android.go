package core

/*
#include <jni.h>
*/
import "C"
import "unsafe"

//export agovDeliverH264
func agovDeliverH264(env *C.JNIEnv, typ C.jclass, id C.jint, address unsafe.Pointer, length C.jint) {
	if length > 0 && address != nil {
		deliverH264(int(id), C.GoBytes(address, length))
	}
}
