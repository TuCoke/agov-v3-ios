// Package execution 定义持久运行记录及状态转换，不依赖数据库实现。
package execution

import (
	"context"
	"encoding/json"
	"errors"
)

type State string

const (
	Queued      State = "queued"
	Running     State = "running"
	Waiting     State = "waiting" // 等待节点已持久挂起，不占用执行并发槽。
	Canceling   State = "canceling"
	Succeeded   State = "succeeded"
	Completed   State = "completed"
	Failed      State = "failed"
	Canceled    State = "canceled"
	Interrupted State = "interrupted"
)

var (
	ErrMaterialBusy = errors.New("同一素材和设备已有未结束任务")
	ErrNotFound     = errors.New("运行不存在或无权访问")
	ErrConflict     = errors.New("运行状态或幂等参数冲突")
)

// Run 保存可查询的运行元数据；凭据和带令牌的素材地址不能放进此记录。
type Run struct {
	Dispatch   *DispatchSpec `json:"-"`
	Snapshot   *Snapshot     `json:"-"`
	Outcome    *Outcome      `json:"outcome,omitempty"`
	ID         string        `json:"id"`
	TenantID   string        `json:"-"`
	BatchID    string        `json:"batchId"`
	DeviceID   string        `json:"deviceId"`
	MaterialID string        `json:"materialId"`
	Title      string        `json:"title"`
	Flow       string        `json:"flow"`
	State      State         `json:"state"`
	Step       int           `json:"step"`
	Steps      int           `json:"steps"`
	Version    int64         `json:"version"`
	CreatedAt  int64         `json:"createdAt"`
	UpdatedAt  int64         `json:"updatedAt"`
}

// Outcome 保存结果来源，不记录模型隐藏推理、提示词正文或凭据。
type Outcome struct {
	StopReason string `json:"stopReason"`
	Success    *bool  `json:"success,omitempty"`
	SuccessBy  string `json:"successBy"`
	// Output 仅保存小型业务结果；截图等大对象应返回证据引用，不得放凭据或源码。
	Output json.RawMessage `json:"output,omitempty"`
}

func (o Outcome) Valid() bool {
	return len(o.StopReason) <= 64 && len(o.SuccessBy) <= 32 && len(o.Output) <= 16<<10 && (len(o.Output) == 0 || json.Valid(o.Output))
}

type Event struct {
	Outcome  *Outcome `json:"outcome,omitempty"`
	RunID    string   `json:"runId"`
	Sequence int64    `json:"sequence"`
	State    State    `json:"state"`
	Step     int      `json:"step"`
	At       int64    `json:"at"`
}

// Store 的状态更新必须与事件写入处于同一事务。
// CreateBatch 返回已有批次时，调用方不得再次安排设备执行。
type Store interface {
	GetRunSnapshot(context.Context, string, string) (*Snapshot, error)
	FindBatch(context.Context, string, string, string) (string, bool, error)
	FinishRun(context.Context, string, string, State, int, Outcome) error
	CreateBatch(context.Context, []Run, string, string) (string, bool, error)
	Transition(context.Context, string, string, State, int) error
	ListRuns(context.Context, string, int) ([]Run, error)
	GetRun(context.Context, string, string) (Run, error)
	RunEvents(context.Context, string, string) ([]Event, error)
}

func Terminal(state State) bool {
	return state == Succeeded || state == Completed || state == Failed || state == Canceled || state == Interrupted
}

func CanTransition(from, to State) bool {
	if from == to {
		return !Terminal(from)
	}
	switch from {
	case Queued:
		return to == Running || to == Canceled || to == Failed || to == Interrupted
	case Running:
		return to == Waiting || to == Succeeded || to == Completed || to == Failed || to == Canceling || to == Canceled || to == Interrupted
	case Waiting:
		return to == Running || to == Canceled || to == Failed || to == Interrupted
	case Canceling:
		return to == Canceled || to == Interrupted
	}
	return false
}
