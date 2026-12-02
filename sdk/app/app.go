//go:build ios

package app

import (
	"encoding/json"
	"mime"
	"path/filepath"
	"strings"

	"gomaton.dev/sdk/core"
)

type AppInfo struct {
	PackageName string // bundleIdentifier
	AppName     string // 应用显示名称
	VersionName string // 版本号
	VersionCode string // 构建号
	IsSystemApp bool   // 是否系统应用
}

// CurrentPackage 获取当前前台应用包名(bundleID)
func CurrentPackage() string {
	return core.AppFrontmost()
}

// Launch 启动应用
func Launch(packageName string) bool {
	return core.AppLaunch(packageName)
}

// ForceStop 关闭应用（通过 FBSSystemService 系统级终止）
func ForceStop(packageName string) {
	core.AppKill(packageName)
}

// GetList 获取已安装应用列表
func GetList(includeSystemApps bool) []AppInfo {
	jsonStr := core.AppGetListJSON(includeSystemApps)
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
		}
	}
	return result
}

// SelfPackage 获取自身应用包名(bundleID)
func SelfPackage() string {
	return core.AppSelfBundleID()
}

// GetBundlePath 通过包名获取应用安装包(.app)路径
func GetBundlePath(packageName string) string {
	return core.AppGetBundlePath(packageName)
}

// GetDataPath 通过包名获取应用数据目录路径
func GetDataPath(packageName string) string {
	return core.AppGetDataPath(packageName)
}

// GetName 通过包名获取应用显示名称
func GetName(packageName string) string {
	return core.AppGetName(packageName)
}

// GetVersion 获取应用版本号
func GetVersion(packageName string) string {
	return core.AppGetVersion(packageName)
}

// GetIcon 获取应用图标（PNG 数据）
func GetIcon(packageName string) []byte {
	return core.AppGetIcon(packageName)
}

// IsInstalled 判断是否已安装某个应用
func IsInstalled(packageName string) bool {
	return core.AppIsInstalled(packageName)
}

// Uninstall 卸载应用
func Uninstall(packageName string) {
	core.AppUninstall(packageName)
}

// Install 安装 IPA 文件
func Install(path string) {
	core.AppInstall(path)
}

// Clear 清除应用数据（会先关闭应用再清除）
func Clear(packageName string) {
	core.AppKill(packageName)
	core.AppClearData(packageName)
}

// OpenUrl 用系统默认方式打开 URL
func OpenUrl(url string) {
	core.AppOpenURL(url)
}

func getMimeType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".txt":
		return "text/plain"
	case ".pdf":
		return "application/pdf"
	case ".ipa":
		return "application/octet-stream"
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".m4a":
		return "audio/mp4"
	default:
		mimeType := mime.TypeByExtension(ext)
		if mimeType == "" {
			return "*/*"
		}
		return mimeType
	}
}
