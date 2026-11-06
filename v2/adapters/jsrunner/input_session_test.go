package jsrunner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// 使用真实Node进程验证正常、异常、取消及未知结果的输入法收尾边界。
func TestInputMethodSessionLifecycle(t *testing.T) {
	for _, test := range []struct {
		name, code             string
		cancel, cleanupFails   bool
		toolErr                error
		wantOff                int
		wantError, wantUnknown bool
	}{
		{name: "正常遗漏关闭由宿主收尾", code: `return {done:true}`, wantOff: 1},
		{name: "主动关闭不重复", code: `await tools.call('device.ime_off',{}); return {done:true}`, wantOff: 1},
		{name: "脚本异常仍收尾", code: `throw new Error('业务异常')`, wantOff: 1, wantError: true},
		{name: "取消后使用独立收尾上下文", code: `await new Promise(()=>{})`, cancel: true, wantOff: 1, wantError: true},
		{name: "在途未知不追加写入", code: `await tools.call('device.text',{})`, toolErr: operation.ErrUncertain, wantError: true, wantUnknown: true},
		{name: "租约丢失不追加写入", code: `await tools.call('device.text',{})`, toolErr: execution.ErrDispatchLeaseLost, wantError: true, wantUnknown: true},
		{name: "明确输入失败仍收尾", code: `await tools.call('device.text',{})`, toolErr: operation.ErrExecutionFailed, wantOff: 1, wantError: true},
		{name: "收尾失败不能报成功", code: `return {done:true}`, cleanupFails: true, wantOff: 1, wantError: true, wantUnknown: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := testRunner(t)
			template := testTemplate(t, `export default async ({tools})=>{await tools.call('device.ime_on',{});`+test.code+`}`)
			template.manifest.Tools = []Tool{{"device.ime_on", "1"}, {"device.ime_off", "1"}, {"device.text", "1"}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			// 独立收尾必须保留原任务的租户、Run、租约等上下文值。
			ctx = execution.WithDispatchLease(ctx, execution.DispatchLease{TenantID: "tenant-a", RunID: "run-a"})
			off, lastSequence := 0, 0
			invoke := func(callCtx context.Context, call Call) (json.RawMessage, error) {
				if call.Sequence <= lastSequence {
					t.Error("输入法收尾复用了业务调用幂等序号")
				}
				lastSequence = call.Sequence
				switch call.Capability {
				case "device.ime_on":
					if test.cancel {
						cancel()
					}
				case "device.text":
					return nil, test.toolErr
				case "device.ime_off":
					off++
					lease, ok := execution.DispatchLeaseFromContext(callCtx)
					if callCtx.Err() != nil || !ok || lease.TenantID != "tenant-a" {
						t.Error("丢失独立收尾上下文或租户身份")
					}
					if test.cleanupFails {
						return nil, operation.ErrExecutionFailed
					}
				}
				return json.RawMessage(`{"OK":true}`), nil
			}
			out, err := withInputMethodCleanup(ctx, template, invoke, func(managed Invoke) (json.RawMessage, error) {
				return r.Run(ctx, template, runInput(), managed)
			})
			if off != test.wantOff || (err != nil) != test.wantError {
				t.Fatalf("收尾次数=%d，错误=%v", off, err)
			}
			if test.wantUnknown && !inputSessionUncertain(err) {
				t.Fatalf("未知结果保护丢失: %v", err)
			}
			if test.cleanupFails && len(out) != 0 {
				t.Fatal("收尾未确认仍返回成功成果")
			}
		})
	}
}

func TestInputMethodRequiresDeclaredCleanupTool(t *testing.T) {
	template := testTemplate(t, `export default async()=>null`)
	calls := 0
	_, err := withInputMethodCleanup(context.Background(), template, func(context.Context, Call) (json.RawMessage, error) {
		calls++
		return nil, nil
	}, func(invoke Invoke) (json.RawMessage, error) {
		return invoke(context.Background(), Call{Capability: "device.ime_on", Sequence: 1})
	})
	if !errors.Is(err, operation.ErrDenied) || calls != 0 || !strings.Contains(err.Error(), "关闭工具") {
		t.Fatal("允许开启无法受控收尾的输入法会话", err, calls)
	}
}
