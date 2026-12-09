//go:build android

package core

import (
	"path/filepath"
	"regexp"
	"strings"
)

var appPackageName = regexp.MustCompile(`^[A-Za-z0-9_]+(?:\.[A-Za-z0-9_]+)*$`)

// AppGetInstallPath 返回 pm path 的首个 APK，即基础 APK，而非安装目录或所有分包。
func AppGetInstallPath(packageName string) string {
	if !appPackageName.MatchString(packageName) {
		return ""
	}
	return appParseInstallPath(Shell("pm path '" + packageName + "'"))
}

func appParseInstallPath(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "package:") {
			continue
		}
		path := strings.TrimSpace(strings.TrimPrefix(line, "package:"))
		if filepath.IsAbs(path) && strings.HasSuffix(strings.ToLower(path), ".apk") {
			return path
		}
	}
	return ""
}

// AppGetDataPath 使用系统包信息中的 dataDir，不拼接 /data/data 或外部存储路径。
func AppGetDataPath(packageName string) string {
	if !appPackageName.MatchString(packageName) {
		return ""
	}
	return appParseDataPath(Shell("dumpsys package '"+packageName+"'"), packageName)
}

func appParseDataPath(output, packageName string) string {
	inPackage := false
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Package [") {
			inPackage = strings.HasPrefix(line, "Package ["+packageName+"] (")
			continue
		}
		if !inPackage || !strings.HasPrefix(line, "dataDir=") {
			continue
		}
		path := strings.TrimSpace(strings.TrimPrefix(line, "dataDir="))
		if filepath.IsAbs(path) {
			return path
		}
		return ""
	}
	return ""
}
