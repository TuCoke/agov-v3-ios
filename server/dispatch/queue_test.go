package dispatch

import (
	"sync"
	"testing"
	"time"
)

// 队列存在的唯一理由:同一台设备上的活必须一条接一条。
// 一台手机只有一块屏幕,两条流程同时跑会互相改同一个界面,
// 而且事后看日志每步都"成功" —— 所以这条必须钉死。
func TestSameDeviceRunsOneAtATime(t *testing.T) {
	q := NewQueue(nil)

	var mu = make(chan struct{}, 1)
	concurrent := false
	// 用假的执行器代替真下发:这里要验的是调度顺序,不是流程引擎
	q.exec = func(it *Item) error {
		select {
		case mu <- struct{}{}:
		default:
			concurrent = true // 上一份还没跑完就进来了
			return nil
		}
		time.Sleep(30 * time.Millisecond)
		<-mu
		return nil
	}

	q.Submit("f", []Job{
		{DeviceID: "d1", Title: "素材1"},
		{DeviceID: "d1", Title: "素材2"},
		{DeviceID: "d1", Title: "素材3"},
	})
	waitIdle(t, q, "d1")
	if concurrent {
		t.Fatal("同一台设备上有两份活同时在跑 —— 它们会互相操作同一块屏幕")
	}
}

// 顺序必须和选择顺序一致:用户勾素材是有意图的(比如按内容节奏排),
// 乱序发出去等于没按他的安排来。
func TestQueueKeepsOrder(t *testing.T) {
	q := NewQueue(nil)
	var got []string
	q.exec = func(it *Item) error {
		got = append(got, it.Title)
		time.Sleep(5 * time.Millisecond)
		return nil
	}
	q.Submit("f", []Job{
		{DeviceID: "d1", Title: "A"},
		{DeviceID: "d1", Title: "B"},
		{DeviceID: "d1", Title: "C"},
	})
	waitIdle(t, q, "d1")
	if len(got) != 3 || got[0] != "A" || got[1] != "B" || got[2] != "C" {
		t.Errorf("执行顺序应为 A B C,实际 %v", got)
	}
}

// 不同设备之间要并行:各有各的屏幕,串起来跑等于白等。
func TestDifferentDevicesRunInParallel(t *testing.T) {
	q := NewQueue(nil)
	start := time.Now()
	q.exec = func(it *Item) error { time.Sleep(60 * time.Millisecond); return nil }
	q.Submit("f", []Job{
		{DeviceID: "d1", Title: "A"},
		{DeviceID: "d2", Title: "B"},
		{DeviceID: "d3", Title: "C"},
	})
	waitIdle(t, q, "d1")
	waitIdle(t, q, "d2")
	waitIdle(t, q, "d3")
	// 三台并行应在 ~60ms 量级;串行会到 180ms 以上
	if el := time.Since(start); el > 150*time.Millisecond {
		t.Errorf("三台设备像是串行跑的(耗时 %v),它们应该并行", el)
	}
}

// 一条素材发失败,不该把后面几条一起卡死 ——
// 失败原因往往是那条素材自己的问题,后面的还有机会。
func TestFailureDoesNotBlockRest(t *testing.T) {
	q := NewQueue(nil)
	var ran []string
	q.exec = func(it *Item) error {
		ran = append(ran, it.Title)
		if it.Title == "B" {
			return errFake
		}
		return nil
	}
	b := q.Submit("f", []Job{
		{DeviceID: "d1", Title: "A"},
		{DeviceID: "d1", Title: "B"},
		{DeviceID: "d1", Title: "C"},
	})
	waitIdle(t, q, "d1")
	if len(ran) != 3 {
		t.Fatalf("失败的那条之后应继续跑,实际只跑了 %v", ran)
	}
	states := map[string]ItemState{}
	for _, it := range b.Items {
		states[it.Title] = it.State
	}
	if states["B"] != Failed {
		t.Errorf("B 应标记为失败,实际 %s", states["B"])
	}
	if states["A"] != Done || states["C"] != Done {
		t.Errorf("A/C 应成功: A=%s C=%s", states["A"], states["C"])
	}
}

// 界面要显示"前面还排着几个",否则用户以为卡住了。
func TestWaitingCount(t *testing.T) {
	q := NewQueue(nil)
	release := make(chan struct{})
	q.exec = func(it *Item) error { <-release; return nil }
	q.Submit("f", []Job{
		{DeviceID: "d1", Title: "A"},
		{DeviceID: "d1", Title: "B"},
		{DeviceID: "d1", Title: "C"},
	})
	time.Sleep(20 * time.Millisecond)
	// A 在跑,B/C 在等
	if n := q.WaitingCount("d1"); n != 2 {
		t.Errorf("应有 2 份在排队,实际 %d", n)
	}
	close(release)
	waitIdle(t, q, "d1")
	if n := q.WaitingCount("d1"); n != 0 {
		t.Errorf("跑完后不该还有排队,实际 %d", n)
	}
}

// 新批次排在前面:任务页要先看到刚提交的那批。
func TestBatchesNewestFirst(t *testing.T) {
	q := NewQueue(nil)
	q.exec = func(it *Item) error { return nil }
	q.Submit("f1", []Job{{DeviceID: "d1", Title: "A"}})
	q.Submit("f2", []Job{{DeviceID: "d1", Title: "B"}})
	waitIdle(t, q, "d1")
	bs := q.Batches()
	if len(bs) != 2 || bs[0].Flow != "f2" {
		t.Errorf("新批次应排最前,实际 %+v", bs)
	}
}

func waitIdle(t *testing.T, q *Queue, dev string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		q.mu.RLock()
		busy := q.running[dev] || len(q.pending[dev]) > 0
		q.mu.RUnlock()
		if !busy {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("设备 %s 的队列 2 秒内没跑完", dev)
}

var errFake = &fakeErr{}

type fakeErr struct{}

func (*fakeErr) Error() string { return "假装失败" }

// 互斥闸真正要防的是【两次派发撞在一起】:第一批还在跑,用户又提交了第二批,
// 这时若不检查"该设备正忙",第二批会立刻另起一条链 —— 同一块屏幕上就有两条流程了。
//
// 单次 Submit 测不出这个:一次提交对每台设备只 kick 一次,后续都由上一份跑完时触发,
// 天然串行。所以必须造出"跑着的时候再来一批"的场景。
func TestSecondSubmitWhileBusyDoesNotRunConcurrently(t *testing.T) {
	q := NewQueue(nil)
	var mu = make(chan struct{}, 1)
	concurrent := false
	q.exec = func(it *Item) error {
		select {
		case mu <- struct{}{}:
		default:
			concurrent = true // 上一份还没跑完,又进来一份
			return nil
		}
		time.Sleep(40 * time.Millisecond)
		<-mu
		return nil
	}

	q.Submit("f", []Job{{DeviceID: "d1", Title: "第一批"}})
	time.Sleep(10 * time.Millisecond)                    // 让第一批先跑起来
	q.Submit("f", []Job{{DeviceID: "d1", Title: "第二批"}}) // 忙着的时候又来一批

	waitIdle(t, q, "d1")
	if concurrent {
		t.Fatal("第一批还在跑时第二批就起来了 —— 两条流程在同时操作一块屏幕")
	}
}

// 多对多:N 条素材 × M 台设备 = N×M 份活。
// 每台设备内部按素材顺序排队,设备之间并行 —— 两条约束必须【同时】成立:
// 只有排队没有并行,10 台设备要等成串;只有并行没有排队,同一块屏幕会被抢。
func TestManyToMany(t *testing.T) {
	q := NewQueue(nil)

	var mu sync.Mutex
	order := map[string][]string{} // 设备 → 它实际跑过的素材顺序
	busy := map[string]bool{}      // 设备 → 此刻是否有活在跑
	overlap := ""                  // 记下第一次并发冲突

	q.exec = func(it *Item) error {
		mu.Lock()
		if busy[it.DeviceID] && overlap == "" {
			overlap = it.DeviceID
		}
		busy[it.DeviceID] = true
		mu.Unlock()

		time.Sleep(30 * time.Millisecond)

		mu.Lock()
		busy[it.DeviceID] = false
		order[it.DeviceID] = append(order[it.DeviceID], it.Title)
		mu.Unlock()
		return nil
	}

	// 模拟 pairUp 的 each 模式:外层设备、内层素材
	var jobs []Job
	for _, d := range []string{"d1", "d2"} {
		for _, m := range []string{"素材A", "素材B", "素材C"} {
			jobs = append(jobs, Job{DeviceID: d, Title: m})
		}
	}
	start := time.Now()
	b := q.Submit("f", jobs)
	if len(b.Items) != 6 {
		t.Fatalf("2 台 × 3 条应产生 6 份活,实际 %d", len(b.Items))
	}
	waitIdle(t, q, "d1")
	waitIdle(t, q, "d2")
	elapsed := time.Since(start)

	if overlap != "" {
		t.Fatalf("设备 %s 上有两份活同时在跑 —— 同一块屏幕被抢了", overlap)
	}
	// 每台各自按素材顺序跑完
	for _, d := range []string{"d1", "d2"} {
		got := order[d]
		if len(got) != 3 || got[0] != "素材A" || got[1] != "素材B" || got[2] != "素材C" {
			t.Errorf("设备 %s 的执行顺序不对: %v", d, got)
		}
	}
	// 两台并行:3×30ms ≈ 90ms 量级;若串成一条会到 180ms 以上
	if elapsed > 160*time.Millisecond {
		t.Errorf("两台设备像是串行跑的(耗时 %v),它们应该并行", elapsed)
	}
}
