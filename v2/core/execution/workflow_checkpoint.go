package execution

import (
	"context"
	"errors"
	"fmt"
)

var ErrWorkflowWaiting = errors.New("流程已持久挂起，等待节点返回")
var ErrCheckpointMissing = errors.New("运行尚无等待检查点")
var ErrWorkflowReserved = fmt.Errorf("%w: 设备由等待流程预约", ErrDispatchBusy)

// WorkflowCheckpoint 仅保存可安全恢复的等待边界，不允许按普通动作的步号自动重放。
// Values 可能包含回调令牌，属于私有执行信封，不能通过运行查询接口返回。
type WorkflowCheckpoint struct {
	TenantID         string            `json:"tenant"`
	RunID            string            `json:"run"`
	DeviceID         string            `json:"device"`
	DefinitionDigest string            `json:"definitionDigest"`
	Step             int               `json:"step"`
	WaitID           string            `json:"waitId"`
	Phase            string            `json:"phase"`
	Values           map[string]string `json:"values"`
}

// WorkflowCheckpointStore 的每个写入都必须校验当前派发租约；挂起与释放执行槽同事务。
type WorkflowCheckpointStore interface {
	LoadWorkflowCheckpoint(context.Context, DispatchLease) (WorkflowCheckpoint, error)
	ParkWorkflow(context.Context, DispatchLease, WorkflowCheckpoint) error
	ConsumeWorkflowCheckpoint(context.Context, DispatchLease) error
}
