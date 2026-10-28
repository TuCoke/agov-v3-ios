// Package media 媒体相关(对标 AutoGo media 包)。纯 shell,无 cgo。
// 注:AutoGo 真源码 media 包只有 ScanFile(PlayMP3/SendSMS 是 mock 空壳里的名字,真源码没有,故不实现)。
package media

import (
	"regexp"
	"strings"

	"autogov1/v2/device/android/system/shell"
)

var reMediaID = regexp.MustCompile(`\b_id=([0-9]+)\b`)

// ScanFile 扫描 path 的媒体文件加入媒体库(对标 AutoGo media.ScanFile)。
// 先发扫描广播;再 content query 找到该文件的 _id,把 is_pending 置 0
// (Android10+ scoped storage:新写入的图片默认 pending,不置 0 相册里看不到)。
func ScanFile(path string) (string, error) {
	out, err := shell.Out(`am broadcast -a android.intent.action.MEDIA_SCANNER_SCAN_FILE -d "file://` + path + `" 2>&1`)
	// 定位并解除 pending(对标 AutoGo)
	mediaPath := strings.Replace(path, "/sdcard", "/storage/emulated/0", 1)
	result, _ := shell.Out(`content query --uri content://media/external/images/media 2>/dev/null`)
	for _, line := range strings.Split(result, "\n") {
		if strings.Contains(line, "_data="+mediaPath) {
			if m := reMediaID.FindStringSubmatch(line); len(m) == 2 {
				_ = shell.Run("content update --uri content://media/external/images/media/" + m[1] + " --bind is_pending:i:0 2>/dev/null")
			}
			break
		}
	}
	return strings.TrimSpace(out), err
}
