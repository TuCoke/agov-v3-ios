#include <jni.h>
#include "_cgo_export.h"

JNIEXPORT void JNICALL Java_dev_agov_platform_capture_AvcOutput_packet(JNIEnv *env, jclass type,
        jint display, jobject buffer, jint offset, jint length) {
    unsigned char *base = (*env)->GetDirectBufferAddress(env, buffer);
    jlong capacity = (*env)->GetDirectBufferCapacity(env, buffer);
    if (!base || offset < 0 || length <= 0 || (jlong)offset + length > capacity) {
        jclass error = (*env)->FindClass(env, "java/lang/IllegalArgumentException");
        (*env)->ThrowNew(env, error, "Invalid AVC output buffer range");
        return;
    }
    agovDeliverH264(env, type, display, base + offset, length);
}
