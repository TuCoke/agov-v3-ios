package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// 试用:陌生人不用找管理员要 token,自己点一下就能进来看。
//
// 这是【唯一不需要鉴权就能调】的写接口(见 main.go 的路由注册),所以限流是它的一部分,
// 不是可选项:没有限流的话,一个脚本几秒就能刷出几万个租户,把库和租户列表撑爆。
//
// 三道约束:
//  1. 每天总量封顶(trialPerDay)
//  2. 每个试用账号只活 TrialHours 小时 —— 到期靠 token 的 expires_at 自然失效,
//     不用后台清理任务(那种任务一旦没跑起来,过期账号就永远有效了)
//  3. 租户 id 带 trial_ 前缀,方便统计和日后清理
const (
	trialPerDay = 10
	// TrialHours 试用 token 的有效时长(小时)。导出给 main.go 的 /api/trial GET 回显 ——
	// 一处定义两处用,免得前端显示的小时数和实际发的 token 对不上。
	TrialHours  = 3
	trialPrefix = "trial_"
)

// TrialQuota 返回今天已用和总额。前端用它显示"今日还剩 N 个名额"。
func (d *DB) TrialQuota(ctx context.Context) (used, total int, err error) {
	start := startOfToday()
	err = d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tenants WHERE id LIKE ? AND created_at >= ?`,
		trialPrefix+"%", start).Scan(&used)
	return used, trialPerDay, err
}

// CreateTrial 开一个试用账号,返回 token 明文和到期时间戳。
//
// 名额用尽返回 ErrForbidden —— 调用方据此回 429,而不是 500:
// 这是预期内的正常拒绝,不是故障。
func (d *DB) CreateTrial(ctx context.Context, name string) (token string, expiresAt int64, err error) {
	used, total, err := d.TrialQuota(ctx)
	if err != nil {
		return "", 0, err
	}
	if used >= total {
		return "", 0, ErrForbidden
	}

	token, err = NewToken()
	if err != nil {
		return "", 0, err
	}
	// 租户 id 用随机串而不是"trial_1/2/3":后者可枚举,而 id 会出现在日志里,
	// 顺序 id 等于把"这台服务器上有哪些账号"直接摊开。
	suffix, err := NewToken()
	if err != nil {
		return "", 0, err
	}
	tid := trialPrefix + suffix[:12]

	now := time.Now()
	expiresAt = now.Add(TrialHours * time.Hour).Unix()

	// name 是用户填的试用标识(用户名),只作显示/token 标签用 —— 试用是纯 token、
	// 不建可登录账号,所以不涉及全局唯一/密码/重名(见 TokenGate 的"Token 不是账号")。
	// 空则给默认名。这样后台租户列表里能看出"这次试用是谁"。
	label := trialLabel(name)
	if _, err := d.CreateTenant(ctx, tid, fmt.Sprintf("试用·%s(%s)", label, now.Format("01-02 15:04"))); err != nil {
		return "", 0, err
	}
	// 过期只挂在 token 上,不动租户状态:租户还在(数据留着),只是这个 token 到点就不认了。
	// 想续期就再发一个 —— 比"到期删租户"安全得多,后者一旦误删拿不回来。
	if err := d.AddToken(ctx, tid, token, label, expiresAt); err != nil {
		return "", 0, err
	}
	return token, expiresAt, nil
}

// trialLabel 清洗用户填的试用标识:去空白、按 rune 截断(免得超长标签撑爆显示),空则给默认名。
func trialLabel(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "试用用户"
	}
	if r := []rune(name); len(r) > 24 {
		return string(r[:24])
	}
	return name
}

// startOfToday 返回本地时区今天 00:00 的时间戳。
//
// 用本地时区而不是 UTC:运营看到的"今天发了几个"要和自己的日历一致,
// UTC 会让配额在下午 8 点(东八区)莫名其妙地重置。
func startOfToday() int64 {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, n.Location()).Unix()
}
