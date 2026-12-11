package media

import (
	"testing"
	"time"
)

func TestFrameLRUCacheAndDedup(t *testing.T) {
	c := newFrameLRUCache(2)
	c.Put("d1:0", []byte("f1"))
	c.Put("d2:0", []byte("f2"))
	if got := string(c.Get("d1:0")); got != "f1" {
		t.Fatalf("expected f1, got %q", got)
	}
	// Inserting d3:0 should evict least recently used d2:0 (d1:0 was just touched)
	c.Put("d3:0", []byte("f3"))
	if c.Get("d2:0") != nil {
		t.Fatalf("expected d2:0 to be evicted")
	}
	if string(c.Get("d1:0")) != "f1" || string(c.Get("d3:0")) != "f3" {
		t.Fatalf("unexpected cache entries after eviction")
	}

	hub := NewStreamHub(nil, nil)
	ds := &deviceStream{
		key:       "dev1:0:wall",
		deviceID:  "dev1",
		displayID: 0,
		profile:   "wall",
		subs:      make(map[*videoSub]struct{}),
	}
	sub := &videoSub{ch: make(chan []byte, 4), done: make(chan struct{})}
	ds.subs[sub] = struct{}{}

	jpg := []byte{0xff, 0xd8, 0x01, 0x02, 0xff, 0xd9}
	if !hub.broadcastWallFrame(ds, jpg) {
		t.Fatalf("first frame should broadcast")
	}
	if hub.broadcastWallFrame(ds, jpg) {
		t.Fatalf("identical static frame within 5s should be deduplicated")
	}
	if hub.dedupSkipped.Load() != 1 {
		t.Fatalf("expected dedupSkipped=1, got %d", hub.dedupSkipped.Load())
	}
	if cached := hub.thumbCache.Get("dev1:0"); len(cached) != 12+len(jpg) {
		t.Fatalf("expected cached frame len=%d, got %d", 12+len(jpg), len(cached))
	}

	// Simulate heartbeat expiry (>5s): identical frame should broadcast again
	ds.mu.Lock()
	ds.lastFrameAt = time.Now().Add(-6 * time.Second)
	ds.mu.Unlock()
	if !hub.broadcastWallFrame(ds, jpg) {
		t.Fatalf("frame after 5s heartbeat interval should broadcast")
	}
}
