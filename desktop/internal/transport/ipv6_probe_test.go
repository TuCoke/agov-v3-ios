package transport

import (
	"context"
	"net"
	"testing"
)

func TestIPv6RouterPriorityAndFallback(t *testing.T) {
	if !IsPublicIPv6(net.ParseIP("2409:8a28:d65:d0f4::1")) {
		t.Fatalf("expected China Mobile global IPv6 to be recognized as public")
	}
	if IsPublicIPv6(net.ParseIP("fe80::1")) || IsPublicIPv6(net.ParseIP("fc00::1")) || IsPublicIPv6(net.ParseIP("192.168.1.3")) {
		t.Fatalf("link-local, ULA, and IPv4 must not be treated as public IPv6")
	}

	r := NewIPv6Router()
	probes := 0
	r.hostHasIPv6 = func() bool { return true }
	r.probeFunc = func(ctx context.Context, baseURL string) bool {
		probes++
		return baseURL == "http://[2409:8a28:d65:d0f4::1]:18821"
	}

	r.Register("dev-ok", "2409:8a28:d65:d0f4::1", 18821)
	r.Register("dev-blocked", "2409:8a28:d65:d0f4::2", 18821)

	url1, ok1 := r.TryDirectURL(context.Background(), "dev-ok")
	if !ok1 || url1 != "http://[2409:8a28:d65:d0f4::1]:18821" || !r.IsActive("dev-ok") {
		t.Fatalf("expected direct IPv6 hit, got url=%q ok=%v", url1, ok1)
	}
	// Second call hits 60s cache (no extra probe) / 二次查询命中 60 秒缓存
	_, okCached := r.TryDirectURL(context.Background(), "dev-ok")
	if !okCached || probes != 1 {
		t.Fatalf("expected cached hit with probes=1, got ok=%v probes=%d", okCached, probes)
	}

	// Blocked IPv6 returns false cleanly to fall back to XTCP / 探测失败无缝回落 XTCP
	if _, ok2 := r.TryDirectURL(context.Background(), "dev-blocked"); ok2 || r.IsActive("dev-blocked") {
		t.Fatalf("expected unreachable IPv6 to fall back")
	}
}
