package execution

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// Snapshot 是提交时固定的定义与输入；不携带访问令牌，不作为自动重放指令。
type Snapshot struct {
	Kind            string            `json:"kind"`
	Definition      json.RawMessage   `json:"definition"`
	Inputs          json.RawMessage   `json:"inputs"`
	References      map[string]string `json:"references,omitempty"`
	RuntimeBindings []string          `json:"runtimeBindings,omitempty"`
}

// NewSnapshot 对结构化凭据和 URL 令牌脱敏，记录需要执行时重新绑定的位置。
func NewSnapshot(kind string, definition, inputs any, references map[string]string) (*Snapshot, error) {
	s := &Snapshot{Kind: kind, References: map[string]string{}}
	for key, value := range references {
		s.References[key] = value
	}
	convert := func(value any, path string) (json.RawMessage, error) {
		body, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		if len(body) > 2<<20 {
			return nil, fmt.Errorf("运行快照超过大小限制")
		}
		var data any
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.UseNumber()
		if err = decoder.Decode(&data); err != nil {
			return nil, err
		}
		var walk func(any, string, int) (any, error)
		walk = func(value any, path string, depth int) (any, error) {
			if depth > 64 {
				return nil, fmt.Errorf("运行快照嵌套过深")
			}
			switch item := value.(type) {
			case map[string]any:
				for key, child := range item {
					where := path + "/" + key
					if sensitiveBinding(key) {
						item[key] = "${runtime_credential}"
						s.RuntimeBindings = append(s.RuntimeBindings, where)
						continue
					}
					next, err := walk(child, where, depth+1)
					if err != nil {
						return nil, err
					}
					item[key] = next
				}
			case []any:
				for i, child := range item {
					next, err := walk(child, fmt.Sprintf("%s/%d", path, i), depth+1)
					if err != nil {
						return nil, err
					}
					item[i] = next
				}
			case string:
				u, err := url.Parse(item)
				if err == nil && (u.Scheme == "http" || u.Scheme == "https" || (u.Scheme == "" && strings.HasPrefix(item, "/") && u.RawQuery != "")) {
					changed := false
					if u.User != nil {
						u.User = nil
						changed = true
					}
					query := u.Query()
					for key := range query {
						if sensitiveBinding(key) || strings.EqualFold(key, "key") {
							query.Set(key, "${runtime_credential}")
							changed = true
						}
					}
					if changed {
						u.RawQuery = query.Encode()
						s.RuntimeBindings = append(s.RuntimeBindings, path)
						return u.String(), nil
					}
				}
			}
			return value, nil
		}
		data, err = walk(data, path, 0)
		if err != nil {
			return nil, err
		}
		return json.Marshal(data)
	}
	var err error
	s.Definition, err = convert(definition, "definition")
	if err != nil {
		return nil, err
	}
	s.Inputs, err = convert(inputs, "inputs")
	if err != nil {
		return nil, err
	}
	sort.Strings(s.RuntimeBindings)
	return s, nil
}

func sensitiveBinding(key string) bool {
	key = strings.ToLower(strings.NewReplacer("_", "", "-", "", ".", "").Replace(key))
	switch key {
	case "token", "accesstoken", "refreshtoken", "apikey", "authorization", "password", "secret", "cookie", "credential", "signature", "sig", "clientsecret", "securitytoken", "awsaccesskeyid", "xgoogsignature", "xgoogcredential", "xamzsignature", "xamzcredential", "xamzsecuritytoken":
		return true
	}
	return false
}
