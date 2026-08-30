// Package storages 本地 KV 存储(按表名分 JSON 文件,落在设备上,脚本重启后仍在)。纯 Go。
package storages

import (
	"encoding/json"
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

func load(table string) map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(tablePath(table)); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func save(table string, m map[string]string) error {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(m)
	return os.WriteFile(tablePath(table), b, 0o644)
}

func Get(table, key string) string { mu.Lock(); defer mu.Unlock(); return load(table)[key] }

func Put(table, key, value string) error {
	mu.Lock()
	defer mu.Unlock()
	m := load(table)
	m[key] = value
	return save(table, m)
}

func Remove(table, key string) error {
	mu.Lock()
	defer mu.Unlock()
	m := load(table)
	delete(m, key)
	return save(table, m)
}

func Contains(table, key string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, ok := load(table)[key]
	return ok
}

func GetAll(table string) map[string]string { mu.Lock(); defer mu.Unlock(); return load(table) }

func Clear(table string) error { mu.Lock(); defer mu.Unlock(); return os.Remove(tablePath(table)) }
