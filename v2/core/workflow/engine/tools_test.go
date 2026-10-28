package flows

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/operation"
)

func TestConditionalToolFlowAndOutputBinding(t *testing.T) {
	previous := InvokeTool
	t.Cleanup(func() { InvokeTool = previous })
	calls := 0
	InvokeTool = func(ctx context.Context, req operation.Request) (operation.Result, error) {
		p, ok := operation.PrincipalFromContext(ctx)
		if !ok || p.TenantID != "a" {
			t.Fatal("流程未传递可信身份")
		}
		calls++
		if calls == 2 {
			var input map[string]string
			if err := json.Unmarshal(req.Input, &input); err != nil || input["text"] != "带\"引号\\的文本" {
				t.Fatal("参数替换破坏JSON", input, err)
			}
		}
		return operation.Result{Operation: operation.Record{ID: "o", State: operation.Succeeded}, Output: json.RawMessage(`{"accepted":true}`)}, nil
	}
	f := &Flow{Name: "条件调用", Steps: []Step{
		{Do: "调用工具", Tool: &ToolCall{Capability: "first", Input: json.RawMessage(`{}`), SaveAs: "result"}},
		{Do: "调用工具", When: &Condition{Variable: "result.accepted", Operator: "eq", Value: "true"}, Tool: &ToolCall{Capability: "next", Input: json.RawMessage(`{"text":"{{text}}"}`)}},
		{Do: "调用工具", When: &Condition{Variable: "result.accepted", Operator: "eq", Value: "false"}, Tool: &ToolCall{Capability: "skip"}},
	}}
	params := map[string]string{"text": "带\"引号\\的文本"}
	ctx := operation.WithPrincipal(context.Background(), operation.Principal{TenantID: "a"})
	if err := RunContext(ctx, hub.New(), f, "phone", params, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("条件分支未生效", calls)
	}
	if _, ok := params["result"]; ok {
		t.Fatal("运行结果污染调用方变量")
	}
}

func TestToolFailureNeverAutomaticallyRetries(t *testing.T) {
	previous := InvokeTool
	t.Cleanup(func() { InvokeTool = previous })
	calls := 0
	InvokeTool = func(context.Context, operation.Request) (operation.Result, error) {
		calls++
		return operation.Result{}, errors.New("模拟外部结果未知")
	}
	ctx := operation.WithPrincipal(context.Background(), operation.Principal{TenantID: "a"})
	f := &Flow{Name: "重试限制", Steps: []Step{{Do: "调用工具", Tries: 10, Tool: &ToolCall{Capability: "external"}}}}
	if err := RunContext(ctx, hub.New(), f, "phone", nil, nil); err == nil || calls != 1 {
		t.Fatal("工具调用被自动重复", calls, err)
	}
	if err := Run(hub.New(), f, "phone", nil, nil); err == nil || calls != 1 {
		t.Fatal("无身份流程调用了工具", err)
	}
}

func TestWaitRespectsCancellationAndConditionValidation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := RunContext(ctx, hub.New(), &Flow{Name: "取消", Steps: []Step{{Do: "等", Sec: 600}}}, "phone", nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatal("取消等待无效", err)
	}
	for _, c := range []*Condition{{Variable: "missing", Operator: "eq"}, {Variable: "x", Operator: "eval"}, {Variable: "x", Operator: "gt", Value: "NaN"}} {
		if _, err := Evaluate(c, map[string]string{"x": "2"}); err == nil {
			t.Fatal("非法条件未拒绝", c)
		}
	}
	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := RunContext(ctx, hub.New(), &Flow{Name: "等待", Steps: []Step{{Do: "等", Sec: 600}}}, "phone", nil, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("等待不响应超时", err)
	}
}
