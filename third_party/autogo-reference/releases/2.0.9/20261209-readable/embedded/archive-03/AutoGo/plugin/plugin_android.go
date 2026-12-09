//go:build android

package plugin

/*
#include "plugin.h"
#include <stdlib.h>
*/
import "C"
import (
	"archive/zip"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

// ClassLoader APK类加载器
type ClassLoader struct {
	handle  unsafe.Pointer
	apkPath string // 保存APK路径，用于AssetManager
	mu      sync.Mutex
}

// Instance Java对象实例
type Instance struct {
	handle  unsafe.Pointer
	apkPath string // 保存APK路径，用于AssetManager
	mu      sync.Mutex
}

// Context Android Context参数标记
// 使用时会自动获取Application Context
type Context struct{}

// NewContext 创建Context参数
func NewContext() Context {
	return Context{}
}

// AssetManager Android AssetManager参数标记
// 使用时会自动使用ClassLoader中保存的APK路径
type AssetManager struct{}

// NewAssetManager 创建AssetManager参数
// 会自动使用创建Instance时ClassLoader保存的APK路径
func NewAssetManager() AssetManager {
	return AssetManager{}
}

// LoadApk 加载外部APK
// apkPath: APK文件路径
// 会自动提取对应架构的SO库到Go二进制所在目录
func LoadApk(apkPath string) *ClassLoader {
	// 获取Go二进制所在目录
	libDir := filepath.Dir(os.Args[0])

	// 确定当前架构对应的ABI
	abi := getABI()

	// 提取SO库（如果失败也不影响加载）
	extractNativeLibs(apkPath, libDir, abi)

	// DEX优化目录使用APK所在目录
	dexDir := filepath.Dir(apkPath)

	cApkPath := C.CString(apkPath)
	defer C.free(unsafe.Pointer(cApkPath))

	cDexDir := C.CString(dexDir)
	defer C.free(unsafe.Pointer(cDexDir))

	cLibDir := C.CString(libDir)
	defer C.free(unsafe.Pointer(cLibDir))

	handle := C.plugin_load_apk(cApkPath, cDexDir, cLibDir)
	if handle == nil {
		return nil
	}

	return &ClassLoader{handle: handle, apkPath: apkPath}
}

// NewInstance 创建类实例
func (cl *ClassLoader) NewInstance(className string, args ...interface{}) *Instance {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	if cl.handle == nil {
		return nil
	}

	cClassName := C.CString(className)
	defer C.free(unsafe.Pointer(cClassName))

	// 转换参数，传递apkPath用于AssetManager
	cArgs := convertArgs(cl.apkPath, args...)
	defer freeArgsStrings(cArgs, len(args))

	handle := C.plugin_new_instance(cl.handle, cClassName, cArgs, C.int(len(args)))
	if handle == nil {
		return nil
	}

	return &Instance{handle: handle, apkPath: cl.apkPath}
}

// Call 调用实例方法，返回结果
func (inst *Instance) Call(methodName string, args ...interface{}) (interface{}, error) {
	inst.mu.Lock()
	defer inst.mu.Unlock()

	if inst.handle == nil {
		return nil, errors.New("null handle")
	}

	cMethodName := C.CString(methodName)
	defer C.free(unsafe.Pointer(cMethodName))

	// 转换参数，传递apkPath用于AssetManager
	cArgs := convertArgs(inst.apkPath, args...)
	defer freeArgsStrings(cArgs, len(args))

	var result C.PluginCallResult
	C.plugin_call_method(inst.handle, cMethodName, cArgs, C.int(len(args)), &result)

	if result.has_error != 0 {
		errMsg := C.GoString(result.error_msg)
		C.free(unsafe.Pointer(result.error_msg))
		return nil, fmt.Errorf("%w: %s", errors.New("failed to call method"), errMsg)
	}

	return convertResult(&result), nil
}

// CallInt 调用返回int的方法
func (inst *Instance) CallInt(methodName string, args ...interface{}) (int, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(int); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not int, got %T", result)
}

// CallLong 调用返回long的方法
func (inst *Instance) CallLong(methodName string, args ...interface{}) (int64, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(int64); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not long, got %T", result)
}

// CallFloat 调用返回float的方法
func (inst *Instance) CallFloat(methodName string, args ...interface{}) (float32, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(float32); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not float, got %T", result)
}

// CallDouble 调用返回double的方法
func (inst *Instance) CallDouble(methodName string, args ...interface{}) (float64, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(float64); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not double, got %T", result)
}

// CallBool 调用返回boolean的方法
func (inst *Instance) CallBool(methodName string, args ...interface{}) (bool, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return false, err
	}
	if v, ok := result.(bool); ok {
		return v, nil
	}
	return false, fmt.Errorf("result is not bool, got %T", result)
}

// CallString 调用返回String的方法
func (inst *Instance) CallString(methodName string, args ...interface{}) (string, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return "", err
	}
	if result == nil {
		return "", nil
	}
	if v, ok := result.(string); ok {
		return v, nil
	}
	return "", fmt.Errorf("result is not string, got %T", result)
}

// CallVoid 调用无返回值的方法
func (inst *Instance) CallVoid(methodName string, args ...interface{}) error {
	_, err := inst.Call(methodName, args...)
	return err
}

// Release 释放实例
func (inst *Instance) Release() {
	inst.mu.Lock()
	defer inst.mu.Unlock()

	if inst.handle != nil {
		C.plugin_release_object(inst.handle)
		inst.handle = nil
	}
}

// Release 释放类加载器
func (cl *ClassLoader) Release() {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	if cl.handle != nil {
		C.plugin_release_object(cl.handle)
		cl.handle = nil
	}
}

// getABI 根据GOARCH获取对应的Android ABI
func getABI() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x86_64"
	case "386":
		return "x86"
	default:
		return "arm64-v8a" // 默认使用arm64
	}
}

// extractNativeLibs 从APK提取对应架构的SO库
func extractNativeLibs(apkPath, outputDir, abi string) error {
	// 打开APK文件
	reader, err := zip.OpenReader(apkPath)
	if err != nil {
		return fmt.Errorf("failed to open apk as zip: %w", err)
	}
	defer reader.Close()

	// 构建lib路径前缀
	libPrefix := fmt.Sprintf("lib/%s/", abi)
	extractedCount := 0

	// 遍历APK中的文件
	for _, file := range reader.File {
		// 检查是否是目标ABI的SO文件
		if strings.HasPrefix(file.Name, libPrefix) && strings.HasSuffix(file.Name, ".so") {
			// 提取文件名（去掉路径）
			soName := filepath.Base(file.Name)
			outputPath := filepath.Join(outputDir, soName)

			// 打开ZIP中的文件
			rc, err := file.Open()
			if err != nil {
				continue
			}

			// 创建输出文件
			outFile, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
			if err != nil {
				rc.Close()
				continue
			}

			// 复制数据
			_, err = io.Copy(outFile, rc)
			rc.Close()
			outFile.Close()

			if err != nil {
				os.Remove(outputPath)
				continue
			}

			// 设置可执行权限
			os.Chmod(outputPath, 0755)
			extractedCount++
		}
	}

	if extractedCount == 0 {
		return fmt.Errorf("no SO files found for ABI %s", abi)
	}

	return nil
}

// convertArgs 将Go参数转换为C参数数组
// apkPath: APK路径，用于AssetManager类型参数
// args: 要转换的参数列表
func convertArgs(apkPath string, args ...interface{}) *C.PluginArg {
	if len(args) == 0 {
		return nil
	}

	cArgs := (*C.PluginArg)(C.malloc(C.size_t(len(args)) * C.size_t(unsafe.Sizeof(C.PluginArg{}))))
	cArgsSlice := (*[1 << 20]C.PluginArg)(unsafe.Pointer(cArgs))[:len(args):len(args)]

	for i, arg := range args {
		switch v := arg.(type) {
		case int:
			cArgsSlice[i].arg_type = C.ARG_TYPE_INT
			cArgsSlice[i].int_val = C.int(v)
		case int32:
			cArgsSlice[i].arg_type = C.ARG_TYPE_INT
			cArgsSlice[i].int_val = C.int(v)
		case int64:
			cArgsSlice[i].arg_type = C.ARG_TYPE_LONG
			cArgsSlice[i].long_val = C.longlong(v)
		case float32:
			cArgsSlice[i].arg_type = C.ARG_TYPE_FLOAT
			cArgsSlice[i].float_val = C.float(v)
		case float64:
			cArgsSlice[i].arg_type = C.ARG_TYPE_DOUBLE
			cArgsSlice[i].double_val = C.double(v)
		case bool:
			cArgsSlice[i].arg_type = C.ARG_TYPE_BOOLEAN
			if v {
				cArgsSlice[i].bool_val = 1
			} else {
				cArgsSlice[i].bool_val = 0
			}
		case string:
			cArgsSlice[i].arg_type = C.ARG_TYPE_STRING
			cArgsSlice[i].string_val = C.CString(v)
		case []byte:
			cArgsSlice[i].arg_type = C.ARG_TYPE_BYTE_ARRAY
			cArgsSlice[i].byte_array = (*C.char)(C.CBytes(v))
			cArgsSlice[i].array_len = C.int(len(v))
		case *image.NRGBA:
			// 将image.NRGBA转换为Bitmap
			cArgsSlice[i].arg_type = C.ARG_TYPE_BITMAP
			cArgsSlice[i].bitmap_width = C.int(v.Bounds().Dx())
			cArgsSlice[i].bitmap_height = C.int(v.Bounds().Dy())
			// 复制像素数据
			pixelData := C.CBytes(v.Pix)
			cArgsSlice[i].bitmap_pixels = (*C.char)(pixelData)
		case Context:
			// Context类型标记
			cArgsSlice[i].arg_type = C.ARG_TYPE_CONTEXT
		case AssetManager:
			// AssetManager类型标记，使用传入的apkPath
			cArgsSlice[i].arg_type = C.ARG_TYPE_ASSET_MANAGER
			cArgsSlice[i].string_val = C.CString(apkPath)
		default:
			// 不支持的类型，设置为null
			cArgsSlice[i].arg_type = C.ARG_TYPE_NULL
		}
	}

	return cArgs
}

// freeArgsStrings 释放参数中的字符串和字节数组
func freeArgsStrings(cArgs *C.PluginArg, count int) {
	if cArgs == nil || count == 0 {
		return
	}

	cArgsSlice := (*[1 << 20]C.PluginArg)(unsafe.Pointer(cArgs))[:count:count]
	for i := 0; i < count; i++ {
		if (cArgsSlice[i].arg_type == C.ARG_TYPE_STRING || cArgsSlice[i].arg_type == C.ARG_TYPE_ASSET_MANAGER) && cArgsSlice[i].string_val != nil {
			C.free(unsafe.Pointer(cArgsSlice[i].string_val))
		} else if cArgsSlice[i].arg_type == C.ARG_TYPE_BYTE_ARRAY && cArgsSlice[i].byte_array != nil {
			C.free(unsafe.Pointer(cArgsSlice[i].byte_array))
		} else if cArgsSlice[i].arg_type == C.ARG_TYPE_BITMAP && cArgsSlice[i].bitmap_pixels != nil {
			C.free(unsafe.Pointer(cArgsSlice[i].bitmap_pixels))
		}
	}
	C.free(unsafe.Pointer(cArgs))
}

// convertResult 将C结果转换为Go值
func convertResult(result *C.PluginCallResult) interface{} {
	switch result.result_type {
	case C.RESULT_TYPE_VOID:
		return nil
	case C.RESULT_TYPE_INT:
		return int(result.int_val)
	case C.RESULT_TYPE_LONG:
		return int64(result.long_val)
	case C.RESULT_TYPE_FLOAT:
		return float32(result.float_val)
	case C.RESULT_TYPE_DOUBLE:
		return float64(result.double_val)
	case C.RESULT_TYPE_BOOLEAN:
		return result.bool_val != 0
	case C.RESULT_TYPE_STRING:
		if result.string_val != nil {
			str := C.GoString(result.string_val)
			C.free(unsafe.Pointer(result.string_val))
			return str
		}
		return ""
	default:
		return nil
	}
}
