package dispatch

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	store "autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/execution"
	perm "autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	flows "autogov1/v2/core/workflow/engine"
)

func TestDurablePendingCancelKeepsFollowingTaskRunnable(t *testing.T) {
	testDurablePendingCancel(t, false)
}

func TestDurableSingleRunCancelKeepsFollowingTaskRunnable(t *testing.T) {
	testDurablePendingCancel(t, true)
}

func testDurablePendingCancel(t *testing.T, byRun bool) {
	t.Setenv("AUTOGO_V2_TOKEN_KEY", strings.Repeat("12", 32))
	if err := store.InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(t.TempDir(), "cancel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	q := NewQueue(nil)
	q.Journal = db
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	if err := q.RegisterWork("cancel-check", "1", func(ctx context.Context, _ operation.Principal, _ json.RawMessage, _ flows.Gate) (execution.Outcome, error) {
		if calls.Add(1) == 1 {
			close(started)
			select {
			case <-release:
			case <-ctx.Done():
				return execution.Outcome{}, ctx.Err()
			}
		}
		return execution.Outcome{StopReason: "finished", SuccessBy: "none"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	actor := perm.Identity{TenantID: "tenant", Role: perm.RoleOwner, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "tenant", "" }
	submit := func(key string) *Batch {
		t.Helper()
		b, err := q.SubmitWorkForKey(actor, resolve, key, []WorkJob{{DeviceID: "phone", Title: key, Steps: 1, Recovery: &RecoverableWork{Type: "cancel-check", Version: "1", Input: []byte(`{}`)}}}, key, strings.Repeat("a", 64))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	submit("A")
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("首任务未执行")
	}
	b := submit("B")
	c := submit("C")
	var cancelErr error
	if byRun {
		cancelErr = q.CancelRunFor(context.Background(), actor, resolve, b.ID+"-1")
	} else {
		cancelErr = q.CancelFor(actor, resolve, b.ID)
	}
	if err := cancelErr; err != nil {
		t.Fatal(err)
	}
	for _, snapshot := range q.Batches() {
		if snapshot.ID == b.ID && snapshot.Items[0].State != Canceled {
			t.Fatal("等待项没有立即取消")
		}
	}
	close(release)
	waitIdle(t, q, "phone")
	if calls.Load() != 2 {
		t.Fatal("已取消项被执行", calls.Load())
	}
	for _, entry := range []struct {
		id   string
		want execution.State
	}{{b.ID + "-1", execution.Canceled}, {c.ID + "-1", execution.Completed}} {
		run, err := db.GetRun(context.Background(), "tenant", entry.id)
		if err != nil || run.State != entry.want {
			t.Fatal("持久状态不一致", run.State, err)
		}
	}
}
