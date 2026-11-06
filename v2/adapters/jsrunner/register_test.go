package jsrunner

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	store "autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/capability"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	perm "autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/results"
	flows "autogov1/v2/core/workflow/engine"
)

// 使用真实 SQLite、队列、操作服务和 Node，验证插件边界而非只验证拼接参数。
func TestPluginUsesExistingQueueIdentityAndPersistedResults(t *testing.T) {
	t.Setenv("AUTOGO_V2_TOKEN_KEY", strings.Repeat("12", 32))
	if err := store.InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(t.TempDir(), "plugin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := db.InitRuns(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.InitOperations(ctx); err != nil {
		t.Fatal(err)
	}
	ops := operation.New(db, 2)
	defer ops.Shutdown(ctx)
	q := dispatch.NewQueue(nil)
	q.Journal = db
	defer q.Shutdown(ctx)
	r := testRunner(t)
	var calls atomic.Int32
	schema := json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`)
	validate, _ := capability.Validator(schema)
	if err := ops.Register(capability.Definition{Name: "test.echo", Version: "1", Description: "测试工具", TargetKind: "function", TargetID: "echo", Permission: string(perm.DeviceControl), TimeoutMS: 1000, InputSchema: schema}, validate, func(ctx context.Context, p operation.Principal, _ json.RawMessage) (json.RawMessage, error) {
		run, ok := execution.RunFromContext(ctx)
		lease, hasLease := execution.DispatchLeaseFromContext(ctx)
		if !ok || !hasLease || run.TenantID != p.TenantID || lease.TenantID != p.TenantID {
			return nil, operation.ErrDenied
		}
		calls.Add(1)
		return json.Marshal(map[string]string{"tenant": p.TenantID, "run": run.RunID})
	}); err != nil {
		t.Fatal(err)
	}
	c, err := Load(fstest.MapFS{
		"templates/test/manifest.json": &fstest.MapFile{Data: []byte(`{"id":"test","version":"1","name":"测试","description":"","timeoutSec":3,"maxCalls":3,"inputSchema":{"type":"object","additionalProperties":false,"properties":{}},"tools":[{"capability":"test.echo","version":"1"}]}`)},
		"templates/test/main.mjs":      &fstest.MapFile{Data: []byte(`export default async ({tools})=>await tools.call('test.echo',{})`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(device string) (string, string) {
		if device == "a-phone" {
			return "a", ""
		}
		return "b", ""
	}
	identity := func(_ context.Context, p operation.Principal) (perm.Identity, error) {
		return perm.Identity{TenantID: p.TenantID, UserID: p.ActorID, Role: perm.RoleOwner, Scope: perm.ScopeAll}, nil
	}
	category, err := db.SaveResultCategory(ctx, "a", "owner", results.Category{Name: "自动归档"})
	if err != nil {
		t.Fatal(err)
	}
	checkResults := func(ctx context.Context, p operation.Principal, dest *results.Destination) error {
		return db.CheckResultCategory(ctx, p.TenantID, results.Owner(p), dest.CategoryID)
	}
	if _, err := Register(Host{Operations: ops, Queue: q, Identity: identity, ResolveDevice: resolve, ValidateResults: checkResults, Admission: func(context.Context, string) error { return nil }}, r, c); err != nil {
		t.Fatal(err)
	}
	template, _ := c.Lookup("test", "1")
	inputFor := func(device string) json.RawMessage {
		body, _ := json.Marshal(SubmitInput{TemplateID: "test", Version: "1", Digest: template.Digest(), DeviceIDs: []string{device}, Params: json.RawMessage(`{}`), Results: &results.Destination{Enabled: true, CategoryID: category.ID}})
		return body
	}
	p := (perm.Identity{TenantID: "a", UserID: "owner", Role: perm.RoleOwner, Scope: perm.ScopeAll}).OperationPrincipal()
	request := operation.Request{Capability: "script.dispatch", Target: operation.Target{Kind: "function", ID: "script.dispatch"}, IdempotencyKey: "submit", Input: inputFor("a-phone")}
	result, err := ops.Execute(ctx, p, request)
	if err != nil || result.ExecutionError() != nil {
		t.Fatal("提交失败", result, err)
	}
	var batch struct {
		BatchID string `json:"batchId"`
	}
	if err := json.Unmarshal(result.Output, &batch); err != nil || batch.BatchID == "" {
		t.Fatal("没有批次", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		run, err := db.GetRun(ctx, "a", batch.BatchID+"-1")
		if err != nil {
			t.Fatal(err)
		}
		if execution.Terminal(run.State) {
			if run.State != execution.Completed || run.Outcome == nil || !strings.Contains(string(run.Outcome.Output), `"tenant":"a"`) {
				t.Fatal("工具身份或结果没有沿原队列保存", run)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("模板未结束")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := db.ProjectResultReports(ctx); err != nil {
		t.Fatal(err)
	}
	archived, err := db.GetResultReport(ctx, "a", "owner", results.RunReportID("a", batch.BatchID+"-1"))
	if err != nil || archived.State != "ready" || !strings.Contains(string(archived.Data), `"tenant":"a"`) {
		t.Fatal("真实 Node 返回未归档到数据库", archived, err)
	}
	replayed, err := ops.Execute(ctx, p, request)
	if err != nil || !replayed.Replayed || calls.Load() != 1 || string(replayed.Output) != string(result.Output) {
		t.Fatal("重复提交重跑脚本", err)
	}
	request.IdempotencyKey = "cross-tenant"
	request.Input = inputFor("b-phone")
	rejected, err := ops.Execute(ctx, p, request)
	if err != nil || rejected.Operation.State != operation.Failed || calls.Load() != 1 {
		t.Fatal("允许越租户使用设备", err)
	}
	if err := ops.ValidateInput(p, "script.dispatch", json.RawMessage(`{"templateId":"missing","version":"1","deviceIds":["a-phone"],"params":{}}`)); err == nil {
		t.Fatal("允许保存不存在模板")
	}
	if _, err := db.GetRun(ctx, "b", batch.BatchID+"-1"); err == nil {
		t.Fatal("其他租户读到了结果")
	}
	var changed SubmitInput
	_ = json.Unmarshal(inputFor("a-phone"), &changed)
	changed.Digest = strings.Repeat("0", 64)
	body, _ := json.Marshal(changed)
	if err := ops.ValidateInput(p, "script.dispatch", body); err == nil {
		t.Fatal("同版本换代码后旧摘要仍可执行")
	}
}

func TestUnavailablePluginDoesNotBlockFollowingTask(t *testing.T) {
	q := dispatch.NewQueue(nil)
	if err := RegisterUnavailable(q); err != nil {
		t.Fatal(err)
	}
	if err := q.RegisterWork("next", "1", func(context.Context, operation.Principal, json.RawMessage, flows.Gate) (execution.Outcome, error) {
		return execution.Outcome{StopReason: "finished", SuccessBy: "none"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOwner, Scope: perm.ScopeAll}
	_, err := q.SubmitWorkForKey(actor, func(string) (string, string) { return "a", "" }, "fallback", []dispatch.WorkJob{
		{DeviceID: "phone", Steps: 1, Recovery: &dispatch.RecoverableWork{Type: "script.device", Version: "1", Input: []byte(`{}`)}},
		{DeviceID: "phone", Steps: 1, Recovery: &dispatch.RecoverableWork{Type: "next", Version: "1", Input: []byte(`{}`)}},
	}, "fallback", strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		items := q.Batches()[0].Items
		if items[0].State == dispatch.Failed && items[1].State == dispatch.Completed {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("停用插件阻断了后续任务")
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	if err := q.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}
