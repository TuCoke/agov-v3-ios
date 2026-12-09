#include <jni.h>
#include <string.h>
#include <unistd.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/wait.h>
#include <libgen.h>
#include "_cgo_export.h"
#ifndef AUTOGO_VDISPLAY_SERVICE_H
#define AUTOGO_VDISPLAY_SERVICE_H
#include <errno.h>
#include <fcntl.h>
#include <grp.h>
#include <limits.h>
#include <signal.h>
#include <sys/stat.h>
#include <sys/syscall.h>

// Serialized by VirtualDisplayService's Java monitor. No credential change in
// the root process: the freshly forked child drops identity and immediately execs.
static pid_t ag_vdisplay_pid = -1;
static int ag_vdisplay_owner_fd = -1;
static char ag_vdisplay_dir[PATH_MAX];
static char ag_vdisplay_dex[PATH_MAX];

static void ag_vdisplay_stop(void) {
    if (ag_vdisplay_owner_fd >= 0) { close(ag_vdisplay_owner_fd); ag_vdisplay_owner_fd = -1; }
    if (ag_vdisplay_pid > 0) {
        int status;
        pid_t result;
        do { result = waitpid(ag_vdisplay_pid, &status, WNOHANG); } while (result < 0 && errno == EINTR);
        if (result == 0) {
            kill(ag_vdisplay_pid, SIGKILL);
            while (waitpid(ag_vdisplay_pid, &status, 0) < 0 && errno == EINTR) { }
        }
        ag_vdisplay_pid = -1;
    }
    if (ag_vdisplay_dex[0]) { unlink(ag_vdisplay_dex); ag_vdisplay_dex[0] = 0; }
    if (ag_vdisplay_dir[0]) { rmdir(ag_vdisplay_dir); ag_vdisplay_dir[0] = 0; }
}

JNIEXPORT void JNICALL Java_com_autogo_GoJni_stopVirtualDisplayService(JNIEnv *env, jclass cls) {
    (void)env; (void)cls;
    ag_vdisplay_stop();
}

JNIEXPORT jboolean JNICALL Java_com_autogo_GoJni_startVirtualDisplayService(
        JNIEnv *env, jclass cls, jstring serviceName, jstring dexPath) {
    (void)cls;
    if (getuid() != 0 || !serviceName || !dexPath) return JNI_FALSE;
    const char *name = (*env)->GetStringUTFChars(env, serviceName, NULL);
    if (!name) return JNI_FALSE;
    const char *source = (*env)->GetStringUTFChars(env, dexPath, NULL);
    if (!source) { (*env)->ReleaseStringUTFChars(env, serviceName, name); return JNI_FALSE; }
    int input = -1, output = -1, owner[2] = {-1, -1}, devnull = -1;
    int success = 0;
    char classpath[PATH_MAX + 32];
    ag_vdisplay_stop();
    input = open(source, O_RDONLY | O_CLOEXEC);
    if (input < 0) goto done;
    strcpy(ag_vdisplay_dir, "/data/local/tmp/autogo-vdisplay-XXXXXX");
    if (!mkdtemp(ag_vdisplay_dir)) { ag_vdisplay_dir[0] = 0; goto done; }
    snprintf(ag_vdisplay_dex, sizeof(ag_vdisplay_dex), "%s/classes.dex", ag_vdisplay_dir);
    output = open(ag_vdisplay_dex, O_WRONLY | O_CREAT | O_EXCL | O_CLOEXEC, 0600);
    if (output < 0) goto done;
    char buffer[16384];
    for (;;) {
        ssize_t n = read(input, buffer, sizeof(buffer));
        if (n < 0 && errno == EINTR) continue;
        if (n < 0) goto done;
        if (n == 0) break;
        for (ssize_t at = 0; at < n;) {
            ssize_t written = write(output, buffer + at, (size_t)(n - at));
            if (written < 0 && errno == EINTR) continue;
            if (written <= 0) goto done;
            at += written;
        }
    }
    // Helper can remove its temporary DEX and directory even if root is killed.
    if (fchown(output, 2000, 2000) || fchmod(output, 0444)
            || chown(ag_vdisplay_dir, 2000, 2000) || chmod(ag_vdisplay_dir, 0700)) goto done;
    close(output); output = -1;
    close(input); input = -1;
    if (syscall(SYS_pipe2, owner, O_CLOEXEC) < 0) goto done;
    devnull = open("/dev/null", O_RDWR | O_CLOEXEC);
    if (devnull < 0) goto done;
    snprintf(classpath, sizeof(classpath), "-Djava.class.path=%s", ag_vdisplay_dex);
#if defined(__LP64__)
    const char *app = "/system/bin/app_process64";
#else
    const char *app = "/system/bin/app_process32";
#endif
    char *const argv[] = {(char *)app, classpath, "/", "com.autogo.binder.Main",
                          (char *)name, ag_vdisplay_dex, NULL};
    extern char **environ;
    pid_t child = fork();
    if (child < 0) goto done;
    if (child == 0) {
        close(owner[1]);
        if (dup2(owner[0], STDIN_FILENO) < 0 || dup2(devnull, STDOUT_FILENO) < 0) _exit(126);
        if (owner[0] != STDIN_FILENO) close(owner[0]);
        if (devnull > STDERR_FILENO) close(devnull);
        // Raw syscalls avoid libc's multi-thread credential propagation after fork.
        if (syscall(SYS_setgroups, 0, NULL) || syscall(SYS_setresgid, 2000, 2000, 2000)
                || syscall(SYS_setresuid, 2000, 2000, 2000)) _exit(126);
        execve(app, argv, environ);
        _exit(127);
    }
    ag_vdisplay_pid = child;
    ag_vdisplay_owner_fd = owner[1]; owner[1] = -1;
    success = 1;
done:
    if (input >= 0) close(input);
    if (output >= 0) close(output);
    if (owner[0] >= 0) close(owner[0]);
    if (owner[1] >= 0) close(owner[1]);
    if (devnull >= 0) close(devnull);
    if (!success) ag_vdisplay_stop();
    (*env)->ReleaseStringUTFChars(env, dexPath, source);
    (*env)->ReleaseStringUTFChars(env, serviceName, name);
    return success ? JNI_TRUE : JNI_FALSE;
}
#endif


JavaVM *jvm;

// 全局变量存储ImageReader相关的类引用和方法ID
static jclass imageReaderClass = NULL;
static jclass imageClass = NULL;
static jclass planeClass = NULL;
static jclass bufferClass = NULL;

// Bitmap相关的全局变量
static jclass bitmapClass = NULL;
static jmethodID getWidthMethod = NULL;
static jmethodID getHeightMethod = NULL;
static jmethodID getPixelsMethod = NULL;

// ImageReader相关方法ID
static jmethodID acquireLatestImageMethod = NULL;
static jmethodID getPlanesMethod = NULL;
static jmethodID getBufferMethod = NULL;
static jmethodID remainingMethod = NULL;
static jmethodID getWidthMethod_Image = NULL;
static jmethodID getHeightMethod_Image = NULL;
static jmethodID getPixelStrideMethod = NULL;
static jmethodID getRowStrideMethod = NULL;
static jmethodID getMethod = NULL;
static jmethodID closeMethod = NULL;
static jmethodID positionMethod, duplicateMethod, recycleMethod;

JNIEXPORT jint JNICALL JNI_OnLoad(JavaVM *vm, void *reserved)
{
    jvm = vm;

    JNIEnv *env;
    if ((*vm)->GetEnv(vm, (void**)&env, JNI_VERSION_1_6) != JNI_OK) {
        return JNI_ERR;
    }

    return JNI_VERSION_1_6;
}

void JNICALL Java_com_autogo_GoJni_GoMain(JNIEnv *env, jobject obj) {
    // 预先获取ImageReader相关的类引用和方法ID，并进行完整验证
    
    // 1. 获取ImageReader类
    jclass localImageReaderClass = (*env)->FindClass(env, "android/media/ImageReader");
    if (localImageReaderClass == NULL) {
        printf("ERROR: Failed to find ImageReader class\n");
        exit(1);
    }
    imageReaderClass = (*env)->NewGlobalRef(env, localImageReaderClass);
    (*env)->DeleteLocalRef(env, localImageReaderClass);
    if (imageReaderClass == NULL) {
        printf("ERROR: Failed to create global reference for ImageReader class\n");
        exit(1);
    }
    
    // 获取ImageReader的方法ID
    acquireLatestImageMethod = (*env)->GetMethodID(env, imageReaderClass, "acquireLatestImage", "()Landroid/media/Image;");
    if (acquireLatestImageMethod == NULL) {
        printf("ERROR: Failed to get acquireLatestImage method ID\n");
        exit(1);
    }

    // 2. 获取Image类
    jclass localImageClass = (*env)->FindClass(env, "android/media/Image");
    if (localImageClass == NULL) {
        printf("ERROR: Failed to find Image class\n");
        exit(1);
    }
    imageClass = (*env)->NewGlobalRef(env, localImageClass);
    (*env)->DeleteLocalRef(env, localImageClass);
    if (imageClass == NULL) {
        printf("ERROR: Failed to create global reference for Image class\n");
        exit(1);
    }
    
    // 获取Image的方法ID
    getPlanesMethod = (*env)->GetMethodID(env, imageClass, "getPlanes", "()[Landroid/media/Image$Plane;");
    if (getPlanesMethod == NULL) {
        printf("ERROR: Failed to get getPlanes method ID\n");
        exit(1);
    }
    
    getWidthMethod_Image = (*env)->GetMethodID(env, imageClass, "getWidth", "()I");
    if (getWidthMethod_Image == NULL) {
        printf("ERROR: Failed to get getWidth method ID\n");
        exit(1);
    }
    
    getHeightMethod_Image = (*env)->GetMethodID(env, imageClass, "getHeight", "()I");
    if (getHeightMethod_Image == NULL) {
        printf("ERROR: Failed to get getHeight method ID\n");
        exit(1);
    }
    
    closeMethod = (*env)->GetMethodID(env, imageClass, "close", "()V");
    if (closeMethod == NULL) {
        printf("ERROR: Failed to get close method ID\n");
        exit(1);
    }

    // 3. 获取Image.Plane类
    jclass localPlaneClass = (*env)->FindClass(env, "android/media/Image$Plane");
    if (localPlaneClass == NULL) {
        printf("ERROR: Failed to find Image$Plane class\n");
        exit(1);
    }
    planeClass = (*env)->NewGlobalRef(env, localPlaneClass);
    (*env)->DeleteLocalRef(env, localPlaneClass);
    if (planeClass == NULL) {
        printf("ERROR: Failed to create global reference for Image$Plane class\n");
        exit(1);
    }
    
    // 获取Plane的方法ID
    getBufferMethod = (*env)->GetMethodID(env, planeClass, "getBuffer", "()Ljava/nio/ByteBuffer;");
    if (getBufferMethod == NULL) {
        printf("ERROR: Failed to get getBuffer method ID\n");
        exit(1);
    }
    
    getPixelStrideMethod = (*env)->GetMethodID(env, planeClass, "getPixelStride", "()I");
    if (getPixelStrideMethod == NULL) {
        printf("ERROR: Failed to get getPixelStride method ID\n");
        exit(1);
    }
    
    getRowStrideMethod = (*env)->GetMethodID(env, planeClass, "getRowStride", "()I");
    if (getRowStrideMethod == NULL) {
        printf("ERROR: Failed to get getRowStride method ID\n");
        exit(1);
    }

    // 4. 获取ByteBuffer类
    jclass localBufferClass = (*env)->FindClass(env, "java/nio/ByteBuffer");
    if (localBufferClass == NULL) {
        printf("ERROR: Failed to find ByteBuffer class\n");
        exit(1);
    }
    bufferClass = (*env)->NewGlobalRef(env, localBufferClass);
    (*env)->DeleteLocalRef(env, localBufferClass);
    if (bufferClass == NULL) {
        printf("ERROR: Failed to create global reference for ByteBuffer class\n");
        exit(1);
    }
    
    // 获取ByteBuffer的方法ID
    remainingMethod = (*env)->GetMethodID(env, bufferClass, "remaining", "()I");
    if (remainingMethod == NULL) {
        printf("ERROR: Failed to get remaining method ID\n");
        exit(1);
    }
    
    getMethod = (*env)->GetMethodID(env, bufferClass, "get", "([BII)Ljava/nio/ByteBuffer;");
    if (getMethod == NULL) {
        printf("ERROR: Failed to get get method ID\n");
        exit(1);
    }

    // 5. 获取Bitmap类和方法ID
    jclass localBitmapClass = (*env)->FindClass(env, "android/graphics/Bitmap");
    if (localBitmapClass == NULL) {
        printf("ERROR: Failed to find Bitmap class\n");
        exit(1);
    }
    bitmapClass = (*env)->NewGlobalRef(env, localBitmapClass);
    (*env)->DeleteLocalRef(env, localBitmapClass);
    if (bitmapClass == NULL) {
        printf("ERROR: Failed to create global reference for Bitmap class\n");
        exit(1);
    }
    
    // 获取Bitmap的方法ID
    getWidthMethod = (*env)->GetMethodID(env, bitmapClass, "getWidth", "()I");
    if (getWidthMethod == NULL) {
        printf("ERROR: Failed to get Bitmap.getWidth method ID\n");
        exit(1);
    }
    
    getHeightMethod = (*env)->GetMethodID(env, bitmapClass, "getHeight", "()I");
    if (getHeightMethod == NULL) {
        printf("ERROR: Failed to get Bitmap.getHeight method ID\n");
        exit(1);
    }
    
    getPixelsMethod = (*env)->GetMethodID(env, bitmapClass, "getPixels", "([IIIIIII)V");
    if (getPixelsMethod == NULL) {
        printf("ERROR: Failed to get Bitmap.getPixels method ID\n");
        exit(1);
    }

    // Root retains the DEX for a possible later virtual-display service start.
    // The packaged launcher removes it when the script exits.
    if (getuid() != 0) {
        const char *path = getenv("APPRUNPATH");
        if (path != NULL) {
            char dexPath[PATH_MAX];
            int n = snprintf(dexPath, sizeof(dexPath), "%s.dex", path);
            if (n > 0 && n < sizeof(dexPath)) remove(dexPath);
        }
    }

    positionMethod = (*env)->GetMethodID(env, bufferClass, "position", "()I");
    duplicateMethod = (*env)->GetMethodID(env, bufferClass, "duplicate", "()Ljava/nio/ByteBuffer;");
    recycleMethod = (*env)->GetMethodID(env, bitmapClass, "recycle", "()V");
    if (!positionMethod || !duplicateMethod || !recycleMethod) return;
    GoMain();
}

#include "AutoGo/core/screen_frame_store.h"


void JNICALL Java_com_autogo_GoJni_ProcessH264Stream(JNIEnv *env, jobject obj, jint displayId, jbyteArray data){
    // 参数有效性检查
    if (data == NULL) {
        return;
    }

    // 获取数组长度
    jint dataLength = (*env)->GetArrayLength(env, data);
    if (dataLength <= 0) {
        return;
    }

    // 获取数组元素指针
    // 注意：使用JNI_ABORT模式，表示只读取不回写（优化性能）
    jbyte* tempData= (*env)->GetByteArrayElements(env, data, NULL);
    if (tempData == NULL) {
        return;
    }

    // 调用Go函数处理H264数据（带displayId标识屏幕来源）
    WriteH264Stream((int)displayId, tempData, (int)dataLength);

    // 释放数组元素
    // JNI_ABORT: 只释放内存，不回写修改（因为我们只读取）
    (*env)->ReleaseByteArrayElements(env, data, tempData, JNI_ABORT);
}

// 音频流处理（AAC编码数据）
void JNICALL Java_com_autogo_GoJni_ProcessAudioStream(JNIEnv *env, jobject obj, jbyteArray data, jlong pts, jboolean isConfig){
    // 参数有效性检查
    if (data == NULL) {
        return;
    }

    // 获取数组长度
    jint dataLength = (*env)->GetArrayLength(env, data);
    if (dataLength <= 0) {
        return;
    }

    // 获取数组元素指针
    jbyte* tempData = (*env)->GetByteArrayElements(env, data, NULL);
    if (tempData == NULL) {
        return;
    }

    // 调用Go函数处理音频数据
    WriteAudioStream(tempData, (int)dataLength, (long long)pts, isConfig ? 1 : 0);

    // 释放数组元素
    (*env)->ReleaseByteArrayElements(env, data, tempData, JNI_ABORT);
}

void JNICALL Java_com_autogo_GoJni_AlertCallback(JNIEnv *env, jobject obj, jint i){
    AlertCallback(i);
}


JNIEXPORT void JNICALL Java_com_autogo_GoJni_VdisplayPreviewEvent(JNIEnv *env, jclass cls, jint id, jint action, jint x, jint y) {
    (void)env; (void)cls;
    VdisplayPreviewEvent(id, action, x, y);
}
