// Package workflow 定义流程版本契约，不依赖控制台、设备连接或数据库。
package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
)

var ErrRevisionConflict = errors.New("流程已被修改，请重新读取当前版本")

type Revision struct {
	ID         string          `json:"revision"`
	Name       string          `json:"name"`
	Status     string          `json:"status"`
	Source     string          `json:"source"`
	ActorID    string          `json:"actorId,omitempty"`
	CreatedAt  int64           `json:"createdAt"`
	Definition json.RawMessage `json:"definition,omitempty"`
}

// Canonical 去掉展示用版本字段，对相同定义生成稳定的内容版本。
func Canonical(body []byte) ([]byte, string, error) {
	if len(body) > 2<<20 {
		return nil, "", errors.New("流程定义超过大小限制")
	}
	var value map[string]any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if !json.Valid(body) {
		return nil, "", errors.New("流程定义不是合法JSON")
	}
	if err := decoder.Decode(&value); err != nil {
		return nil, "", err
	}
	if value == nil {
		return nil, "", errors.New("流程定义必须是对象")
	}
	delete(value, "revision")
	canonical, err := json.Marshal(value)
	if err != nil {
		return nil, "", err
	}
	digest := sha256.Sum256(canonical)
	return canonical, hex.EncodeToString(digest[:]), nil
}
