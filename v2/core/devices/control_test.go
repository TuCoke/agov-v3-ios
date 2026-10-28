package devices

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestManualWaitsForCanceledExecutorToExit(t *testing.T) {
	c := NewController()
	defer c.Close()
	flow, release, err := c.Acquire(context.Background(), "phone", "a", "flow", "flow")
	if err != nil {
		t.Fatal(err)
	}
	type outcome struct {
		release func()
		err     error
	}
	done := make(chan outcome, 1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() { r, e := c.Manual(ctx, []string{"phone"}, "a", "person", time.Second); done <- outcome{r, e} }()
	select {
	case <-flow.Done():
	case <-ctx.Done():
		t.Fatal("旧执行器没有收到取消")
	}
	select {
	case <-done:
		t.Fatal("旧执行器尚未退出就转移控制权")
	default:
	}
	release()
	manual := <-done
	if manual.err != nil {
		t.Fatal(manual.err)
	}
	if sessions := c.Sessions(); len(sessions) != 1 || sessions[0].Mode != "manual" {
		t.Fatal("人工会话没有建立", sessions)
	}
	c.EndManual("phone", "person")
	blocked, stop := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer stop()
	if _, _, err := c.Acquire(blocked, "phone", "a", "other", "flow"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("人工发送期间释放了控制权", err)
	}
	manual.release()
	_, next, err := c.Acquire(ctx, "phone", "a", "next", "flow")
	if err != nil {
		t.Fatal(err)
	}
	next()
}

func TestManualIdleStartsAfterSendAndBatchDoesNotPartiallyClaim(t *testing.T) {
	c := NewController()
	defer c.Close()
	manual, err := c.Manual(context.Background(), []string{"a"}, "tenant", "person", time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, _, err := c.Acquire(ctx, "a", "tenant", "flow", "flow"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("在途人工调用提前过期", err)
	}
	manual()
	_, releaseA, err := c.AcquireWithin(context.Background(), "a", "tenant", "flow", "flow", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	releaseA()
	_, releaseB, err := c.Acquire(context.Background(), "b", "tenant", "flow-b", "flow")
	if err != nil {
		t.Fatal(err)
	}
	defer releaseB()
	ctx2, cancel2 := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel2()
	if _, err := c.Manual(ctx2, []string{"a", "b"}, "tenant", "person", time.Second); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("批量接管没有等待旧执行器退出", err)
	}
	if sessions := c.Sessions(); len(sessions) != 1 || sessions[0].DeviceID != "b" {
		t.Fatal("失败批次遗留部分控制权", sessions)
	}
}

func TestControlWaitingTimeoutDoesNotCancelExecution(t *testing.T) {
	c := NewController()
	defer c.Close()
	ctx, release, err := c.AcquireWithin(context.Background(), "phone", "a", "tool", "tool", time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	time.Sleep(3 * time.Millisecond)
	if ctx.Err() != nil {
		t.Fatal("排队超时误取消正在执行的工具", ctx.Err())
	}
	child, nested, err := c.Acquire(ctx, "phone", "a", "nested", "flow")
	if err != nil {
		t.Fatal(err)
	}
	nested()
	if child.Err() != nil {
		t.Fatal("嵌套释放取消了外层会话")
	}
	c.Close()
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal("关闭未取消控制会话")
	}
	if _, _, err := c.Acquire(context.Background(), "other", "a", "new", "flow"); !errors.Is(err, ErrControlClosed) {
		t.Fatal("关闭后仍创建控制会话", err)
	}
}
