package app

type AppInfo struct {
	PackageName string
	AppName     string
	VersionName string
	VersionCode string
	IsSystemApp bool
	Enabled     bool
}

type IntentOptions struct {
	Action      string
	Type        string
	Data        string
	Category    []string
	PackageName string
	Extras      map[string]string
	Flags       []string
}

// CurrentPackage 获取当前页面的应用包名。
func CurrentPackage() (r0 string) { return }

// CurrentActivity 获取当前页面的应用类名。仅支持安卓。
func CurrentActivity() (r0 string) { return }

// Launch 通过应用包名在主屏启动应用，成功返回 true，否则返回 false。
//
// 参数：
//   - packageName：应用包名；iOS 使用 Bundle ID
func Launch(packageName string) (r0 bool) { return }

// SelfPackage 获取当前脚本/宿主自身的包名；安卓非 APK 宿主运行时可能返回空。
func SelfPackage() (r0 string) { return }

// GetName 获取指定包名应用的应用名称。
//
// 参数：
//   - packageName：应用包名
func GetName(packageName string) (r0 string) { return }

// GetIcon 获取应用图标。
//
// 参数：
//   - packageName：应用包名
func GetIcon(packageName string) (r0 []byte) { return }

// GetVersion 获取应用版本号。
//
// 参数：
//   - packageName：应用包名
func GetVersion(packageName string) (r0 string) { return }

// GetInstallPath 获取已安装应用包的完整路径。安卓返回基础 APK 路径，不包含其他 split APK；iOS 返回 .app 路径。查询不到返回空字符串。
//
// 参数：
//   - packageName：应用包名
func GetInstallPath(packageName string) (r0 string) { return }

// GetDataPath 获取应用内部数据目录。安卓返回系统包信息中的 dataDir，iOS 返回应用数据容器目录；查询不到返回空字符串。获取路径不代表拥有该目录的读写权限。
//
// 参数：
//   - packageName：应用包名
func GetDataPath(packageName string) (r0 string) { return }

// OpenSetting 打开应用的详情页（设置页）。仅支持安卓。
//
// 参数：
//   - packageName：应用包名
func OpenSetting(packageName string) (r0 bool) { return }

// ViewFile 用其他应用查看文件。文件不存在的情况由查看文件的应用处理。仅支持安卓。
//
// 参数：
//   - path：文件路径
func ViewFile(path string) {}

// EditFile 用其他应用编辑文件。文件不存在的情况由编辑文件的应用处理。仅支持安卓。
//
// 参数：
//   - path：文件路径
func EditFile(path string) {}

// Uninstall 卸载应用。
//
// 参数：
//   - packageName：应用包名
func Uninstall(packageName string) {}

// Install 安装应用：安卓支持 APK、XAPK，iOS 支持 IPA。
//
// 参数：
//   - path：安装包文件路径
func Install(path string) {}

// IsInstalled 判断是否已经安装某个应用。
//
// 参数：
//   - packageName：应用包名
func IsInstalled(packageName string) (r0 bool) { return }

// Clear 清除应用数据；iOS 会先停止应用再清理数据。
//
// 参数：
//   - packageName：应用包名
func Clear(packageName string) {}

// ForceStop 强制停止应用。
//
// 参数：
//   - packageName：应用包名
func ForceStop(packageName string) {}

// Disable 禁用应用。仅支持安卓。
//
// 参数：
//   - packageName：应用包名
func Disable(packageName string) {}

// Enable 启用应用。仅支持安卓。
//
// 参数：
//   - packageName：应用包名
func Enable(packageName string) {}

// EnableAccessibility 启用无障碍服务。仅支持安卓。
//
// 参数：
//   - packageName：应用包名
func EnableAccessibility(packageName string) {}

// DisableAccessibility 关闭无障碍服务。仅支持安卓。
//
// 参数：
//   - packageName：应用包名
func DisableAccessibility(packageName string) {}

// IgnoreBattOpt 忽略应用电池优化。仅支持安卓。
//
// 参数：
//   - packageName：应用包名
func IgnoreBattOpt(packageName string) {}

// GetBrowserPackage 获取系统默认浏览器包名。
func GetBrowserPackage() (r0 string) { return }

// OpenUrl 使用默认浏览器打开指定网址。
//
// 参数：
//   - url：网站地址
func OpenUrl(url string) {}

// StartActivity 根据选项构造一个 Intent，并启动该 Activity。仅支持安卓。
//
// 参数：
//   - options：Intent 选项
func StartActivity(options IntentOptions) {}

// SendBroadcast 根据选项构造一个 Intent，并发送广播。仅支持安卓。
//
// 参数：
//   - options：Intent 选项
func SendBroadcast(options IntentOptions) {}

// StartService 根据选项构造一个 Intent，并启动服务。仅支持安卓。
//
// 参数：
//   - options：Intent 选项
func StartService(options IntentOptions) {}

// GetList 获取手机中所有应用列表，返回 []AppInfo。 | 字段 | 类型 | 说明 | |---|---|---| | PackageName | string | 应用包名，iOS 为 Bundle ID | | AppName | string | 应用显示名称 | | VersionName | string | 版本名称 | | VersionCode | string | 版本代码或构建号 | | IsSystemApp | bool | 是否系统应用 | | Enabled | bool | 安卓为实际启用状态；iOS 固定为 true，仅作为兼容值 |
//
// 参数：
//   - includeSystemApps：是否需要包含系统应用
func GetList(includeSystemApps bool) (r0 []AppInfo) { return }
