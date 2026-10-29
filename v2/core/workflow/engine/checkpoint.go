package flows

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"autogov1/v2/core/execution"
)

type checkpointKey struct{}
type checkpointRuntime struct {
	store  execution.WorkflowCheckpointStore
	lease  execution.DispatchLease
	digest string
	resume *execution.WorkflowCheckpoint
}

// WithCheckpoints 只由持久派发器装配，普通单机回放保持原同步等待契约。
func WithCheckpoints(ctx context.Context, store execution.WorkflowCheckpointStore) context.Context {
	return context.WithValue(ctx, checkpointKey{}, &checkpointRuntime{store: store})
}

func restoreCheckpoint(ctx context.Context, f *Flow, device string, params map[string]string) (context.Context, int, map[string]string, error) {
	configured, ok := ctx.Value(checkpointKey{}).(*checkpointRuntime)
	if !ok {
		return ctx, 0, params, nil
	}
	lease, owns := execution.DispatchLeaseFromContext(ctx)
	if !owns || lease.DeviceID != device {
		return ctx, 0, nil, execution.ErrDispatchLeaseLost
	}
	body, err := json.Marshal(f)
	if err != nil {
		return ctx, 0, nil, err
	}
	sum := sha256.Sum256(body)
	runtime := &checkpointRuntime{store: configured.store, lease: lease, digest: hex.EncodeToString(sum[:])}
	saved, err := configured.store.LoadWorkflowCheckpoint(ctx, lease)
	if err != nil && !errors.Is(err, execution.ErrCheckpointMissing) {
		return ctx, 0, nil, err
	}
	start := 0
	if err == nil {
		if saved.TenantID != lease.TenantID || saved.RunID != lease.RunID || saved.Phase != "waiting" || saved.DefinitionDigest != runtime.digest || saved.Step < 0 || saved.Step >= len(f.Steps) || saved.DeviceID != device {
			return ctx, 0, nil, fmt.Errorf("等待检查点与固定流程不一致，禁止回放")
		}
		action := f.Steps[saved.Step].Do
		if action != "人工确认" && action != "等待事件" {
			return ctx, 0, nil, fmt.Errorf("检查点不是可恢复等待步骤")
		}
		runtime.resume = &saved
		start = saved.Step
		params = map[string]string{}
		for key, value := range saved.Values {
			params[key] = value
		}
	}
	return context.WithValue(ctx, checkpointKey{}, runtime), start, params, nil
}

func parkWaiting(ctx context.Context, device string, step int, id string, params map[string]string) error {
	runtime, ok := ctx.Value(checkpointKey{}).(*checkpointRuntime)
	if !ok {
		return nil
	}
	saved := execution.WorkflowCheckpoint{TenantID: runtime.lease.TenantID, RunID: runtime.lease.RunID, DeviceID: device, DefinitionDigest: runtime.digest, Step: step, WaitID: id, Phase: "waiting", Values: params}
	if err := runtime.store.ParkWorkflow(ctx, runtime.lease, saved); err != nil {
		return err
	}
	return execution.ErrWorkflowWaiting
}

func consumeWaiting(ctx context.Context) error {
	runtime, ok := ctx.Value(checkpointKey{}).(*checkpointRuntime)
	if !ok {
		return nil
	}
	return runtime.store.ConsumeWorkflowCheckpoint(ctx, runtime.lease)
}
