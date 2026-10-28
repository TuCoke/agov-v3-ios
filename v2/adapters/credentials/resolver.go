// Package credentials 按租户解析凭据引用，调用结束后不缓存明文。
package credentials

import (
	"autogov1/v2/core/integration"
	"context"
	"os"
	"regexp"
)

var environmentName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)

func ResolveEnvironment(ctx context.Context, tenant, ref, environment string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if tenant == "" || ref != "" {
		return "", integration.ErrCredential
	}
	if environment == "" {
		return "", nil
	}
	if !environmentName.MatchString(environment) {
		return "", integration.ErrCredential
	}
	value := os.Getenv(environment)
	if value == "" {
		return "", integration.ErrCredential
	}
	return value, nil
}

func Resolver(store integration.CredentialStore) func(context.Context, string, string, string) (string, error) {
	return func(ctx context.Context, tenant, ref, environment string) (string, error) {
		if ref != "" {
			if environment != "" || tenant == "" || !integration.ValidCredentialRef(ref) {
				return "", integration.ErrCredential
			}
			return store.ResolveCredential(ctx, tenant, ref)
		}
		return ResolveEnvironment(ctx, tenant, ref, environment)
	}
}
