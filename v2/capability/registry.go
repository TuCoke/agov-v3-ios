// Package capability 维护能力契约，不依赖协议入口或具体执行技术。
package capability

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Class 说明一个能力该走哪条执行通道。
//
// 【为什么类别必须写在契约里】。同一条设备命令,"要不要独占目标""要不要等回执"
// "要不要落库审计"的答案完全不同;这些判断以前散落在权限表、协议函数和入口的
// if 里各写一遍,三处不一致就会出现"按动作处理的手势帧"——点击的抬手指被前一个
// 操作的目标独占挤掉,设备端表现为长按。所以类别只能有一处定义,由入口读取。
type Class string

const (
	// ClassObservation 只读取现场,不占控制权,可与动作并行。
	ClassObservation Class = "observation"
	// ClassControl 会话与媒体信令,直接驱动连接。
	ClassControl Class = "control"
	// ClassInput 实时输入帧(按下/移动/抬起),属于控制会话的连续流。
	// 不建操作记录、不等回执:帧不是业务动作,抬手指那一帧尤其不能排队。
	ClassInput Class = "input"
	// ClassAction 有业务语义的完整动作(点击/滑动/输入/按键),走统一操作。
	ClassAction Class = "action"
)

func (c Class) Valid() bool {
	switch c {
	case ClassObservation, ClassControl, ClassInput, ClassAction:
		return true
	}
	return false
}

type Definition struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	Description   string `json:"description"`
	TargetKind    string `json:"targetKind"`
	TargetID      string `json:"targetId"`
	DynamicTarget bool   `json:"dynamicTarget,omitempty"`
	Permission    string `json:"permission"`
	TenantID      string `json:"-"`
	ReadOnly      bool   `json:"readOnly"`
	// Orchestrator 仅由服务端注册，使用独立额度，避免长任务占满内部动作的执行名额。
	Orchestrator bool            `json:"orchestrator,omitempty"`
	Class        Class           `json:"class,omitempty"`
	TimeoutMS    int             `json:"timeoutMs"`
	InputSchema  json.RawMessage `json:"inputSchema"`
	// DeviceInput 声明函数型能力的设备参数，调度/UI 无需为每种插件写名称分支。
	DeviceInput      string `json:"deviceInput,omitempty"`
	DeviceInputArray bool   `json:"deviceInputArray,omitempty"`
	// TaskSubmission 表示只提交异步批次，返回成功不是设备任务已经完成。
	TaskSubmission bool `json:"taskSubmission,omitempty"`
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
	if (d.DeviceInputArray && d.DeviceInput == "") || len(d.DeviceInput) > 64 || strings.ContainsAny(d.DeviceInput, ". /\\\x00") {
		return fmt.Errorf("能力设备参数声明无效")
	}
	if strings.TrimSpace(d.Name) == "" || d.Version == "" || d.Permission == "" || d.TargetKind == "" || (!d.DynamicTarget && d.TargetID == "") || (d.DynamicTarget && d.TargetID != "") || d.TimeoutMS < 1 || d.TimeoutMS > 300000 || !json.Valid(d.InputSchema) {
		return fmt.Errorf("能力定义无效: %s", d.Name)
	}
	// 留空表示尚未分类(旧能力),但一旦声明就必须是四种之一,避免拼写错误静默降级。
	if d.Class != "" && !d.Class.Valid() {
		return fmt.Errorf("能力类别无效: %s(%s)", d.Name, d.Class)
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
