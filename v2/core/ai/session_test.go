package brain

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

type sessionTestBridge struct {
	closed atomic.Bool
	wait   bool
	ready  chan struct{}
}

func (b *sessionTestBridge) Perceive(ctx context.Context, _ string) (Observation, error) {
	if b.ready != nil {
		close(b.ready)
	}
	if b.wait {
		<-ctx.Done()
		return Observation{}, ctx.Err()
	}
	return Observation{}, fmt.Errorf("模拟感知明确失败")
}

func (*sessionTestBridge) CallAction(context.Context, string, string, map[string]any) (string, error) {
	return "已返回", nil
}

func (b *sessionTestBridge) Close() error { b.closed.Store(true); return nil }

// 同一根任务连续启动 AI，必须保留租约与会话；回调发生时内部资源已清理。
func TestManagedAIInheritsRootSessionAndCleansBeforeCallback(t *testing.T) {
	previous := LocalBridgeFactory
	t.Cleanup(func() { LocalBridgeFactory = previous })
	controller := devices.NewController()
	defer controller.Close()
	parent := execution.WithRun(context.Background(), "tenant", "root-run")
	lease := execution.DispatchLease{TenantID: "tenant", DeviceID: "phone", RunID: "root-run", Token: "private"}
	parent = execution.WithDispatchLease(parent, lease)
	parent = devices.WithSessionRun(parent, "tenant", "root-run")
	root, releaseRoot, err := controller.Acquire(parent, "phone", "tenant", "dispatch:root-run", "task")
	if err != nil {
		t.Fatal(err)
	}
	defer releaseRoot()
	manager := NewManager()
	cfg := Config{APIKey: "test", BaseURL: "http://unused.invalid", Model: "test", MCPURL: "http://unused.invalid/mcp"}
	for i := 0; i < 2; i++ {
		bridge := &sessionTestBridge{}
		LocalBridgeFactory = func(ctx context.Context, device string) (context.Context, ToolBridge, func(), error) {
			inherited, ok := execution.DispatchLeaseFromContext(ctx)
			run, hasRun := execution.RunFromContext(ctx)
			if !ok || inherited != lease || !hasRun || run.RunID != "root-run" || !controller.Owns(ctx, device) {
				return ctx, nil, nil, fmt.Errorf("AI丢失根任务执行身份")
			}
			controlled, borrowedRelease, err := controller.Acquire(ctx, device, "tenant", "ai", "ai")
			return controlled, bridge, borrowedRelease, err
		}
		done := make(chan error, 1)
		err := manager.StartContext(root, "phone", "目标", "", cfg, RunOptions{Principal: operation.Principal{TenantID: "tenant"}}, nil, func(result RunResult) {
			if !bridge.closed.Load() || len(manager.Running()) != 0 || !controller.Owns(root, "phone") {
				done <- fmt.Errorf("回调提前或借用者释放了根会话")
				return
			}
			done <- nil
		})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("连续任务未完成")
		}
	}
}

// 根任务取消必须传到 AI，不能留下独立 Background 执行器。
func TestManagedAICancellationReachesBridge(t *testing.T) {
	previous := LocalBridgeFactory
	t.Cleanup(func() { LocalBridgeFactory = previous })
	bridge := &sessionTestBridge{wait: true, ready: make(chan struct{})}
	LocalBridgeFactory = func(ctx context.Context, _ string) (context.Context, ToolBridge, func(), error) {
		return ctx, bridge, func() {}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := NewManager()
	done := make(chan RunResult, 1)
	err := manager.StartContext(ctx, "phone", "目标", "", Config{APIKey: "test", BaseURL: "http://unused.invalid", Model: "test", MCPURL: "http://unused.invalid/mcp"}, RunOptions{}, nil, func(result RunResult) { done <- result })
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-bridge.ready:
	case <-time.After(3 * time.Second):
		t.Fatal("AI未启动")
	}
	cancel()
	select {
	case result := <-done:
		if !errors.Is(result.Err, context.Canceled) || !bridge.closed.Load() {
			t.Fatal("取消未传递或收尾未完成", result)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("AI未响应根任务取消")
	}
}

func TestManagedAIRejectsForeignLease(t *testing.T) {
	ctx := execution.WithDispatchLease(context.Background(), execution.DispatchLease{TenantID: "other", DeviceID: "phone"})
	err := NewManager().StartContext(ctx, "phone", "目标", "", Config{}, RunOptions{Principal: operation.Principal{TenantID: "tenant"}}, nil, nil)
	if err == nil {
		t.Fatal("允许借用其他租户执行权")
	}
}
