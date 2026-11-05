package devices

import "context"

type sessionRunKey struct{}

type sessionRun struct {
	tenant string
	run    string
}

// WithSessionRun 由可信执行器关联根任务，不接受客户端直接提供的会话凭据。
// AI 可以有自己的运行记录，但设备会话仍属于外层领取设备的任务。
func WithSessionRun(ctx context.Context, tenant, run string) context.Context {
	return context.WithValue(ctx, sessionRunKey{}, sessionRun{tenant: tenant, run: run})
}

func sessionRunID(ctx context.Context, tenant string) string {
	value, ok := ctx.Value(sessionRunKey{}).(sessionRun)
	if !ok || value.tenant != tenant {
		return ""
	}
	return value.run
}
