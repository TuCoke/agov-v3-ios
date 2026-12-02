package app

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

	"github.com/Dasongzi1366/AutoGo/core"
)

// AppInfo 应用信息结构体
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

// CurrentPackage 获取当前页面应用包名
func CurrentPackage() string {
	re := regexp.MustCompile(`mCurrentFocus=Window\{[^}]+\s([^\s/]+)/([^\s}]+)`)
	output := core.Shell("dumpsys window | grep mCurrentFocus")
	match := re.FindStringSubmatch(output)
	if len(match) > 2 {
		return match[1]
	}
	return ""
}

// CurrentActivity 获取当前页面应用类名
func CurrentActivity() string {
	re := regexp.MustCompile(`mCurrentFocus=Window\{[^}]+\s([^\s/]+)/([^\s}]+)`)
	output := core.Shell("dumpsys window | grep mCurrentFocus")
	match := re.FindStringSubmatch(output)
	if len(match) > 2 {
		return match[2]
	}
	return ""
}

// Launch 通过应用包名启动应用。成功返回true；否则返回false。
func Launch(packageName string, displayId int) bool {
	if displayId == 0 && os.Getuid() != 2000 {
		return strings.Contains(core.Shell("am start -n $(cmd package resolve-activity --brief "+packageName+" android.intent.action.MAIN | grep "+packageName+"/)"), "Starting")
	} else {
		return core.AppLaunch(packageName, displayId)
	}
}

// SelfPackage 获取当前脚本/宿主自身的包名。
func SelfPackage() string {
	if os.Getenv("APPPID") != "" {
		dir := filepath.Dir(os.Args[0])
		return filepath.Base(dir)
	}
	return ""
}

// GetList 获取手机中所有应用列表。
func GetList(includeSystemApps bool) []AppInfo {
	list := core.AppGetList(includeSystemApps)
	result := make([]AppInfo, len(list))
	for i, v := range list {
		result[i] = AppInfo{
			PackageName: v.PackageName,
			AppName:     v.AppName,
			VersionName: v.VersionName,
			VersionCode: v.VersionCode,
			IsSystemApp: v.IsSystemApp,
			Enabled:     v.Enabled,
		}
	}
	return result
}

func GetName(packageName string) string {
	list := core.AppGetList(true)
	for _, v := range list {
		if v.PackageName == packageName {
			return v.AppName
		}
	}
	return ""
}

// OpenSetting 打开应用的详情页(设置页)。如果找不到该应用，返回false; 否则返回true。
func OpenSetting(packageName string) bool {
	return !strings.Contains(core.Shell(`am start -a android.settings.APPLICATION_DETAILS_SETTINGS -d "package:`+packageName+`"`), "Error:")
}

// ViewFile 用其他应用查看文件。文件不存在的情况由查看文件的应用处理。
func ViewFile(path string) {
	StartActivity(IntentOptions{
		Action: "VIEW",
		Type:   getMimeType(path),
		Data:   "file://" + path,
	})
}

// EditFile 用其他应用编辑文件。文件不存在的情况由编辑文件的应用处理
func EditFile(path string) {
	StartActivity(IntentOptions{
		Action: "EDIT",
		Type:   getMimeType(path),
		Data:   "file://" + path,
	})
}

// Uninstall 卸载应用
func Uninstall(packageName string) {
	core.Shell("pm uninstall " + packageName)
}

// Install 安装应用（支持 APK 和 XAPK）
func Install(path string) {
	if strings.HasSuffix(strings.ToLower(path), ".xapk") {
		installXapk(path)
	} else {
		installApk(path)
	}
}

// IsInstalled 判断是否已经安装某个应用
func IsInstalled(packageName string) bool {
	return core.Shell("pm list packages | grep "+packageName) != ""
}

// Clear 清除应用数据
func Clear(packageName string) {
	core.Shell("pm clear " + packageName)
}

// ForceStop 强制停止应用
func ForceStop(packageName string) {
	core.Shell("am force-stop " + packageName)
}

// Disable 禁用应用
func Disable(packageName string) {
	core.Shell("pm disable-user " + packageName)
}

// Enable 启用应用
func Enable(packageName string) {
	core.Shell("pm enable " + packageName)
}

// EnableAccessibility 启用无障碍服务
func EnableAccessibility(packageName string) {
	ret := core.Shell(`dumpsys package ` + packageName + ` | grep -A 1 "BIND_ACCESSIBILITY_SERVICE" | grep "` + packageName + `/"`)
	parts := strings.Fields(ret)
	if len(parts) < 2 {
		return
	}
	list := core.Shell("settings get secure enabled_accessibility_services")
	if strings.Contains(list, packageName) {
		return
	}
	if list == "" {
		list = parts[1]
	} else {
		list += ":" + parts[1]
	}
	core.Shell("settings put secure enabled_accessibility_services \"" + list + "\"")
}

// DisableAccessibility 禁用无障碍服务
func DisableAccessibility(packageName string) {
	ret := core.Shell(`dumpsys package ` + packageName + ` | grep -A 1 "BIND_ACCESSIBILITY_SERVICE" | grep "` + packageName + `/"`)
	parts := strings.Fields(ret)
	if len(parts) < 2 {
		return
	}
	list := core.Shell("settings get secure enabled_accessibility_services")
	services := strings.Split(list, ":")
	var filtered []string
	for _, s := range services {
		if s != parts[1] {
			filtered = append(filtered, s)
		}
	}
	core.Shell("settings put secure enabled_accessibility_services \"" + strings.Join(filtered, ":") + "\"")
}

// IgnoreBattOpt 忽略电池优化
func IgnoreBattOpt(packageName string) {
	core.Shell("dumpsys deviceidle whitelist +" + packageName)
	core.Shell("appops set " + packageName + " RUN_ANY_IN_BACKGROUND allow")
	core.Shell("appops set " + packageName + " RUN_IN_BACKGROUND allow")
}

// GetBrowserPackage 获取系统默认浏览器包名
func GetBrowserPackage() string {
	str := core.Shell("pm resolve-activity -a android.intent.action.VIEW -d http://example.com")
	re := regexp.MustCompile(`packageName=([a-zA-Z0-9_]+\.[^\s]+)`)
	match := re.FindStringSubmatch(str)
	if len(match) >= 2 {
		return match[1]
	}
	return ""
}

// OpenUrl 用浏览器打开网站url。
func OpenUrl(url string) {
	StartActivity(IntentOptions{
		Action: "VIEW",
		Data:   url,
	})
}

// StartActivity 根据选项构造一个Intent，并启动该Activity。
func StartActivity(options IntentOptions) {
	core.Shell(buildIntentCommand(options, "start"))
}

// SendBroadcast 根据选项构造一个Intent，并发送该广播。
func SendBroadcast(options IntentOptions) {
	core.Shell(buildIntentCommand(options, "broadcast"))
}

// StartService 根据选项构造一个Intent，并启动该服务。
func StartService(options IntentOptions) {
	core.Shell(buildIntentCommand(options, "startservice"))
}

func buildIntentCommand(options IntentOptions, commandType string) string {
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

func GetIcon(packageName string) []byte {
	return core.AppGetIcon(packageName)
}

func GetVersion(packageName string) string {
	parts := strings.SplitN(core.Shell("pm dump "+packageName+" | grep -E 'versionName'"), "=", 2)
	if len(parts) == 2 {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

// installApk 安装普通 APK
func installApk(path string) {
	if strings.HasPrefix(path, "/data/local/tmp/") {
		// 已在 /data/local/tmp/ 目录，直接安装
		core.Shell("pm install -r " + path)
	} else {
		// 复制到 /data/local/tmp/ 目录，使用时间戳作为文件名
		tmpPath := fmt.Sprintf("/data/local/tmp/%d.apk", time.Now().UnixNano())
		core.Shell("cp -rf " + path + " " + tmpPath)
		core.Shell("pm install -r " + tmpPath)
		// 安装完成后删除复制的文件
		core.Shell("rm -f " + tmpPath)
	}
}

// installXapk 安装 XAPK（分包 APK）
func installXapk(xapkPath string) {
	// 创建临时目录
	tempDir := fmt.Sprintf("/data/local/tmp/xapk_install_%d", time.Now().UnixNano())
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return
	}
	defer os.RemoveAll(tempDir)

	// 解压 XAPK
	if err := unzipFile(xapkPath, tempDir); err != nil {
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
	output := core.Shell(fmt.Sprintf("pm install-create -S %d", totalSize))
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
			core.Shell("pm install-abandon " + sessionID)
			return
		}
		result := core.Shell(fmt.Sprintf("pm install-write -S %d %s %d %s", info.Size(), sessionID, i, apk))
		if strings.Contains(result, "Error") || strings.Contains(result, "Exception") {
			core.Shell("pm install-abandon " + sessionID)
			return
		}
	}

	// 提交安装
	core.Shell("pm install-commit " + sessionID)

	// 处理 OBB 文件
	if packageName != "" {
		obbSource := filepath.Join(tempDir, "Android", "obb", packageName)
		if info, err := os.Stat(obbSource); err == nil && info.IsDir() {
			obbTarget := filepath.Join("/sdcard/Android/obb", packageName)
			os.MkdirAll(obbTarget, 0755)
			core.Shell(fmt.Sprintf("cp -r %s/* %s/", obbSource, obbTarget))
		}
	}
}

// unzipFile 解压 ZIP 文件到指定目录
func unzipFile(src, dest string) error {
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
