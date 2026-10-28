package execution

import "context"

type runContextKey struct{}
type RunContext struct{ TenantID, RunID string }

// WithRun 只由已预约运行的执行器调用，不从用户参数直接构造。
func WithRun(ctx context.Context, tenant, id string) context.Context {
	return context.WithValue(ctx, runContextKey{}, RunContext{tenant, id})
}
func RunFromContext(ctx context.Context) (RunContext, bool) {
	value, ok := ctx.Value(runContextKey{}).(RunContext)
	return value, ok
}
