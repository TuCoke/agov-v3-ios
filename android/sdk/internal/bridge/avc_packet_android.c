#include <jni.h>
#include "_cgo_export.h"

JNIEXPORT void JNICALL Java_dev_agov_platform_capture_AvcOutput_sessionPacket(JNIEnv *env, jclass type,
        jlong session, jobject buffer, jint offset, jint length) {
    unsigned char *base = (*env)->GetDirectBufferAddress(env, buffer);
    jlong capacity = (*env)->GetDirectBufferCapacity(env, buffer);
    if (!base || offset < 0 || length <= 0 || (jlong)offset + length > capacity) {
        jclass error = (*env)->FindClass(env, "java/lang/IllegalArgumentException");
        (*env)->ThrowNew(env, error, "Invalid AVC output buffer range");
        return;
    }
    agovDeliverAVCPacket(session, base + offset, length);
}
