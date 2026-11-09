// Package definitions 统一设备工具的参数契约，供能力发现与执行前校验共用。
package definitions

import (
	"autogov1/v2/capability"
	"autogov1/v2/core/gesture"
	"autogov1/v2/protocol"
	"encoding/json"
	"reflect"
	"strings"
)

func Device(command, permission string) capability.Definition {
	properties := map[string]any{}
	t := reflect.TypeOf(protocol.Cmd{})
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		property := map[string]any{}
		switch field.Type.Kind() {
		case reflect.String:
			property["type"] = "string"
			property["maxLength"] = 1 << 20
		case reflect.Int, reflect.Int64:
			property["type"] = "integer"
		case reflect.Float64:
			property["type"] = "number"
		case reflect.Bool:
			property["type"] = "boolean"
		case reflect.Pointer:
			property["type"] = "object"
		case reflect.Slice:
			if field.Type != reflect.TypeOf(json.RawMessage{}) {
				property["type"] = "array"
				property["maxItems"] = 32
			}
		}
		properties[name] = property
	}
	for _, name := range []string{"type", "id", "sessionId", "requestId"} {
		properties[name] = map[string]any{"type": "string", "maxLength": 0}
	}
	properties["deadlineAt"] = map[string]any{"type": "integer", "const": 0}
	properties["fence"] = map[string]any{"type": "integer", "const": 0}
	properties["cmd"] = map[string]any{"type": "string", "enum": []string{command}}
	if command == "tap" || command == "touch" || command == "swipe" || command == "long_press" || command == "pinch" {
		for _, name := range []string{"x", "y", "x2", "y2"} {
			properties[name] = map[string]any{"type": "number", "minimum": 0, "maximum": 1}
		}
		properties["dur"] = map[string]any{"type": "integer", "minimum": 0, "maximum": 120000}
	}
	if command == "touch" {
		properties["action"] = map[string]any{"type": "integer", "enum": []int{0, 1, 2}}
	}
	if command == "gesture" || command == "touch" {
		axes := map[string]any{"id": map[string]any{"type": "integer", "minimum": 0, "maximum": gesture.MaxContacts - 1}}
		for _, name := range []string{"x", "y", "pressure", "touchMajor", "touchMinor", "widthMajor", "widthMinor", "orientation"} {
			axes[name] = map[string]any{"type": "number", "minimum": 0, "maximum": 1}
		}
		point := map[string]any{"type": "object", "additionalProperties": false, "required": []string{"id", "x", "y"}, "properties": axes}
		frame := map[string]any{"type": "object", "additionalProperties": false, "required": []string{"atMs", "contacts"}, "properties": map[string]any{"atMs": map[string]any{"type": "integer", "minimum": 0, "maximum": 120000}, "contacts": map[string]any{"type": "array", "maxItems": gesture.MaxContacts, "items": point}}}
		limit, minimum := 2048, 1
		if command == "touch" {
			limit, minimum = 1, 0
		}
		properties["frames"] = map[string]any{"type": "array", "minItems": minimum, "maxItems": limit, "items": frame}
	} else {
		properties["frames"] = map[string]any{"type": "array", "maxItems": 0}
	}
	root := map[string]any{"type": "object", "additionalProperties": false, "properties": properties}
	if command == "gesture" {
		root["required"] = []string{"frames"}
	}
	schema, _ := json.Marshal(root)
	return capability.Definition{Name: "device." + command, Version: "1", Description: "调用设备命令并等待回执；业务效果需单独核验", TargetKind: "device", DynamicTarget: true, Permission: permission, TimeoutMS: 180000, InputSchema: schema}
}
