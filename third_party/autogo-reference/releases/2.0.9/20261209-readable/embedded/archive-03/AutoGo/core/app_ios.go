//go:build ios

package core

import "encoding/json"

type AppInfo struct {
	PackageName string // 包名
	AppName     string // 应用显示名称
	VersionName string // 版本名称
	VersionCode string // 版本代码
	IsSystemApp bool   // 是否系统应用
	Enabled     bool   // 是否启用
}

func AppList(includeSystemApps bool) []AppInfo {
	jsonStr := AppGetListJSON(includeSystemApps)
	var raw []struct {
		PackageName string `json:"packageName"`
		AppName     string `json:"appName"`
		VersionName string `json:"versionName"`
		VersionCode string `json:"versionCode"`
		IsSystemApp bool   `json:"isSystemApp"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil
	}
	result := make([]AppInfo, len(raw))
	for i, v := range raw {
		result[i] = AppInfo{
			PackageName: v.PackageName,
			AppName:     v.AppName,
			VersionName: v.VersionName,
			VersionCode: v.VersionCode,
			IsSystemApp: v.IsSystemApp,
			Enabled:     true,
		}
	}
	return result
}

func AppCurrentPackage() string                   { return AppFrontmost() }
func AppLaunchMain(packageName string) bool       { return AppLaunch(packageName) }
func AppSelfPackage() string                      { return AppSelfBundleID() }
func AppForceStop(packageName string)             { AppKill(packageName) }
func AppClear(packageName string)                 { AppKill(packageName); AppClearData(packageName) }
func AppGetInstallPath(packageName string) string { return AppGetBundlePath(packageName) }

// AppGetBrowserPackage 固定返回 Safari，不查询用户设置的默认浏览器。
func AppGetBrowserPackage() string { return "com.apple.mobilesafari" }

// 以下操作仅适用于安卓，iOS 保留声明供跨平台脚本引用。
func AppCurrentActivity() string                 { return "" }
func AppOpenSetting(packageName string) bool     { return false }
func AppViewFile(path string)                    {}
func AppEditFile(path string)                    {}
func AppDisable(packageName string)              {}
func AppEnable(packageName string)               {}
func AppEnableAccessibility(packageName string)  {}
func AppDisableAccessibility(packageName string) {}
func AppIgnoreBattOpt(packageName string)        {}
func AppStartActivity(options AppIntentOptions)  {}
func AppSendBroadcast(options AppIntentOptions)  {}
func AppStartService(options AppIntentOptions)   {}
