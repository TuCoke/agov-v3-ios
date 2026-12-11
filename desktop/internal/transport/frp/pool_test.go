package frp

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeHandle struct {
	addr   string
	closed atomic.Bool
}

func (f *fakeHandle) LocalAddr() string { return f.addr }
func (f *fakeHandle) Mode() string      { return "xtcp+stcp" }
func (f *fakeHandle) Close()            { f.closed.Store(true) }

type fakeOpener struct {
	opens atomic.Int32
	mu    sync.Mutex
	made  map[string]*fakeHandle
}

func (o *fakeOpener) OpenTunnel(_ context.Context, _ Options, dev RemoteDevice, _ TunnelPolicy) (TunnelHandle, error) {
	n := o.opens.Add(1)
	h := &fakeHandle{addr: fmt.Sprintf("127.0.0.1:%d", 30000+n)}
	o.mu.Lock()
	if o.made == nil {
		o.made = make(map[string]*fakeHandle)
	}
	o.made[dev.DeviceID] = h
	o.mu.Unlock()
	return h, nil
}

func TestVisitorPoolLazyAndLRU(t *testing.T) {
	opener := &fakeOpener{}
	pool := NewVisitorPool(2, 50*time.Millisecond, opener)
	defer pool.Close()

	// Register 1000 standby devices -> 0 tunnels should be opened.
	remotes := make([]RemoteDevice, 1000)
	for i := 0; i < 1000; i++ {
		remotes[i] = RemoteDevice{DeviceID: fmt.Sprintf("dev-%04d", i), Platform: "android"}
	}
	pool.Configure(Options{FRPSAddr: "127.0.0.1:7000", UserID: "u1"}, false, remotes)
	if st := pool.Stats(); st.Registered != 1000 || st.Active != 0 || opener.opens.Load() != 0 {
		t.Fatalf("expected 1000 standby / 0 active tunnels, got %+v opens=%d", st, opener.opens.Load())
	}

	// Acquire dev-0001 and dev-0002 -> 2 active tunnels.
	a1, err := pool.Acquire(context.Background(), "dev-0001")
	if err != nil || a1 == "" {
		t.Fatalf("Acquire dev-0001: %v", err)
	}
	a2, err := pool.Acquire(context.Background(), "dev-0002")
	if err != nil || a2 == "" {
		t.Fatalf("Acquire dev-0002: %v", err)
	}
	// Repeat Acquire dev-0001 should reuse cached tunnel & refresh LRU.
	a1Again, err := pool.Acquire(context.Background(), "dev-0001")
	if err != nil || a1Again != a1 || opener.opens.Load() != 2 {
		t.Fatalf("expected cached addr %q, got %q opens=%d", a1, a1Again, opener.opens.Load())
	}

	// Acquire dev-0003 exceeds cap=2 -> should evict LRU (dev-0002) and close it.
	if _, err := pool.Acquire(context.Background(), "dev-0003"); err != nil {
		t.Fatalf("Acquire dev-0003: %v", err)
	}
	if !opener.made["dev-0002"].closed.Load() {
		t.Fatalf("expected dev-0002 handle to be closed on LRU eviction")
	}
	if st := pool.Stats(); st.Active != 2 {
		t.Fatalf("expected Active=2 after eviction, got %d", st.Active)
	}

	// Idle reaper should evict tunnels older than idleTTL.
	time.Sleep(70 * time.Millisecond)
	reaped := pool.ReapIdle()
	if reaped != 2 || pool.Stats().Active != 0 {
		t.Fatalf("expected ReapIdle=2 and Active=0, got reaped=%d active=%d", reaped, pool.Stats().Active)
	}
}
