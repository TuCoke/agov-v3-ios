// Package storages 本地 KV 存储(按表名分 JSON 文件,落在设备上,脚本重启后仍在)。纯 Go。
package storages

import (
	"regexp"
	"sync"
)

var (
	baseDir = "/data/local/tmp/autogov-storage"
	mu      sync.Mutex
	safe    = regexp.MustCompile(`[^A-Za-z0-9_.-]`)
)

func Get(table, key string) string { var r0 string; return r0 }

func Put(table, key, value string) error { var r0 error; return r0 }

func Remove(table, key string) error { var r0 error; return r0 }

func Contains(table, key string) bool { var r0 bool; return r0 }

func GetAll(table string) map[string]string { var r0 map[string]string; return r0 }

func Clear(table string) error { var r0 error; return r0 }
