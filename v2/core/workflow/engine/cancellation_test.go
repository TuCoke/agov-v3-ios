package flows

import (
	"context"
	"errors"
	"testing"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/operation"
)

type uncertainAssist struct{ calls int }

func (a *uncertainAssist) Recover(string, string) (string, error) {
	a.calls++
	return "", hub.ErrExecutionUnknown
}

func TestFallbackPropagatesUnknownAndNeverRetriesAction(t *testing.T) {
	previousAssist, previousGuard := Assist, AuthorizeRun
	t.Cleanup(func() { Assist, AuthorizeRun = previousAssist, previousGuard })
	AuthorizeRun = nil
	assist := &uncertainAssist{}
	Assist = assist
	h := hub.New()
	defer h.Close()
	actions := 0
	err := withAIFallbackContext(context.Background(), h, "device", Step{Val: "目标"}, func() error {
		actions++
		return errors.New("目标不可见")
	})
	if !errors.Is(err, hub.ErrExecutionUnknown) || actions != 1 || assist.calls != 1 {
		t.Fatalf("未知副作用被掩盖或重试: %v 动作=%d 自愈=%d", err, actions, assist.calls)
	}
}

func TestPollingImmediatelyStopsAfterUnknownOrRevocation(t *testing.T) {
	for _, stopErr := range []error{hub.ErrExecutionUnknown, operation.ErrDenied} {
		calls := 0
		err := waitForContext(context.Background(), time.Second, func() error { calls++; return stopErr })
		if !errors.Is(err, stopErr) || calls != 1 {
			t.Fatalf("应立即退出轮询: %v 次数=%d", err, calls)
		}
	}
}

func TestCanceledFallbackDoesNotInvokeModel(t *testing.T) {
	previousAssist, previousGuard := Assist, AuthorizeRun
	t.Cleanup(func() { Assist, AuthorizeRun = previousAssist, previousGuard })
	AuthorizeRun = nil
	assist := &uncertainAssist{}
	Assist = assist
	h := hub.New()
	defer h.Close()
	ctx, cancel := context.WithCancel(context.Background())
	err := withAIFallbackContext(ctx, h, "device", Step{Val: "目标"}, func() error {
		cancel()
		return errors.New("目标不可见")
	})
	if !errors.Is(err, context.Canceled) || assist.calls != 0 {
		t.Fatalf("取消后继续调用模型: %v 次数=%d", err, assist.calls)
	}
}
