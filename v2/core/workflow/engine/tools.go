package flows

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"autogov1/v2/core/operation"
)

type Condition struct {
	Variable string `json:"变量"`
	Operator string `json:"运算"`
	Value    string `json:"值,omitempty"`
}
type ToolCall struct {
	Capability string           `json:"能力"`
	Target     operation.Target `json:"目标"`
	Input      json.RawMessage  `json:"参数"`
	SaveAs     string           `json:"保存为,omitempty"`
}

// InvokeTool 在启动时注入统一执行服务；未注入或无可信身份的流程不能调用工具。
var InvokeTool func(context.Context, operation.Request) (operation.Result, error)

// AuthorizeRun 由云端注入，在每一步及每次重试前重新检查当前执行身份。
var AuthorizeRun func(context.Context, string) error

func Evaluate(c *Condition, params map[string]string) (bool, error) {
	if c == nil {
		return true, nil
	}
	if c.Variable == "" {
		return false, fmt.Errorf("条件缺少变量")
	}
	value, exists := params[c.Variable]
	if c.Operator == "exists" {
		return exists, nil
	}
	if !exists {
		return false, fmt.Errorf("条件变量不存在: %s", c.Variable)
	}
	switch c.Operator {
	case "eq":
		return value == c.Value, nil
	case "ne":
		return value != c.Value, nil
	case "contains":
		return strings.Contains(value, c.Value), nil
	case "gt", "gte", "lt", "lte":
		a, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(a) || math.IsInf(a, 0) {
			return false, fmt.Errorf("条件变量不是有限数值")
		}
		b, err := strconv.ParseFloat(c.Value, 64)
		if err != nil || math.IsNaN(b) || math.IsInf(b, 0) {
			return false, fmt.Errorf("条件比较值不是有限数值")
		}
		switch c.Operator {
		case "gt":
			return a > b, nil
		case "gte":
			return a >= b, nil
		case "lt":
			return a < b, nil
		default:
			return a <= b, nil
		}
	default:
		return false, fmt.Errorf("不支持的条件运算: %s", c.Operator)
	}
}

// bindInput 在 JSON 值层替换变量，避免引号和反斜杠破坏参数结构。
func bindInput(input json.RawMessage, params map[string]string) (json.RawMessage, error) {
	if len(input) == 0 {
		return json.RawMessage(`{}`), nil
	}
	var value any
	if err := json.Unmarshal(input, &value); err != nil {
		return nil, err
	}
	var replace func(any) (any, error)
	replace = func(v any) (any, error) {
		switch x := v.(type) {
		case string:
			var out strings.Builder
			for {
				start := strings.Index(x, "{{")
				if start < 0 {
					out.WriteString(x)
					break
				}
				end := strings.Index(x[start+2:], "}}")
				if end < 0 {
					return nil, fmt.Errorf("工具参数变量未闭合")
				}
				end += start + 2
				replacement, ok := params[x[start+2:end]]
				if !ok {
					return nil, fmt.Errorf("工具参数变量不存在")
				}
				out.WriteString(x[:start])
				out.WriteString(replacement)
				x = x[end+2:]
				if out.Len() > 1<<20 {
					return nil, fmt.Errorf("工具参数展开超过上限")
				}
			}
			return out.String(), nil
		case map[string]any:
			for key, item := range x {
				next, err := replace(item)
				if err != nil {
					return nil, err
				}
				x[key] = next
			}
			return x, nil
		case []any:
			for i, item := range x {
				next, err := replace(item)
				if err != nil {
					return nil, err
				}
				x[i] = next
			}
			return x, nil
		default:
			return v, nil
		}
	}
	bound, err := replace(value)
	if err != nil {
		return nil, err
	}
	return json.Marshal(bound)
}

func runTool(ctx context.Context, s Step, params map[string]string, key string) error {
	if s.Tool == nil || InvokeTool == nil {
		return fmt.Errorf("工具步骤未配置或执行服务未就绪")
	}
	if _, ok := operation.PrincipalFromContext(ctx); !ok {
		return operation.ErrDenied
	}
	input, err := bindInput(s.Tool.Input, params)
	if err != nil {
		return err
	}
	result, err := InvokeTool(ctx, operation.Request{Capability: s.Tool.Capability, Target: s.Tool.Target, Input: input, IdempotencyKey: key})
	if err != nil {
		return err
	}
	if result.Operation.State != operation.Succeeded {
		if result.Operation.State == operation.Unknown {
			return fmt.Errorf("%w: %s", operation.ErrUncertain, result.Operation.ID)
		}
		return fmt.Errorf("工具操作未确认成功: %s (%s)", result.Operation.ID, result.Operation.State)
	}
	if s.Tool.SaveAs != "" {
		if len(result.Output) == 0 {
			return fmt.Errorf("工具结果未保存，需核对历史操作 %s", result.Operation.ID)
		}
		params[s.Tool.SaveAs] = string(result.Output)
		if err := bindOutput(params, s.Tool.SaveAs, result.Output); err != nil {
			return err
		}
	}
	return nil
}

// bindOutput 保留 JSON 大整数，业务编号不能先转成 float64 再保存到等待检查点。
func bindOutput(params map[string]string, prefix string, body json.RawMessage) error {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return fmt.Errorf("工具或等待输出必须是单一 JSON 值")
	}
	flattenOutput(params, prefix, value)
	return nil
}

func flattenOutput(params map[string]string, prefix string, value any) {
	if len(prefix) > 256 || strings.Count(prefix, ".") > 16 || len(params) > 1024 {
		return
	}
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			if strings.Contains(key, ".") {
				continue
			}
			flattenOutput(params, prefix+"."+key, item)
		}
	case string:
		params[prefix] = v
	default:
		b, _ := json.Marshal(v)
		params[prefix] = string(b)
	}
}
