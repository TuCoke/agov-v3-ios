#include <jni.h>
#include <stdio.h>
#include <stdlib.h>
#include "native_frames.h"

extern void AGOVRun(void);
static JavaVM *vm;
static jclass bridge_class;
static jmethodID exchange_method;
static jclass entry;
static jmethodID display_info;
static jclass capture;
static jmethodID capture_run;
static jclass audio;
static jmethodID audio_run;

JNIEXPORT jint JNICALL JNI_OnLoad(JavaVM *loaded, void *unused) {
    JNIEnv *env;
    if ((*loaded)->GetEnv(loaded, (void **)&env, JNI_VERSION_1_6) != JNI_OK) return JNI_ERR;
    jclass local = (*env)->FindClass(env, "dev/agov/platform/display/DisplayQuery");
    if (!local) return JNI_ERR;
    display_info = (*env)->GetStaticMethodID(env, local, "displayInfo", "(I)[I");
    if (!display_info) return JNI_ERR;
    entry = (*env)->NewGlobalRef(env, local);
    if (!entry) return JNI_ERR;
    jclass cls = (*env)->FindClass(env, "dev/agov/platform/capture/AvcCapture");
    if (!cls) return JNI_ERR;
    capture_run = (*env)->GetStaticMethodID(env, cls, "run", "(IIIIIJ)V");
    if (!capture_run) return JNI_ERR;
    capture = (*env)->NewGlobalRef(env, cls);
    if (!capture) return JNI_ERR;
    jclass framework = (*env)->FindClass(env, "com/autogov/utils/Utils");
    if (!framework) return JNI_ERR;
    exchange_method = (*env)->GetStaticMethodID(env, framework, "sdkExchange", "([B)[B");
    if (!exchange_method) return JNI_ERR;
    bridge_class = (*env)->NewGlobalRef(env, framework);
    if (!bridge_class) return JNI_ERR;
    jclass audio_local = (*env)->FindClass(env, "com/autogov/utils/SystemAudio");
    if (!audio_local) return JNI_ERR;
    audio_run = (*env)->GetStaticMethodID(env, audio_local, "run", "(J)V");
    if (!audio_run) return JNI_ERR;
    audio = (*env)->NewGlobalRef(env, audio_local);
    if (!audio) return JNI_ERR;
    vm = loaded;
    if (!agov_frames_init(loaded,env)) return JNI_ERR;
    return JNI_VERSION_1_6;
}

JNIEXPORT void JNICALL Java_dev_agov_runtime_ScriptMain_runScript(JNIEnv *env, jclass type) {
    AGOVRun();
}

int agov_display_info(jint id, jint out[4]) {
    if (!vm) return 0;
    JNIEnv *env;
    jint status = (*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6);
    int attach = status == JNI_EDETACHED;
    if (attach) status = (*vm)->AttachCurrentThread(vm, &env, NULL);
    if (status != JNI_OK) return 0;
    jintArray result = (*env)->CallStaticObjectMethod(env, entry, display_info, id);
    int ok = !(*env)->ExceptionCheck(env) && result && (*env)->GetArrayLength(env, result) == 4;
    if (ok) (*env)->GetIntArrayRegion(env, result, 0, 4, out);
    if ((*env)->ExceptionCheck(env)) {
        fprintf(stderr, "agov: display query failed for displayId=%d\n", id);
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        ok = 0;
    }
    if (result) (*env)->DeleteLocalRef(env, result);
    if (attach) (*vm)->DetachCurrentThread(vm);
    return ok;
}

int agov_capture(jint id, jint width, jint height, jint bitrate, jint fps, jlong session) {
    if (!vm || !capture || !capture_run) return 0;
    JNIEnv *env;
    jint status = (*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6);
    int attach = status == JNI_EDETACHED;
    if (attach) status = (*vm)->AttachCurrentThread(vm, &env, NULL);
    if (status != JNI_OK) return 0;
    (*env)->CallStaticVoidMethod(env, capture, capture_run, id, width, height, bitrate, fps, session);
    int ok = !(*env)->ExceptionCheck(env);
    if (!ok) { (*env)->ExceptionDescribe(env); (*env)->ExceptionClear(env); }
    if (attach) (*vm)->DetachCurrentThread(vm);
    return ok;
}

int agov_system_audio(jlong session) {
    if (!vm) return 0;
    JNIEnv *env = NULL;
    jint status = (*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6);
    int attach = status == JNI_EDETACHED;
    if (attach) status = (*vm)->AttachCurrentThread(vm, &env, NULL);
    if (status != JNI_OK) return 0;
    (*env)->CallStaticVoidMethod(env, audio, audio_run, session);
    int ok = !(*env)->ExceptionCheck(env);
    if (!ok) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
    }
    if (attach) (*vm)->DetachCurrentThread(vm);
    return ok;
}

int jni_ready(void) { return vm != NULL; }
void *jni_exchange(const void *request, int size, int *reply_size) {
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
