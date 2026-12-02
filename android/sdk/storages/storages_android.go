//go:build android

// Package storages 本地 KV 存储(按表名分 JSON 文件,落在设备上,脚本重启后仍在)。纯 Go。
//
// 能力总览:Get / Put / Remove / Contains 按表读写单键、GetAll 取整表、Clear 清整表。
// 按 table 名分文件,适合存进度、账号态等需要跨脚本重启保留的小数据。并发安全。
package storages

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

var (
	baseDir = "/data/local/tmp/autogov-storage"
	mu      sync.Mutex
	safe    = regexp.MustCompile(`[^A-Za-z0-9_.-]`)
)

func tablePath(table string) string {
	return filepath.Join(baseDir, safe.ReplaceAllString(table, "_")+".json")
}

func load(table string) (map[string]string, error) {
	b, err := os.ReadFile(tablePath(table))
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err = json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("storages: table must contain a JSON object")
	}
	return m, nil
}

func save(table string, m map[string]string) error {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(m)
	return os.WriteFile(tablePath(table), b, 0o644)
}

// Get 读取 table 表里 key 的值;不存在返回空串。
func Get(table, key string) string { mu.Lock(); defer mu.Unlock(); m, _ := load(table); return m[key] }

// Put 在 table 表里写入 key=value(表文件不存在则创建)。
func PutWithError(table, key, value string) error {
	mu.Lock()
	defer mu.Unlock()
	m, err := load(table)
	if err != nil {
		return err
	}
	m[key] = value
	return save(table, m)
}

// Remove 从 table 表里删除 key。
func RemoveWithError(table, key string) error {
	mu.Lock()
	defer mu.Unlock()
	m, err := load(table)
	if err != nil {
		return err
	}
	delete(m, key)
	return save(table, m)
}

// Contains table 表里是否存在 key。
func Contains(table, key string) bool {
	mu.Lock()
	defer mu.Unlock()
	m, _ := load(table)
	_, ok := m[key]
	return ok
}

// GetAll 返回 table 表的全部键值对副本。
func GetAll(table string) map[string]string {
	mu.Lock()
	defer mu.Unlock()
	m, err := load(table)
	if err != nil {
		return map[string]string{}
	}
	return m
}

// Clear 清空整张 table 表(删除其表文件)。
func ClearWithError(table string) error {
	mu.Lock()
	defer mu.Unlock()
	return os.Remove(tablePath(table))
}

func Clear(table string) {
	ClearWithError(table)
}

func Put(table, key, value string) {
	PutWithError(table, key, value)
}

func Remove(table, key string) {
	RemoveWithError(table, key)
}
