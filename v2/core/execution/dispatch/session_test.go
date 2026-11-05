package dispatch

import (
	"context"
	"testing"

	"autogov1/v2/core/operation"
)

// 准备阶段超时、取消与明确失败不应进入结果未知状态，后续任务仍可执行。
func TestDefiniteSessionFailureDoesNotInterruptNextTask(t *testing.T) {
	for _, failure := range []error{context.DeadlineExceeded, context.Canceled, operation.ErrExecutionFailed, operation.ErrUncertain} {
		q := NewQueue(nil)
		q.exec = func(item *Item) error {
			if item.Title == "first" {
				return failure
			}
			return nil
		}
		q.Submit("session", []Job{{DeviceID: "phone", Title: "first"}, {DeviceID: "phone", Title: "next"}})
		waitIdle(t, q, "phone")
		items := q.Batches()[0].Items
		want := Failed
		if failure == context.Canceled {
			want = Canceled
		}
		if failure == operation.ErrUncertain {
			want = Interrupted
		}
		if items[0].State != want || items[1].State != Completed {
			t.Fatalf("%v 的终态或交接错误: %s / %s", failure, items[0].State, items[1].State)
		}
	}
}
