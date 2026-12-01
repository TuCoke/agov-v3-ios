// Package testmedia 测试 media 包(媒体库扫描)。
package testmedia

import (
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/media"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("media —— 媒体库扫描")

	// 造一个文件,通知媒体库扫描(不校验图库可见性,只验命令通道)
	p := "/data/local/tmp/agov-scan.txt"
	_ = files.WriteWithError(p, "scan me")
	tk.A("ScanFile", media.ScanFileWithError(p) == nil)
	_ = files.RemoveWithError(p)
	tk.N("真实相册可见性需存到 /sdcard/DCIM 等媒体目录,这里只验证命令通道")
}
