package operation

import "context"

type principalKey struct{}

// WithPrincipal 供可信入口向流程等后台执行链传递身份，不从工具参数取租户。
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok && p.TenantID != ""
}
