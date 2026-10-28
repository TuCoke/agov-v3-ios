package dispatch

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/identity/access"
)

func TestExecutionPoolLimitsTenantAndLetsOtherTenantRun(t *testing.T) {
	q := NewQueue(nil, Limits{MaxActive: 2, MaxTenantActive: 1})
	var mu sync.Mutex
	active := map[string]int{}
	total := 0
	started := make(chan string, 8)
	releases := map[string]chan struct{}{"a1": make(chan struct{}), "a2": make(chan struct{}), "b1": make(chan struct{})}
	t.Cleanup(func() {
		for _, release := range releases {
			select {
			case <-release:
			default:
				close(release)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		q.Shutdown(ctx)
	})
	q.exec = func(it *Item) error {
		mu.Lock()
		active[it.tenantID]++
		total++
		if active[it.tenantID] > 1 || total > 2 {
			t.Error("超出全局或租户并发预算")
		}
		mu.Unlock()
		started <- it.DeviceID
		<-releases[it.DeviceID]
		mu.Lock()
		active[it.tenantID]--
		total--
		mu.Unlock()
		return nil
	}
	resolve := func(device string) (string, string) { return device[:1], "" }
	owner := func(tenant string) perm.Identity {
		return perm.Identity{TenantID: tenant, Role: perm.RoleOwner, Scope: perm.ScopeAll}
	}
	if _, err := q.SubmitFor(owner("a"), resolve, "f", []Job{{DeviceID: "a1"}, {DeviceID: "a2"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SubmitFor(owner("b"), resolve, "f", []Job{{DeviceID: "b1"}}); err != nil {
		t.Fatal(err)
	}
	first := map[string]bool{}
	for i := 0; i < 2; i++ {
		select {
		case device := <-started:
			first[device] = true
		case <-time.After(5 * time.Second):
			t.Fatal("另一租户被排队租户阻塞")
		}
	}
	if !first["a1"] || !first["b1"] || first["a2"] {
		t.Fatal("租户隔离的执行预算未生效", first)
	}
	close(releases["a1"])
	select {
	case device := <-started:
		if device != "a2" {
			t.Fatal(device)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("释放预算后未继续执行")
	}
	close(releases["a2"])
	close(releases["b1"])
	waitIdle(t, q, "a2")
	waitIdle(t, q, "b1")
}

func TestQueueFullStillReturnsExistingIdempotentBatch(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "full.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	q := NewQueue(nil, Limits{MaxActive: 1, MaxTenantActive: 1, MaxQueued: 1, MaxTenantQueued: 1})
	q.Journal = db
	release := make(chan struct{})
	t.Cleanup(func() {
		close(release)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		q.Shutdown(ctx)
	})
	q.exec = func(*Item) error { <-release; return nil }
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOwner, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "a", "" }
	fingerprint := strings.Repeat("a", 64)
	first, err := q.SubmitForKey(actor, resolve, "f", []Job{{DeviceID: "phone"}}, "first", fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.SubmitForKey(actor, resolve, "f", []Job{{DeviceID: "phone"}}, "second", fingerprint); !errors.Is(err, ErrOverloaded) {
		t.Fatal("队列满仍接受新任务", err)
	}
	duplicate, err := q.SubmitForKey(actor, resolve, "f", []Job{{DeviceID: "phone"}}, "first", fingerprint)
	if err != nil || duplicate.ID != first.ID {
		t.Fatal("已有预约被容量限制遮蔽", err)
	}
}
