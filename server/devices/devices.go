// Package devices —— 设备档案(备注名/分组/备注)服务端存储。
//
// 关键:重命名/分组必须存服务端(按序列号绑),否则 agent 断线重连会用自报名覆盖掉。
// 落盘 data/devices/<id>.json;快照广播时用它覆盖 Name、补 Group/Note。owner 预留多租户。
package devices

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Profile 一台设备的档案。JSON tag 用中文,人可读可手改。
type Profile struct {
	ID    string `json:"id"`
	Name  string `json:"备注名,omitempty"`
	Group string `json:"分组,omitempty"`
	Note  string `json:"备注,omitempty"`
	Owner string `json:"owner,omitempty"`
}

var (
	mu      sync.RWMutex
	dataDir = "./data/devices"
	cache   = map[string]*Profile{} // id -> profile(启动时加载)
)

// SetDir 覆盖存储目录。必须在 Load 之前调用(main 里就是这个顺序)。
// 线上把数据放在程序目录之外,更新时不会被覆盖 —— 见 main.go 的 AUTOGO_DATA_DIR。
func SetDir(d string) { mu.Lock(); dataDir = d; mu.Unlock() }

func safe(id string) string {
	return strings.NewReplacer("/", "_", "\\", "_", "..", "_").Replace(id)
}

// Load 启动时把已存档案读进缓存(快照广播每台都查,走内存)。
func Load() {
	mu.Lock()
	defer mu.Unlock()
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dataDir, e.Name()))
		if err != nil {
			continue
		}
		var p Profile
		if json.Unmarshal(b, &p) == nil && p.ID != "" {
			cache[p.ID] = &p
		}
	}
}

// Get 取一台的档案(内存),无则返回 nil。
func Get(id string) *Profile {
	mu.RLock()
	defer mu.RUnlock()
	return cache[id]
}

// List 列出全部档案。
func List() []*Profile {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]*Profile, 0, len(cache))
	for _, p := range cache {
		out = append(out, p)
	}
	return out
}

// Save 保存/更新一台的档案(落盘 + 更新缓存)。
func Save(p *Profile) error {
	if p.Owner == "" {
		p.Owner = "default"
	}
	mu.Lock()
	defer mu.Unlock()
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	if err := os.WriteFile(filepath.Join(dataDir, safe(p.ID)+".json"), b, 0644); err != nil {
		return err
	}
	cache[p.ID] = p
	return nil
}
