// Package actiongap 给"连续的设备动作"之间加一段间隔。
//
// 【要解决的问题】两次动作之间几乎零间隔是自动化最稳定的特征之一:真人点完一下,
// 眼睛要看清结果、手要移动到下一个目标,中间必然有几百毫秒;机器是算完坐标立刻发下一条。
// 只看单次触摸(落指停顿、按压时长、落点抖动)解决不了这个问题 —— 那是手势层,
// 这里管的是动作与动作之间。
//
// 【只管间隔,不做语义判定】不判断"这次是不是发送/提交",所有会改变界面的动作一视同仁。
// 判定要靠关键词表,而关键词永远有例外;间隔则不需要知道动作是什么意思。
//
// 参数用环境变量调(单位毫秒),默认 300~1200ms:
//
//	AUTOGOV_ACTION_GAP_OFF=1        关掉(立即返回)
//	AUTOGOV_ACTION_GAP_MIN_MS=300   间隔下限
//	AUTOGOV_ACTION_GAP_MAX_MS=1200  间隔上限
//	AUTOGOV_ACTION_GAP_STEP_MS=0    每多做一次,上限再加多少(0=不递增)
//	AUTOGOV_ACTION_GAP_CAP_MS=5000  上限封顶
//	AUTOGOV_ACTION_GAP_WINDOW_MIN=5 统计窗口(分钟),窗口外的记录不算
package actiongap

import (
	"context"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	mu      sync.Mutex
	rng     = rand.New(rand.NewSource(time.Now().UnixNano()))
	enabled = os.Getenv("AUTOGOV_ACTION_GAP_OFF") != "1"
	limits  = limitsFromEnv()
	nowFn   = time.Now
	clock   func() time.Time // 测试注入
)

// Limits 是间隔参数。零值表示不等待。
type Limits struct {
	Lo     time.Duration // 间隔下限
	Hi     time.Duration // 间隔上限
	Step   time.Duration // 每多做一次,上限再加多少
	Cap    time.Duration // 上限封顶
	Window time.Duration // 统计窗口
}

func ms(name string, def int) int {
	if raw := strings.TrimSpace(os.Getenv(name)); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 {
			return v
		}
	}
	return def
}

func limitsFromEnv() Limits {
	lo := time.Duration(ms("AUTOGOV_ACTION_GAP_MIN_MS", 300)) * time.Millisecond
	hi := time.Duration(ms("AUTOGOV_ACTION_GAP_MAX_MS", 1200)) * time.Millisecond
	step := time.Duration(ms("AUTOGOV_ACTION_GAP_STEP_MS", 0)) * time.Millisecond
	cap := time.Duration(ms("AUTOGOV_ACTION_GAP_CAP_MS", 5000)) * time.Millisecond
	window := time.Duration(ms("AUTOGOV_ACTION_GAP_WINDOW_MIN", 5)) * time.Minute
	if hi < lo {
		hi = lo
	}
	if cap > 0 && cap < hi {
		cap = hi
	}
	return Limits{Lo: lo, Hi: hi, Step: step, Cap: cap, Window: window}
}

// Enabled 报告是否要等待。
func Enabled() bool { return enabled }

// SetEnabled 供装配层/测试关闭。
func SetEnabled(v bool) { enabled = v }

// SetLimits 供装配层/测试覆盖参数。
func SetLimits(l Limits) { limits = l }

// LimitsNow 返回当前生效的参数(排查"为什么等这么久"用)。
func LimitsNow() Limits { return limits }

func clockNow() time.Time {
	if clock != nil {
		return clock()
	}
	return nowFn()
}

type record struct {
	at  time.Time
	gap time.Duration // 这一次动作【之后】到下一次之间要求的间隔
}

// Pacer 按"同一台设备"记录动作并给出间隔。并发安全(设备动作本来就是串行的,
// 但回执和状态查询可能并发读)。
type Pacer struct {
	mu   sync.Mutex
	last *record
}

// NewPacer 建一个计时器。
func NewPacer() *Pacer { return &Pacer{} }

// Wait 睡完"距上一次动作该等的时间",返回实际等待时长;0 表示没等。
//
// deadline 是这次命令的最晚开始时间:等完会超过它就不等 —— 把命令等超时只会让
// 上层看到"动作没开始",比少等几百毫秒更糟。
func (p *Pacer) Wait(ctx context.Context, deadline time.Time) time.Duration {
	if !enabled || p == nil {
		return 0
	}
	wait := p.remaining()
	if wait <= 0 {
		return 0
	}
	if !deadline.IsZero() && time.Now().Add(wait).After(deadline.Add(-time.Second)) {
		return 0
	}
	start := time.Now()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return time.Since(start)
	case <-ctx.Done():
		return time.Since(start)
	}
}

// NoteDone 记一次动作完成;下一次 Wait 依据它算间隔。
func (p *Pacer) NoteDone() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := clockNow()
	p.last = &record{at: now, gap: draw()}
}

// remaining 算出"距上一次动作还差多久"。
func (p *Pacer) remaining() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	last := p.last
	if last == nil {
		return 0 // 这台设备上的第一个动作之前不等
	}
	now := clockNow()
	if limits.Window > 0 && now.Sub(last.at) > limits.Window {
		return 0 // 上一次动作已经过去很久,不必再补
	}
	if last.gap <= 0 {
		return 0
	}
	if spent := now.Sub(last.at); spent < last.gap {
		return last.gap - spent
	}
	return 0
}

// draw 取一个间隔:在 [Lo, Hi] 之间均匀随机。
func draw() time.Duration {
	l := limits
	if l.Hi <= 0 && l.Lo <= 0 {
		return 0
	}
	lo, hi := l.Lo, l.Hi
	if hi < lo {
		hi = lo
	}
	if l.Cap > 0 && hi > l.Cap {
		hi = l.Cap
	}
	if hi <= lo {
		return lo
	}
	mu.Lock()
	defer mu.Unlock()
	return lo + time.Duration(rng.Float64()*float64(hi-lo))
}
