package app

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	brain "autogov1/v2/core/ai"
	"autogov1/v2/core/devices"
	"autogov1/v2/core/operation"
)

func TestAITaskDoesNotQuarantineDefiniteSetupFailure(t *testing.T) {
	known := aiTaskResultError(brain.RunResult{Outcome: brain.OutcomeSetupFailed, Err: context.DeadlineExceeded})
	if !errors.Is(known, operation.ErrExecutionFailed) || errors.Is(known, operation.ErrUncertain) {
		t.Fatal("准备失败被误判未知", known)
	}
	unknown := aiTaskResultError(brain.RunResult{Outcome: brain.OutcomeTakeover, Err: fmt.Errorf("回执缺失: %w", devices.ErrExecutionUnknown)})
	if !errors.Is(unknown, operation.ErrUncertain) {
		t.Fatal("在途未知被误判明确失败", unknown)
	}
}

func TestAITaskWaitsForCleanupAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan brain.RunResult, 1)
	returned := make(chan error, 1)
	cancel()
	go func() { _, err := awaitAITaskResult(ctx, done); returned <- err }()
	select {
	case <-returned:
		t.Fatal("取消后未等待执行器收尾")
	case <-time.After(20 * time.Millisecond):
	}
	done <- brain.RunResult{Outcome: brain.OutcomeCanceled}
	select {
	case err := <-returned:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("收尾完成后未返回")
	}
}
