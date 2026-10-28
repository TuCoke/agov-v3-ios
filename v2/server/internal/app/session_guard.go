package app

import (
	"context"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/identity/access"
)

func freshClientIdentity(ctx context.Context, c *hub.Client) (perm.Identity, bool) {
	old := c.Identity()
	if old.UserID != "" {
		current, err := db.IdentityBySession(ctx, c.Token())
		return current, err == nil
	}
	if old.CredentialID != "" {
		return old, db.CredentialActive(ctx, old.TenantID, old.CredentialID)
	}
	return old, old.Anonymous && allowAnonymous && db.TenantActive(ctx, old.TenantID)
}

// invalidateUser 同时失效会话和长连接，不能只改数据库而继续相信旧连接中的身份。
func invalidateUser(tenant, user string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = db.KickUser(ctx, user)
	h.KickUser(tenant, user)
}

// watchClientIdentity 使没有继续发消息的观看连接也能在撤权后关闭。
func watchClientIdentity(c *hub.Client, done <-chan struct{}, closeConn func()) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			fresh, ok := freshClientIdentity(ctx, c)
			cancel()
			if !ok || !c.SameIdentity(fresh) {
				closeConn()
				return
			}
		}
	}
}
