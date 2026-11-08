// Package jsrunner 将平台内置 JS 接入已有工具和派发队列，不建立第二套调度系统。
package jsrunner

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"sort"

	"autogov1/v2/capability"
)

type Tool struct {
	Capability string `json:"capability"`
	Version    string `json:"version"`
}

// Manifest 是唯一公开的模板描述；入口名固定，不能由 HTTP 参数指定路径。
type Manifest struct {
	// Digest 由服务端计算并公开用于固定版本，不允许在清单文件中自行填写。
	Digest      string          `json:"digest,omitempty"`
	ID          string          `json:"id"`
	Version     string          `json:"version"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	TimeoutSec  int             `json:"timeoutSec"`
	MaxCalls    int             `json:"maxCalls"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Tools       []Tool          `json:"tools"`
}

type Template struct {
	manifest Manifest
	source   []byte
	digest   string
	validate func(json.RawMessage) error
}

type Catalog struct{ items map[string]Template }

var identifier = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
var version = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,31}$`)

// Load 在启动时固定源码和摘要。运行时不重新读磁盘，不会把旧任务换成新脚本。
func Load(source fs.FS) (*Catalog, error) {
	entries, err := fs.Glob(source, "templates/*/manifest.json")
	if err != nil {
		return nil, err
	}
	c := &Catalog{items: map[string]Template{}}
	for _, path := range entries {
		body, err := fs.ReadFile(source, path)
		if err != nil || len(body) > 64<<10 || !json.Valid(body) {
			return nil, fmt.Errorf("模板清单无法读取或过大")
		}
		var m Manifest
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&m); err != nil {
			return nil, fmt.Errorf("模板清单无效: %w", err)
		}
		// 调用预算上限从 100 提到 1000。
		//
		// 【为什么必须改】模板的参数上限放到 50 条以后，一次任务要几百次设备调用
		// （每个商品约 4~6 次：点卡片、读详情、停留期间复读、返回、等列表）。
		// 卡在 100 的话，模板写了 50 条也会跑到 1/4 就被预算掐断 —— 而且掐断的表现是
		// "任务结束、记录数不满"，看起来像页面问题，很难联想到是预算。
		// 真正防跑飞的是每个模板自己的 timeoutSec（≤1800 秒）+ 运行期计时，不靠这个数。
		if m.Digest != "" || !identifier.MatchString(m.ID) || !version.MatchString(m.Version) || m.Name == "" || len(m.Name) > 128 || len(m.Description) > 2048 || m.TimeoutSec < 1 || m.TimeoutSec > 1800 || m.MaxCalls < 1 || m.MaxCalls > 1000 || len(m.Tools) > 32 {
			return nil, fmt.Errorf("模板标识、时限或调用预算无效")
		}
		seen := map[string]bool{}
		for _, tool := range m.Tools {
			if tool.Capability == "" || tool.Version == "" || seen[tool.Capability] {
				return nil, fmt.Errorf("模板工具重复或缺少固定版本")
			}
			seen[tool.Capability] = true
		}
		var schema map[string]any
		if json.Unmarshal(m.InputSchema, &schema) != nil || schema["type"] != "object" || schema["additionalProperties"] != false {
			return nil, fmt.Errorf("模板参数必须为封闭对象")
		}
		validate, err := capability.Validator(m.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("模板参数定义无效: %w", err)
		}
		code, err := fs.ReadFile(source, path[:len(path)-len("manifest.json")]+"main.mjs")
		if err != nil || len(code) == 0 || len(code) > 256<<10 {
			return nil, fmt.Errorf("模板缺少 main.mjs 或源码过大")
		}
		canonical, _ := json.Marshal(m)
		h := sha256.New()
		h.Write(canonical)
		h.Write([]byte{0})
		h.Write(code)
		key := m.ID + "@" + m.Version
		if _, exists := c.items[key]; exists {
			return nil, fmt.Errorf("模板版本重复")
		}
		m.Digest = hex.EncodeToString(h.Sum(nil))
		c.items[key] = Template{manifest: m, source: append([]byte(nil), code...), digest: m.Digest, validate: validate}
	}
	return c, nil
}

func (c *Catalog) Lookup(id, version string) (Template, bool) {
	t, ok := c.items[id+"@"+version]
	return t, ok
}
func (t Template) Digest() string { return t.digest }
func (t Template) Validate(input json.RawMessage) error {
	if len(input) > 32<<10 || !json.Valid(input) {
		return fmt.Errorf("模板参数无效或超过 32KB")
	}
	return t.validate(input)
}
func (t Template) Manifest() Manifest {
	m := t.manifest
	m.InputSchema = append(json.RawMessage(nil), m.InputSchema...)
	m.Tools = append([]Tool(nil), m.Tools...)
	return m
}
func (c *Catalog) List() []Manifest {
	list := make([]Manifest, 0, len(c.items))
	for _, t := range c.items {
		list = append(list, t.Manifest())
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].ID == list[j].ID {
			return list[i].Version < list[j].Version
		}
		return list[i].ID < list[j].ID
	})
	return list
}
