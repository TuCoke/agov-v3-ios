// Package storages 本地 KV 持久化(对标 AutoGo storages 包)。
// 实现:每个 table 一个 JSON 文件(map[string]string),读改写整文件——纯 Go、无 cgo、无 sqlite 依赖。
// 量级:面向"脚本存点状态/配置",非高频大数据;够用且零依赖。
package storages

import (
	"regexp"
	"sync"
)

// baseDir KV 文件存放目录(agent 以 shell/root 跑,可写 /data/local/tmp)。
var baseDir = "/data/local/tmp/autogov-storage"

var mu sync.Mutex

var safeTable = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// 净化表名,防路径穿越

// Get 取值;不存在返回 ""。
func Get(table, key string) string { var r0 string; return r0 }

// Put 存值。
func Put(table, key, value string) error { var r0 error; return r0 }

// Remove 删键。
func Remove(table, key string) error { var r0 error; return r0 }

// Contains 键是否存在。
func Contains(table, key string) bool { var r0 bool; return r0 }

// GetAll 取整表(副本)。
func GetAll(table string) map[string]string { var r0 map[string]string; return r0 }

// Clear 清空整表(删文件)。
func Clear(table string) error { var r0 error; return r0 }
