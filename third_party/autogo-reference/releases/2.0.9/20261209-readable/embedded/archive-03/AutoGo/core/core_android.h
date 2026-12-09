#include <jni.h>
#include <string.h>
#include <unistd.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <android/log.h>
#include <pthread.h>

extern JavaVM *jvm;
static jclass jniClass;

// 线程本地存储，用于跟踪线程是否已附加
static pthread_key_t thread_attached_key;
static pthread_once_t key_once = PTHREAD_ONCE_INIT;

// 定义结构体存储方法名、签名和方法 ID
typedef struct {
    const char *name;
    const char *signature;
    jmethodID methodID;
} JniMethod;

// 定义全局数组存储所有方法信息
JniMethod jniMethods[] = {
    {"toast", "(Ljava/lang/String;III)V", NULL},
    {"alert", "(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V", NULL},
    {"rhinoEval", "(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;", NULL},
    {"rhinoInit", "(Ljava/lang/String;)V", NULL},
    {"appLaunch", "(Ljava/lang/String;I)Z", NULL},
    {"appGetIcon", "(Ljava/lang/String;)[B", NULL},
    {"appGetList", "(Z)[[Ljava/lang/String;", NULL},
    {"deviceGetDisplayInfo", "(I)[I", NULL},
    {"touchDisplayInfo", "(I)Ljava/lang/String;", NULL},
    {"touchDisplayBinding", "(Ljava/lang/String;Ljava/lang/String;Z)Z", NULL},
    {"touchDeviceDisplay", "(Ljava/lang/String;)I", NULL},
    {"deviceSetDisplayPower", "(I)V", NULL},
    {"imagesInit", "()V", NULL},
    {"restartScreenCapture", "()V", NULL},
    {"motionTouchDown", "(IIII)V", NULL},
    {"motionTouchMove", "(IIII)V", NULL},
    {"motionTouchUp", "(IIII)V", NULL},
    {"motionSwipe", "(IIIIIII)V", NULL},
    {"motionSwipe2", "(IIIIIII)V", NULL},
    {"motionKeyAction", "(II)V", NULL},
    {"motionKeyActionDown", "(II)V", NULL},
    {"motionKeyActionUp", "(II)V", NULL},
    {"imeGetClipText", "()Ljava/lang/String;", NULL},
    {"imeInputTextByKeys", "(Ljava/lang/String;I)I", NULL},
    {"imeSetClipText", "(Ljava/lang/String;)Z", NULL},
    {"vdisplayPrepare", "()V", NULL},
    {"vdisplayPreview", "(IIIILjava/lang/String;)Z", NULL},
    {"nativeOverlay", "(IIILjava/lang/String;)I", NULL},
    {"vdisplayCreate", "(III)I", NULL},
    {"vdisplayDestroy", "(I)V", NULL},
    {"vdisplayGetList", "()Ljava/lang/String;", NULL},
    {"shell", "(Ljava/lang/String;)Ljava/lang/String;", NULL},
    {"setEncoderParams", "(III)V", NULL},
    {"startEncoding", "(I)V", NULL},
    {"stopEncoding", "(I)V", NULL},
    {"startAudioEncoding", "()V", NULL},
    {"stopAudioEncoding", "()V", NULL},
    {"getNotification", "()[[Ljava/lang/String;", NULL},
};

// 获取方法数量
size_t jniMethodsCount = sizeof(jniMethods) / sizeof(JniMethod);

// 线程退出时自动调用的函数
static void detach_current_thread(void* value) {
    if (value != NULL) {
        JavaVM* vm = (JavaVM*)value;
        (*vm)->DetachCurrentThread(vm);
    }
}

// 初始化线程本地存储键
static void create_thread_key() {
    pthread_key_create(&thread_attached_key, detach_current_thread);
}

// 安全获取JNIEnv的函数，返回是否是新附加的线程
int get_jni_env(JNIEnv **env) {
    // 确保线程键已初始化
    pthread_once(&key_once, create_thread_key);
    
    // 检查是否已经附加
    if ((*jvm)->GetEnv(jvm, (void**)env, JNI_VERSION_1_6) == JNI_OK) {
        // 已经附加，无需重新附加
        return 0;
    }
    
    // 线程未附加，进行附加
    if ((*jvm)->AttachCurrentThread(jvm, env, NULL) != JNI_OK) {
        // 附加失败
        *env = NULL;
        return 0;
    }
    
    // 存储JavaVM指针，以便线程退出时自动分离
    pthread_setspecific(thread_attached_key, jvm);
    return 1; // 表示这是新附加的线程
}

int InitJni() {
    int retry_count = 0;
    while (jvm == NULL && retry_count < 50) {
        usleep(20000);
        retry_count++;
    }
    
    if (jvm == NULL) {
        printf("JVM初始化失败\n");
        return 0;
    }

    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return 0;
    }

    jclass cls = (*env)->FindClass(env, "com/autogo/GoJni");
    if (cls == NULL) {
        return 0;
    }

    // 将 jclass 全局化
    jniClass = (*env)->NewGlobalRef(env, cls);
    (*env)->DeleteLocalRef(env, cls);
    if (jniClass == NULL) {
        return 0;
    }

    for (size_t i = 0; i < jniMethodsCount; i++) {
        jniMethods[i].methodID = (*env)->GetStaticMethodID(env, jniClass, jniMethods[i].name, jniMethods[i].signature);
        if (jniMethods[i].methodID == NULL) {
            printf("没有找到方法: %s\n", jniMethods[i].name);
            return 0;
        }
    }
    
    setenv("LD_LIBRARY_PATH", "", 1);

    return 1;
}

jmethodID getMethodID(const char *name) {
    for (size_t i = 0; i < jniMethodsCount; i++) {
        if (strcmp(jniMethods[i].name, name) == 0) {
            if (jniMethods[i].methodID != NULL) {
                return jniMethods[i].methodID;
            }
            break;
        }
    }
    printf("ID获取失败: 找不到方法 %s\n", name);
    exit(1);
    return NULL;
}

void logI(const char* label,const char* message) {
    __android_log_print(ANDROID_LOG_INFO, label, "%s", message);
}

void logE(const char* label, const char* message) {
    __android_log_print(ANDROID_LOG_ERROR, label, "%s", message);
}

void CallJavaToast(const char* message,int x, int y,int duration) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    // 创建Java字符串
    jstring jMessage = (*env)->NewStringUTF(env, message);
    if (jMessage == NULL) {
        return;
    }

    // 调用Java的toast方法
    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("toast"), jMessage, x, y, duration);
    
    // 释放资源
    (*env)->DeleteLocalRef(env, jMessage);
}

void CallJavaAlert(const char* title, const char* content, const char* btn1Text, const char* btn2Text) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    jstring jTitle = (*env)->NewStringUTF(env, title);
    jstring jContent = (*env)->NewStringUTF(env, content);
    jstring jBtn1Text = (*env)->NewStringUTF(env, btn1Text);
    jstring jBtn2Text = (*env)->NewStringUTF(env, btn2Text);

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("alert"), jTitle, jContent, jBtn1Text, jBtn2Text);

    // 释放资源
    (*env)->DeleteLocalRef(env, jTitle);
    (*env)->DeleteLocalRef(env, jContent);
    (*env)->DeleteLocalRef(env, jBtn1Text);
    (*env)->DeleteLocalRef(env, jBtn2Text);
}

void CallJavaRhinoInit(const char* dexPath) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    jstring jDexPath = (*env)->NewStringUTF(env, dexPath);

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("rhinoInit"), jDexPath);
    (*env)->DeleteLocalRef(env, jDexPath);
}

const char* CallJavaRhinoEval(const char* contextId,const char* js) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }

    jstring jContextId = (*env)->NewStringUTF(env, contextId);
    jstring jJs = (*env)->NewStringUTF(env, js);

    jstring javaResultStr = (jstring)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("rhinoEval"), jContextId, jJs);
    (*env)->DeleteLocalRef(env, jContextId);
    (*env)->DeleteLocalRef(env, jJs);
    if (javaResultStr == NULL) {
        return NULL;
    }

    // 将返回的 Java 字符串转换为 C 字符串
    const char* resultStr = (*env)->GetStringUTFChars(env, javaResultStr, 0);

    // 分配内存给新的 C 字符串缓冲区
    char* resultCopy = strdup(resultStr);  // 复制字符串到新的内存区域

    // 释放 Java 字符串
    (*env)->ReleaseStringUTFChars(env, javaResultStr, resultStr);
    (*env)->DeleteLocalRef(env, javaResultStr);

    return resultCopy;  // 返回复制的字符串
}

int CallJavaAppLaunch(const char* packageName, int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return 0;
    }

    jstring jPackageName = (*env)->NewStringUTF(env, packageName);

    jboolean result = (*env)->CallStaticBooleanMethod(env, jniClass, getMethodID("appLaunch"), jPackageName, displayId);
       
    (*env)->DeleteLocalRef(env, jPackageName);

    return result ? 1 : 0;
}

unsigned char* CallJavaAppGetIcon(const char* packageName, size_t* outLength) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        if (outLength) *outLength = 0;
        return NULL;
    }

    jstring jPackageName = (*env)->NewStringUTF(env, packageName);

    jbyteArray jArray = (jbyteArray)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("appGetIcon"), jPackageName);
    (*env)->DeleteLocalRef(env, jPackageName);
    if (jArray == NULL) {
        if (outLength) *outLength = 0;
        return NULL;
    }

    // 获取数组长度和元素
    jsize length = (*env)->GetArrayLength(env, jArray);
    jbyte *elements = (*env)->GetByteArrayElements(env, jArray, NULL);
    
    // 分配内存给新的 C 数组
    unsigned char *result = (unsigned char*)malloc(length * sizeof(unsigned char));
    if (result) {
        for (int i = 0; i < length; i++) {
            result[i] = (unsigned char)elements[i];
        }
        if (outLength) *outLength = length;
    } else {
        if (outLength) *outLength = 0;
    }
    
    // 释放 Java 数组元素和引用
    (*env)->ReleaseByteArrayElements(env, jArray, elements, JNI_ABORT);
    (*env)->DeleteLocalRef(env, jArray);
    
    return result;
}

int* CallJavaGetDisplayInfo(int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }

    jintArray jArray = (jintArray)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("deviceGetDisplayInfo"), displayId);
    if (jArray == NULL) {
        return NULL;
    }

    // 获取数组长度和元素
    jsize length = (*env)->GetArrayLength(env, jArray);
    jint *elements = (*env)->GetIntArrayElements(env, jArray, NULL);
    
    // 分配内存给新的 C 数组
    int *result = (int*)malloc(length * sizeof(int));
    if (result) {
        for (int i = 0; i < length; i++) {
            result[i] = elements[i];
        }
    }
    
    // 释放 Java 数组元素和引用
    (*env)->ReleaseIntArrayElements(env, jArray, elements, JNI_ABORT);
    (*env)->DeleteLocalRef(env, jArray);
    
    return result;
}

void CallJavaDeviceSetDisplayPower(int on) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("deviceSetDisplayPower"), on);
}

void CallJavaImagesInit() {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("imagesInit"));
}

void CallJavaMotionTouchDown(int x,int y,int fingerID,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionTouchDown"),x,y,fingerID,displayId);
}

void CallJavaMotionTouchMove(int x,int y,int fingerID,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionTouchMove"),x,y,fingerID,displayId);
}

void CallJavaMotionTouchUp(int x,int y,int fingerID,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionTouchUp"),x,y,fingerID,displayId);
}

void CallJavaMotionSwipe(int x1,int y1,int x2,int y2,int duration,int fingerID,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionSwipe"),x1,y1,x2,y2,duration,fingerID,displayId);
}

void CallJavaMotionSwipe2(int x1,int y1,int x2,int y2,int duration,int fingerID,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionSwipe2"),x1,y1,x2,y2,duration,fingerID,displayId);
}

void CallJavaMotionKeyAction(int code,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionKeyAction"),code,displayId);
}

void CallJavaMotionKeyActionDown(int code,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionKeyActionDown"),code,displayId);
}

void CallJavaMotionKeyActionUp(int code,int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("motionKeyActionUp"),code,displayId);
}

const char* CallJavaImeGetClipText(){
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }

    jstring javaResultStr = (jstring)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("imeGetClipText"));
    if (javaResultStr == NULL) {
        return NULL;
    }

    const char* resultStr = (*env)->GetStringUTFChars(env, javaResultStr, 0);

    char* resultCopy = strdup(resultStr);

    (*env)->ReleaseStringUTFChars(env, javaResultStr, resultStr);
    (*env)->DeleteLocalRef(env, javaResultStr);

    return resultCopy;
}

int CallJavaImeInputTextByKeys(const jchar *text, jint length, jint displayId) {
    JNIEnv *env = NULL;
    get_jni_env(&env);
    if (env == NULL) return -1;
    jstring value = (*env)->NewString(env, text, length);
    if (value == NULL || (*env)->ExceptionCheck(env)) {
        if ((*env)->ExceptionCheck(env)) { (*env)->ExceptionDescribe(env); (*env)->ExceptionClear(env); }
        return -1;
    }
    jint result = (*env)->CallStaticIntMethod(env, jniClass, getMethodID("imeInputTextByKeys"), value, displayId);
    (*env)->DeleteLocalRef(env, value);
    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        return -1;
    }
    return result;
}

int CallJavaImeSetClipText(const char* text) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return 0;
    }

    jstring jText = (*env)->NewStringUTF(env, text);

    jboolean result = (*env)->CallStaticBooleanMethod(env, jniClass, getMethodID("imeSetClipText"), jText);

    (*env)->DeleteLocalRef(env, jText);

    return result ? 1 : 0;
}

void CallJavaVdisplayPrepare(void) {
    JNIEnv *env;
    get_jni_env(&env);
    if (env == NULL) return;
    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("vdisplayPrepare"));
    // Warmup is optional; a later Create retains the normal failure/retry path.
    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
    }
}

int CallJavaVdisplayCreate(int width, int height, int dpi) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return 0;
    }

    jint result = (*env)->CallStaticIntMethod(env, jniClass, getMethodID("vdisplayCreate"), width, height, dpi);
    
    return result;
}

void CallJavaVdisplayDestroy(int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("vdisplayDestroy"), displayId);
}

const char* CallJavaVdisplayGetList() {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }

    jstring javaResultStr = (jstring)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("vdisplayGetList"));
    if (javaResultStr == NULL) {
        return NULL;
    }

    const char* resultStr = (*env)->GetStringUTFChars(env, javaResultStr, 0);
    char* resultCopy = strdup(resultStr);
    (*env)->ReleaseStringUTFChars(env, javaResultStr, resultStr);
    (*env)->DeleteLocalRef(env, javaResultStr);

    return resultCopy;
}

void CallJavaRestartScreenCapture(void) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("restartScreenCapture"));
}

const char* CallJavaShell(const char* cmd) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }

    jstring jCmd = (*env)->NewStringUTF(env, cmd);

    jstring javaResultStr = (jstring)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("shell"), jCmd);
    (*env)->DeleteLocalRef(env, jCmd);
    if (javaResultStr == NULL) {
        return NULL;
    }

    // 将返回的 Java 字符串转换为 C 字符串
    const char* resultStr = (*env)->GetStringUTFChars(env, javaResultStr, 0);

    // 分配内存给新的 C 字符串缓冲区
    char* resultCopy = strdup(resultStr);  // 复制字符串到新的内存区域

    // 释放 Java 字符串
    (*env)->ReleaseStringUTFChars(env, javaResultStr, resultStr);
    (*env)->DeleteLocalRef(env, javaResultStr);

    return resultCopy;  // 返回复制的字符串
}

void CallJavaSetEncoderParams(int size, int bit, int fps) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("setEncoderParams"), size, bit, fps);
}

void CallJavaStartEncoding(int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("startEncoding"), displayId);
}

void CallJavaStopEncoding(int displayId) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("stopEncoding"), displayId);
}

void CallJavaStartAudioEncoding() {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("startAudioEncoding"));
}

void CallJavaStopAudioEncoding() {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return;
    }

    (*env)->CallStaticVoidMethod(env, jniClass, getMethodID("stopAudioEncoding"));
}

// 通知信息结构体
typedef struct {
    char* packageName;  // 包名
    char* id;           // ID(字符串)
    char* tag;          // Tag
    char* title;        // 标题
    char* content;      // 内容
} NotificationInfo;

// 通知结果结构体，包含数组和长度
typedef struct {
    NotificationInfo* notifications;
    int count;
} NotificationResult;

// 应用信息结构体
typedef struct {
    char* packageName;   // 包名
    char* appName;       // 应用显示名称
    char* versionName;   // 版本名称
    char* versionCode;   // 版本代码
    char* isSystemApp;   // 是否系统应用 ("true"/"false")
    char* enabled;       // 是否启用 ("true"/"false")
} AppInfo;

// 应用列表结果结构体，包含数组和长度
typedef struct {
    AppInfo* apps;
    int count;
} AppListResult;

NotificationResult* CallJavaGetNotification() {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }

    // 调用Java方法获取二维字符串数组
    jobjectArray jArray = (jobjectArray)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("getNotification"));
    if (jArray == NULL) {
        return NULL;
    }

    // 获取外层数组长度
    jsize outerLength = (*env)->GetArrayLength(env, jArray);
    if (outerLength == 0) {
        (*env)->DeleteLocalRef(env, jArray);
        NotificationResult* result = (NotificationResult*)malloc(sizeof(NotificationResult));
        result->notifications = NULL;
        result->count = 0;
        return result;
    }

    // 分配内存给结果结构体
    NotificationResult* result = (NotificationResult*)malloc(sizeof(NotificationResult));
    if (result == NULL) {
        (*env)->DeleteLocalRef(env, jArray);
        return NULL;
    }

    // 分配内存给通知数组
    result->notifications = (NotificationInfo*)malloc(outerLength * sizeof(NotificationInfo));
    if (result->notifications == NULL) {
        free(result);
        (*env)->DeleteLocalRef(env, jArray);
        return NULL;
    }

    result->count = outerLength;

    // 遍历外层数组，每个元素是一个字符串数组
    for (jsize i = 0; i < outerLength; i++) {
        // 获取内层字符串数组
        jobjectArray innerArray = (jobjectArray)(*env)->GetObjectArrayElement(env, jArray, i);
        if (innerArray == NULL) {
            // 如果某个元素为空，初始化所有字段为NULL
            result->notifications[i].packageName = NULL;
            result->notifications[i].id = NULL;
            result->notifications[i].tag = NULL;
            result->notifications[i].title = NULL;
            result->notifications[i].content = NULL;
            continue;
        }

        jsize innerLength = (*env)->GetArrayLength(env, innerArray);
        
        // 初始化结构体字段
        result->notifications[i].packageName = NULL;
        result->notifications[i].id = NULL;
        result->notifications[i].tag = NULL;
        result->notifications[i].title = NULL;
        result->notifications[i].content = NULL;

        // 提取5个字段（索引0-4）
        if (innerLength > 0) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 0);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->notifications[i].packageName = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 1) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 1);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->notifications[i].id = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 2) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 2);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->notifications[i].tag = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 3) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 3);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->notifications[i].title = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 4) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 4);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->notifications[i].content = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }

        (*env)->DeleteLocalRef(env, innerArray);
    }

    (*env)->DeleteLocalRef(env, jArray);
    return result;
}

// 释放通知结果内存
void FreeNotificationResult(NotificationResult* result) {
    if (result == NULL) {
        return;
    }
    if (result->notifications != NULL) {
        for (int i = 0; i < result->count; i++) {
            if (result->notifications[i].packageName != NULL) {
                free(result->notifications[i].packageName);
            }
            if (result->notifications[i].id != NULL) {
                free(result->notifications[i].id);
            }
            if (result->notifications[i].tag != NULL) {
                free(result->notifications[i].tag);
            }
            if (result->notifications[i].title != NULL) {
                free(result->notifications[i].title);
            }
            if (result->notifications[i].content != NULL) {
                free(result->notifications[i].content);
            }
        }
        free(result->notifications);
    }
    free(result);
}

AppListResult* CallJavaAppGetList(int includeSystemApps) {
    JNIEnv *env;
    int was_attached = get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }

    // 调用Java方法获取二维字符串数组，传入 boolean 参数
    jobjectArray jArray = (jobjectArray)(*env)->CallStaticObjectMethod(env, jniClass, getMethodID("appGetList"), includeSystemApps ? JNI_TRUE : JNI_FALSE);
    if (jArray == NULL) {
        return NULL;
    }

    // 获取外层数组长度
    jsize outerLength = (*env)->GetArrayLength(env, jArray);
    if (outerLength == 0) {
        (*env)->DeleteLocalRef(env, jArray);
        AppListResult* result = (AppListResult*)malloc(sizeof(AppListResult));
        result->apps = NULL;
        result->count = 0;
        return result;
    }

    // 分配内存给结果结构体
    AppListResult* result = (AppListResult*)malloc(sizeof(AppListResult));
    if (result == NULL) {
        (*env)->DeleteLocalRef(env, jArray);
        return NULL;
    }

    // 分配内存给应用数组
    result->apps = (AppInfo*)malloc(outerLength * sizeof(AppInfo));
    if (result->apps == NULL) {
        free(result);
        (*env)->DeleteLocalRef(env, jArray);
        return NULL;
    }

    result->count = outerLength;

    // 遍历外层数组，每个元素是一个字符串数组
    for (jsize i = 0; i < outerLength; i++) {
        // 获取内层字符串数组
        jobjectArray innerArray = (jobjectArray)(*env)->GetObjectArrayElement(env, jArray, i);
        if (innerArray == NULL) {
            // 如果某个元素为空，初始化所有字段为NULL
            result->apps[i].packageName = NULL;
            result->apps[i].appName = NULL;
            result->apps[i].versionName = NULL;
            result->apps[i].versionCode = NULL;
            result->apps[i].isSystemApp = NULL;
            result->apps[i].enabled = NULL;
            continue;
        }

        jsize innerLength = (*env)->GetArrayLength(env, innerArray);
        
        // 初始化结构体字段
        result->apps[i].packageName = NULL;
        result->apps[i].appName = NULL;
        result->apps[i].versionName = NULL;
        result->apps[i].versionCode = NULL;
        result->apps[i].isSystemApp = NULL;
        result->apps[i].enabled = NULL;

        // 提取6个字段（索引0-5）
        if (innerLength > 0) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 0);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->apps[i].packageName = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 1) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 1);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->apps[i].appName = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 2) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 2);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->apps[i].versionName = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 3) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 3);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->apps[i].versionCode = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 4) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 4);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->apps[i].isSystemApp = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }
        if (innerLength > 5) {
            jstring jStr = (jstring)(*env)->GetObjectArrayElement(env, innerArray, 5);
            if (jStr != NULL) {
                const char* cStr = (*env)->GetStringUTFChars(env, jStr, NULL);
                result->apps[i].enabled = strdup(cStr);
                (*env)->ReleaseStringUTFChars(env, jStr, cStr);
                (*env)->DeleteLocalRef(env, jStr);
            }
        }

        (*env)->DeleteLocalRef(env, innerArray);
    }

    (*env)->DeleteLocalRef(env, jArray);
    return result;
}

// 释放应用列表结果内存
void FreeAppListResult(AppListResult* result) {
    if (result == NULL) {
        return;
    }
    if (result->apps != NULL) {
        for (int i = 0; i < result->count; i++) {
            if (result->apps[i].packageName != NULL) {
                free(result->apps[i].packageName);
            }
            if (result->apps[i].appName != NULL) {
                free(result->apps[i].appName);
            }
            if (result->apps[i].versionName != NULL) {
                free(result->apps[i].versionName);
            }
            if (result->apps[i].versionCode != NULL) {
                free(result->apps[i].versionCode);
            }
            if (result->apps[i].isSystemApp != NULL) {
                free(result->apps[i].isSystemApp);
            }
            if (result->apps[i].enabled != NULL) {
                free(result->apps[i].enabled);
            }
        }
        free(result->apps);
    }
    free(result);
}
// Native previews return a command status instead of leaving a JNI exception pending.
int CallJavaVdisplayPreview(int id, int command, int a, int b, const jchar *text, int len) {
    JNIEnv *env; get_jni_env(&env);
    if (!env) return 0;
    jstring str = (*env)->NewString(env, text, len);
    if (!str) { (*env)->ExceptionClear(env); return 0; }
    jboolean ok = (*env)->CallStaticBooleanMethod(env, jniClass, getMethodID("vdisplayPreview"), id, command, a, b, str);
    (*env)->DeleteLocalRef(env, str);
    if ((*env)->ExceptionCheck(env)) { (*env)->ExceptionDescribe(env); (*env)->ExceptionClear(env); return 0; }
    return ok == JNI_TRUE;
}

int CallJavaNativeOverlay(int kind,int id,int op,const jchar *payload,int length) {
    JNIEnv *env; get_jni_env(&env);
    if (!env) return 0;
    jstring str=(*env)->NewString(env,payload,length);
    if (!str) { (*env)->ExceptionClear(env); return 0; }
    jint result=(*env)->CallStaticIntMethod(env,jniClass,getMethodID("nativeOverlay"),kind,id,op,str);
    (*env)->DeleteLocalRef(env,str);
    if ((*env)->ExceptionCheck(env)) { (*env)->ExceptionDescribe(env); (*env)->ExceptionClear(env); return 0; }
    return result;
}

int CallJavaTouchDisplayInfo(int id,int *info,char *uid,int capacity) {
    JNIEnv *env;get_jni_env(&env);if(!env)return 0;
    jstring r=(jstring)(*env)->CallStaticObjectMethod(env,jniClass,getMethodID("touchDisplayInfo"),id);
    if((*env)->ExceptionCheck(env)){(*env)->ExceptionClear(env);return 0;}if(!r)return 0;
    const char *v=(*env)->GetStringUTFChars(env,r,NULL);int n=0,ok=0;
    if(v && sscanf(v,"%d,%d,%d%n",info,info+1,info+2,&n)==3 && v[n]=='\n' && info[0]>0 && info[1]>0 && info[2]>=0 && info[2]<4 && strlen(v+n+1)>0 && strlen(v+n+1)<(size_t)capacity){strcpy(uid,v+n+1);ok=1;}
    if(v)(*env)->ReleaseStringUTFChars(env,r,v);(*env)->DeleteLocalRef(env,r);if((*env)->ExceptionCheck(env))(*env)->ExceptionClear(env);return ok;
}
int CallJavaTouchDisplayBinding(const char *port,const char *uid,int add) {
    JNIEnv *env;get_jni_env(&env);if(!env)return 0;
    jstring p=(*env)->NewStringUTF(env,port),u=(*env)->NewStringUTF(env,uid);jboolean ok=JNI_FALSE;
    if(p&&u)ok=(*env)->CallStaticBooleanMethod(env,jniClass,getMethodID("touchDisplayBinding"),p,u,add?JNI_TRUE:JNI_FALSE);
    if(p)(*env)->DeleteLocalRef(env,p);if(u)(*env)->DeleteLocalRef(env,u);
    if((*env)->ExceptionCheck(env)){(*env)->ExceptionClear(env);return 0;}return ok==JNI_TRUE;
}
int CallJavaTouchDeviceDisplay(const char *name) {
    JNIEnv *env;get_jni_env(&env);if(!env)return -1;jstring n=(*env)->NewStringUTF(env,name);if(!n){(*env)->ExceptionClear(env);return -1;}
    jint id=(*env)->CallStaticIntMethod(env,jniClass,getMethodID("touchDeviceDisplay"),n);(*env)->DeleteLocalRef(env,n);
    if((*env)->ExceptionCheck(env)){(*env)->ExceptionClear(env);return -1;}return id;
}
