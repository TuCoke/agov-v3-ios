package verifiers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// Rule 由服务端配置加载，调用方只能选择规则，不能提交预期结论或任意查询地址。
// 流程版本与工具版本都必须固定，避免修改配置后旧任务被新规则静默解释。
type Rule struct {
	Polling           *PollingPolicy    `json:"polling,omitempty"`
	ID                string            `json:"id"`
	Version           string            `json:"version"`
	TenantID          string            `json:"tenantId"`
	Flow              string            `json:"flow"`
	FlowRevision      string            `json:"flowRevision"`
	Capability        string            `json:"capability"`
	CapabilityVersion string            `json:"capabilityVersion"`
	MaxAgeSeconds     int               `json:"maxAgeSeconds"`
	Target            operation.Target  `json:"target"`
	Input             json.RawMessage   `json:"input"`
	Bindings          map[string]string `json:"bindings,omitempty"`
	Correlate         map[string]string `json:"correlate"`
	Success           []Assertion       `json:"success"`
	Failure           []Assertion       `json:"failure"`
}

// PollingPolicy 限制后台查询次数和有效期，onCompleted 仅影响新提交的固定流程。
type PollingPolicy struct {
	OnCompleted     bool  `json:"onCompleted"`
	IntervalSeconds int64 `json:"intervalSeconds"`
	MaxAttempts     int   `json:"maxAttempts"`
	DeadlineSeconds int64 `json:"deadlineSeconds"`
	DelaySeconds    int64 `json:"delaySeconds"`
}

// Assertion 使用 JSON Pointer 定位标量，保持字符串、数字、布尔值的类型区别。
type Assertion struct {
	Pointer string          `json:"pointer"`
	Equals  json.RawMessage `json:"equals"`
}

func (r Rule) Validate() error {
	if p := r.Polling; p != nil && (p.IntervalSeconds < 5 || p.IntervalSeconds > 3600 || p.MaxAttempts < 1 || p.MaxAttempts > 100 || p.DeadlineSeconds < 30 || p.DeadlineSeconds > 7*86400 || p.DelaySeconds < 0 || p.DelaySeconds >= p.DeadlineSeconds) {
		return fmt.Errorf("后台核对轮询次数、间隔或有效期无效")
	}
	if r.MaxAgeSeconds < 1 || r.MaxAgeSeconds > 300 {
		return fmt.Errorf("核对查询有效期必须在 1 至 300 秒之间")
	}
	for _, value := range []string{r.ID, r.Version, r.TenantID, r.Flow, r.FlowRevision, r.Capability, r.CapabilityVersion, r.Target.Kind, r.Target.ID} {
		if strings.TrimSpace(value) == "" || len(value) > 128 || strings.ContainsRune(value, '\x00') {
			return fmt.Errorf("核对规则缺少有效标识或固定版本")
		}
	}
	var input map[string]json.RawMessage
	if len(r.Input) > 64<<10 || json.Unmarshal(r.Input, &input) != nil || input == nil || len(r.Bindings) > 16 {
		return fmt.Errorf("核对工具参数必须是有界 JSON 对象")
	}
	for key, source := range r.Bindings {
		if key == "" || len(key) > 128 {
			return fmt.Errorf("核对参数绑定名无效")
		}
		switch source {
		case "runId", "deviceId", "materialId":
		default:
			return fmt.Errorf("核对参数仅允许绑定运行、设备及素材标识")
		}
	}
	if len(r.Correlate) < 1 || len(r.Correlate) > 8 {
		return fmt.Errorf("核对结果必须关联当前运行或素材，不能只判断通用成功字段")
	}
	businessKey := false
	for pointer, source := range r.Correlate {
		if _, err := pointerParts(pointer); err != nil {
			return err
		}
		switch source {
		case "runId", "materialId":
			businessKey = true
		case "deviceId":
		default:
			return fmt.Errorf("核对关联来源无效")
		}
	}
	if !businessKey {
		return fmt.Errorf("核对结果需要运行或素材标识，设备标识不能单独证明当前业务成功")
	}
	for _, group := range [][]Assertion{r.Success, r.Failure} {
		if len(group) < 1 || len(group) > 16 {
			return fmt.Errorf("成功和失败都需要 1 至 16 条明确断言")
		}
		for _, a := range group {
			if _, err := pointerParts(a.Pointer); err != nil {
				return err
			}
			v, err := decodeScalar(a.Equals)
			if err != nil || v == nil {
				return fmt.Errorf("核对断言必须比较非空标量")
			}
		}
	}
	return nil
}

func (r Rule) Plan() (execution.VerificationPlan, error) {
	if err := r.Validate(); err != nil {
		return execution.VerificationPlan{}, err
	}
	if r.Polling == nil {
		return execution.VerificationPlan{}, fmt.Errorf("规则未开启后台核对")
	}
	body, err := json.Marshal(r)
	p := r.Polling
	if len(body) > 128<<10 {
		return execution.VerificationPlan{}, fmt.Errorf("后台核对规则超过 128 KiB")
	}
	return execution.VerificationPlan{RuleID: r.ID, RuleDigest: r.Digest(), Rule: body, IntervalSeconds: p.IntervalSeconds, MaxAttempts: p.MaxAttempts, DeadlineSeconds: p.DeadlineSeconds, DelaySeconds: p.DelaySeconds}, err
}

func (r Rule) Digest() string {
	body, _ := json.Marshal(r)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func (r Rule) Matches(run execution.Run, snapshot *execution.Snapshot) bool {
	return r.TenantID == run.TenantID && r.Flow == run.Flow && run.State == execution.Completed && snapshot != nil && snapshot.Kind == "workflow" && snapshot.References["flowRevision"] == r.FlowRevision
}

// Query 只从数据库读取的运行标识绑定参数，禁止从浏览器传入业务结果和工具参数。
func (r Rule) Query(run execution.Run, key string) (operation.Request, error) {
	if run.TenantID != r.TenantID || run.ID == "" || run.State != execution.Completed {
		return operation.Request{}, fmt.Errorf("运行不属于核对规则租户或尚未结束")
	}
	if err := r.Validate(); err != nil {
		return operation.Request{}, err
	}
	var input map[string]json.RawMessage
	_ = json.Unmarshal(r.Input, &input)
	for name, source := range r.Bindings {
		var value string
		switch source {
		case "runId":
			value = run.ID
		case "deviceId":
			value = run.DeviceID
		case "materialId":
			value = run.MaterialID
		}
		if value == "" {
			return operation.Request{}, fmt.Errorf("运行缺少核对所需的标识")
		}
		input[name], _ = json.Marshal(value)
	}
	body, err := json.Marshal(input)
	return operation.Request{Capability: r.Capability, Target: r.Target, Input: body, IdempotencyKey: key}, err
}

// Judge 对不完整、矛盾和无法匹配的状态返回 inconclusive，禁止把“非成功”自动当成失败。
func (r Rule) Judge(ctx context.Context, run execution.Run, output json.RawMessage) (string, error) {
	if run.TenantID != r.TenantID || run.ID == "" || run.State != execution.Completed {
		return "", fmt.Errorf("运行不属于核对规则租户或尚未结束")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := r.Validate(); err != nil {
		return "", err
	}
	if len(output) == 0 || len(output) > 1<<20 {
		return "", fmt.Errorf("核对结果为空或超过上限")
	}
	dec := json.NewDecoder(bytes.NewReader(output))
	dec.UseNumber()
	value, err := decodeUnique(dec, 0)
	if err != nil || dec.Decode(new(any)) != io.EOF {
		return "", fmt.Errorf("核对工具结果无效、字段重复或嵌套过深")
	}
	for pointer, source := range r.Correlate {
		want := ""
		switch source {
		case "runId":
			want = run.ID
		case "materialId":
			want = run.MaterialID
		case "deviceId":
			want = run.DeviceID
		}
		got, ok := lookup(value, pointer)
		if want == "" || !ok || got != want {
			return "inconclusive", nil
		}
	}
	match := func(group []Assertion) bool {
		for _, a := range group {
			current, ok := lookup(value, a.Pointer)
			if !ok {
				return false
			}
			want, _ := decodeScalar(a.Equals)
			// 数字采用保守的字面比较，避免浮点精度损失；1 与 1.0 不自动视为相同。
			got, err := json.Marshal(current)
			expected, _ := json.Marshal(want)
			if err != nil || !bytes.Equal(got, expected) {
				return false
			}
		}
		return true
	}
	success, failure := match(r.Success), match(r.Failure)
	if success == failure {
		return "inconclusive", nil
	}
	if success {
		return "confirmed", nil
	}
	return "rejected", nil
}

func lookup(value any, pointer string) (any, bool) {
	parts, err := pointerParts(pointer)
	if err != nil {
		return nil, false
	}
	for _, part := range parts {
		switch current := value.(type) {
		case map[string]any:
			var ok bool
			value, ok = current[part]
			if !ok {
				return nil, false
			}
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(current) || strconv.Itoa(index) != part {
				return nil, false
			}
			value = current[index]
		default:
			return nil, false
		}
	}
	return value, true
}

// decodeUnique 拒绝同名 JSON 字段，避免不同工具或客户端采用不同覆盖规则。
func decodeUnique(dec *json.Decoder, depth int) (any, error) {
	if depth > 32 {
		return nil, fmt.Errorf("结果嵌套过深")
	}
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, compound := token.(json.Delim)
	if !compound {
		return token, nil
	}
	switch delim {
	case '{':
		object := map[string]any{}
		for dec.More() {
			token, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, ok := token.(string)
			if !ok {
				return nil, fmt.Errorf("对象键无效")
			}
			if _, exists := object[key]; exists {
				return nil, fmt.Errorf("结果字段重复")
			}
			value, err := decodeUnique(dec, depth+1)
			if err != nil {
				return nil, err
			}
			object[key] = value
		}
		end, err := dec.Token()
		if err != nil || end != json.Delim('}') {
			return nil, fmt.Errorf("对象未闭合")
		}
		return object, nil
	case '[':
		array := []any{}
		for dec.More() {
			value, err := decodeUnique(dec, depth+1)
			if err != nil {
				return nil, err
			}
			array = append(array, value)
		}
		end, err := dec.Token()
		if err != nil || end != json.Delim(']') {
			return nil, fmt.Errorf("数组未闭合")
		}
		return array, nil
	default:
		return nil, fmt.Errorf("无效结果结构")
	}
}

func decodeScalar(body []byte) (any, error) {
	if len(body) == 0 || len(body) > 4096 {
		return nil, fmt.Errorf("断言值无效")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var value any
	if dec.Decode(&value) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("断言值无效")
	}
	switch value.(type) {
	case string, bool, json.Number, nil:
		return value, nil
	default:
		return nil, fmt.Errorf("断言只能比较标量")
	}
}

func pointerParts(pointer string) ([]string, error) {
	if pointer == "" {
		return nil, nil
	}
	if len(pointer) > 512 || !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("核对路径必须为 JSON Pointer")
	}
	parts := strings.Split(pointer[1:], "/")
	if len(parts) > 16 {
		return nil, fmt.Errorf("核对路径过深")
	}
	for i, part := range parts {
		for j := 0; j < len(part); j++ {
			if part[j] == '~' {
				j++
				if j >= len(part) || (part[j] != '0' && part[j] != '1') {
					return nil, fmt.Errorf("核对路径转义无效")
				}
			}
		}
		parts[i] = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
	}
	return parts, nil
}
