package dispatch

import (
	"fmt"
	"sync"
	"time"

	"autogov1/server/flows"
	"autogov1/server/hub"
)

// 派发队列:同一台设备上的活【一条接一条】跑,绝不并发。
//
// 为什么必须排队:一台手机只有一块屏幕。两条流程同时跑,一条在相册勾图、
// 另一条同时点发布,彼此都在改同一个界面 —— 结果完全不可预测,而且事后
// 从日志上看每一步都"成功"了。
//
// 不同设备之间是并行的:它们各有各的屏幕,互不干扰。
//
// 这里只做"排队 + 执行 + 记进度",不碰持久化 —— 存哪儿是另一件事,
// 以后接数据库时只需在状态变更处多写一笔,队列逻辑不用动。

// ItemState 队列里一份活的状态。
type ItemState string

const (
	Waiting ItemState = "waiting" // 排队中
	Working ItemState = "working" // 执行中
	Done    ItemState = "done"
	Failed  ItemState = "failed"
)

// Item 队列里的一份活 = 一条素材发到一台设备。
type Item struct {
	ID         string    `json:"id"`
	DeviceID   string    `json:"deviceId"`
	MaterialID string    `json:"materialId"`
	Title      string    `json:"title"`
	Flow       string    `json:"flow"`
	State      ItemState `json:"state"`
	Step       int       `json:"step"`
	Steps      int       `json:"steps"`
	Err        string    `json:"error,omitempty"`
	Queued     int64     `json:"queuedAt"`
	Started    int64     `json:"startedAt,omitempty"`
	Ended      int64     `json:"endedAt,omitempty"`

	steps  []flows.Step
	params map[string]string
}

// Batch 一次派发(用户点一次"立即派发"产生的一批活)。
type Batch struct {
	ID      string  `json:"id"`
	Flow    string  `json:"flow"`
	Created int64   `json:"createdAt"`
	Items   []*Item `json:"jobs"`
}

// Queue 派发队列。
type Queue struct {
	h *hub.Hub

	mu      sync.RWMutex
	batches []*Batch
	seq     int
	// 每台设备一条待跑链。用切片而不是 channel:界面要能看到"前面还排着几个",
	// channel 里的东西数不出来也列不出来。
	pending map[string][]*Item
	running map[string]bool // 该设备是否正有活在跑

	// OnChange 状态有变动时回调(推给控制台)。
	OnChange func()

	// OnDone 一份活【成功】跑完时回调,用来记发布记录。
	//
	// 只在成功时调:失败也记的话,那条素材会被当成"已派发",界面上标着
	// 发过了、再也不会重发 —— 而它其实根本没发出去。
	OnDone func(it *Item)

	// exec 真正执行一份活。抽成字段是为了能离线测调度本身 ——
	// 队列要保证的是"顺序"和"同设备互斥",这些不该依赖真设备才能验证。
	exec func(*Item) error
}

// NewQueue 建队列。
func NewQueue(h *hub.Hub) *Queue {
	q := &Queue{h: h, pending: map[string][]*Item{}, running: map[string]bool{}}
	q.exec = q.runFlow
	return q
}

// Submit 提交一批活。同设备的活按传入顺序排队,不同设备并行。
func (q *Queue) Submit(flowName string, jobs []Job) *Batch {
	q.mu.Lock()
	q.seq++
	now := time.Now().UnixMilli()
	b := &Batch{ID: fmt.Sprintf("b%d", q.seq), Flow: flowName, Created: now}
	for i, j := range jobs {
		it := &Item{
			ID:         fmt.Sprintf("b%d-%d", q.seq, i+1),
			DeviceID:   j.DeviceID,
			MaterialID: j.MaterialID,
			Title:      j.Title,
			Flow:       flowName,
			State:      Waiting,
			Steps:      len(j.Steps),
			Queued:     now,
			steps:      j.Steps,
			params:     j.Params,
		}
		b.Items = append(b.Items, it)
		q.pending[j.DeviceID] = append(q.pending[j.DeviceID], it)
	}
	q.batches = append([]*Batch{b}, q.batches...) // 新的在前
	devices := make([]string, 0, len(jobs))
	seen := map[string]bool{}
	for _, j := range jobs {
		if !seen[j.DeviceID] {
			seen[j.DeviceID] = true
			devices = append(devices, j.DeviceID)
		}
	}
	q.mu.Unlock()

	q.changed()
	for _, d := range devices {
		q.kick(d) // 每台设备各起一条链
	}
	return b
}

// kick 若该设备当前空闲,就取下一份活开跑。
func (q *Queue) kick(deviceID string) {
	q.mu.Lock()
	if q.running[deviceID] {
		q.mu.Unlock()
		return // 正忙 —— 它跑完会自己再 kick 一次
	}
	list := q.pending[deviceID]
	if len(list) == 0 {
		delete(q.pending, deviceID)
		q.mu.Unlock()
		return
	}
	it := list[0]
	q.pending[deviceID] = list[1:]
	q.running[deviceID] = true
	it.State = Working
	it.Started = time.Now().UnixMilli()
	q.mu.Unlock()

	q.changed()
	go q.run(it)
}

// runFlow 是默认执行器:真的把流程下发到设备。
func (q *Queue) runFlow(it *Item) error {
	f := &flows.Flow{Name: it.Flow, Steps: it.steps}
	q.h.Logf(it.DeviceID, "info", "▶ [队列] 开始「%s」(%d 步)", it.Title, len(it.steps))

	// 每步回调更新进度:界面上要能看到"第 12/39 步",否则长流程期间用户
	// 只能盯着一个不动的转圈,分不清是在跑还是卡死了。
	gate := func(step, total int) error {
		q.mu.Lock()
		it.Step, it.Steps = step+1, total
		q.mu.Unlock()
		q.changed()
		return nil
	}
	return flows.Run(q.h, f, it.DeviceID, it.params, gate)
}

func (q *Queue) run(it *Item) {
	err := q.exec(it)

	q.mu.Lock()
	it.Ended = time.Now().UnixMilli()
	if err != nil {
		it.State, it.Err = Failed, err.Error()
	} else {
		it.State = Done
		it.Step = it.Steps
	}
	q.running[it.DeviceID] = false
	q.mu.Unlock()

	if q.h != nil { // 测试里没有 hub
		if err != nil {
			q.h.Logf(it.DeviceID, "err", "▶ [队列] 「%s」失败: %v", it.Title, err)
		} else {
			q.h.Logf(it.DeviceID, "ok", "▶ [队列] 「%s」完成", it.Title)
		}
	}
	if err == nil && q.OnDone != nil {
		q.OnDone(it)
	}
	q.changed()

	// 接着跑这台设备的下一份活。失败也继续 —— 一条素材发砸了不该让
	// 后面几条一起卡住(而且失败原因往往是那条素材自己的问题)。
	q.kick(it.DeviceID)
}

// Batches 返回全部批次快照(新→旧)。
func (q *Queue) Batches() []*Batch {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := make([]*Batch, len(q.batches))
	copy(out, q.batches)
	return out
}

// WaitingCount 某设备还排着几份活(界面上显示"前面还有 N 个")。
func (q *Queue) WaitingCount(deviceID string) int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.pending[deviceID])
}

func (q *Queue) changed() {
	if q.OnChange != nil {
		q.OnChange()
	}
}
