// JNI 桥：把 Java 的 native 方法绑到 Go 导出的 GoStart，并给 Go 提供回调 Java 的入口。
#include <jni.h>
#include <string.h>
extern void GoStart(void);   // 由 Go 的 //export GoStart 提供

static JavaVM* g_vm = NULL;
static JNIEnv* g_env = NULL;
static jclass  g_cls = NULL;

JNIEXPORT void JNICALL
Java_com_autogov_launcher_GoJni_goStart(JNIEnv* env, jclass cls) {
    g_env = env;
    g_vm = NULL;
    (*env)->GetJavaVM(env, &g_vm);
    if (g_cls != NULL) {
        (*env)->DeleteGlobalRef(env, g_cls);
    }
    g_cls = (jclass)(*env)->NewGlobalRef(env, cls);
    GoStart();
}

static JNIEnv* env_of(void) {
    if (g_env != NULL) return g_env;
    if (g_vm == NULL) return NULL;
    JNIEnv* env = NULL;
    (*g_vm)->AttachCurrentThread(g_vm, &env, NULL);
    return env;
}

void jni_log(const char* msg) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL || msg == NULL) return;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "logFromGo", "(Ljava/lang/String;)V");
    if (m == NULL) return;
    jstring s = (*env)->NewStringUTF(env, msg);
    (*env)->CallStaticVoidMethod(env, g_cls, m, s);
    (*env)->DeleteLocalRef(env, s);
}

int jni_add(int a, int b) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL) return -1;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "add", "(II)I");
    if (m == NULL) return -1;
    return (int)(*env)->CallStaticIntMethod(env, g_cls, m, (jint)a, (jint)b);
}

void jni_toast(const char* msg) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL || msg == NULL) return;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "toast", "(Ljava/lang/String;)V");
    if (m == NULL) return;
    jstring s = (*env)->NewStringUTF(env, msg);
    (*env)->CallStaticVoidMethod(env, g_cls, m, s);
    (*env)->DeleteLocalRef(env, s);
}
char* jni_clip_get(void) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL) return NULL;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "clipboardGet", "()Ljava/lang/String;");
    if (m == NULL) return NULL;
    jstring s = (jstring)(*env)->CallStaticObjectMethod(env, g_cls, m);
    if (s == NULL) return NULL;
    const char* cs = (*env)->GetStringUTFChars(env, s, NULL);
    char* out = cs ? strdup(cs) : NULL;
    if (cs) (*env)->ReleaseStringUTFChars(env, s, cs);
    (*env)->DeleteLocalRef(env, s);
    return out;
}

void jni_clip_set(const char* s) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL || s == NULL) return;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "clipboardSet", "(Ljava/lang/String;)V");
    if (m == NULL) return;
    jstring js = (*env)->NewStringUTF(env, s);
    (*env)->CallStaticVoidMethod(env, g_cls, m, js);
    (*env)->DeleteLocalRef(env, js);
}

int jni_launch_app(const char* pkg) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL || pkg == NULL) return 0;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "launchApp", "(Ljava/lang/String;)Z");
    if (m == NULL) return 0;
    jstring js = (*env)->NewStringUTF(env, pkg);
    jboolean r = (*env)->CallStaticBooleanMethod(env, g_cls, m, js);
    (*env)->DeleteLocalRef(env, js);
    return r ? 1 : 0;
}
char* jni_files_dir(void) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL) return NULL;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "filesDir", "()Ljava/lang/String;");
    if (m == NULL) return NULL;
    jstring s = (jstring)(*env)->CallStaticObjectMethod(env, g_cls, m);
    if (s == NULL) return NULL;
    const char* cs = (*env)->GetStringUTFChars(env, s, NULL);
    char* out = cs ? strdup(cs) : NULL;
    if (cs) (*env)->ReleaseStringUTFChars(env, s, cs);
    (*env)->DeleteLocalRef(env, s);
    return out;
}

long jni_screenshot(const char* path) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL || path == NULL) return -1;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "screenshot", "(Ljava/lang/String;)J");
    if (m == NULL) return -1;
    jstring js = (*env)->NewStringUTF(env, path);
    jlong n = (*env)->CallStaticLongMethod(env, g_cls, m, js);
    (*env)->DeleteLocalRef(env, js);
    return (long)n;
}

int jni_tap(int x, int y) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL) return 0;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "tap", "(II)Z");
    if (m == NULL) return 0;
    jboolean r = (*env)->CallStaticBooleanMethod(env, g_cls, m, (jint)x, (jint)y);
    return r ? 1 : 0;
}
char* jni_rhino_eval(const char* js) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL || js == NULL) return NULL;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "rhinoEval", "(Ljava/lang/String;)Ljava/lang/String;");
    if (m == NULL) return NULL;
    jstring s = (*env)->NewStringUTF(env, js);
    jstring r = (jstring)(*env)->CallStaticObjectMethod(env, g_cls, m, s);
    (*env)->DeleteLocalRef(env, s);
    if (r == NULL) return NULL;
    const char* cs = (*env)->GetStringUTFChars(env, r, NULL);
    char* out = cs ? strdup(cs) : NULL;
    if (cs) (*env)->ReleaseStringUTFChars(env, r, cs);
    (*env)->DeleteLocalRef(env, r);
    return out;
}
int jni_wait_service(int ms) {
    JNIEnv* env = env_of();
    if (env == NULL || g_cls == NULL) return 0;
    jmethodID m = (*env)->GetStaticMethodID(env, g_cls, "waitService", "(I)Z");
    if (m == NULL) return 0;
    jboolean r = (*env)->CallStaticBooleanMethod(env, g_cls, m, (jint)ms);
    return r ? 1 : 0;
}