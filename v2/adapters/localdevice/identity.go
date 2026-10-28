// Package localdevice 为单机运行建立明确身份；回环网络不等于已经认证。
package localdevice

import (
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
)

func Principal(device string) operation.Principal {
	hash := sha256.Sum256([]byte(device))
	return (perm.Identity{TenantID: "local-" + hex.EncodeToString(hash[:16]), UserID: "local-owner", Role: perm.RoleOwner, Scope: perm.ScopeAll}).OperationPrincipal()
}

func Authorized(r *http.Request, token string) bool {
	if len(token) < 16 {
		return false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return false
	}
	provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if provided == "" {
		provided = r.Header.Get("X-Gomaton-Token")
	}
	if provided == "" {
		provided = r.URL.Query().Get("token")
	}
	want := sha256.Sum256([]byte(token))
	got := sha256.Sum256([]byte(provided))
	return subtle.ConstantTimeCompare(want[:], got[:]) == 1
}
