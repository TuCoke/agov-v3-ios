// Package storages 本地 KV 持久化(对标 AutoGo storages 包)。
// 实现:每个 table 一个 JSON 文件(map[string]string),读改写整文件——纯 Go、无 cgo、无 sqlite 依赖。
// 量级:面向"脚本存点状态/配置",非高频大数据;够用且零依赖。
package storages

import (
	"autogov1/v2/device/android/layout"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

// baseDir KV 文件存放目录(agent 以 shell/root 跑,可写 /data/local/tmp/autogov2)。
var baseDir = layout.File("autogov-storage")

var mu sync.Mutex

var safeTable = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func tablePath(table string) string {
	// 净化表名,防路径穿越
	return filepath.Join(baseDir, safeTable.ReplaceAllString(table, "_")+".json")
}

func load(table string) map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(tablePath(table))
	if err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func save(table string, m map[string]string) error {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return err
	}
	b, _ := json.Marshal(m)
	return os.WriteFile(tablePath(table), b, 0644)
}

// Get 取值;不存在返回 ""。
func Get(table, key string) string {
	mu.Lock()
	defer mu.Unlock()
	return load(table)[key]
}

// Put 存值。
func Put(table, key, value string) error {
	mu.Lock()
	defer mu.Unlock()
	m := load(table)
	m[key] = value
	return save(table, m)
}

// Remove 删键。
func Remove(table, key string) error {
	mu.Lock()
	defer mu.Unlock()
	m := load(table)
	delete(m, key)
	return save(table, m)
}

// Contains 键是否存在。
func Contains(table, key string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, ok := load(table)[key]
	return ok
}

// GetAll 取整表(副本)。
func GetAll(table string) map[string]string {
	mu.Lock()
	defer mu.Unlock()
	return load(table)
}

// Clear 清空整表(删文件)。
func Clear(table string) error {
	mu.Lock()
	defer mu.Unlock()
	err := os.Remove(tablePath(table))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
