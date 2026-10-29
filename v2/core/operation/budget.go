package operation

import "context"

// ExecutionGuard 在真正调用适配器前再检查预约，避免过期/已回收的运行继续启动副作用。
type ExecutionGuard interface {
	CheckOperationStart(context.Context, string, string, int64) error
}

type invocationDepthKey struct{}
