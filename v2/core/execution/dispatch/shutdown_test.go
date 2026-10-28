package dispatch

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestShutdownRejectsSubmissionAndStopsPending(t *testing.T) {
	q := NewQueue(nil)
	started, release := make(chan struct{}), make(chan struct{})
	var count atomic.Int32
	q.exec = func(*Item) error { count.Add(1); close(started); <-release; return nil }
	q.Submit("f", []Job{{DeviceID: "phone"}, {DeviceID: "phone"}})
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := q.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("未退出的执行器被当作关闭完成", err)
	}
	if batch := q.Submit("f", []Job{{DeviceID: "phone"}}); batch != nil {
		t.Fatal("关闭后仍接受派发")
	}
	close(release)
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second)
	defer cancel2()
	if err := q.Shutdown(ctx2); err != nil {
		t.Fatal("不能等待执行器退出", err)
	}
	if count.Load() != 1 {
		t.Fatal("关闭后排队项仍执行", count.Load())
	}
	for _, item := range q.Batches()[0].Items {
		if item.State != Canceled {
			t.Fatal("关闭后取消状态错误", item.State)
		}
	}
}
