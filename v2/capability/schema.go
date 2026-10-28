package capability

import (
	"encoding/json"
	"github.com/google/jsonschema-go/jsonschema"
)

// Validator 使用真实 JSON Schema 校验，不加载配置以外的远程引用。
func Validator(schema json.RawMessage) (func(json.RawMessage) error, error) {
	var definition jsonschema.Schema
	if err := json.Unmarshal(schema, &definition); err != nil {
		return nil, err
	}
	resolved, err := definition.Resolve(nil)
	if err != nil {
		return nil, err
	}
	return func(input json.RawMessage) error {
		var value any
		if err := json.Unmarshal(input, &value); err != nil {
			return err
		}
		return resolved.Validate(value)
	}, nil
}
