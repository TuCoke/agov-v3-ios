package actiongap

import (
	"context"
	"testing"
	"time"
)

func withLimits(t *testing.T, l Limits) {
	t.Helper()
	old := LimitsNow()
	SetLimits(l)
	SetEnabled(true)
	t.Cleanup(func() { SetLimits(old); SetEnabled(true) })
}

// TestFirstActionNoWait 设备上的第一个动作之前不该等。
func TestFirstActionNoWait(t *testing.T) {
	withLimits(t, Limits{Lo: 300 * time.Millisecond, Hi: time.Second, Window: time.Minute})
	p := NewPacer()
	if w := p.Wait(context.Background(), time.Time{}); w != 0 {
		t.Fatalf("第一个动作不该等,实际 %v", w)
	}
}

// TestGapWithinRange 刚做完一个动作,紧接着的下一个要等,且落在给定的上下限内。
func TestGapWithinRange(t *testing.T) {
	l := Limits{Lo: 300 * time.Millisecond, Hi: 600 * time.Millisecond, Window: time.Minute}
	withLimits(t, l)
	p := NewPacer()
	p.NoteDone()
	rem := p.remaining()
	if rem < l.Lo || rem > l.Hi {
		t.Fatalf("剩余等待 %v 不在 [%v, %v] 内", rem, l.Lo, l.Hi)
	}
}

// TestGapIsRandom 间隔必须是随机的:恒定值等于没加随机化。
func TestGapIsRandom(t *testing.T) {
	withLimits(t, Limits{Lo: 300 * time.Millisecond, Hi: 1200 * time.Millisecond, Window: time.Minute})
	seen := map[time.Duration]bool{}
	for i := 0; i < 200; i++ {
		seen[draw()] = true
	}
	if len(seen) < 50 {
		t.Fatalf("间隔几乎没有变化,只出现 %d 种", len(seen))
	}
}

// TestWindowExpires 上一次动作过去很久(超过窗口)就不再补等。
func TestWindowExpires(t *testing.T) {
	withLimits(t, Limits{Lo: time.Second, Hi: time.Second, Window: time.Minute})
	now := time.Now()
	clock = func() time.Time { return now }
	t.Cleanup(func() { clock = nil })

	p := NewPacer()
	p.NoteDone()
	if rem := p.remaining(); rem <= 0 {
		t.Fatal("刚做完应当要等")
	}
	now = now.Add(2 * time.Minute)
	if rem := p.remaining(); rem != 0 {
		t.Fatalf("超过窗口后不该再等,实际 %v", rem)
	}
}

// TestDisabled 关掉后不等待。
func TestDisabled(t *testing.T) {
	withLimits(t, Limits{Lo: time.Second, Hi: time.Second, Window: time.Minute})
	p := NewPacer()
	p.NoteDone()
	SetEnabled(false)
	defer SetEnabled(true)
	if w := p.Wait(context.Background(), time.Time{}); w != 0 {
		t.Fatalf("关掉后不该等,实际 %v", w)
	}
}

// TestDeadlineSkips 等完会超过命令截止时间时跳过,避免把命令等超时。
func TestDeadlineSkips(t *testing.T) {
	withLimits(t, Limits{Lo: 2 * time.Second, Hi: 2 * time.Second, Window: time.Minute})
	p := NewPacer()
	p.NoteDone()
	if w := p.Wait(context.Background(), time.Now().Add(500*time.Millisecond)); w != 0 {
		t.Fatalf("截止时间太近时不该等,实际 %v", w)
	}
}

// TestCancelStopsWait 用户点停止(ctx 取消)时立刻结束等待。
func TestCancelStopsWait(t *testing.T) {
	withLimits(t, Limits{Lo: 5 * time.Second, Hi: 5 * time.Second, Window: time.Minute})
	p := NewPacer()
	p.NoteDone()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	p.Wait(ctx, time.Time{})
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("ctx 取消后应立即返回,实际卡了 %v", elapsed)
	}
}
