package flows

import (
	"math/rand"
	"time"
)

// 拟人化的随机:概率执行 + 随机停顿。
//
// 为什么这是刚需而不是锦上添花:几十台设备跑同一条流程,如果每台都
// "见帖就赞、每步固定停 3 秒",时序和行为组合完全一致 —— 这种同步性
// 比任何单点技术特征都更容易被聚类识别出来。真人不会这样。
//
// 随机源用全局 rand(Go 1.20 起自动随机播种),不需要各处自己 Seed。

// shouldRun 按概率决定这一步做不做。
//
// 0 或负数一律视为"必定执行" —— 省略字段的步骤占绝大多数,
// 让默认值等于"照常执行"才不会误伤已有流程;而 >=1 也是必定执行。
func shouldRun(p float64) bool {
	if p <= 0 || p >= 1 {
		return true
	}
	return rand.Float64() < p
}

// pickSec 取这一步实际要等多久。
//
// 写了「秒最大」就在 [秒, 秒最大] 之间随机;否则用固定值。
// 区间写反了(最大 < 最小)按固定值处理,不报错 —— 这是内容配置错误,
// 不值得让整条流程失败,按最小值等即可。
func pickSec(sec, secMax float64) time.Duration {
	if secMax > sec {
		sec += rand.Float64() * (secMax - sec)
	}
	if sec <= 0 {
		return 0
	}
	return time.Duration(sec * float64(time.Second))
}

// PickOne 从候选里随机取一条(话术池、搜索词轮换都用它)。
// 空池返回空串,由调用方决定是跳过还是报错。
func PickOne(pool []string) string {
	if len(pool) == 0 {
		return ""
	}
	return pool[rand.Intn(len(pool))]
}
