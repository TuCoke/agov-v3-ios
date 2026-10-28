package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
)

type taskFlowStore struct {
	db     *store.DB
	tenant string
}

func (s taskFlowStore) SaveFlow(n, p, i, b, status, source string) error {
	return s.db.SaveFlow(context.Background(), s.tenant, n, p, i, b, status, source, "", "")
}
func (s taskFlowStore) GetFlow(n string) (string, error) {
	b, e := s.db.GetFlow(context.Background(), s.tenant, n)
	if errors.Is(e, store.ErrFlowNotFound) {
		e = flows.ErrFlowNotFound
	}
	return b, e
}
func (s taskFlowStore) ListFlowBodies() ([]string, error) {
	return s.db.ListFlowBodies(context.Background(), s.tenant)
}
func (s taskFlowStore) DeleteFlow(n string) error {
	return s.db.DeleteFlow(context.Background(), s.tenant, n)
}
func (s taskFlowStore) FindFlowByIntent(p, i string) (string, error) {
	b, e := s.db.FindFlowByIntent(context.Background(), s.tenant, p, i)
	if errors.Is(e, store.ErrFlowNotFound) {
		e = flows.ErrFlowNotFound
	}
	return b, e
}

func waitTaskTerminal(t *testing.T, m *Manager) *Task {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		jobs := m.Jobs()
		if len(jobs) > 0 && len(jobs[0].Tasks) > 0 {
			task := jobs[0].Tasks[0]
			if task.State != Pending && task.State != Running {
				return task
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("任务未进入终态")
	return nil
}

func TestTaskAttemptsPersistAndRetryUsesOriginalFlow(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	flows.UseTenantStores(func(tenant string) flows.Store { return taskFlowStore{db, tenant} })
	t.Cleanup(func() { flows.UseTenantStores(nil) })
	previous := flows.InvokeTool
	t.Cleanup(func() { flows.InvokeTool = previous })
	var calls atomic.Int32
	flows.InvokeTool = func(ctx context.Context, req operation.Request) (operation.Result, error) {
		p, ok := operation.PrincipalFromContext(ctx)
		if !ok || p.TenantID != "a" {
			t.Error("执行身份丢失")
		}
		if req.Capability != "original" {
			t.Error("重试读取了后来修改的流程")
		}
		if calls.Add(1) == 1 {
			return operation.Result{}, errors.New("第一次失败")
		}
		return operation.Result{Operation: operation.Record{State: operation.Succeeded}, Output: json.RawMessage(`{}`)}, nil
	}
	lib, _ := flows.ForTenant("a")
	f := &flows.Flow{Name: "f", Steps: []flows.Step{{Do: "调用工具", Tool: &flows.ToolCall{Capability: "original"}}}}
	if err := lib.Save(f); err != nil {
		t.Fatal(err)
	}
	m := New(hub.New())
	m.Journal = db
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
	job, err := m.CreateFor(actor, func(string) (string, string) { return "a", "" }, "f", "", []string{"phone"}, []string{"content"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	first := waitTaskTerminal(t, m)
	if first.State != Fail || first.RunID == "" || calls.Load() != 1 {
		t.Fatal("初次失败被自动重试或没有运行记录", first, calls.Load())
	}
	f.Steps[0].Tool.Capability = "modified"
	if err := lib.Save(f); err != nil {
		t.Fatal(err)
	}
	m.RetryOne(job.ID, "phone")
	second := waitTaskTerminal(t, m)
	if second.State != OK || second.RunID == first.RunID || calls.Load() != 2 {
		t.Fatal("人工重试覆盖旧运行或未完成", second, calls.Load())
	}
	old, err := db.GetRun(context.Background(), "a", first.RunID)
	if err != nil || old.State != execution.Failed {
		t.Fatal("旧失败历史被覆盖", old, err)
	}
	current, err := db.GetRun(context.Background(), "a", second.RunID)
	if err != nil || current.State != execution.Succeeded {
		t.Fatal("重试结果未持久化", current, err)
	}
}
