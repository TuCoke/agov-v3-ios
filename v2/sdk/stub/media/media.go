// Package media 媒体库(胶水:am broadcast 触发媒体扫描)。
package media

// ScanFile 通知系统媒体库扫描文件(存进相册后让图库能看到)。
func ScanFileWithError(path string) error { var r0 error; return r0 }

func ScanFile(path string) {}
