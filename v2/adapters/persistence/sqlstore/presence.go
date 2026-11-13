package store

import (
	"context"
	"fmt"
	"time"
)

// 在线 / 日活的数据层。
//
// 两张表的分工：
//   user_presence —— 每人一行，最近一次活动时间。判"现在在线"用它（窗口 5 分钟）。
//   user_activity —— 每人每天一行。判"日活"用它（一天只算一次，天然去重）。
//
// 【为什么不只留 user_presence】在线表只记得最后一次，跨天就丢；
// 【为什么不只留 user_activity】它只有天粒度，答不了"此刻几个人在线"。

// OnlineWindow 在线判定窗口：最后一次活动在这个时间内算在线。
//
// 5 分钟：控制台会周期性拉接口（设备列表、任务状态），正常在用的账号
// 基本上一两分钟内必有一次请求；窗口再短会出现"人在用但显示离线"的抖动。
const OnlineWindow = 5 * time.Minute

// TouchPresence 记录一次用户活动：更新在线时间 + 当日活跃记录。
//
// 【调用方要做节流】。这个函数每次调用是一次（或两次）写库；
// 控制台一次操作会打十来个接口，不节流会把数据库写满 ——
// 节流放在 HTTP 中间件（一个进程内 map），见 app.withAuth。
func (d *DB) TouchPresence(ctx context.Context, userID, tenantID string, now time.Time) error {
	if userID == "" {
		return nil // 匿名/卡身份没有"用户"，不记
	}
	ts := now.Unix()
	day := DayKey(now)

	// user_presence：只更新，不保留历史
	var sqlText string
	if d.driver == "mysql" {
		sqlText = `INSERT INTO user_presence(user_id, tenant_id, last_seen_at) VALUES(?,?,?)
		           ON DUPLICATE KEY UPDATE tenant_id=VALUES(tenant_id), last_seen_at=VALUES(last_seen_at)`
	} else {
		sqlText = `INSERT INTO user_presence(user_id, tenant_id, last_seen_at) VALUES(?,?,?)
		           ON CONFLICT(user_id) DO UPDATE SET tenant_id=excluded.tenant_id, last_seen_at=excluded.last_seen_at`
	}
	if _, err := d.db.ExecContext(ctx, sqlText, userID, tenantID, ts); err != nil {
		return fmt.Errorf("更新在线状态: %w", err)
	}

	// user_activity：当天第一次插入时 first_at=last_at，之后只推 last_at
	if d.driver == "mysql" {
		sqlText = `INSERT INTO user_activity(user_id, tenant_id, day, first_at, last_at) VALUES(?,?,?,?,?)
		           ON DUPLICATE KEY UPDATE last_at=VALUES(last_at), tenant_id=VALUES(tenant_id)`
	} else {
		sqlText = `INSERT INTO user_activity(user_id, tenant_id, day, first_at, last_at) VALUES(?,?,?,?,?)
		           ON CONFLICT(user_id, day) DO UPDATE SET last_at=excluded.last_at, tenant_id=excluded.tenant_id`
	}
	if _, err := d.db.ExecContext(ctx, sqlText, userID, tenantID, day, ts, ts); err != nil {
		return fmt.Errorf("记录当日活跃: %w", err)
	}
	return nil
}

// DayKey 把时间转成「本地日期」的整数键，形如 20261114。
//
// 【为什么不用 Unix 天数】。Unix/86400 是 UTC 的天边界，对东八区来说
// 每天 08:00 才算“新的一天” —— 凌晨那段活跃会被算进前一天，日活看着就少一截。
// 存 YYYYMMDD 既跨方言又跨时区，查询也直观（WHERE day = 20261114）。
func DayKey(t time.Time) int {
	y, m, d := t.Local().Date()
	return y*10000 + int(m)*100 + d
}

// OnlineUsers 返回此刻在线的用户数（窗口见 OnlineWindow）。
func (d *DB) OnlineUsers(ctx context.Context, now time.Time) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_presence WHERE last_seen_at > ?`,
		now.Add(-OnlineWindow).Unix()).Scan(&n)
	return n, err
}

// ActiveOn 返回某一天有多少用户活跃（dayIdx = Unix 天数）。
func (d *DB) ActiveOn(ctx context.Context, dayIdx int) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_activity WHERE day = ?`, dayIdx).Scan(&n)
	return n, err
}

// DAUSeries 返回最近 days 天的日活（按天补齐，没数据给 0）。
//
// 返回 []OpsPoint，与运营看板其它曲线同构，前端直接复用同一个图表组件。
func (d *DB) DAUSeries(ctx context.Context, days int) ([]OpsPoint, error) {
	if days <= 0 {
		days = 14
	}
	// 用本地日期往前推 days 天（跨月/跨年交给 AddDate，不自己算）
	start := time.Now().Local()
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.Local)
	start = start.AddDate(0, 0, -(days - 1))
	from := DayKey(start)

	rows, err := d.db.QueryContext(ctx,
		`SELECT day, COUNT(*) FROM user_activity WHERE day >= ? GROUP BY day`, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[int]int{}
	for rows.Next() {
		var day, n int
		if err := rows.Scan(&day, &n); err != nil {
			return nil, err
		}
		counts[day] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]OpsPoint, 0, days)
	for i := 0; i < days; i++ {
		d := start.AddDate(0, 0, i)
		out = append(out, OpsPoint{
			Day: d.Format("2006-01-02"),
			N:   counts[DayKey(d)],
		})
	}
	return out, nil
}

// LastSeenMap 返回一组用户的最近活动时间（user_id -> unix 秒）。
//
// 成员列表用它给每行标"在线/离线"。一次查完再在内存里配对，
// 不要按行查 —— 那是 N+1 查询，成员一多页面就慢。
func (d *DB) LastSeenMap(ctx context.Context, userIDs []string) (map[string]int64, error) {
	out := map[string]int64{}
	if len(userIDs) == 0 {
		return out, nil
	}
	// 参数个数不定：拼占位符（只拼 ?，值走参数，不拼字符串）
	ph := ""
	args := make([]any, 0, len(userIDs))
	for i, id := range userIDs {
		if i > 0 {
			ph += ","
		}
		ph += "?"
		args = append(args, id)
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT user_id, last_seen_at FROM user_presence WHERE user_id IN (`+ph+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var uid string
		var ts int64
		if err := rows.Scan(&uid, &ts); err != nil {
			return nil, err
		}
		out[uid] = ts
	}
	return out, rows.Err()
}
