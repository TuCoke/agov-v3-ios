package materials

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ImportIfAbsent 只创建不存在的素材；通过同目录临时文件和原子建链接避免覆盖与半份内容。
func (l *Library) ImportIfAbsent(m *Material) (bool, error) {
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		_, created, err := l.repository.SaveMaterial(ctx, l.tenant, m, true)
		return created, err
	}
	if m == nil || m.ID == "" || strings.TrimSpace(m.Title) == "" || len(m.Platforms) == 0 {
		return false, fmt.Errorf("旧素材缺少必要字段")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	copy := *m
	copy.Owner = l.tenant
	copy.Updated = time.Now().UnixMilli()
	path := l.itemPath(copy.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return false, err
	}
	body, err := json.MarshalIndent(copy, "", "  ")
	if err != nil {
		return false, err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".import-*")
	if err != nil {
		return false, err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.Write(body); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	if err := os.Link(name, path); err != nil {
		if os.IsExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
