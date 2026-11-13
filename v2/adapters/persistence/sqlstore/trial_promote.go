package store

import (
	perm "autogov1/v2/core/identity/access"
	"context"
	"fmt"
	"strings"
	"time"
)

// PromoteTrial 把一个「试用租户」转成正式客户账号。
//
// 背景：试用只建租户 + 一张卡，不建账号（/api/trial）。用户觉得不错要转正式，
// 原来只能新建一个客户、把设备重新装一遍 —— 设备和卡都在旧租户里，等于白装。
//
// 这个函数做四件事（同一个租户 id 不变，设备/卡都留着）：
//  1. 校验：必须是试用租户（id 以 trial 开头）且名下还没有账号
//  2. 建登录账号（owner 角色由 identity 的兜底逻辑给出）
//  3. 可选：写租户配额
//  4. 可选：把该租户现有有效卡改成永久（试用期结束即长期可用）
//
// 不做的事：不复制设备、不新建租户、不动已有卡的备注和名额。
func (d *DB) PromoteTrial(ctx context.Context, tenantID, username, password string, maxDevices int, makePermanent bool) error {
	tenantID = strings.TrimSpace(tenantID)
	username = strings.TrimSpace(username)
	if tenantID == "" {
		return fmt.Errorf("缺少租户")
	}
	if username == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if len(password) < 6 {
		return fmt.Errorf("密码至少 6 位")
	}

	// 1) 必须是试用租户
	if !strings.HasPrefix(tenantID, trialPrefix) {
		return fmt.Errorf("这不是试用租户")
	}

	// 2) 名下不能已经有账号（否则会建出两个"主人"，权限语义就乱了）
	var existing int
	if err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM users WHERE tenant_id = ?`, tenantID).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 {
		return fmt.Errorf("这个试用租户已经有账号了")
	}

	// 3) 确认租户真实存在
	var status string
	if err := d.db.QueryRowContext(ctx,
		`SELECT status FROM tenants WHERE id = ?`, tenantID).Scan(&status); err != nil {
		return fmt.Errorf("试用租户不存在")
	}

	// 4) 建账号 + 显式给 owner 角色。
	// 【角色必须显式写】CreateUserForTenant 只插 users 行，不写 user_roles；
	// 没有角色行时 identity 的权限集是空的 —— 表现为"能登录但每个接口都 403"，
	// 看着像系统坏了。成员列表里的"角色兜底成 owner"只是显示用的兜底，不是授权。
	if err := d.CreateUserForTenant(ctx, username, password, tenantID); err != nil {
		return err
	}
	var uid string
	if err := d.db.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ?`, username).Scan(&uid); err != nil {
		return fmt.Errorf("查新账号失败: %w", err)
	}
	if err := d.AssignRole(ctx, uid, perm.RoleOwner); err != nil {
		return fmt.Errorf("赋角色失败: %w", err)
	}

	// 5) 配额（卖了几台就写几台；<=0 表示不改）
	if maxDevices > 0 {
		if err := d.SetTenantQuota(ctx, tenantID, maxDevices); err != nil {
			return err
		}
	}

	// 6) 卡改永久：转正式意味着不再按试用期到期
	if makePermanent {
		if _, err := d.db.ExecContext(ctx,
			`UPDATE tokens SET expires_at = 0 WHERE tenant_id = ? AND status = 'active'`, tenantID); err != nil {
			return err
		}
	}

	// 7) 租户名把「试用·」前缀去掉，后台列表里一眼能看出已转正
	var name string
	if err := d.db.QueryRowContext(ctx, `SELECT name FROM tenants WHERE id = ?`, tenantID).Scan(&name); err == nil {
		clean := strings.TrimPrefix(name, "试用·")
		if i := strings.Index(clean, "(转正 "); i > 0 {
			clean = clean[:i]
		}
		clean = clean + "(转正 " + time.Now().Format("01-02") + ")"
		_, _ = d.db.ExecContext(ctx, `UPDATE tenants SET name = ? WHERE id = ?`, clean, tenantID)
	}

	return nil
}
