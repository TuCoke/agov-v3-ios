package plugin

type ClassLoader struct {
}

type Instance struct {
}

type Context struct{}

func NewContext() (r0 Context) { return }

type AssetManager struct{}

func NewAssetManager() (r0 AssetManager) { return }

// LoadApk 加载外部APK插件文件，返回一个类加载器对象。加载时会自动提取APK中与当前Go二进制架构对应的SO库到Go二进制所在目录。仅支持安卓。
//
// 参数：
//   - apkPath：APK文件的绝对路径
//
// 返回值：
// - *ClassLoader 类加载器对象，加载失败返回 nil
func LoadApk(apkPath string) (r0 *ClassLoader) { return }

// NewInstance 创建APK中指定类的实例。支持普通类和静态内部类（使用$分隔）。仅支持安卓。
//
// 参数：
//   - className：完整的类名，例如 "com.example.MyClass" 或 "com.example.MyClass$InnerClass"
//   - args：构造函数参数（可选）
//
// 返回值：
// - *Instance 实例对象，创建失败返回 nil
func (cl *ClassLoader) NewInstance(className string, args ...interface{}) (r0 *Instance) { return }

// Call 调用实例的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - interface{} 方法返回值（可能为 nil）
// - error 错误信息，成功返回 nil
//
// 注意事项：
// - 如果Java方法需要 long 类型参数，Go端需要显式传递 int64 类型，不能直接传递 int
// - 传递 *image.NRGBA 作为参数时，会自动转换为 android.graphics.Bitmap，并在方法调用后自动调用 recycle() 释放内存
// - 返回值类型需要根据实际情况进行类型断言或使用类型安全的调用方法
func (inst *Instance) Call(methodName string, args ...interface{}) (r0 interface{}, r1 error) { return }

// CallInt 调用返回 int 类型的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - int 方法返回的整数值
// - error 错误信息，成功返回 nil
func (inst *Instance) CallInt(methodName string, args ...interface{}) (r0 int, r1 error) { return }

// CallLong 调用返回 long 类型的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - int64 方法返回的长整数值
// - error 错误信息，成功返回 nil
func (inst *Instance) CallLong(methodName string, args ...interface{}) (r0 int64, r1 error) { return }

// CallFloat 调用返回 float 类型的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - float32 方法返回的浮点数值
// - error 错误信息，成功返回 nil
func (inst *Instance) CallFloat(methodName string, args ...interface{}) (r0 float32, r1 error) {
	return
}

// CallDouble 调用返回 double 类型的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - float64 方法返回的双精度浮点数值
// - error 错误信息，成功返回 nil
func (inst *Instance) CallDouble(methodName string, args ...interface{}) (r0 float64, r1 error) {
	return
}

// CallBool 调用返回 boolean 类型的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - bool 方法返回的布尔值
// - error 错误信息，成功返回 nil
func (inst *Instance) CallBool(methodName string, args ...interface{}) (r0 bool, r1 error) { return }

// CallString 调用返回 String 类型的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - string 方法返回的字符串
// - error 错误信息，成功返回 nil
func (inst *Instance) CallString(methodName string, args ...interface{}) (r0 string, r1 error) {
	return
}

// CallVoid 调用无返回值的方法。仅支持安卓。
//
// 参数：
//   - methodName：方法名称
//   - args：方法参数（可选）
//
// 返回值：
// - error 错误信息，成功返回 nil
func (inst *Instance) CallVoid(methodName string, args ...interface{}) (r0 error) { return }

// Release 释放实例占用的资源。调用后不能再使用该实例调用方法。仅支持安卓。
func (inst *Instance) Release() {}

// Release 释放类加载器占用的资源。调用后不能再使用该类加载器创建新实例。仅支持安卓。
func (cl *ClassLoader) Release() {}
