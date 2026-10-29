package flows

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow"
)

type memoryCheckpoint struct {
	saved            execution.WorkflowCheckpoint
	exists, consumed bool
}

func (m *memoryCheckpoint) LoadWorkflowCheckpoint(context.Context, execution.DispatchLease) (execution.WorkflowCheckpoint, error) {
	if !m.exists {
		return execution.WorkflowCheckpoint{}, execution.ErrCheckpointMissing
	}
	return m.saved, nil
}
func (m *memoryCheckpoint) ParkWorkflow(_ context.Context, _ execution.DispatchLease, saved execution.WorkflowCheckpoint) error {
	m.saved = saved
	m.exists = true
	return nil
}
func (m *memoryCheckpoint) ConsumeWorkflowCheckpoint(context.Context, execution.DispatchLease) error {
	m.consumed = true
	return nil
}

type fixedWait struct{ node workflow.Wait }

func (m *fixedWait) CreateWait(_ context.Context, node workflow.Wait, _ string) error {
	m.node = node
	return nil
}
func (m *fixedWait) GetWait(context.Context, string, string) (workflow.Wait, error) {
	return m.node, nil
}
func (m *fixedWait) RunWaits(context.Context, string, string) ([]workflow.Wait, error) {
	return []workflow.Wait{m.node}, nil
}
func (*fixedWait) ResolveWait(context.Context, string, string, int64, json.RawMessage, string) (workflow.Wait, error) {
	return workflow.Wait{}, workflow.ErrWait
}
func (*fixedWait) CallbackWait(context.Context, string, json.RawMessage) (workflow.Wait, error) {
	return workflow.Wait{}, workflow.ErrWait
}

func checkpointContext(store *memoryCheckpoint) context.Context {
	ctx := operation.WithPrincipal(context.Background(), operation.Principal{TenantID: "tenant", ActorID: "actor"})
	ctx = execution.WithRun(ctx, "tenant", "run")
	ctx = execution.WithDispatchLease(ctx, execution.DispatchLease{TenantID: "tenant", RunID: "run", DeviceID: "phone", Token: "lease"})
	return WithCheckpoints(ctx, store)
}

func isolateCheckpointHooks(t *testing.T) {
	t.Helper()
	oldWaits, oldInvoke, oldAuth, oldRecord := Waits, InvokeTool, AuthorizeRun, RecordStep
	t.Cleanup(func() { Waits, InvokeTool, AuthorizeRun, RecordStep = oldWaits, oldInvoke, oldAuth, oldRecord })
	AuthorizeRun = nil
	RecordStep = nil
}

// 检查恢复不会重做等待前动作，也不会重新掷概率或丢失工具结果变量；本轮不执行。
func TestRestoreWaitingDoesNotReplayPrefix(t *testing.T) {
	isolateCheckpointHooks(t)
	f := &Flow{Name: "固定流程", Steps: []Step{
		{Do: "调用工具", Tool: &ToolCall{Capability: "before"}},
		{Do: "人工确认", Await: &workflow.WaitSpec{Kind: "human", SaveAs: "approval", TimeoutSeconds: 60}, Prob: 0.000001, When: &Condition{Variable: "never-present", Operator: "eq", Value: "never"}},
		{Do: "调用工具", Tool: &ToolCall{Capability: "after", Input: json.RawMessage(`{"value":"{{saved}}"}`)}},
	}}
	body, _ := json.Marshal(f)
	digest := sha256.Sum256(body)
	store := &memoryCheckpoint{exists: true, saved: execution.WorkflowCheckpoint{TenantID: "tenant", RunID: "run", DeviceID: "phone", DefinitionDigest: hex.EncodeToString(digest[:]), Step: 1, WaitID: "wait-id", Phase: "waiting", Values: map[string]string{"saved": "保留的工具结果"}}}
	Waits = &workflow.WaitService{Repository: &fixedWait{node: workflow.Wait{TenantID: "tenant", ID: "wait-id", RunID: "run", State: "returned", Output: json.RawMessage(`{"approved":true}`)}}}
	calls := 0
	InvokeTool = func(_ context.Context, request operation.Request) (operation.Result, error) {
		calls++
		if request.Capability != "after" || string(request.Input) != `{"value":"保留的工具结果"}` {
			t.Fatalf("重放了前置动作或变量丢失: %+v", request)
		}
		return operation.Result{Operation: operation.Record{State: operation.Succeeded}}, nil
	}
	h := hub.New()
	defer h.Close()
	if err := RunContext(checkpointContext(store), h, f, "phone", nil, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !store.consumed {
		t.Fatalf("恢复未按单次等待消费执行: calls=%d consumed=%v", calls, store.consumed)
	}
}

func TestPendingHumanNodeParksBeforeFollowingAction(t *testing.T) {
	isolateCheckpointHooks(t)
	store := &memoryCheckpoint{}
	Waits = &workflow.WaitService{Repository: &fixedWait{}}
	InvokeTool = func(context.Context, operation.Request) (operation.Result, error) {
		t.Fatal("挂起后执行了下一步")
		return operation.Result{}, nil
	}
	f := &Flow{Name: "固定流程", Steps: []Step{{Do: "人工确认", Await: &workflow.WaitSpec{Kind: "human", SaveAs: "approval", TimeoutSeconds: 60}}, {Do: "调用工具", Tool: &ToolCall{Capability: "after"}}}}
	h := hub.New()
	defer h.Close()
	err := RunContext(checkpointContext(store), h, f, "phone", map[string]string{"saved": "结果"}, nil)
	if !errors.Is(err, execution.ErrWorkflowWaiting) || !store.exists || store.saved.Values["saved"] != "结果" || store.saved.WaitID == "" || store.consumed {
		t.Fatalf("等待未完整保存或被提前消费: %v %+v", err, store)
	}
	if store.saved.Step != 0 || store.saved.Phase != "waiting" {
		t.Fatal("等待边界错误")
	}
}

func TestChangedDefinitionCannotResumeWaiting(t *testing.T) {
	store := &memoryCheckpoint{exists: true, saved: execution.WorkflowCheckpoint{TenantID: "tenant", RunID: "run", DeviceID: "phone", DefinitionDigest: "错误版本", Step: 0, Phase: "waiting", WaitID: "wait-id"}}
	f := &Flow{Name: "修改后的流程", Steps: []Step{{Do: "人工确认"}}}
	if _, _, _, err := restoreCheckpoint(checkpointContext(store), f, "phone", nil); err == nil {
		t.Fatal("修改后的流程不能消费旧检查点")
	}
}

func TestCheckpointOutputPreservesBusinessInteger(t *testing.T) {
	values := map[string]string{}
	if err := bindOutput(values, "result", json.RawMessage(`{"businessId":9007199254740993}`)); err != nil {
		t.Fatal(err)
	}
	if values["result.businessId"] != "9007199254740993" {
		t.Fatalf("业务编号精度丢失: %s", values["result.businessId"])
	}
}
