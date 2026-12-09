//go:build android

#include "plugin.h"
#include <jni.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/stat.h>
#include <fcntl.h>
#include <errno.h>
#include <dirent.h>

// 引用core包中的全局JavaVM和JNI环境获取函数
extern JavaVM *jvm;
extern int get_jni_env(JNIEnv **env);


// 获取Java类签名
static char* get_class_signature(const char* class_name) {
    if (class_name == NULL) return strdup("V");
    
    // 基本类型
    if (strcmp(class_name, "int") == 0) return strdup("I");
    if (strcmp(class_name, "long") == 0) return strdup("J");
    if (strcmp(class_name, "short") == 0) return strdup("S");
    if (strcmp(class_name, "byte") == 0) return strdup("B");
    if (strcmp(class_name, "char") == 0) return strdup("C");
    if (strcmp(class_name, "float") == 0) return strdup("F");
    if (strcmp(class_name, "double") == 0) return strdup("D");
    if (strcmp(class_name, "boolean") == 0) return strdup("Z");
    if (strcmp(class_name, "void") == 0) return strdup("V");
    
    // 对象类型
    size_t len = strlen(class_name);
    char* signature = (char*)malloc(len + 3);
    signature[0] = 'L';
    strcpy(signature + 1, class_name);
    for (size_t i = 1; i < len + 1; i++) {
        if (signature[i] == '.') signature[i] = '/';
    }
    signature[len + 1] = ';';
    signature[len + 2] = '\0';
    
    return signature;
}

// 根据参数类型推断Java类型签名
static char* infer_signature_from_arg(PluginArg* arg) {
    switch (arg->arg_type) {
        case ARG_TYPE_INT: return strdup("I");
        case ARG_TYPE_LONG: return strdup("J");
        case ARG_TYPE_FLOAT: return strdup("F");
        case ARG_TYPE_DOUBLE: return strdup("D");
        case ARG_TYPE_BOOLEAN: return strdup("Z");
        case ARG_TYPE_STRING: return strdup("Ljava/lang/String;");
        case ARG_TYPE_BYTE_ARRAY: return strdup("[B");
        case ARG_TYPE_BITMAP: return strdup("Landroid/graphics/Bitmap;");
        case ARG_TYPE_CONTEXT: return strdup("Landroid/content/Context;");
        case ARG_TYPE_ASSET_MANAGER: return strdup("Landroid/content/res/AssetManager;");
        default: return strdup("Ljava/lang/Object;");
    }
}

// 构建方法签名
static char* build_method_signature(PluginArg* args, int arg_count, const char* return_type) {
    char* sig = (char*)malloc(2048);
    strcpy(sig, "(");
    
    for (int i = 0; i < arg_count; i++) {
        char* param_sig = infer_signature_from_arg(&args[i]);
        strcat(sig, param_sig);
        free(param_sig);
    }
    
    strcat(sig, ")");
    
    if (return_type != NULL) {
        char* ret_sig = get_class_signature(return_type);
        strcat(sig, ret_sig);
        free(ret_sig);
    } else {
        strcat(sig, "V");
    }
    
    return sig;
}

// 将PluginArg转换为jvalue
static jvalue arg_to_jvalue(JNIEnv* env, PluginArg* arg) {
    jvalue val;
    memset(&val, 0, sizeof(jvalue));
    
    switch (arg->arg_type) {
        case ARG_TYPE_INT:
            val.i = arg->int_val;
            break;
        case ARG_TYPE_LONG:
            val.j = arg->long_val;
            break;
        case ARG_TYPE_FLOAT:
            val.f = arg->float_val;
            break;
        case ARG_TYPE_DOUBLE:
            val.d = arg->double_val;
            break;
        case ARG_TYPE_BOOLEAN:
            val.z = arg->bool_val;
            break;
        case ARG_TYPE_STRING:
            if (arg->string_val != NULL) {
                val.l = (*env)->NewStringUTF(env, arg->string_val);
            }
            break;
        case ARG_TYPE_BYTE_ARRAY:
            if (arg->byte_array != NULL && arg->array_len > 0) {
                jbyteArray arr = (*env)->NewByteArray(env, arg->array_len);
                (*env)->SetByteArrayRegion(env, arr, 0, arg->array_len, (jbyte*)arg->byte_array);
                val.l = arr;
            }
            break;
        case ARG_TYPE_BITMAP:
            if (arg->bitmap_pixels != NULL) {
                // 创建Android Bitmap对象
                jclass bitmapConfig = (*env)->FindClass(env, "android/graphics/Bitmap$Config");
                jfieldID argb8888Field = (*env)->GetStaticFieldID(env, bitmapConfig, 
                    "ARGB_8888", "Landroid/graphics/Bitmap$Config;");
                jobject argb8888 = (*env)->GetStaticObjectField(env, bitmapConfig, argb8888Field);
                
                jclass bitmapClass = (*env)->FindClass(env, "android/graphics/Bitmap");
                jmethodID createBitmap = (*env)->GetStaticMethodID(env, bitmapClass, "createBitmap",
                    "(IILandroid/graphics/Bitmap$Config;)Landroid/graphics/Bitmap;");
                
                jobject bitmap = (*env)->CallStaticObjectMethod(env, bitmapClass, createBitmap,
                    arg->bitmap_width, arg->bitmap_height, argb8888);
                
                if (bitmap != NULL) {
                    // 将像素数据写入Bitmap
                    jintArray pixels = (*env)->NewIntArray(env, arg->bitmap_width * arg->bitmap_height);
                    jint* pixelArray = (*env)->GetIntArrayElements(env, pixels, NULL);
                    
                    // 将RGBA转换为ARGB（Android Bitmap格式）
                    unsigned char* src = (unsigned char*)arg->bitmap_pixels;
                    for (int i = 0; i < arg->bitmap_width * arg->bitmap_height; i++) {
                        int r = src[i * 4 + 0];
                        int g = src[i * 4 + 1];
                        int b = src[i * 4 + 2];
                        int a = src[i * 4 + 3];
                        pixelArray[i] = (a << 24) | (r << 16) | (g << 8) | b;
                    }
                    
                    (*env)->ReleaseIntArrayElements(env, pixels, pixelArray, 0);
                    
                    jmethodID setPixels = (*env)->GetMethodID(env, bitmapClass, "setPixels",
                        "([IIIIIII)V");
                    (*env)->CallVoidMethod(env, bitmap, setPixels, pixels, 0, arg->bitmap_width,
                        0, 0, arg->bitmap_width, arg->bitmap_height);
                    
                    (*env)->DeleteLocalRef(env, pixels);
                }
                
                (*env)->DeleteLocalRef(env, bitmapConfig);
                (*env)->DeleteLocalRef(env, argb8888);
                (*env)->DeleteLocalRef(env, bitmapClass);
                
                val.l = bitmap;
            }
            break;
        case ARG_TYPE_CONTEXT: {
            // 调用FakeContext.get()获取Context
            jclass fakeContextClass = (*env)->FindClass(env, "com/genymobile/scrcpy/FakeContext");
            if (fakeContextClass != NULL) {
                jmethodID getMethod = (*env)->GetStaticMethodID(env, fakeContextClass, "get",
                    "()Landroid/content/Context;");
                if (getMethod != NULL) {
                    jobject context = (*env)->CallStaticObjectMethod(env, fakeContextClass, getMethod);
                    val.l = context;
                }
                (*env)->DeleteLocalRef(env, fakeContextClass);
            }
            break;
        }
        case ARG_TYPE_ASSET_MANAGER: {
            // 通过反射创建AssetManager并添加资源路径
            if (arg->string_val != NULL) {
                jclass assetManagerClass = (*env)->FindClass(env, "android/content/res/AssetManager");
                if (assetManagerClass != NULL) {
                    // 获取无参构造函数
                    jmethodID constructor = (*env)->GetMethodID(env, assetManagerClass, "<init>", "()V");
                    if (constructor != NULL) {
                        // 创建AssetManager实例
                        jobject assetManager = (*env)->NewObject(env, assetManagerClass, constructor);
                        if (assetManager != NULL) {
                            // 获取addAssetPath方法
                            jmethodID addAssetPath = (*env)->GetMethodID(env, assetManagerClass, 
                                "addAssetPath", "(Ljava/lang/String;)I");
                            if (addAssetPath != NULL) {
                                // 创建路径字符串
                                jstring pathStr = (*env)->NewStringUTF(env, arg->string_val);
                                if (pathStr != NULL) {
                                    // 调用addAssetPath方法
                                    (*env)->CallIntMethod(env, assetManager, addAssetPath, pathStr);
                                    (*env)->DeleteLocalRef(env, pathStr);
                                    
                                    // 检查是否有异常
                                    if (!(*env)->ExceptionCheck(env)) {
                                        val.l = assetManager;
                                    } else {
                                        (*env)->ExceptionClear(env);
                                        (*env)->DeleteLocalRef(env, assetManager);
                                    }
                                } else {
                                    (*env)->DeleteLocalRef(env, assetManager);
                                }
                            } else {
                                (*env)->DeleteLocalRef(env, assetManager);
                            }
                        }
                    }
                    (*env)->DeleteLocalRef(env, assetManagerClass);
                }
            }
            break;
        }
        case ARG_TYPE_OBJECT:
            val.l = (jobject)arg->object_val;
            break;
        default:
            break;
    }
    
    return val;
}

void* plugin_load_apk(const char* apk_path, const char* dex_dir, const char* lib_dir) {
    if (apk_path == NULL) {
        return NULL;
    }
    
    JNIEnv* env;
    get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }
    
    // 查找DexClassLoader类
    jclass dex_loader_class = (*env)->FindClass(env, "dalvik/system/DexClassLoader");
    if (dex_loader_class == NULL) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        return NULL;
    }
    
    // 获取构造函数
    jmethodID constructor = (*env)->GetMethodID(env, dex_loader_class, "<init>",
        "(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/ClassLoader;)V");
    if (constructor == NULL) {
        (*env)->DeleteLocalRef(env, dex_loader_class);
        (*env)->ExceptionClear(env);
        return NULL;
    }
    
    // 创建字符串参数
    jstring jApkPath = (*env)->NewStringUTF(env, apk_path);
    jstring jDexDir = dex_dir ? (*env)->NewStringUTF(env, dex_dir) : NULL;
    jstring jLibDir = lib_dir ? (*env)->NewStringUTF(env, lib_dir) : NULL;
    
    // 获取父ClassLoader
    jclass class_loader_class = (*env)->FindClass(env, "java/lang/ClassLoader");
    jmethodID get_system_cl = (*env)->GetStaticMethodID(env, class_loader_class, 
        "getSystemClassLoader", "()Ljava/lang/ClassLoader;");
    jobject parent_loader = (*env)->CallStaticObjectMethod(env, class_loader_class, get_system_cl);
    
    // 创建DexClassLoader实例
    jobject class_loader = (*env)->NewObject(env, dex_loader_class, constructor,
        jApkPath, jDexDir, jLibDir, parent_loader);
    
    // 清理局部引用
    (*env)->DeleteLocalRef(env, jApkPath);
    if (jDexDir) (*env)->DeleteLocalRef(env, jDexDir);
    if (jLibDir) (*env)->DeleteLocalRef(env, jLibDir);
    (*env)->DeleteLocalRef(env, dex_loader_class);
    (*env)->DeleteLocalRef(env, class_loader_class);
    if (parent_loader) (*env)->DeleteLocalRef(env, parent_loader);
    
    if (class_loader == NULL || (*env)->ExceptionCheck(env)) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        return NULL;
    }
    
    // 创建全局引用
    jobject global_ref = (*env)->NewGlobalRef(env, class_loader);
    (*env)->DeleteLocalRef(env, class_loader);
    
    return (void*)global_ref;
}

void* plugin_new_instance(void* class_loader, const char* class_name,
                         PluginArg* args, int arg_count) {
    if (class_loader == NULL || class_name == NULL) {
        return NULL;
    }
    
    JNIEnv* env;
    get_jni_env(&env);
    if (env == NULL) {
        return NULL;
    }
    
    jobject loader = (jobject)class_loader;
    
    // 使用ClassLoader加载类
    jclass loader_class = (*env)->GetObjectClass(env, loader);
    jmethodID load_class = (*env)->GetMethodID(env, loader_class, "loadClass", "(Ljava/lang/String;)Ljava/lang/Class;");
    
    jstring jClassName = (*env)->NewStringUTF(env, class_name);
    jclass target_class = (jclass)(*env)->CallObjectMethod(env, loader, load_class, jClassName);
    
    (*env)->DeleteLocalRef(env, jClassName);
    (*env)->DeleteLocalRef(env, loader_class);
    
    if (target_class == NULL || (*env)->ExceptionCheck(env)) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        return NULL;
    }
    
    // 构建构造函数签名
    char* signature = build_method_signature(args, arg_count, "void");
    
    // 获取构造函数
    jmethodID constructor = (*env)->GetMethodID(env, target_class, "<init>", signature);
    free(signature);
    
    if (constructor == NULL) {
        (*env)->DeleteLocalRef(env, target_class);
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        return NULL;
    }
    
    // 转换参数
    jvalue* jargs = NULL;
    jobject* bitmaps_to_recycle = NULL;  // 记录需要释放的Bitmap
    int bitmap_count = 0;
    
    if (arg_count > 0) {
        jargs = (jvalue*)malloc(sizeof(jvalue) * arg_count);
        bitmaps_to_recycle = (jobject*)malloc(sizeof(jobject) * arg_count);
        
        for (int i = 0; i < arg_count; i++) {
            jargs[i] = arg_to_jvalue(env, &args[i]);
            // 记录Bitmap以便后续释放
            if (args[i].arg_type == ARG_TYPE_BITMAP && jargs[i].l != NULL) {
                bitmaps_to_recycle[bitmap_count++] = jargs[i].l;
            }
        }
    }
    
    // 创建实例
    jobject instance = (*env)->NewObjectA(env, target_class, constructor, jargs);
    
    // 清理参数和释放Bitmap
    if (jargs) {
        for (int i = 0; i < arg_count; i++) {
            if (args[i].arg_type == ARG_TYPE_STRING || args[i].arg_type == ARG_TYPE_BYTE_ARRAY) {
                if (jargs[i].l) (*env)->DeleteLocalRef(env, jargs[i].l);
            }
        }
        free(jargs);
    }
    
    // 释放Bitmap内存
    if (bitmap_count > 0 && bitmaps_to_recycle) {
        jclass bitmapClass = (*env)->FindClass(env, "android/graphics/Bitmap");
        if (bitmapClass != NULL) {
            jmethodID recycleMethod = (*env)->GetMethodID(env, bitmapClass, "recycle", "()V");
            if (recycleMethod != NULL) {
                for (int i = 0; i < bitmap_count; i++) {
                    if (bitmaps_to_recycle[i] != NULL) {
                        (*env)->CallVoidMethod(env, bitmaps_to_recycle[i], recycleMethod);
                        (*env)->DeleteLocalRef(env, bitmaps_to_recycle[i]);
                    }
                }
            }
            (*env)->DeleteLocalRef(env, bitmapClass);
        }
        free(bitmaps_to_recycle);
    }
    
    (*env)->DeleteLocalRef(env, target_class);
    
    if (instance == NULL || (*env)->ExceptionCheck(env)) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        return NULL;
    }
    
    // 创建全局引用
    jobject global_ref = (*env)->NewGlobalRef(env, instance);
    (*env)->DeleteLocalRef(env, instance);
    
    return (void*)global_ref;
}

void plugin_call_method(void* instance, const char* method_name,
                       PluginArg* args, int arg_count, PluginCallResult* result) {
    memset(result, 0, sizeof(PluginCallResult));
    
    if (instance == NULL || method_name == NULL || result == NULL) {
        result->has_error = 1;
        result->error_msg = strdup("Invalid parameters");
        return;
    }
    
    JNIEnv* env;
    get_jni_env(&env);
    if (env == NULL) {
        result->has_error = 1;
        result->error_msg = strdup("Failed to get JNI environment");
        return;
    }
    
    jobject obj = (jobject)instance;
    jclass obj_class = (*env)->GetObjectClass(env, obj);
    
    // 尝试推断返回值类型（先尝试常见类型）
    const char* return_types[] = {"void", "int", "long", "float", "double", "boolean", "java.lang.String", NULL};
    jmethodID method = NULL;
    int result_type = RESULT_TYPE_VOID;
    
    for (int i = 0; return_types[i] != NULL; i++) {
        char* signature = build_method_signature(args, arg_count, return_types[i]);
        method = (*env)->GetMethodID(env, obj_class, method_name, signature);
        free(signature);
        
        if (method != NULL) {
            result_type = i;
            break;
        }
        (*env)->ExceptionClear(env);
    }
    
    if (method == NULL) {
        (*env)->DeleteLocalRef(env, obj_class);
        result->has_error = 1;
        result->error_msg = strdup("Method not found");
        return;
    }
    
    // 转换参数
    jvalue* jargs = NULL;
    jobject* bitmaps_to_recycle = NULL;  // 记录需要释放的Bitmap
    int bitmap_count = 0;
    
    if (arg_count > 0) {
        jargs = (jvalue*)malloc(sizeof(jvalue) * arg_count);
        bitmaps_to_recycle = (jobject*)malloc(sizeof(jobject) * arg_count);
        
        for (int i = 0; i < arg_count; i++) {
            jargs[i] = arg_to_jvalue(env, &args[i]);
            // 记录Bitmap以便后续释放
            if (args[i].arg_type == ARG_TYPE_BITMAP && jargs[i].l != NULL) {
                bitmaps_to_recycle[bitmap_count++] = jargs[i].l;
            }
        }
    }
    
    // 调用方法
    result->result_type = result_type;
    switch (result_type) {
        case RESULT_TYPE_VOID:
            (*env)->CallVoidMethodA(env, obj, method, jargs);
            break;
        case RESULT_TYPE_INT:
            result->int_val = (*env)->CallIntMethodA(env, obj, method, jargs);
            break;
        case RESULT_TYPE_LONG:
            result->long_val = (*env)->CallLongMethodA(env, obj, method, jargs);
            break;
        case RESULT_TYPE_FLOAT:
            result->float_val = (*env)->CallFloatMethodA(env, obj, method, jargs);
            break;
        case RESULT_TYPE_DOUBLE:
            result->double_val = (*env)->CallDoubleMethodA(env, obj, method, jargs);
            break;
        case RESULT_TYPE_BOOLEAN:
            result->bool_val = (*env)->CallBooleanMethodA(env, obj, method, jargs);
            break;
        case RESULT_TYPE_STRING: {
            jstring jstr = (jstring)(*env)->CallObjectMethodA(env, obj, method, jargs);
            if (jstr != NULL) {
                const char* str = (*env)->GetStringUTFChars(env, jstr, NULL);
                result->string_val = strdup(str);
                (*env)->ReleaseStringUTFChars(env, jstr, str);
                (*env)->DeleteLocalRef(env, jstr);
            }
            break;
        }
        default:
            break;
    }
    
    // 清理参数和释放Bitmap
    if (jargs) {
        for (int i = 0; i < arg_count; i++) {
            if (args[i].arg_type == ARG_TYPE_STRING || args[i].arg_type == ARG_TYPE_BYTE_ARRAY) {
                if (jargs[i].l) (*env)->DeleteLocalRef(env, jargs[i].l);
            }
        }
        free(jargs);
    }
    
    // 释放Bitmap内存
    if (bitmap_count > 0 && bitmaps_to_recycle) {
        jclass bitmapClass = (*env)->FindClass(env, "android/graphics/Bitmap");
        if (bitmapClass != NULL) {
            jmethodID recycleMethod = (*env)->GetMethodID(env, bitmapClass, "recycle", "()V");
            if (recycleMethod != NULL) {
                for (int i = 0; i < bitmap_count; i++) {
                    if (bitmaps_to_recycle[i] != NULL) {
                        (*env)->CallVoidMethod(env, bitmaps_to_recycle[i], recycleMethod);
                        (*env)->DeleteLocalRef(env, bitmaps_to_recycle[i]);
                    }
                }
            }
            (*env)->DeleteLocalRef(env, bitmapClass);
        }
        free(bitmaps_to_recycle);
    }
    
    (*env)->DeleteLocalRef(env, obj_class);
    
    // 检查异常
    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionDescribe(env);
        (*env)->ExceptionClear(env);
        result->has_error = 1;
        result->error_msg = strdup("Exception during method call");
    }
}

void plugin_release_object(void* handle) {
    if (handle == NULL) return;
    
    JNIEnv* env;
    get_jni_env(&env);
    if (env == NULL) return;
    
    (*env)->DeleteGlobalRef(env, (jobject)handle);
}