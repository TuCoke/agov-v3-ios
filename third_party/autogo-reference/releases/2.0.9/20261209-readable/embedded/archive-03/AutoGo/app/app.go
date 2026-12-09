// Package app 提供应用管理与应用间交互功能。
package app

import "github.com/Dasongzi1366/AutoGo/core"

type AppInfo struct {
	PackageName string // 包名
	AppName     string // 应用显示名称
	VersionName string // 版本名称
	VersionCode string // 版本代码
	IsSystemApp bool   // 是否系统应用
	Enabled     bool   // 是否启用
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

// CurrentPackage 获取当前前台应用包名。
func CurrentPackage() string { return core.AppCurrentPackage() }

// CurrentActivity 获取当前 Activity 类名，仅支持安卓。
func CurrentActivity() string { return core.AppCurrentActivity() }

// Launch 在主屏启动应用。
func Launch(packageName string) bool { return core.AppLaunchMain(packageName) }

// SelfPackage 获取当前脚本或宿主自身包名。
func SelfPackage() string { return core.AppSelfPackage() }

// GetName 获取应用显示名称。
func GetName(packageName string) string { return core.AppGetName(packageName) }

// GetIcon 获取应用图标数据。
func GetIcon(packageName string) []byte { return core.AppGetIcon(packageName) }

// GetVersion 获取应用版本号。
func GetVersion(packageName string) string { return core.AppGetVersion(packageName) }

// GetInstallPath 获取安卓基础 APK 路径或 iOS 的 .app 路径。
func GetInstallPath(packageName string) string { return core.AppGetInstallPath(packageName) }

// GetDataPath 获取应用内部数据目录。
func GetDataPath(packageName string) string { return core.AppGetDataPath(packageName) }

// OpenSetting 打开应用详情设置页，仅支持安卓。
func OpenSetting(packageName string) bool { return core.AppOpenSetting(packageName) }

// ViewFile 使用其他应用查看文件，仅支持安卓。
func ViewFile(path string) { core.AppViewFile(path) }

// EditFile 使用其他应用编辑文件，仅支持安卓。
func EditFile(path string) { core.AppEditFile(path) }

// Uninstall 卸载应用。
func Uninstall(packageName string) { core.AppUninstall(packageName) }

// Install 安装应用：安卓支持 APK/XAPK，iOS 支持 IPA。
func Install(path string) { core.AppInstall(path) }

// IsInstalled 判断应用是否已安装。
func IsInstalled(packageName string) bool { return core.AppIsInstalled(packageName) }

// Clear 清除应用数据。
func Clear(packageName string) { core.AppClear(packageName) }

// ForceStop 强制停止应用。
func ForceStop(packageName string) { core.AppForceStop(packageName) }

// Disable 禁用应用，仅支持安卓。
func Disable(packageName string) { core.AppDisable(packageName) }

// Enable 启用应用，仅支持安卓。
func Enable(packageName string) { core.AppEnable(packageName) }

// EnableAccessibility 启用应用无障碍服务，仅支持安卓。
func EnableAccessibility(packageName string) { core.AppEnableAccessibility(packageName) }

// DisableAccessibility 禁用应用无障碍服务，仅支持安卓。
func DisableAccessibility(packageName string) { core.AppDisableAccessibility(packageName) }

// IgnoreBattOpt 忽略应用电池优化，仅支持安卓。
func IgnoreBattOpt(packageName string) { core.AppIgnoreBattOpt(packageName) }

// GetBrowserPackage 获取安卓默认网页处理应用；iOS 固定返回 Safari。
func GetBrowserPackage() string { return core.AppGetBrowserPackage() }

// OpenUrl 按系统方式打开网址，不依赖 GetBrowserPackage。
func OpenUrl(url string) { core.AppOpenURL(url) }

// StartActivity 启动 Activity，仅支持安卓。
func StartActivity(options IntentOptions) { core.AppStartActivity(core.AppIntentOptions(options)) }

// SendBroadcast 发送广播，仅支持安卓。
func SendBroadcast(options IntentOptions) { core.AppSendBroadcast(core.AppIntentOptions(options)) }

// StartService 启动服务，仅支持安卓。
func StartService(options IntentOptions) { core.AppStartService(core.AppIntentOptions(options)) }

// GetList 获取已安装应用列表。iOS 的 Enabled 固定为 true，仅作为兼容值。
func GetList(includeSystemApps bool) []AppInfo {
	list := core.AppList(includeSystemApps)
	if list == nil {
		return nil
	}
	result := make([]AppInfo, len(list))
	for i, v := range list {
		result[i] = AppInfo{PackageName: v.PackageName, AppName: v.AppName, VersionName: v.VersionName,
			VersionCode: v.VersionCode, IsSystemApp: v.IsSystemApp, Enabled: v.Enabled}
	}
	return result
}
