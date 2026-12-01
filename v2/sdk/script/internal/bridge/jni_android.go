//go:build agov_jni && android && cgo

package bridge

/*
#include <jni.h>
#include <stdlib.h>
#include <string.h>
#include <stdatomic.h>

extern void AgovScriptMain(jchar* resources, int length);
static JavaVM *vm;
static jclass bridge_class;
static jmethodID exchange_method;
static atomic_int ready;

JNIEXPORT void JNICALL
Java_com_autogov_utils_Utils_sdkRun(JNIEnv *env, jclass cls, jstring resources) {
    if ((*env)->GetJavaVM(env, &vm) != JNI_OK) return;
    bridge_class = (*env)->NewGlobalRef(env, cls);
    if (!bridge_class) return;
    exchange_method = (*env)->GetStaticMethodID(env, bridge_class, "sdkExchange", "([B)[B");
    if (!exchange_method) return;
    const jchar* resource_dir = (*env)->GetStringChars(env, resources, NULL);
    if (!resource_dir) return;
    atomic_store(&ready, 1);
    AgovScriptMain((jchar*) resource_dir, (*env)->GetStringLength(env, resources));
    atomic_store(&ready, 0);
    (*env)->ReleaseStringChars(env, resources, resource_dir);
    // The host exits immediately after the entry returns. Keep the VM and class
    // references valid for goroutines that are still unwinding.
}

static int jni_ready(void) { return atomic_load(&ready); }

static void *jni_exchange(const void *request, int size, int *reply_size) {
    if (!jni_ready()) return NULL;
    JNIEnv *env = NULL;
    int state = (*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6);
    if (state == JNI_EDETACHED &&
        (*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) return NULL;
    if (!env) return NULL;
    void *result = NULL;
    if ((*env)->PushLocalFrame(env, 3) != JNI_OK) goto done;
    jbyteArray input = (*env)->NewByteArray(env, size);
    if (input) {
        (*env)->SetByteArrayRegion(env, input, 0, size, request);
        jbyteArray reply = (jbyteArray)(*env)->CallStaticObjectMethod(env, bridge_class, exchange_method, input);
        if (reply && !(*env)->ExceptionCheck(env)) {
            int length = (*env)->GetArrayLength(env, reply);
            if (length > 0 && length <= 32 * 1024 * 1024) {
                result = malloc(length);
                if (result) {
                    (*env)->GetByteArrayRegion(env, reply, 0, length, result);
                    *reply_size = length;
                }
            }
        }
    }
    (*env)->PopLocalFrame(env, NULL);
done:
    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionClear(env);
        free(result);
        result = NULL;
    }
    if (state == JNI_EDETACHED) (*vm)->DetachCurrentThread(vm);
    return result;
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

func init() {
	localReady = func() bool { return C.jni_ready() != 0 }
	localExchange = func(line string) ([]byte, error) {
		if len(line) == 0 || len(line) > maxFrame {
			return nil, errors.New("JNI bridge: invalid request size")
		}
		var size C.int
		reply := C.jni_exchange(unsafe.Pointer(unsafe.StringData(line)), C.int(len(line)), &size)
		if reply == nil {
			return nil, errors.New("JNI bridge: no reply")
		}
		defer C.free(reply)
		return C.GoBytes(reply, size), nil
	}
}
