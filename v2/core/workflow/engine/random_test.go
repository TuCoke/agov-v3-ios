package flows

import (
	"testing"
	"time"
)

// 省略概率的步骤占绝大多数,默认必须是「照常执行」—— 否则加这个字段会把
// 所有已有流程都变成随机跳过,后果是流程时好时坏、极难查。
func TestShouldRunDefaultsToAlways(t *testing.T) {
	for _, p := range []float64{0, -1, 1, 2} {
		n := 0
		for i := 0; i < 50; i++ {
			if shouldRun(p) {
				n++
			}
		}
		if n != 50 {
			t.Errorf("概率 %v 应恒执行,50 次里只执行了 %d 次", p, n)
		}
	}
}

// 概率要真的起作用:0.5 跑 400 次应该落在中间一大段区间里。
// 边界给得宽是有意的 —— 这是随机测试,窄了会偶发失败,而偶发失败的测试
// 最后一定会被人加 skip,等于没有。
func TestShouldRunIsProbabilistic(t *testing.T) {
	n := 0
	for i := 0; i < 400; i++ {
		if shouldRun(0.5) {
			n++
		}
	}
	if n < 120 || n > 280 {
		t.Errorf("概率 0.5 跑 400 次执行了 %d 次,不像随机", n)
	}
	// 低概率也要偶尔发生,不能被优化成永不执行
	m := 0
	for i := 0; i < 400; i++ {
		if shouldRun(0.9) {
			m++
		}
	}
	if m <= n {
		t.Errorf("0.9 的执行次数(%d)应明显多于 0.5(%d)", m, n)
	}
}

// 固定停顿会让几十台设备时序完全同步,那是最好认的机器签名。
func TestPickSecRandomizesWithinRange(t *testing.T) {
	seen := map[time.Duration]bool{}
	for i := 0; i < 40; i++ {
		d := pickSec(1, 3)
		if d < time.Second || d > 3*time.Second {
			t.Fatalf("随机结果 %v 超出 [1s,3s]", d)
		}
		seen[d] = true
	}
	if len(seen) < 5 {
		t.Errorf("40 次只出现 %d 种时长,不像随机", len(seen))
	}
}

func TestPickSecFixedWhenNoRange(t *testing.T) {
	if got := pickSec(2, 0); got != 2*time.Second {
		t.Errorf("没写区间时应按固定值,实际 %v", got)
	}
	// 区间写反了不该让流程失败 —— 这是配置错误,按最小值等即可
	if got := pickSec(2, 1); got != 2*time.Second {
		t.Errorf("区间写反时应退回固定值,实际 %v", got)
	}
	if got := pickSec(0, 0); got != 0 {
		t.Errorf("0 应不等待,实际 %v", got)
	}
}

// 话术池:空池要能安全处理(由调用方决定跳过还是报错),非空要真的随机
func TestPickOne(t *testing.T) {
	if PickOne(nil) != "" {
		t.Error("空池应返回空串")
	}
	pool := []string{"a", "b", "c", "d"}
	seen := map[string]bool{}
	for i := 0; i < 60; i++ {
		s := PickOne(pool)
		if s == "" {
			t.Fatal("非空池不该返回空串")
		}
		seen[s] = true
	}
	if len(seen) < 2 {
		t.Errorf("60 次只取到 %d 种话术,不像随机 —— 几十台设备发一样的评论最扎眼", len(seen))
	}
}
