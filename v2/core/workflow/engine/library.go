package flows

import (
	"autogov1/v2/core/workflow"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

var tenantStores struct {
	sync.RWMutex
	factory func(string) Store
}

// UseTenantStores 在启动时注入租户仓库工厂，不能在每个请求中切换全局 Store。
func UseTenantStores(factory func(string) Store) {
	tenantStores.Lock()
	tenantStores.factory = factory
	tenantStores.Unlock()
}

type Library struct {
	tenant string
	store  Store
}

// VersionedStore 是云端可选的版本存储扩展，保留本地旧 Store 的兼容能力。
type VersionedStore interface {
	SaveFlowExpected(context.Context, string, string, string, string, string, string, string) error
}

func stampRevision(f *Flow) *Flow {
	if f == nil {
		return nil
	}
	if f.Revision != "" {
		return f
	}
	body, err := json.Marshal(f)
	if err == nil {
		_, f.Revision, _ = workflow.Canonical(body)
	}
	return f
}

func ForTenant(tenant string) (*Library, error) {
	if tenant == "" {
		return nil, fmt.Errorf("缺少流程租户")
	}
	tenantStores.RLock()
	factory := tenantStores.factory
	tenantStores.RUnlock()
	if factory == nil {
		return nil, fmt.Errorf("租户流程存储未就绪")
	}
	s := factory(tenant)
	if s == nil {
		return nil, fmt.Errorf("租户流程存储未就绪")
	}
	return &Library{tenant: tenant, store: s}, nil
}

// defaults 只读取随程序交付的模板，不把旧全局库中的用户流程当作公共数据。
var templateDefinitions = map[string]*Flow{}
var templateMu sync.RWMutex

// RegisterTemplates 只在启动期调用，保存深拷贝，防止业务装配方修改已发布定义。
func RegisterTemplates(definitions []*Flow) error {
	templateMu.Lock()
	defer templateMu.Unlock()
	for _, f := range definitions {
		if f == nil || f.Name == "" {
			return fmt.Errorf("业务模板无效")
		}
		if _, exists := templateDefinitions[f.Name]; exists {
			return fmt.Errorf("业务模板重复: %s", f.Name)
		}
		body, err := json.Marshal(f)
		if err != nil {
			return err
		}
		var copy Flow
		if err = json.Unmarshal(body, &copy); err != nil {
			return err
		}
		templateDefinitions[f.Name] = &copy
	}
	return nil
}
func defaults() map[string]*Flow {
	templateMu.RLock()
	defer templateMu.RUnlock()
	out := map[string]*Flow{}
	for name, f := range templateDefinitions {
		body, _ := json.Marshal(f)
		var copy Flow
		_ = json.Unmarshal(body, &copy)
		out[name] = &copy
	}
	return out
}

func (l *Library) Get(name string) (*Flow, error) {
	body, err := l.store.GetFlow(name)
	if errors.Is(err, ErrFlowNotFound) {
		if f := defaults()[name]; f != nil {
			return stampRevision(f), nil
		}
	}
	if err != nil {
		return nil, err
	}
	var f Flow
	if err := json.Unmarshal([]byte(body), &f); err != nil {
		return nil, err
	}
	_, f.Revision, err = workflow.Canonical([]byte(body))
	return &f, err
}

func (l *Library) List() ([]*Flow, error) {
	bodies, err := l.store.ListFlowBodies()
	if err != nil {
		return nil, err
	}
	all := defaults()
	for _, body := range bodies {
		var f Flow
		if err := json.Unmarshal([]byte(body), &f); err != nil {
			return nil, err
		}
		all[f.Name] = &f
		_, f.Revision, err = workflow.Canonical([]byte(body))
		if err != nil {
			return nil, err
		}
	}
	out := make([]*Flow, 0, len(all))
	for _, f := range all {
		out = append(out, stampRevision(f))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (l *Library) Save(f *Flow) error {
	return l.SaveContext(context.Background(), f, "")
}

// SaveContext 传递操作者和乐观并发版本，不在库层猜测执行身份。
func (l *Library) SaveContext(ctx context.Context, f *Flow, expected string) error {
	if f == nil || strings.TrimSpace(f.Name) == "" {
		return fmt.Errorf("流程缺少名称")
	}
	cp := *f
	cp.Revision = ""
	cp.Owner = l.tenant
	if cp.Status == "" {
		cp.Status = "verified"
	}
	if cp.Source == "" {
		cp.Source = "human"
	}
	body, err := json.Marshal(cp)
	if err != nil {
		return err
	}
	if versioned, ok := l.store.(VersionedStore); ok {
		if expected != "" && expected != "*" {
			_, lookupErr := l.store.GetFlow(cp.Name)
			if errors.Is(lookupErr, ErrFlowNotFound) {
				builtin := stampRevision(defaults()[cp.Name])
				if builtin == nil || builtin.Revision != expected {
					return workflow.ErrRevisionConflict
				}
				// 从公共模板创建租户私有版本仍需保证没有并发的新建覆盖。
				expected = "*"
			} else if lookupErr != nil {
				return lookupErr
			}
		}
		return versioned.SaveFlowExpected(ctx, cp.Name, cp.Platform, cp.Intent, string(body), cp.Status, cp.Source, expected)
	}
	if expected != "" {
		return fmt.Errorf("当前流程存储不支持版本条件更新")
	}
	return l.store.SaveFlow(cp.Name, cp.Platform, cp.Intent, string(body), cp.Status, cp.Source)
}

func (l *Library) Delete(name string) error { return l.store.DeleteFlow(name) }

func (l *Library) FindByIntent(platform, intent string) (*Flow, error) {
	body, err := l.store.FindFlowByIntent(platform, intent)
	if err == nil {
		var f Flow
		if err := json.Unmarshal([]byte(body), &f); err != nil {
			return nil, err
		}
		_, f.Revision, err = workflow.Canonical([]byte(body))
		return &f, err
	}
	if !errors.Is(err, ErrFlowNotFound) {
		return nil, err
	}
	// 租户自定义同名模板拥有覆盖权，草稿不能经公共模板回退绕过验证。
	all, err := l.List()
	if err != nil {
		return nil, err
	}
	for _, f := range all {
		if f.Platform == platform && f.Intent == intent && (f.Status == "verified" || (f.Owner == "default" && f.Status == "")) {
			return f, nil
		}
	}
	return nil, ErrFlowNotFound
}

func GetFor(tenant, name string) (*Flow, error) {
	l, err := ForTenant(tenant)
	if err != nil {
		return nil, err
	}
	return l.Get(name)
}
