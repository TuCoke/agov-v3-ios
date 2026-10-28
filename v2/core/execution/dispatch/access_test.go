package dispatch

import (
	"autogov1/v2/core/identity/access"
	"sync/atomic"
	"testing"
)

func TestCancelForStopsPendingItemsWithoutPublishingSuccess(t *testing.T) {
	q := NewQueue(nil)
	started, release := make(chan struct{}), make(chan struct{})
	var executed, completed atomic.Int32
	q.exec = func(*Item) error { executed.Add(1); close(started); <-release; return nil }
	q.OnDone = func(*Item) { completed.Add(1) }
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "a", "sales" }
	batch, err := q.SubmitFor(actor, resolve, "f", []Job{{DeviceID: "phone"}, {DeviceID: "phone"}})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	other := actor
	other.TenantID = "b"
	if q.CancelFor(other, resolve, batch.ID) == nil {
		close(release)
		t.Fatal("其他租户取消了批次")
	}
	if err := q.CancelFor(actor, resolve, batch.ID); err != nil {
		close(release)
		t.Fatal(err)
	}
	close(release)
	waitIdle(t, q, "phone")
	if executed.Load() != 1 || completed.Load() != 0 {
		t.Fatal("取消后仍执行排队任务或登记成功")
	}
	for _, item := range q.Batches()[0].Items {
		if item.State != Canceled {
			t.Fatalf("状态=%s", item.State)
		}
	}
}

func TestPanicDoesNotStrandDeviceQueue(t *testing.T) {
	q := NewQueue(nil)
	q.exec = func(item *Item) error {
		if item.Title == "panic" {
			panic("测试异常")
		}
		return nil
	}
	q.Submit("f", []Job{{DeviceID: "phone", Title: "panic"}, {DeviceID: "phone", Title: "next"}})
	waitIdle(t, q, "phone")
	items := q.Batches()[0].Items
	if items[0].State != Failed || items[1].State != Done {
		t.Fatal("异常导致设备队列无法继续")
	}
}

func TestBatchSnapshotsAreTenantScopedAndDetached(t *testing.T) {
	q := NewQueue(nil)
	q.batches = []*Batch{{ID: "batch", TenantID: "a", Items: []*Item{{ID: "item", DeviceID: "phone", State: Waiting}}}}
	actor := perm.Identity{TenantID: "a", Role: perm.RoleViewer, Scope: perm.ScopeAll}
	owner := "a"
	resolve := func(string) (string, string) { return owner, "sales" }
	visible := q.BatchesFor(actor, resolve)
	if len(visible) != 1 {
		t.Fatal("授权批次不可见")
	}
	visible[0].Items[0].State = Done
	if q.batches[0].Items[0].State != Waiting {
		t.Fatal("快照修改污染运行状态")
	}
	actor.TenantID = "b"
	if len(q.BatchesFor(actor, resolve)) != 0 {
		t.Fatal("跨租户批次泄露")
	}
	owner = "b"
	if len(q.BatchesFor(actor, resolve)) != 0 {
		t.Fatal("转租泄露历史批次")
	}
}

func TestSubmitForRejectsWholeBatchWithoutSideEffects(t *testing.T) {
	q := NewQueue(nil)
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
	resolve := func(id string) (string, string) {
		if id == "own" {
			return "a", "sales"
		}
		return "b", "sales"
	}
	if _, err := q.SubmitFor(actor, resolve, "f", []Job{{DeviceID: "own"}, {DeviceID: "other"}}); err == nil {
		t.Fatal("跨租户批次应整批拒绝")
	}
	if len(q.Batches()) != 0 || q.WaitingCount("own") != 0 {
		t.Fatal("拒绝批次仍产生了队列副作用")
	}
}
