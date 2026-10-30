package core

import (
	"context"
	"testing"
	"time"
)

// 仅编写回归用例，不在本批运行。
func TestInputLanePreservesGestureEdges(t *testing.T) {
	lane := &commandLane{ctx: context.Background(), limit: 4, wake: make(chan struct{}, 1)}
	for _, c := range []Cmd{{Cmd: "touch", Action: 0}, {Cmd: "touch", Action: 2, X: .2}, {Cmd: "touch", Action: 2, X: .8}, {Cmd: "touch", Action: 1}} {
		if !lane.offer(c) {
			t.Fatal("合法手势被拒绝")
		}
	}
	if len(lane.queue) != 3 || lane.queue[0].command.Action != 0 || lane.queue[1].command.X != .8 || lane.queue[2].command.Action != 1 {
		t.Fatal("移动未合并或跨越了手势边界")
	}
}

func TestLaneRejectsOverflowAndKeepsOriginalAge(t *testing.T) {
	lane := &commandLane{ctx: context.Background(), limit: 1, wake: make(chan struct{}, 1)}
	lane.offer(Cmd{Cmd: "touch", Action: 2})
	old := time.Now().Add(-time.Second)
	lane.queue[0].at = old
	if !lane.offer(Cmd{Cmd: "touch", Action: 2, X: .5}) || !lane.queue[0].at.Equal(old) {
		t.Fatal("合并刷新了过期输入的时间")
	}
	if lane.offer(Cmd{Cmd: "touch", Action: 1}) {
		t.Fatal("满队列未拒绝关键事件，无法触发会话清理")
	}
}

func TestLaneDoesNotMergeRequestsWithReceipts(t *testing.T) {
	lane := &commandLane{ctx: context.Background(), limit: 4, wake: make(chan struct{}, 1)}
	lane.offer(Cmd{Cmd: "video_key", ID: "first"})
	lane.offer(Cmd{Cmd: "video_key", ID: "second"})
	if len(lane.queue) != 2 {
		t.Fatal("带回执的请求被丢弃")
	}
}
