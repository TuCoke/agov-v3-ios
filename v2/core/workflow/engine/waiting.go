package flows

import (
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow"
	"context"
	"encoding/json"
	"fmt"
)

var Waits *workflow.WaitService

func runWaitingStep(ctx context.Context, s Step, params map[string]string, index int) error {
	principal, ok := operation.PrincipalFromContext(ctx)
	run, hasRun := execution.RunFromContext(ctx)
	if !ok || !hasRun || principal.TenantID != run.TenantID || Waits == nil || s.Await == nil {
		return fmt.Errorf("等待节点缺少持久运行上下文")
	}
	id := params[s.Await.Reference+".id"]
	if s.Do == "创建等待" || s.Do == "人工确认" {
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
	output, err := Waits.Await(ctx, run.TenantID, run.RunID, id)
	if err != nil {
		return err
	}
	if s.Await.SaveAs != "" {
		params[s.Await.SaveAs] = string(output)
		var value any
		if json.Unmarshal(output, &value) == nil {
			flattenOutput(params, s.Await.SaveAs, value)
		}
	}
	return nil
}
