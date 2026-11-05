package operation

import (
	"errors"
	"testing"
)

func TestExecutionErrorKeepsDefiniteFailureSeparateFromUnknown(t *testing.T) {
	for _, test := range []struct {
		state State
		want  error
	}{
		{Succeeded, nil}, {Failed, ErrExecutionFailed}, {Unknown, ErrUncertain}, {Running, ErrUncertain}, {Queued, ErrUncertain},
	} {
		err := (Result{Operation: Record{State: test.state}}).ExecutionError()
		if !errors.Is(err, test.want) {
			t.Fatalf("状态 %s 分类错误: %v", test.state, err)
		}
		if test.state == Failed && errors.Is(err, ErrUncertain) {
			t.Fatal("明确失败变成结果未知")
		}
	}
}
