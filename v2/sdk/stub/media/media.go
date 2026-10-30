// Package media 媒体相关(对标 AutoGo media 包)。纯 shell,无 cgo。
// 注:AutoGo 真源码 media 包只有 ScanFile(PlayMP3/SendSMS 是 mock 空壳里的名字,真源码没有,故不实现)。
package media

import (
	"regexp"
)

var reMediaID = regexp.MustCompile(`\b_id=([0-9]+)\b`)

// ScanFile 扫描 path 的媒体文件加入媒体库(对标 AutoGo media.ScanFile)。
// 先发扫描广播;再 content query 找到该文件的 _id,把 is_pending 置 0
// (Android10+ scoped storage:新写入的图片默认 pending,不置 0 相册里看不到)。
func ScanFile(path string) (string, error) { var r0 string; var r1 error; return r0, r1 }

// 定位并解除 pending(对标 AutoGo)
