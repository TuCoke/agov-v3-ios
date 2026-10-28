package devices

import (
	"context"
	"errors"
)

type cleanupKey struct{}

// WithCleanup 仅由持有当前会话的可信收尾器装配，不能作为普通动作的隔离绕过开关。
func WithCleanup(ctx context.Context, device string) context.Context {
	return context.WithValue(ctx, cleanupKey{}, device)
}
func IsCleanup(ctx context.Context, device string) bool {
	return device != "" && ctx.Value(cleanupKey{}) == device
}

var ErrDeviceHeld = errors.New("设备有未核对的执行结果，已阻止自动执行")
var ErrHoldResolved = errors.New("该次操作的不确定结果已经核对")

// Hold 独立于控制会话保存不确定性，不能因超时、重连或新建任务自动解除。
type Hold struct {
	DeviceID    string `json:"deviceId"`
	TenantID    string `json:"-"`
	Token       string `json:"-"`
	Version     int64  `json:"version"`
	State       string `json:"state"`
	Command     string `json:"command"`
	RunID       string `json:"runId,omitempty"`
	OperationID string `json:"operationId,omitempty"`
	UpdatedAt   int64  `json:"updatedAt"`
}
