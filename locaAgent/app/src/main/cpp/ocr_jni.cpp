// 把 libppocr.so 的 C 接口包成 JNI,给 APK 的 Java 侧用。
//
// 【为什么需要这一层】libppocr.so 导出的是普通 C 函数(ppocr_load / ppocr_detect),
// 本来是给 Go 内核走 cgo 调的。Java 调不了裸 C 函数,必须有个 JNI 符号做桥。
//
// 【为什么要在 APK 里做 OCR】免电脑激活要读系统「与设备配对」框里的 6 位码,
// 而那个码只能在那个框还在屏幕上时用 —— 任何会抢焦点的输入方式都会让配对作废
// (见 shot/ShotService 的注释)。录屏 + 自己认字是唯一不打断它的办法。
//
// 编译(不走 AGP,和内核一样直接用 NDK clang):见 build-ocrjni.ps1

#include <jni.h>
#include <android/bitmap.h>
#include <android/log.h>
#include <stdlib.h>
#include <string.h>

#define LOGI(...) __android_log_print(ANDROID_LOG_INFO, "GomatonOcr", __VA_ARGS__)
#define LOGW(...) __android_log_print(ANDROID_LOG_WARN, "GomatonOcr", __VA_ARGS__)

#include <dlfcn.h>

// 【为什么用 dlopen 而不是直接链接 libppocr】libppocr.so **没有 SONAME**
// (readelf -d 看得到:只有 libopencv_java4 有)。没有 SONAME 的库从 data 目录
// System.load 进来之后,链接器记的是它的完整路径而不是 "libppocr.so";
// 于是 APK lib 目录里的 libocrjni.so 按 DT_NEEDED 名字去找就会失败:
//   dlopen failed: library "libppocr.so" not found ... in namespace clns-4
// 真机上实测就是这么炸的。
// 改成运行时按【绝对路径】dlopen + dlsym,既绕开 SONAME 的问题,也不用把那 20MB
// 的 so 再往 jniLibs 里复制一份(assets 里已经有一份给内核用了)。
static int   (*p_load)(const char*, const char*, const char*, const char*, int) = 0;
static char* (*p_detect)(const unsigned char*, int, int) = 0;
static void  (*p_free)(char*) = 0;
static void  (*p_close)() = 0;

extern "C" JNIEXPORT jboolean JNICALL
Java_com_gomaton_local_shot_Ocr_nOpen(JNIEnv* env, jclass, jstring soPath)
{
    // 【历史坑,留个记号】libppocr 以前是用 -fopenmp -static-openmp 编的,静态链了
    // LLVM 的 libomp。那个运行时在【应用身份】下初始化 CPU 亲和性时断言失败、直接 abort:
    //   __kmp_do_middle_initialize → __kmp_affinity_initialize
    //     → __kmp_aux_affinity_initialize → __kmp_create_affinity_none_places
    //       → __kmp_debug_assert → __kmp_fatal → abort
    // 2026-09-26 真机(小米 12S Pro / HyperOS)实测 ppocr_detect 必崩,和图片大小无关;
    // 同一个库在 Go 内核里没事,因为内核是 shell 身份(uid 2000)。
    // KMP_AFFINITY=disabled 也救不了:机器被判"亲和性不可用"时 libomp 会把类型强制改成
    // affinity_none,照样走进那个断言 —— 所以这里不要再去试环境变量那条路。
    // 【真正的修法在 agent/ppocr/native/build.bat】:改用 ncnn 自带的 simpleomp,
    // 彻底不链 libomp(现在 .so 里 __kmp_ 符号数为 0)。
    const char* path = env->GetStringUTFChars(soPath, 0);
    void* h = dlopen(path, RTLD_NOW | RTLD_GLOBAL);
    if (!h) { LOGW("dlopen %s 失败: %s", path, dlerror()); env->ReleaseStringUTFChars(soPath, path); return JNI_FALSE; }
    env->ReleaseStringUTFChars(soPath, path);

    p_load   = (int(*)(const char*,const char*,const char*,const char*,int)) dlsym(h, "ppocr_load");
    p_detect = (char*(*)(const unsigned char*,int,int))                      dlsym(h, "ppocr_detect");
    p_free   = (void(*)(char*))                                              dlsym(h, "ppocr_free");
    p_close  = (void(*)())                                                   dlsym(h, "ppocr_close");
    if (!p_load || !p_detect || !p_free) { LOGW("dlsym 少符号"); return JNI_FALSE; }
    LOGI("libppocr 符号已就位");
    return JNI_TRUE;
}

#define ppocr_load   p_load
#define ppocr_detect p_detect
#define ppocr_free   p_free
#define ppocr_close  p_close

extern "C" JNIEXPORT jint JNICALL
Java_com_gomaton_local_shot_Ocr_nLoad(JNIEnv* env, jclass,
                                      jstring detParam, jstring detBin,
                                      jstring recParam, jstring recBin, jint targetSize)
{
    const char* dp = env->GetStringUTFChars(detParam, 0);
    const char* db = env->GetStringUTFChars(detBin, 0);
    const char* rp = env->GetStringUTFChars(recParam, 0);
    const char* rb = env->GetStringUTFChars(recBin, 0);
    int rc = ppocr_load(dp, db, rp, rb, targetSize);
    LOGI("ppocr_load rc=%d", rc);
    env->ReleaseStringUTFChars(detParam, dp);
    env->ReleaseStringUTFChars(detBin, db);
    env->ReleaseStringUTFChars(recParam, rp);
    env->ReleaseStringUTFChars(recBin, rb);
    return rc;
}

/**
 * 直接吃一张 Bitmap,省掉 Java 侧那次 int[] 拷贝(整屏 1440x3200 是 18MB,拷两遍很肉疼)。
 * 【只收 ARGB_8888】其它格式直接返回 null,别猜着解 —— 猜错了得到的是一张彩色噪声,
 * OCR 什么都认不出来,而且完全看不出是格式的问题。
 */
extern "C" JNIEXPORT jstring JNICALL
Java_com_gomaton_local_shot_Ocr_nDetect(JNIEnv* env, jclass, jobject bmp)
{
    AndroidBitmapInfo info;
    if (AndroidBitmap_getInfo(env, bmp, &info) != ANDROID_BITMAP_RESULT_SUCCESS) {
        LOGW("取不到 Bitmap 信息"); return 0;
    }
    if (info.format != ANDROID_BITMAP_FORMAT_RGBA_8888) {
        LOGW("Bitmap 不是 ARGB_8888(format=%d)", info.format); return 0;
    }

    void* pixels = 0;
    if (AndroidBitmap_lockPixels(env, bmp, &pixels) != ANDROID_BITMAP_RESULT_SUCCESS) {
        LOGW("锁不住 Bitmap"); return 0;
    }

    const int w = (int)info.width, h = (int)info.height;
    unsigned char* rgb = (unsigned char*)malloc((size_t)w * h * 3);
    if (!rgb) { AndroidBitmap_unlockPixels(env, bmp); return 0; }

    // RGBA_8888 在内存里的字节序就是 R,G,B,A;按行走,因为 stride 可能大于 width*4。
    for (int y = 0; y < h; y++) {
        const unsigned char* src = (const unsigned char*)pixels + (size_t)y * info.stride;
        unsigned char* dst = rgb + (size_t)y * w * 3;
        for (int x = 0; x < w; x++) {
            dst[x * 3 + 0] = src[x * 4 + 0];
            dst[x * 3 + 1] = src[x * 4 + 1];
            dst[x * 3 + 2] = src[x * 4 + 2];
        }
    }
    AndroidBitmap_unlockPixels(env, bmp);

    char* json = ppocr_detect(rgb, w, h);
    free(rgb);
    if (!json) { LOGW("ppocr_detect 返回空"); return 0; }
    jstring out = env->NewStringUTF(json);
    ppocr_free(json);
    return out;
}

extern "C" JNIEXPORT void JNICALL
Java_com_gomaton_local_shot_Ocr_nClose(JNIEnv*, jclass) { if (p_close) ppocr_close(); }
