#ifndef AUTOGO_PLUGIN_H
#define AUTOGO_PLUGIN_H

#ifdef __cplusplus
extern "C" {
#endif

// 参数类型枚举
typedef enum {
    ARG_TYPE_NULL = 0,
    ARG_TYPE_INT = 1,
    ARG_TYPE_LONG = 2,
    ARG_TYPE_FLOAT = 3,
    ARG_TYPE_DOUBLE = 4,
    ARG_TYPE_BOOLEAN = 5,
    ARG_TYPE_STRING = 6,
    ARG_TYPE_BYTE_ARRAY = 7,
    ARG_TYPE_OBJECT = 8,
    ARG_TYPE_BITMAP = 9,
    ARG_TYPE_CONTEXT = 10,  // 新增：Context类型
    ARG_TYPE_ASSET_MANAGER = 11  // 新增：AssetManager类型
} PluginArgType;

// 返回值类型枚举
typedef enum {
    RESULT_TYPE_VOID = 0,
    RESULT_TYPE_INT = 1,
    RESULT_TYPE_LONG = 2,
    RESULT_TYPE_FLOAT = 3,
    RESULT_TYPE_DOUBLE = 4,
    RESULT_TYPE_BOOLEAN = 5,
    RESULT_TYPE_STRING = 6,
    RESULT_TYPE_OBJECT = 7
} PluginResultType;

// 参数结构体（不使用union，cgo可以直接访问）
typedef struct {
    int arg_type;  // PluginArgType
    int int_val;
    long long long_val;
    float float_val;
    double double_val;
    char bool_val;
    char* string_val;
    char* byte_array;
    int array_len;
    void* object_val;
    // Bitmap专用字段
    int bitmap_width;
    int bitmap_height;
    char* bitmap_pixels;  // RGBA pixel data
} PluginArg;

// 返回值结构体
typedef struct {
    int result_type;  // PluginResultType
    int int_val;
    long long long_val;
    float float_val;
    double double_val;
    char bool_val;
    char* string_val;
    void* object_val;
    char has_error;
    char* error_msg;
} PluginCallResult;

// 加载APK文件，返回ClassLoader的全局引用
void* plugin_load_apk(const char* apk_path, const char* dex_dir, const char* lib_dir);

// 创建类实例，返回对象的全局引用
void* plugin_new_instance(void* class_loader, const char* class_name, PluginArg* args, int arg_count);

// 调用实例方法
void plugin_call_method(void* instance, const char* method_name, PluginArg* args, int arg_count, PluginCallResult* result);

// 释放对象引用
void plugin_release_object(void* handle);

#ifdef __cplusplus
}
#endif

#endif // AUTOGO_PLUGIN_H
