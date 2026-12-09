//go:build android

package core

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"mime"
	"path/filepath"
	"regexp"
	"strings"
)

// AppCurrentPackage 获取当前页面应用包名
func AppCurrentPackage() string {
	re := regexp.MustCompile(`mCurrentFocus=Window\{[^}]+\s([^\s/]+)/([^\s}]+)`)
	output := Shell("dumpsys window | grep mCurrentFocus")
	match := re.FindStringSubmatch(output)
	if len(match) > 2 {
		return match[1]
	}
	return ""
}

// AppCurrentActivity 获取当前页面应用类名
func AppCurrentActivity() string {
	re := regexp.MustCompile(`mCurrentFocus=Window\{[^}]+\s([^\s/]+)/([^\s}]+)`)
	output := Shell("dumpsys window | grep mCurrentFocus")
	match := re.FindStringSubmatch(output)
	if len(match) > 2 {
		return match[2]
	}
	return ""
}

// AppLaunchMain 通过应用包名在主屏启动应用。成功返回true；否则返回false。
func AppLaunchMain(packageName string) bool {
	if os.Getuid() != 2000 {
		return strings.Contains(Shell("am start -n $(cmd package resolve-activity --brief "+packageName+" android.intent.action.MAIN | grep "+packageName+"/)"), "Starting")
	} else {
		return AppLaunch(packageName, 0)
	}
}

// AppSelfPackage 获取当前脚本/宿主自身的包名。
func AppSelfPackage() string {
	if os.Getenv("APPPID") != "" {
		dir := filepath.Dir(os.Args[0])
		return filepath.Base(dir)
	}
	return ""
}

// AppList 获取手机中所有应用列表。
func AppList(includeSystemApps bool) []AppInfo {
	list := AppGetList(includeSystemApps)
	// 保留原 app.GetList 的非 nil 空列表语义，字段转换由公共 app 包完成。
	if list == nil {
		return []AppInfo{}
	}
	return list
}

func AppGetName(packageName string) string {
	list := AppGetList(true)
	for _, v := range list {
		if v.PackageName == packageName {
			return v.AppName
		}
	}
	return ""
}

// AppOpenSetting 打开应用的详情页(设置页)。如果找不到该应用，返回false; 否则返回true。
func AppOpenSetting(packageName string) bool {
	return !strings.Contains(Shell(`am start -a android.settings.APPLICATION_DETAILS_SETTINGS -d "package:`+packageName+`"`), "Error:")
}

// AppViewFile 用其他应用查看文件。文件不存在的情况由查看文件的应用处理。
func AppViewFile(path string) {
	AppStartActivity(AppIntentOptions{
		Action: "VIEW",
		Type:   appMimeType(path),
		Data:   "file://" + path,
	})
}

// AppEditFile 用其他应用编辑文件。文件不存在的情况由编辑文件的应用处理
func AppEditFile(path string) {
	AppStartActivity(AppIntentOptions{
		Action: "EDIT",
		Type:   appMimeType(path),
		Data:   "file://" + path,
	})
}

// AppUninstall 卸载应用
func AppUninstall(packageName string) {
	Shell("pm uninstall " + packageName)
}

// AppInstall 安装应用（支持 APK 和 XAPK）
func AppInstall(path string) {
	if strings.HasSuffix(strings.ToLower(path), ".xapk") {
		appInstallXapk(path)
	} else {
		appInstallApk(path)
	}
}

// AppIsInstalled 判断是否已经安装某个应用
func AppIsInstalled(packageName string) bool {
	return Shell("pm list packages | grep "+packageName) != ""
}

// AppClear 清除应用数据
func AppClear(packageName string) {
	Shell("pm clear " + packageName)
}

// AppForceStop 强制停止应用
func AppForceStop(packageName string) {
	Shell("am force-stop " + packageName)
}

// AppDisable 禁用应用
func AppDisable(packageName string) {
	Shell("pm disable-user " + packageName)
}

// AppEnable 启用应用
func AppEnable(packageName string) {
	Shell("pm enable " + packageName)
}

// AppEnableAccessibility 启用无障碍服务
func AppEnableAccessibility(packageName string) {
	ret := Shell(`dumpsys package ` + packageName + ` | grep -A 1 "BIND_ACCESSIBILITY_SERVICE" | grep "` + packageName + `/"`)
	parts := strings.Fields(ret)
	if len(parts) < 2 {
		return
	}
	list := Shell("settings get secure enabled_accessibility_services")
	if strings.Contains(list, packageName) {
		return
	}
	if list == "" {
		list = parts[1]
	} else {
		list += ":" + parts[1]
	}
	Shell("settings put secure enabled_accessibility_services \"" + list + "\"")
}

// AppDisableAccessibility 禁用无障碍服务
func AppDisableAccessibility(packageName string) {
	ret := Shell(`dumpsys package ` + packageName + ` | grep -A 1 "BIND_ACCESSIBILITY_SERVICE" | grep "` + packageName + `/"`)
	parts := strings.Fields(ret)
	if len(parts) < 2 {
		return
	}
	list := Shell("settings get secure enabled_accessibility_services")
	services := strings.Split(list, ":")
	var filtered []string
	for _, s := range services {
		if s != parts[1] {
			filtered = append(filtered, s)
		}
	}
	Shell("settings put secure enabled_accessibility_services \"" + strings.Join(filtered, ":") + "\"")
}

// AppIgnoreBattOpt 忽略电池优化
func AppIgnoreBattOpt(packageName string) {
	Shell("dumpsys deviceidle whitelist +" + packageName)
	Shell("appops set " + packageName + " RUN_ANY_IN_BACKGROUND allow")
	Shell("appops set " + packageName + " RUN_IN_BACKGROUND allow")
}

// AppOpenURL 用浏览器打开网站url。
func AppOpenURL(url string) {
	AppStartActivity(AppIntentOptions{
		Action: "VIEW",
		Data:   url,
	})
}

// AppStartActivity 根据选项构造一个Intent，并启动该Activity。
func AppStartActivity(options AppIntentOptions) {
	Shell(appBuildIntentCommand(options, "start"))
}

// AppSendBroadcast 根据选项构造一个Intent，并发送该广播。
func AppSendBroadcast(options AppIntentOptions) {
	Shell(appBuildIntentCommand(options, "broadcast"))
}

// AppStartService 根据选项构造一个Intent，并启动该服务。
func AppStartService(options AppIntentOptions) {
	Shell(appBuildIntentCommand(options, "startservice"))
}

func appBuildIntentCommand(options AppIntentOptions, commandType string) string {
	var commandBuilder strings.Builder

	commandBuilder.WriteString("am " + commandType)

	if options.Action != "" {
		if strings.HasPrefix(options.Action, "android.") {
			commandBuilder.WriteString(" -a " + options.Action)
		} else {
			commandBuilder.WriteString(" -a android.intent.action." + options.Action)
		}
	}

	if options.Type != "" {
		commandBuilder.WriteString(" -t " + options.Type)
	}

	if options.Data != "" {
		commandBuilder.WriteString(" -d \"" + options.Data + "\"")
	}

	for _, category := range options.Category {
		commandBuilder.WriteString(" -c " + category)
	}

	if options.PackageName != "" {
		if strings.Contains(options.PackageName, "/") {
			commandBuilder.WriteString(" -n " + options.PackageName)
		} else {
			commandBuilder.WriteString(" -p " + options.PackageName)
		}
	}

	for key, value := range options.Extras {
		commandBuilder.WriteString(" --es " + key + " \"" + value + "\"")
	}

	for _, flag := range options.Flags {
		if strings.HasPrefix(flag, "0x") || strings.HasPrefix(flag, "0X") {
			commandBuilder.WriteString(" -f " + flag)
		} else {
			flagMap := map[string]string{
				// 基础任务栈控制 Flag
				"FLAG_ACTIVITY_NEW_TASK":             "0x10000000",
				"FLAG_ACTIVITY_CLEAR_TOP":            "0x04000000",
				"FLAG_ACTIVITY_SINGLE_TOP":           "0x20000000",
				"FLAG_ACTIVITY_CLEAR_TASK":           "0x08000000",
				"FLAG_ACTIVITY_MULTIPLE_TASK":        "0x00000800", // 修复：原错误值 0x08000000，正确值 0x00000800（已废弃）
				"FLAG_ACTIVITY_RESET_TASK_IF_NEEDED": "0x00200000",
				"FLAG_ACTIVITY_TASK_ON_HOME":         "0x00008000",
				"FLAG_ACTIVITY_REORDER_TO_FRONT":     "0x00020000",

				// 历史与生命周期控制 Flag
				"FLAG_ACTIVITY_NO_HISTORY":           "0x40000000",
				"FLAG_ACTIVITY_EXCLUDE_FROM_RECENTS": "0x00800000",
				"FLAG_ACTIVITY_FORWARD_RESULT":       "0x02000000",
				"FLAG_ACTIVITY_PREVIOUS_IS_TOP":      "0x01000000",

				// 文档与窗口控制 Flag
				"FLAG_ACTIVITY_NEW_DOCUMENT":          "0x00080000",
				"FLAG_ACTIVITY_NO_ANIMATION":          "0x00010000",
				"FLAG_ACTIVITY_CLEAR_WHEN_TASK_RESET": "0x00040000",

				// 启动模式相关 Flag（系统自动设置/已废弃）
				"FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY": "0x00100000",
				"FLAG_ACTIVITY_BROUGHT_TO_FRONT":      "0x00400000",
				"FLAG_ACTIVITY_RETAIN_IN_RECENTS":     "0x00002000",

				// 补充：开发中常用的额外 Flag
				"FLAG_ACTIVITY_NO_USER_ACTION":      "0x00000400", // 跳过 onUserLeaveHint 回调（后台启动Activity）
				"FLAG_ACTIVITY_LAUNCH_ADJACENT":     "0x00001000", // API24+ 分屏模式相邻启动
				"FLAG_ACTIVITY_REQUIRE_DEFAULT":     "0x00004000", // API28+ 强制使用默认启动模式
				"FLAG_ACTIVITY_REQUIRE_NON_BROWSER": "0x00008000", // API29+ 禁止浏览器启动该Activity
				"FLAG_ACTIVITY_NEW_INSTANCE":        "0x00000010", // 已废弃，强制新建实例
				"FLAG_ACTIVITY_NO_INPUT_FLAGS":      "0x00000008", // 禁用输入相关Flag（如屏蔽软键盘）
				"FLAG_ACTIVITY_MATCH_EXTERNAL":      "0x00010000", // API26+ 匹配外部存储的Activity实例
			}
			if hexValue, ok := flagMap[flag]; ok {
				commandBuilder.WriteString(" -f " + hexValue)
			} else {
				// If flag name not found, try to use it directly (might be already hex)
				commandBuilder.WriteString(" -f " + flag)
			}
		}
	}

	return commandBuilder.String()
}

func appMimeType(path string) string {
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
	case ".apk":
		return "application/vnd.android.package-archive"
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".ogg":
		return "audio/ogg"
	case ".flac":
		return "audio/flac"
	case ".aac":
		return "audio/aac"
	case ".m4a":
		return "audio/mp4"
	default:
		// Try to detect mime type based on file extension
		mimeType := mime.TypeByExtension(ext)
		if mimeType == "" {
			return "*/*"
		}
		return mimeType
	}
}

func AppGetVersion(packageName string) string {
	parts := strings.SplitN(Shell("pm dump "+packageName+" | grep -E 'versionName'"), "=", 2)
	if len(parts) == 2 {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

// appInstallApk 安装普通 APK
func appInstallApk(path string) {
	if strings.HasPrefix(path, "/data/local/tmp/") {
		// 已在 /data/local/tmp/ 目录，直接安装
		Shell("pm install -r " + path)
	} else {
		// 复制到 /data/local/tmp/ 目录，使用时间戳作为文件名
		tmpPath := fmt.Sprintf("/data/local/tmp/%d.apk", time.Now().UnixNano())
		Shell("cp -rf " + path + " " + tmpPath)
		Shell("pm install -r " + tmpPath)
		// 安装完成后删除复制的文件
		Shell("rm -f " + tmpPath)
	}
}

// appInstallXapk 安装 XAPK（分包 APK）
func appInstallXapk(xapkPath string) {
	// 创建临时目录
	tempDir := fmt.Sprintf("/data/local/tmp/xapk_install_%d", time.Now().UnixNano())
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return
	}
	defer os.RemoveAll(tempDir)

	// 解压 XAPK
	if err := appUnzipFile(xapkPath, tempDir); err != nil {
		return
	}

	// 解析 manifest.json 获取包名
	var packageName string
	manifestPath := filepath.Join(tempDir, "manifest.json")
	if data, err := os.ReadFile(manifestPath); err == nil {
		var manifest struct {
			PackageName string `json:"package_name"`
		}
		if json.Unmarshal(data, &manifest) == nil {
			packageName = manifest.PackageName
		}
	}

	// 查找所有 APK 文件
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return
	}

	var apkFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".apk") {
			apkFiles = append(apkFiles, filepath.Join(tempDir, entry.Name()))
		}
	}

	if len(apkFiles) == 0 {
		return
	}

	// 计算总大小
	var totalSize int64
	for _, apk := range apkFiles {
		if info, err := os.Stat(apk); err == nil {
			totalSize += info.Size()
		}
	}

	// 创建安装会话
	output := Shell(fmt.Sprintf("pm install-create -S %d", totalSize))
	re := regexp.MustCompile(`\[(\d+)\]`)
	match := re.FindStringSubmatch(output)
	if len(match) < 2 {
		return
	}
	sessionID := match[1]

	// 写入 APK 文件
	for i, apk := range apkFiles {
		info, err := os.Stat(apk)
		if err != nil {
			Shell("pm install-abandon " + sessionID)
			return
		}
		result := Shell(fmt.Sprintf("pm install-write -S %d %s %d %s", info.Size(), sessionID, i, apk))
		if strings.Contains(result, "Error") || strings.Contains(result, "Exception") {
			Shell("pm install-abandon " + sessionID)
			return
		}
	}

	// 提交安装
	Shell("pm install-commit " + sessionID)

	// 处理 OBB 文件
	if packageName != "" {
		obbSource := filepath.Join(tempDir, "Android", "obb", packageName)
		if info, err := os.Stat(obbSource); err == nil && info.IsDir() {
			obbTarget := filepath.Join("/sdcard/Android/obb", packageName)
			os.MkdirAll(obbTarget, 0755)
			Shell(fmt.Sprintf("cp -r %s/* %s/", obbSource, obbTarget))
		}
	}
}

// appUnzipFile 解压 ZIP 文件到指定目录
func appUnzipFile(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		fpath := filepath.Join(dest, f.Name)

		// 安全检查：防止 zip slip 攻击
		if !strings.HasPrefix(fpath, filepath.Clean(dest)+string(os.PathSeparator)) {
			continue
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, os.ModePerm)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()

		if err != nil {
			return err
		}
	}
	return nil
}
