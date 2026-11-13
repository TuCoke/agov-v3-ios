package store

import (
	"context"
	"fmt"
	"time"
)

// OpsPoint 是运营看板里"某天有多少"的一个点。Day 形如 2026-11-13。
type OpsPoint struct {
	Day string `json:"day"`
	N   int    `json:"n"`
}

// OpsLogin 是登录表的一行。LastLoginAt 为 0 表示从未登录。
type OpsLogin struct {
	Username  string `json:"username"`
	TenantID  string `json:"tenantId"`
	LastLogin int64  `json:"lastLoginAt"`
	CreatedAt int64  `json:"createdAt"`
	Platform  bool   `json:"platformAdmin"`
	Status    string `json:"status"`
	DaysSince int    `json:"daysSince"` // -1 = 从未登录
}

// OpsDevice 是设备表的一行。UpdatedAt 是最后一次状态变化（不是心跳）。
type OpsDevice struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenantId"`
	Model     string `json:"model"`
	Name      string `json:"name"`
	UpdatedAt int64  `json:"updatedAt"`
}

// OpsStats 是运营看板的全部数据。只有平台管理员能取（路由层限定）。
//
// 【为什么在存储层做，而不是在 handler 里拼 SQL】
// 本包注释第 2 条：业务层一句 SQL 都不写。看板属于"跨表的只读统计"，
// 但它仍然是 SQL，所以留在这一层；handler 只负责取数和序列化。
//
// 【为什么时间边界在 Go 里算，不在 SQL 里算】
// MySQL 用 UNIX_TIMESTAMP()、SQLite 用 strftime()，写进 SQL 就分叉了。
// 这里全部"传参 + Go 侧分桶"，两边方言通用，也方便单测。
type OpsStats struct {
	GeneratedAt int64 `json:"generatedAt"`
	Days        int   `json:"days"`

	Tenants         int `json:"tenants"`
	TrialTenants    int `json:"trialTenants"`
	Users           int `json:"users"`
	UsersLogged7d   int `json:"usersLogged7d"`
	DevicesTotal    int `json:"devicesTotal"`
	DevicesActive24 int `json:"devicesActive24h"`
	DevicesActive7  int `json:"devicesActive7d"`
	Events24h       int `json:"events24h"`
	Events7d        int `json:"events7d"`
	RunsTotal       int `json:"runsTotal"`
	SessionsActive  int `json:"sessionsActive"`
	// 在线与日活。OnlineUsers 是"此刻"（窗口 5 分钟），ActiveToday 是今天去重后的用户数。
	OnlineUsers int `json:"onlineUsers"`
	ActiveToday int `json:"activeToday"`

	NewTenants     []OpsPoint `json:"newTenants"`
	NewUsers       []OpsPoint `json:"newUsers"`
	NewDevices     []OpsPoint `json:"newDevices"`
	Events         []OpsPoint `json:"events"`
	SessionsPerDay []OpsPoint `json:"sessionsPerDay"`
	DAU            []OpsPoint `json:"dau"`

	Logins  []OpsLogin  `json:"logins"`
	Devices []OpsDevice `json:"devices"`
}

// OpsStats 汇总运营看板需要的数据。days 只接受 7/14/30，其它值按 14 处理。
func (d *DB) OpsStats(ctx context.Context, days int) (OpsStats, error) {
	if days != 7 && days != 14 && days != 30 {
		days = 14
	}
	now := time.Now()
	since := now.AddDate(0, 0, -days).Unix()
	dayAgo := now.Add(-24 * time.Hour).Unix()
	weekAgo := now.AddDate(0, 0, -7).Unix()

	out := OpsStats{GeneratedAt: now.Unix(), Days: days}

	// ---- 总量 ----
	type q struct {
		sql  string
		arg  any // nil = 无参数
		dest *int
	}
	queries := []q{
		{`SELECT COUNT(*) FROM tenants`, nil, &out.Tenants},
		{`SELECT COUNT(*) FROM tenants WHERE id LIKE 'trial%'`, nil, &out.TrialTenants},
		{`SELECT COUNT(*) FROM users`, nil, &out.Users},
		{`SELECT COUNT(*) FROM users WHERE last_login_at > ?`, weekAgo, &out.UsersLogged7d},
		{`SELECT COUNT(*) FROM devices WHERE removed_from = ''`, nil, &out.DevicesTotal},
		{`SELECT COUNT(DISTINCT target_id) FROM interaction_events WHERE at_ms > ?`, dayAgo * 1000, &out.DevicesActive24},
		{`SELECT COUNT(DISTINCT target_id) FROM interaction_events WHERE at_ms > ?`, weekAgo * 1000, &out.DevicesActive7},
		{`SELECT COUNT(*) FROM interaction_events WHERE at_ms > ?`, dayAgo * 1000, &out.Events24h},
		{`SELECT COUNT(*) FROM interaction_events WHERE at_ms > ?`, weekAgo * 1000, &out.Events7d},
		{`SELECT COUNT(*) FROM execution_runs`, nil, &out.RunsTotal},
		{`SELECT COUNT(*) FROM sessions WHERE expires_at > ?`, now.Unix(), &out.SessionsActive},
	}
	for _, item := range queries {
		var err error
		if item.arg == nil {
			err = d.db.QueryRowContext(ctx, item.sql).Scan(item.dest)
		} else {
			err = d.db.QueryRowContext(ctx, item.sql, item.arg).Scan(item.dest)
		}
		if err != nil {
			return OpsStats{}, fmt.Errorf("运营统计(%s): %w", item.sql, err)
		}
	}

	// ---- 按天序列（补齐空天，前端的线才连续）----
	var err error
	if out.NewTenants, err = d.opsBucket(ctx, `SELECT created_at FROM tenants WHERE created_at > ?`, since, days, false); err != nil {
		return OpsStats{}, err
	}
	if out.NewUsers, err = d.opsBucket(ctx, `SELECT created_at FROM users WHERE created_at > ?`, since, days, false); err != nil {
		return OpsStats{}, err
	}
	if out.NewDevices, err = d.opsBucket(ctx, `SELECT created_at FROM devices WHERE created_at > ?`, since, days, false); err != nil {
		return OpsStats{}, err
	}
	if out.Events, err = d.opsBucket(ctx, `SELECT at_ms FROM interaction_events WHERE at_ms > ?`, since*1000, days, true); err != nil {
		return OpsStats{}, err
	}
	if out.SessionsPerDay, err = d.opsBucket(ctx, `SELECT created_at FROM sessions WHERE created_at > ?`, since, days, false); err != nil {
		return OpsStats{}, err
	}
	// 在线用户 / 今日活跃 / 日活曲线
	if out.OnlineUsers, err = d.OnlineUsers(ctx, now); err != nil {
		return OpsStats{}, err
	}
	if out.ActiveToday, err = d.ActiveOn(ctx, DayKey(now)); err != nil {
		return OpsStats{}, err
	}
	if out.DAU, err = d.DAUSeries(ctx, days); err != nil {
		return OpsStats{}, err
	}

	// ---- 用户登录 ----
	rows, err := d.db.QueryContext(ctx, `SELECT username, tenant_id, last_login_at, created_at, is_platform_admin, status
		FROM users ORDER BY last_login_at DESC, created_at DESC`)
	if err != nil {
		return OpsStats{}, fmt.Errorf("查询用户登录: %w", err)
	}
	for rows.Next() {
		var r OpsLogin
		var last *int64
		if err := rows.Scan(&r.Username, &r.TenantID, &last, &r.CreatedAt, &r.Platform, &r.Status); err != nil {
			rows.Close()
			return OpsStats{}, err
		}
		if last != nil && *last > 0 {
			r.LastLogin = *last
			r.DaysSince = int(now.Sub(time.Unix(*last, 0)).Hours() / 24)
		} else {
			r.DaysSince = -1
		}
		out.Logins = append(out.Logins, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return OpsStats{}, err
	}
	rows.Close()

	// ---- 设备最近活跃 ----
	drows, err := d.db.QueryContext(ctx, `SELECT id, tenant_id, COALESCE(model,''), COALESCE(name,''), updated_at
		FROM devices WHERE removed_from = '' ORDER BY updated_at DESC LIMIT 30`)
	if err != nil {
		return OpsStats{}, fmt.Errorf("查询设备: %w", err)
	}
	for drows.Next() {
		var r OpsDevice
		if err := drows.Scan(&r.ID, &r.TenantID, &r.Model, &r.Name, &r.UpdatedAt); err != nil {
			drows.Close()
			return OpsStats{}, err
		}
		out.Devices = append(out.Devices, r)
	}
	if err := drows.Err(); err != nil {
		drows.Close()
		return OpsStats{}, err
	}
	drows.Close()

	return out, nil
}

// opsBucket 取一列时间戳并分桶到今天为止的 days 天。
//
// ms=true 表示列是毫秒（interaction_events.at_ms），否则是秒。
// 返回按日期升序、长度恰好为 days 的切片（没数据的给 0）。
func (d *DB) opsBucket(ctx context.Context, query string, since int64, days int, ms bool) ([]OpsPoint, error) {
	rows, err := d.db.QueryContext(ctx, query, since)
	if err != nil {
		return nil, fmt.Errorf("按天统计(%s): %w", query, err)
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var ts int64
		if err := rows.Scan(&ts); err != nil {
			return nil, err
		}
		sec := ts
		if ms {
			sec = ts / 1000
		}
		counts[time.Unix(sec, 0).Format("2006-01-02")]++
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]OpsPoint, 0, days)
	start := time.Now().AddDate(0, 0, -(days - 1))
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		out = append(out, OpsPoint{Day: day, N: counts[day]})
	}
	return out, nil
}
