//go:build android

// Package media 媒体库(胶水:am broadcast 触发媒体扫描)。
package media

import (
	"gomaton.dev/sdk/internal/dev"
)

// ScanFile 通知系统媒体库扫描文件(存进相册后让图库能看到)。
func ScanFileWithError(path string) error {
	return dev.Run("am broadcast -a android.intent.action.MEDIA_SCANNER_SCAN_FILE -d file://" + path)
}

func ScanFile(path string) {
	ScanFileWithError(path)
}
