package integration

import (
	"context"
	"errors"
	"regexp"
)

var ErrCredential = errors.New("凭据不存在、已撤销或版本冲突")
var credentialName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$`)

func ValidCredentialRef(ref string) bool { return credentialName.MatchString(ref) }

type Credential struct {
	Ref       string `json:"ref"`
	Version   int64  `json:"version"`
	Enabled   bool   `json:"enabled"`
	UpdatedAt int64  `json:"updatedAt"`
}

// CredentialStore 不向控制台提供明文读取；执行适配器按可信租户解析当前有效版本。
type CredentialStore interface {
	ResolveCredential(context.Context, string, string) (string, error)
	RotateCredential(context.Context, string, string, string, string, int64, bool) (Credential, error)
	ListCredentials(context.Context, string) ([]Credential, error)
}
