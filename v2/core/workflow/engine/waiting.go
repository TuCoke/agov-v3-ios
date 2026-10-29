package flows

import (
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow"
	"context"
	"fmt"
	"time"
)

var Waits *workflow.WaitService

func runWaitingStep(ctx context.Context, s Step, params map[string]string, index int) error {
	principal, ok := operation.PrincipalFromContext(ctx)
	run, hasRun := execution.RunFromContext(ctx)
	if !ok || !hasRun || principal.TenantID != run.TenantID || Waits == nil || s.Await == nil {
		return fmt.Errorf("等待节点缺少持久运行上下文")
	}
	id := params[s.Await.Reference+".id"]
	resuming := false
	if runtime, ok := ctx.Value(checkpointKey{}).(*checkpointRuntime); ok && runtime.resume != nil && runtime.resume.Step == index {
		id = runtime.resume.WaitID
		resuming = true
	}
	if !resuming && (s.Do == "创建等待" || s.Do == "人工确认") {
		spec := *s.Await
		if s.Do == "人工确认" {
			spec.Kind = "human"
		}
		w, token, err := Waits.Open(ctx, run.TenantID, run.RunID, index, spec)
		if err != nil {
			return err
		}
		id = w.ID
		if spec.SaveAs != "" {
			params[spec.SaveAs+".id"] = w.ID
			if spec.Kind == "callback" {
				params[spec.SaveAs+".token"] = token
			}
		}
		if s.Do == "创建等待" {
			return nil
		}
	}
	if id == "" {
		return fmt.Errorf("等待引用不存在")
	}
	if runtime, ok := ctx.Value(checkpointKey{}).(*checkpointRuntime); ok {
		node, err := Waits.Repository.GetWait(ctx, run.TenantID, id)
		if err != nil || node.RunID != run.RunID {
			return workflow.ErrWait
		}
		if node.State == "pending" && time.Now().UnixMilli() < node.ExpiresAt {
			return parkWaiting(ctx, runtime.lease.DeviceID, index, id, params)
		}
		// 返回或超时后的等待结果先标记已消费，后续副作用不能从旧等待边界重放。
		if err := consumeWaiting(ctx); err != nil {
			return err
		}
	}
	output, err := Waits.Await(ctx, run.TenantID, run.RunID, id)
	if err != nil {
		return err
	}
	if s.Await.SaveAs != "" {
		params[s.Await.SaveAs] = string(output)
		if err := bindOutput(params, s.Await.SaveAs, output); err != nil {
			return err
		}
	}
	return nil
}
