package media

import (
	"testing"
	"time"
)

func TestABRControllerAIMD(t *testing.T) {
	abr := NewABRController(2_000_000)
	t0 := time.Now()

	// Congestion drops bitrate by 0.65x / 拥塞触发 0.65 倍降码率
	br, apply := abr.OnTelemetry(t0, 10, 3, 20, 40)
	if !apply || br != 1_300_000 {
		t.Fatalf("expected drop to 1300000, got br=%d apply=%v", br, apply)
	}

	// Within 15s cooldown, further congestion should not thrash / 15 秒冷却期内不重复震荡
	if _, apply2 := abr.OnTelemetry(t0.Add(5*time.Second), 12, 4, 18, 450); apply2 {
		t.Fatalf("expected cooldown to suppress adjustment")
	}

	// After 10 consecutive clean ticks past cooldown, bitrate climbs upward by 1.15x
	// 连续 10 秒无拥塞且超过冷却期后，码率平滑回升 1.15 倍
	var climbed int
	var didClimb bool
	for i := 1; i <= 10; i++ {
		climbed, didClimb = abr.OnTelemetry(t0.Add(time.Duration(15+i)*time.Second), 0, 0, 24, 20)
	}
	if !didClimb || climbed <= 1_300_000 || climbed > 2_000_000 {
		t.Fatalf("expected upward climb within (1300000, 2000000], got br=%d apply=%v", climbed, didClimb)
	}
}
