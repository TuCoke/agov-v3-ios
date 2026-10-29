package execution

import (
	"context"
	"encoding/json"
	"errors"

	"autogov1/v2/core/operation"
)

var ErrDispatchBusy = errors.New("派发执行权正在使用")
var ErrDispatchLeaseLost = errors.New("派发执行租约已失效")
var ErrDispatchCapacity = errors.New("派发队列已达到全局或租户容量限制")

// DispatchSpec 是私有执行信封，与 Run 同事务保存；禁止通过查询接口返回。
// 固定流程可以恢复尚未开始的任务和持久等待边界；进程内闭包只能由原执行进程消费。
type DispatchSpec struct {
	Verifications []VerificationPlan  `json:"verifications,omitempty"`
	Kind          string              `json:"kind"`
	Owner         string              `json:"owner"`
	Principal     operation.Principal `json:"principal"`
	Payload       json.RawMessage     `json:"payload,omitempty"`
	ExpiresAt     int64               `json:"expiresAt"`
}

type PendingDispatch struct {
	Run  Run
	Spec DispatchSpec
}

// DispatchLease 对整趟派发独占物理设备，租户转移不能产生两份设备执行权。
type DispatchLease struct {
	TrackedRunID string
	TenantID     string
	RunID        string
	DeviceID     string
	Owner        string
	Token        string
	Until        int64
}

// DurableDispatchStore 以显式领取替代幂等 Transition；领取失败者不得写入任务终态。
// 等待边界以外的已开始任务失联后必须中断隔离，不能按租约超时自动重播副作用。
type DurableDispatchStore interface {
	PendingDispatches(context.Context, string, string, int) ([]PendingDispatch, error)
	ClaimDispatch(context.Context, string, string, string, int, int) (DispatchLease, error)
	RenewDispatch(context.Context, DispatchLease) (bool, error)
	FinishDispatch(context.Context, DispatchLease, State, int, Outcome) error
	ReapDispatches(context.Context, int) error
	CheckDispatchAccess(context.Context, string) error
	RequestCancelDispatch(context.Context, string, string, string) error
	CancelDispatchesForDevice(context.Context, string, string, string) error
}

type dispatchLeaseKey struct{}

func WithDispatchLease(ctx context.Context, lease DispatchLease) context.Context {
	return context.WithValue(ctx, dispatchLeaseKey{}, lease)
}

func DispatchLeaseFromContext(ctx context.Context) (DispatchLease, bool) {
	value, ok := ctx.Value(dispatchLeaseKey{}).(DispatchLease)
	return value, ok
}
