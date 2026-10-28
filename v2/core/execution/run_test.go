package execution

import "testing"

func TestRunStateMachine(t *testing.T) {
	if !CanTransition(Queued, Running) || !CanTransition(Running, Canceling) || !CanTransition(Canceling, Canceled) {
		t.Fatal("合法转换被拒绝")
	}
	for _, state := range []State{Succeeded, Failed, Canceled, Interrupted} {
		if CanTransition(state, Running) || CanTransition(state, Queued) {
			t.Fatal("终态允许自动重跑", state)
		}
	}
	if CanTransition(Queued, Succeeded) || CanTransition(Canceling, Succeeded) {
		t.Fatal("跳过执行或取消约束")
	}
}
