// Package scripts 保存平台审核后内置的只读模板，普通用户不能上传或编辑源码。
package scripts

import (
	"embed"
	"io/fs"
)

//go:embed templates/*/manifest.json templates/*/main.mjs
var assets embed.FS

// Files 新模板只需加入清单与 main.mjs，随服务端发布，无需改任务内核。
func Files() fs.FS { return assets }
