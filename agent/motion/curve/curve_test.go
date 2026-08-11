package curve

import (
	"math"
	"testing"
)

// 滑动的抬手速度必须【不为零】—— 安卓靠它判定 fling(翻页/切视频)。
//
// 真机 bug:原先滑动用 Ease(最小急动度),速度 30t²(1-t)² 在 t=1 恒为 0。
// 模型给的滑动又常常不到半屏(0.70→0.26 = 0.44 屏),两个判定条件都不满足,
// PagerSnapHelper 一律 snap 回原位 —— 表现为"滑了但视频没换",
// 模型对着同一个视频反复开评论直到步数耗尽。
func TestFlingKeepsLiftOffVelocity(t *testing.T) {
	const dt = 1e-4
	vFling := (Fling(1) - Fling(1-dt)) / dt
	vEase := (Ease(1) - Ease(1-dt)) / dt

	// 先确认前提:Ease 的末速度确实是 0(这正是当初的坑)
	if vEase > 1e-3 {
		t.Fatalf("前提变了:Ease 末速度应为 0,实测 %.4f", vEase)
	}
	if vFling < 1.0 {
		t.Errorf("甩动末速度 %.3f 倍平均速度,太小触发不了 fling", vFling)
	}
	if want := 1 / (1 - FlingAccel/2); math.Abs(vFling-want) > 0.01 {
		t.Errorf("末速度 %.4f,期望 ≈%.4f(=1/(1-a/2))", vFling, want)
	}
}

// 位移剖面要从 0 走到 1 且单调不回头 —— 回头意味着轨迹上出现反向移动,
// 既不像人,也可能让手势识别判废整次滑动。
func TestFlingProfileMonotonic(t *testing.T) {
	if Fling(0) != 0 {
		t.Errorf("起点位移应为 0,得到 %v", Fling(0))
	}
	if math.Abs(Fling(1)-1) > 1e-9 {
		t.Errorf("终点位移应为 1,得到 %v", Fling(1))
	}
	prev := 0.0
	for i := 1; i <= 1000; i++ {
		s := Fling(float64(i) / 1000)
		if s < prev {
			t.Fatalf("位移在 t=%.3f 处回头:%.6f < %.6f", float64(i)/1000, s, prev)
		}
		prev = s
	}
}

// 加速段与匀速段必须接得上:衔接处跳变 = 一次顿挫,既不像人也可能丢事件。
func TestFlingProfileContinuousAtJoin(t *testing.T) {
	const eps = 1e-6
	if l, r := Fling(FlingAccel-eps), Fling(FlingAccel+eps); math.Abs(r-l) > 1e-4 {
		t.Errorf("衔接处跳变:左 %.6f 右 %.6f", l, r)
	}
}

// Ease 仍然要保持"两端归零"的特性 —— 拖拽类动作依赖它平稳停住。
func TestEaseStillStopsAtBothEnds(t *testing.T) {
	const dt = 1e-4
	if v0 := (Ease(dt) - Ease(0)) / dt; v0 > 1e-3 {
		t.Errorf("Ease 起点速度应为 0,得到 %.6f", v0)
	}
	if v1 := (Ease(1) - Ease(1-dt)) / dt; v1 > 1e-3 {
		t.Errorf("Ease 终点速度应为 0,得到 %.6f", v1)
	}
}
