#include <jni.h>
#include <string.h>
#include <unistd.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/wait.h>
#include <libgen.h>
#include "_cgo_export.h"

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

    char dexPath[256];
    snprintf(dexPath, sizeof(dexPath), "%s.dex", getenv("APPRUNPATH"));

    if (getuid() == 0 && getenv("BINDERID") == NULL)//调试模式
    {
        system("pkill -f 'com.autogo.binder.Main 1000binder'");
        pid_t pid = fork();
        if (pid == 0)
        {
            setuid(2000);
            system("nohup app_process -Djava.class.path=/data/local/tmp/autogo.dex / com.autogo.binder.Main 1000binder > /dev/null 2>&1 &");

            exit(0); // 子进程完成启动后立即退出
        } else if (pid > 0) {
            waitpid(pid, NULL, 0);
        }
        setenv("BINDERID", "1000binder", 1);
    }else{
        remove(dexPath);
    }

    GoMain();
}

// 新的JNI函数：直接处理ImageReader对象
void JNICALL Java_com_autogo_GoJni_ProcessImageReader(JNIEnv *env, jobject obj, jint displayId, jobject imageReader) {
    if (imageReader == NULL) {
        return;
    }

    // 调用acquireLatestImage获取Image对象
    jobject image = (*env)->CallObjectMethod(env, imageReader, acquireLatestImageMethod);
    if (image == NULL) {
        return;
    }

    // 获取planes数组
    jobjectArray planes = (jobjectArray)(*env)->CallObjectMethod(env, image, getPlanesMethod);
    if (planes == NULL) {
        // 释放Image对象
        (*env)->CallVoidMethod(env, image, closeMethod);
        (*env)->DeleteLocalRef(env, image);
        return;
    }

    // 获取第一个plane
    jobject plane = (*env)->GetObjectArrayElement(env, planes, 0);
    if (plane == NULL) {
        // 释放Image对象
        (*env)->CallVoidMethod(env, image, closeMethod);
        (*env)->DeleteLocalRef(env, planes);
        (*env)->DeleteLocalRef(env, image);
        return;
    }

    // 获取ByteBuffer
    jobject buffer = (*env)->CallObjectMethod(env, plane, getBufferMethod);
    if (buffer == NULL) {
        // 释放Image对象
        (*env)->CallVoidMethod(env, image, closeMethod);
        (*env)->DeleteLocalRef(env, plane);
        (*env)->DeleteLocalRef(env, planes);
        (*env)->DeleteLocalRef(env, image);
        return;
    }

    // 获取数据长度
    jint dataLength = (*env)->CallIntMethod(env, buffer, remainingMethod);

    // 获取Image的尺寸信息
    jint width = (*env)->CallIntMethod(env, image, getWidthMethod_Image);
    jint height = (*env)->CallIntMethod(env, image, getHeightMethod_Image);

    // 获取Plane的stride信息
    jint pixelStride = (*env)->CallIntMethod(env, plane, getPixelStrideMethod);
    jint rowStride = (*env)->CallIntMethod(env, plane, getRowStrideMethod);
    jint rowPadding = rowStride - pixelStride * width;
    jint bitmapWidth = width + rowPadding / pixelStride;

    // 使用正确的方式获取ByteBuffer数据
    // 方法1：尝试使用GetDirectBufferAddress（如果可用）
    void* bufferAddress = (*env)->GetDirectBufferAddress(env, buffer);
    
    if (bufferAddress != NULL) {
        // 直接缓冲区，可以直接访问内存
        WriteBitmap(displayId, (int)bitmapWidth, (int)height, bufferAddress, (int)dataLength);
    } else {
        // 非直接缓冲区，需要复制数据
        // 创建临时数组来存储数据
        jbyteArray tempArray = (*env)->NewByteArray(env, dataLength);
        if (tempArray == NULL) {
            // 释放Image对象
            (*env)->CallVoidMethod(env, image, closeMethod);
            (*env)->DeleteLocalRef(env, buffer);
            (*env)->DeleteLocalRef(env, plane);
            (*env)->DeleteLocalRef(env, planes);
            (*env)->DeleteLocalRef(env, image);
            return;
        }
        
        // 调用get方法复制数据到数组
        (*env)->CallObjectMethod(env, buffer, getMethod, tempArray, 0, dataLength);
        
        // 获取数组元素指针
        jbyte* tempData = (*env)->GetByteArrayElements(env, tempArray, NULL);
        if (tempData == NULL) {
            // 释放Image对象
            (*env)->CallVoidMethod(env, image, closeMethod);
            (*env)->DeleteLocalRef(env, tempArray);
            (*env)->DeleteLocalRef(env, buffer);
            (*env)->DeleteLocalRef(env, plane);
            (*env)->DeleteLocalRef(env, planes);
            (*env)->DeleteLocalRef(env, image);
            return;
        }
        
        // 调用Go函数
        WriteBitmap(displayId, (int)bitmapWidth, (int)height, tempData, (int)dataLength);
        
        // 释放资源
        (*env)->ReleaseByteArrayElements(env, tempArray, tempData, 0);
        (*env)->DeleteLocalRef(env, tempArray);
    }

    // 释放Image资源
    (*env)->CallVoidMethod(env, image, closeMethod);

    // 清理所有本地引用
    (*env)->DeleteLocalRef(env, buffer);
    (*env)->DeleteLocalRef(env, plane);
    (*env)->DeleteLocalRef(env, planes);
    (*env)->DeleteLocalRef(env, image);
}

void JNICALL Java_com_autogo_GoJni_ProcessBitmap(JNIEnv *env, jobject obj, jint displayId, jobject bitmap) {
    // 获取Bitmap的宽度和高度
    jint width = (*env)->CallIntMethod(env, bitmap, getWidthMethod);
    jint height = (*env)->CallIntMethod(env, bitmap, getHeightMethod);

    // 创建像素数组
    jintArray pixelArray = (*env)->NewIntArray(env, width * height);
    if (pixelArray == NULL) {
        return;
    }

    // 调用getPixels方法填充数组
    (*env)->CallVoidMethod(env, bitmap, getPixelsMethod, pixelArray, 0, width, 0, 0, width, height);

    // 获取数组元素
    jint *pixels = (*env)->GetIntArrayElements(env, pixelArray, NULL);
    if (pixels == NULL) {
        (*env)->DeleteLocalRef(env, pixelArray);
        return;
    }

    // 计算数据大小
    int dataLength = width * height * 4; // 每个像素4字节

    // 创建新的RGBA缓冲区
    unsigned char *rgbaBuffer = (unsigned char *)malloc(dataLength);
    if (rgbaBuffer == NULL) {
        (*env)->ReleaseIntArrayElements(env, pixelArray, pixels, JNI_ABORT);
        (*env)->DeleteLocalRef(env, pixelArray);
        return;
    }

    // BGRA 到 RGBA 的转换
    for (int i = 0; i < width * height; i++) {
        uint32_t pixel = (uint32_t)pixels[i];
        // Android ARGB_8888 实际内存布局是 BGRA (小端序)
        unsigned char b = pixel & 0xFF;         // 蓝色在最低字节
        unsigned char g = (pixel >> 8) & 0xFF;  // 绿色在第二字节
        unsigned char r = (pixel >> 16) & 0xFF; // 红色在第三字节
        unsigned char a = (pixel >> 24) & 0xFF; // Alpha在最高字节

        // 转换为RGBA格式
        int idx = i * 4;
        rgbaBuffer[idx]     = r; // 红色放在第一位
        rgbaBuffer[idx + 1] = g; // 绿色放在第二位
        rgbaBuffer[idx + 2] = b; // 蓝色放在第三位
        rgbaBuffer[idx + 3] = a; // Alpha放在第四位
    }

    // 调用WriteBitmap函数，传递转换后的RGBA数据
    WriteBitmap(displayId, width, height, rgbaBuffer, dataLength);

    // 释放资源
    free(rgbaBuffer);
    (*env)->ReleaseIntArrayElements(env, pixelArray, pixels, JNI_ABORT);
    (*env)->DeleteLocalRef(env, pixelArray);
}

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

void JNICALL Java_com_autogo_GoJni_FloatwinPatch(JNIEnv *env, jobject obj){
    FloatwinPatch();
}