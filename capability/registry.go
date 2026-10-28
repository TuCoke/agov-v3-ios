// Package capability 维护能力契约，不依赖协议入口或具体执行技术。
package capability

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
)

type Definition struct {
	Name          string          `json:"name"`
	Version       string          `json:"version"`
	Description   string          `json:"description"`
	TargetKind    string          `json:"targetKind"`
	TargetID      string          `json:"targetId"`
	DynamicTarget bool            `json:"dynamicTarget,omitempty"`
	Permission    string          `json:"permission"`
	TenantID      string          `json:"-"`
	ReadOnly      bool            `json:"readOnly"`
	TimeoutMS     int             `json:"timeoutMs"`
	InputSchema   json.RawMessage `json:"inputSchema"`
}

type Registry struct {
	mu    sync.RWMutex
	items map[string]Definition
}

func copyDefinition(d Definition) Definition {
	d.InputSchema = append(json.RawMessage(nil), d.InputSchema...)
	return d
}

// Register 在启动时校验，重复注册直接返回错误，不覆盖原定义。
func (r *Registry) Register(d Definition) error {
	if strings.TrimSpace(d.Name) == "" || d.Version == "" || d.Permission == "" || d.TargetKind == "" || (!d.DynamicTarget && d.TargetID == "") || (d.DynamicTarget && d.TargetID != "") || d.TimeoutMS < 1 || d.TimeoutMS > 300000 || !json.Valid(d.InputSchema) {
		return fmt.Errorf("能力定义无效: %s", d.Name)
	}
	if len(d.Name) > 128 || len(d.TargetID) > 128 || len(d.TargetKind) > 32 || len(d.Version) > 64 || len(d.TenantID) > 64 || strings.ContainsAny(d.Name+d.TargetID+d.TenantID, "\x00") {
		return fmt.Errorf("能力标识超过上限或包含非法字符")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.items == nil {
		r.items = map[string]Definition{}
	}
	key := d.TenantID + "\x00" + d.Name
	if _, ok := r.items[key]; ok {
		return fmt.Errorf("能力重复注册: %s", d.Name)
	}
	r.items[key] = copyDefinition(d)
	return nil
}

func (r *Registry) Get(name string) (Definition, bool) {
	return r.GetFor("", name)
}

func (r *Registry) GetFor(tenant, name string) (Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.items[tenant+"\x00"+name]
	if !ok {
		d, ok = r.items["\x00"+name]
	}
	return copyDefinition(d), ok
}
func (r *Registry) List() []Definition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Definition, 0, len(r.items))
	for _, d := range r.items {
		out = append(out, copyDefinition(d))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
