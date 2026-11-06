package dispatch

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	hub "autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
)

// 派发队列:同一台设备上的活【一条接一条】跑,绝不并发。
//
// 为什么必须排队:一台手机只有一块屏幕。两条流程同时跑,一条在相册勾图、
// 另一条同时点发布,彼此都在改同一个界面 —— 结果完全不可预测,而且事后
// 从日志上看每一步都"成功"了。
//
// 不同设备之间是并行的:它们各有各的屏幕,互不干扰。
//
// 持久化通过 Journal 契约注入；记录失败必须阻止继续执行。

// ItemState 队列里一份活的状态。
type ItemState string

const (
	Waiting     ItemState = "waiting" // 排队中
	Working     ItemState = "working" // 执行中
	Done        ItemState = "done"
	Failed      ItemState = "failed"
	Canceled    ItemState = "canceled"
	Interrupted ItemState = "interrupted"
	Completed   ItemState = "completed" // 执行结束，业务效果待验证
	Suspended   ItemState = "suspended" // 等待已保存，可由任一实例接续。
)

// Item 队列里的一份活 = 一条素材发到一台设备。
type Item struct {
	lease      *execution.DispatchLease
	leaseLost  bool
	Revision   string `json:"flowRevision,omitempty"`
	work       *WorkJob
	snapshot   *execution.Snapshot
	Outcome    *execution.Outcome `json:"outcome,omitempty"`
	ctx        context.Context
	cancel     context.CancelFunc
	tenantID   string
	canceled   bool
	canExecute func(string) bool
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
	TenantID string  `json:"-"`
	ID       string  `json:"id"`
	Flow     string  `json:"flow"`
	Created  int64   `json:"createdAt"`
	Items    []*Item `json:"jobs"`
}

// Queue 派发队列。
type Queue struct {
	// PlanVerification 只作启动配置的内存匹配，不能在队列锁内访问数据库或网络。
	PlanVerification  func(operation.Principal, execution.Run) ([]execution.VerificationPlan, error)
	handlers          map[string]WorkHandler
	owner             string
	AuthorizeDispatch func(context.Context, operation.Principal, string) error
	OnRecoveryError   func(error)
	limits            Limits
	executing         int
	perTenant         map[string]int
	cursor            int
	closed            bool
	active            sync.WaitGroup
	// Journal 在启动装配时注入，写入失败必须阻止设备执行。
	Journal execution.Store
	h       hub.Driver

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
func NewQueue(h hub.Driver, limits ...Limits) *Queue {
	configured := Limits{}
	if len(limits) > 0 {
		configured = limits[0]
	}
	q := &Queue{owner: "worker-" + rand.Text(), h: h, limits: configured.normalized(), perTenant: map[string]int{}, pending: map[string][]*Item{}, running: map[string]bool{}}
	q.exec = q.runFlow
	return q
}

// Submit 提交一批活。同设备的活按传入顺序排队,不同设备并行。
func (q *Queue) Submit(flowName string, jobs []Job) *Batch {
	batch, _ := q.submit("", flowName, jobs, nil, "", "")
	return batch
}

func (q *Queue) SubmitFor(actor perm.Identity, resolve func(string) (string, string), flowName string, jobs []Job) (*Batch, error) {
	return q.SubmitForKey(actor, resolve, flowName, jobs, "", "")
}

// SubmitForKey 的幂等键和请求摘要来自已授权的业务入口。
func (q *Queue) SubmitForKey(actor perm.Identity, resolve func(string) (string, string), flowName string, jobs []Job, key, fingerprint string) (*Batch, error) {
	if actor.TenantID == "" || !actor.Can(perm.DeviceControl) || resolve == nil {
		return nil, fmt.Errorf("无权派发任务")
	}
	for _, job := range jobs {
		tenant, group := resolve(job.DeviceID)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			return nil, fmt.Errorf("设备不存在或无权访问")
		}
	}
	return q.submit(actor.TenantID, flowName, jobs, func(device string) bool {
		tenant, group := resolve(device)
		return tenant == actor.TenantID && actor.CanTouchDevice(tenant, group)
	}, key, fingerprint, actor.OperationPrincipal())
}

func (q *Queue) submit(tenantID, flowName string, jobs []Job, canExecute func(string) bool, key, fingerprint string, principals ...operation.Principal) (*Batch, error) {
	if len(jobs) == 0 {
		return nil, fmt.Errorf("没有可执行任务")
	}
	// 固定本次执行定义，调用方后续修改流程、参数或工具对象不能改变已排队内容。
	snapshot, err := json.Marshal(jobs)
	if err != nil {
		return nil, fmt.Errorf("任务定义无效: %w", err)
	}
	var copies []Job
	if err := json.Unmarshal(snapshot, &copies); err != nil {
		return nil, err
	}
	for i := range jobs {
		// 执行函数来自服务端装配，不经过客户端 JSON，也不写入快照或返回接口。
		copies[i].work = jobs[i].work
	}
	jobs = copies
	if fingerprint == "" {
		payload, _ := json.Marshal(struct {
			Flow string
			Jobs []Job
		}{flowName, jobs})
		digest := sha256.Sum256(payload)
		fingerprint = hex.EncodeToString(digest[:])
	}
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil, fmt.Errorf("派发队列正在关闭")
	}
	if q.Journal != nil && tenantID != "" && key != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		existing, found, lookupErr := q.Journal.FindBatch(ctx, tenantID, key, fingerprint)
		cancel()
		if lookupErr != nil {
			q.mu.Unlock()
			return nil, lookupErr
		}
		if found {
			q.mu.Unlock()
			return &Batch{TenantID: tenantID, ID: existing, Flow: flowName}, nil
		}
	}
	queued, tenantQueued := q.executing, q.perTenant[tenantID]
	for _, items := range q.pending {
		queued += len(items)
		for _, item := range items {
			if item.tenantID == tenantID {
				tenantQueued++
			}
		}
	}
	if queued+len(jobs) > q.limits.MaxQueued || tenantQueued+len(jobs) > q.limits.MaxTenantQueued {
		q.mu.Unlock()
		return nil, ErrOverloaded
	}
	now := time.Now().UnixMilli()
	b := &Batch{TenantID: tenantID, ID: "b" + rand.Text(), Flow: flowName, Created: now}
	for i, j := range jobs {
		it := &Item{
			Revision:   j.Revision,
			work:       j.work,
			snapshot:   j.Snapshot,
			tenantID:   tenantID,
			canExecute: canExecute,
			ID:         fmt.Sprintf("%s-%d", b.ID, i+1),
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
		if j.work != nil {
			it.Steps = j.work.Steps
		}
		baseCtx := context.Background()
		if len(principals) > 0 {
			baseCtx = operation.WithPrincipal(baseCtx, principals[0])
		}
		it.ctx, it.cancel = context.WithCancel(execution.WithRun(baseCtx, tenantID, it.ID))
		b.Items = append(b.Items, it)
	}
	if q.Journal != nil && tenantID != "" {
		if key == "" {
			key = b.ID
		}
		runs := make([]execution.Run, 0, len(b.Items))
		for _, item := range b.Items {
			snapshot := item.snapshot
			if item.work != nil {
				snapshot = item.work.Snapshot
			}
			if snapshot == nil {
				var snapshotErr error
				snapshot, snapshotErr = execution.NewSnapshot("workflow", &flows.Flow{Name: flowName, Steps: item.steps}, item.params, map[string]string{"flowRevision": item.Revision})
				if snapshotErr != nil {
					q.mu.Unlock()
					return nil, snapshotErr
				}
			}
			var spec *execution.DispatchSpec
			if _, durable := q.Journal.(execution.DurableDispatchStore); durable && len(principals) > 0 {
				spec = &execution.DispatchSpec{Kind: "ephemeral", Owner: q.owner, Principal: principals[0], ExpiresAt: now + 24*60*60*1000}
				if item.work == nil {
					spec.Kind = "workflow"
					payload, err := json.Marshal(Job{Revision: item.Revision, DeviceID: item.DeviceID, MaterialID: item.MaterialID, Title: item.Title, Steps: item.steps, Params: item.params})
					if err != nil {
						q.mu.Unlock()
						return nil, err
					}
					spec.Payload = payload
				} else if item.work.Recovery != nil {
					spec.Kind = "work"
					payload, err := json.Marshal(savedWork{DeviceID: item.DeviceID, MaterialID: item.MaterialID, Title: item.Title, Steps: item.Steps, Descriptor: *item.work.Recovery})
					if err != nil {
						q.mu.Unlock()
						return nil, err
					}
					spec.Payload = payload
				}
			}
			run := execution.Run{Dispatch: spec, Snapshot: snapshot, ID: item.ID, TenantID: tenantID, BatchID: b.ID, DeviceID: item.DeviceID, MaterialID: item.MaterialID, Title: item.Title, Flow: flowName, Steps: item.Steps}
			if spec != nil && spec.Kind == "workflow" && q.PlanVerification != nil {
				plans, err := q.PlanVerification(spec.Principal, run)
				if err != nil {
					q.mu.Unlock()
					return nil, err
				}
				spec.Verifications = plans
			}
			runs = append(runs, run)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		existing, created, err := q.Journal.CreateBatch(ctx, runs, key, fingerprint)
		cancel()
		if err != nil {
			q.mu.Unlock()
			return nil, err
		}
		if !created {
			q.mu.Unlock()
			return &Batch{TenantID: tenantID, ID: existing, Flow: flowName}, nil
		}
	}
	for _, item := range b.Items {
		q.pending[item.DeviceID] = append(q.pending[item.DeviceID], item)
	}
	q.batches = append([]*Batch{b}, q.batches...) // 新的在前
	q.trimHistory()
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
	return b, nil
}

// kick 若该设备当前空闲,就取下一份活开跑。
func (q *Queue) kick(deviceID string) {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	if q.h != nil && !q.h.IsOnline(deviceID) {
		q.mu.Unlock()
		return
	}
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
	if q.executing >= q.limits.MaxActive || q.perTenant[it.tenantID] >= q.limits.MaxTenantActive {
		q.mu.Unlock()
		return
	}
	q.executing++
	q.perTenant[it.tenantID]++
	q.pending[deviceID] = list[1:]
	if len(list) == 1 {
		delete(q.pending, deviceID)
	}
	q.running[deviceID] = true
	it.State = Working
	it.Started = time.Now().UnixMilli()
	q.active.Add(1)
	q.mu.Unlock()

	q.changed()
	go func() { defer q.active.Done(); q.run(it) }()
}

// Shutdown 停止本进程；持久固定流程的未领取项留待在线实例恢复，在途流程协作取消。
func (q *Queue) Shutdown(ctx context.Context) error {
	q.mu.Lock()
	q.closed = true
	for _, batch := range q.batches {
		for _, item := range batch.Items {
			if item.State != Waiting && item.State != Working {
				continue
			}
			item.canceled = true
			if item.cancel != nil {
				item.cancel()
			}
			if item.State == Waiting {
				if _, durable := q.Journal.(execution.DurableDispatchStore); durable && (item.work == nil || item.work.Recovery != nil) {
					continue
				}
				if q.Journal == nil || item.tenantID == "" || q.Journal.Transition(ctx, item.tenantID, item.ID, execution.Canceled, item.Step) == nil {
					item.State = Canceled
					item.Err = "服务正在关闭"
				}
			}
		}
	}
	q.pending = map[string][]*Item{}
	q.mu.Unlock()
	q.changed()
	done := make(chan struct{})
	go func() { q.active.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runFlow 是默认执行器:真的把流程下发到设备。
func (q *Queue) runFlow(it *Item) error {
	f := &flows.Flow{Name: it.Flow, Steps: it.steps}
	q.h.Logf(it.DeviceID, "info", "▶ [队列] 开始「%s」(%d 步)", it.Title, len(it.steps))

	// 每步回调更新进度:界面上要能看到"第 12/39 步",否则长流程期间用户
	// 只能盯着一个不动的转圈,分不清是在跑还是卡死了。
	gate := func(step, total int) error {
		if q.isCanceled(it) {
			return fmt.Errorf("任务已取消")
		}
		if it.canExecute != nil && !it.canExecute(it.DeviceID) {
			return fmt.Errorf("设备授权已变化，任务停止")
		}
		if err := q.record(it, execution.Running, step); err != nil {
			return fmt.Errorf("运行进度保存失败，停止执行: %w", err)
		}
		q.mu.Lock()
		it.Step, it.Steps = step+1, total
		q.mu.Unlock()
		q.changed()
		return nil
	}
	ctx := it.ctx
	if store, ok := q.Journal.(execution.WorkflowCheckpointStore); ok && it.lease != nil {
		ctx = flows.WithCheckpoints(ctx, store)
	}
	return flows.RunContext(ctx, q.h, f, it.DeviceID, it.params, gate)
}

func (q *Queue) run(it *Item) {
	claimed, stopHeartbeat, claimErr := q.claimRun(it)
	if !claimed {
		q.deferUnclaimed(it, claimErr)
		return
	}
	defer stopHeartbeat()
	defer func() {
		q.mu.Lock()
		// 终态历史仅保留元数据，释放捕获凭据的执行闭包与运行参数。
		it.work, it.params, it.steps = nil, nil, nil
		q.mu.Unlock()
	}()
	if it.cancel != nil {
		defer it.cancel()
	}
	var err error
	if q.isCanceled(it) {
		err = fmt.Errorf("任务已取消")
	} else if recordErr := q.record(it, execution.Running, it.Step); recordErr != nil {
		err = fmt.Errorf("运行领取失败，禁止执行: %w", recordErr)
	} else if it.canExecute != nil && !it.canExecute(it.DeviceID) {
		err = fmt.Errorf("设备授权已变化，禁止执行")
	} else {
		if q.AuthorizeDispatch != nil {
			principal, ok := operation.PrincipalFromContext(it.ctx)
			if !ok {
				err = operation.ErrDenied
			} else {
				err = q.AuthorizeDispatch(it.ctx, principal, it.DeviceID)
			}
		}
		if err == nil {
			err = q.executeSafely(it)
		}
	}
	stopHeartbeat()
	if errors.Is(err, execution.ErrWorkflowWaiting) {
		q.finishWaiting(it)
		return
	}

	// 终态写入成功后才能登记业务成功，避免数据库失败被当成完成。
	q.mu.Lock()
	if it.leaseLost {
		err = execution.ErrDispatchLeaseLost
	}
	// 步骤返回只证明执行器结束；没有独立业务证据不能登记发布成功。
	state := execution.Completed
	if it.Outcome == nil {
		reason := "flow_returned"
		if err != nil {
			reason = "execution_failed"
		}
		it.Outcome = &execution.Outcome{StopReason: reason, SuccessBy: "none"}
	}
	if err != nil {
		state = execution.Failed
	}
	uncertain := errors.Is(err, hub.ErrExecutionUnknown) || errors.Is(err, operation.ErrUncertain) || errors.Is(err, execution.ErrDispatchLeaseLost)
	if uncertain {
		state = execution.Interrupted
	}
	// 准备或模型阶段取消并不证明手机有未知动作；在途未知必须由命令层明确上报。
	if (it.canceled || errors.Is(err, context.Canceled)) && !uncertain {
		it.canceled = true
		state = execution.Canceled
	}
	step := it.Step
	if state == execution.Succeeded || state == execution.Completed {
		step = it.Steps
	}
	if recordErr := q.record(it, state, step); recordErr != nil {
		err = fmt.Errorf("运行终态保存失败，需核对: %w", recordErr)
	}
	it.Ended = time.Now().UnixMilli()
	if it.canceled && !uncertain {
		it.State, it.Err = Canceled, "任务已取消"
	} else if err != nil {
		it.State, it.Err = Failed, err.Error()
		if state == execution.Interrupted {
			it.State = Interrupted
		}
	} else {
		it.State = Completed
		it.Step = it.Steps
	}
	delete(q.running, it.DeviceID)
	q.executing--
	q.perTenant[it.tenantID]--
	if q.perTenant[it.tenantID] == 0 {
		delete(q.perTenant, it.tenantID)
	}
	canceled := it.canceled
	q.mu.Unlock()

	if q.h != nil { // 测试里没有 hub
		if uncertain {
			q.h.Logf(it.DeviceID, "warn", "▶ [队列] 「%s」执行结果未知，需核对设备", it.Title)
		} else if canceled {
			q.h.Logf(it.DeviceID, "warn", "▶ [队列] 「%s」已取消", it.Title)
		} else if err != nil {
			q.h.Logf(it.DeviceID, "err", "▶ [队列] 「%s」失败: %v", it.Title, err)
		} else {
			q.h.Logf(it.DeviceID, "info", "▶ [队列] 「%s」执行结束，业务结果待验证", it.Title)
		}
	}
	if err == nil && !canceled && state == execution.Succeeded && q.OnDone != nil {
		q.OnDone(it)
	}
	q.changed()

	// 接着跑这台设备的下一份活。失败也继续 —— 一条素材发砸了不该让
	// 后面几条一起卡住(而且失败原因往往是那条素材自己的问题)。
	q.kickPending()
}

// kickPending 从轮转位置检查待执行设备，单租户不能占满整个执行池。
func (q *Queue) kickPending() {
	q.mu.Lock()
	keys := make([]string, 0, len(q.pending))
	for device, items := range q.pending {
		if len(items) > 0 {
			keys = append(keys, device)
		}
	}
	sort.Strings(keys)
	start := 0
	if len(keys) > 0 {
		start = q.cursor % len(keys)
		q.cursor++
	}
	q.mu.Unlock()
	for i := 0; i < len(keys); i++ {
		q.kick(keys[(start+i)%len(keys)])
	}
}

// trimHistory 只清理已终结的内存展示批次，持久运行记录不删除。
func (q *Queue) trimHistory() {
	kept := q.batches[:0]
	terminalKept := 0
	for _, batch := range q.batches {
		active := false
		for _, item := range batch.Items {
			if item.State == Waiting || item.State == Working {
				active = true
				break
			}
		}
		if active || terminalKept < 200 {
			kept = append(kept, batch)
			if !active {
				terminalKept++
			}
		}
	}
	for i := len(kept); i < len(q.batches); i++ {
		q.batches[i] = nil
	}
	q.batches = kept
}

func (q *Queue) record(it *Item, state execution.State, step int) error {
	if q.Journal == nil || it.tenantID == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(it.ctx), 5*time.Second)
	defer cancel()
	if it.lease != nil && execution.Terminal(state) {
		if it.leaseLost {
			return execution.ErrDispatchLeaseLost
		}
		if store, ok := q.Journal.(execution.DurableDispatchStore); ok && it.Outcome != nil {
			if err := store.FinishDispatch(ctx, *it.lease, state, step, *it.Outcome); err != nil {
				return err
			}
			if run, err := q.Journal.GetRun(ctx, it.tenantID, it.ID); err == nil && run.State == execution.Canceled {
				it.canceled = true
			}
			return nil
		}
	}
	if execution.Terminal(state) && it.Outcome != nil {
		return q.Journal.FinishRun(ctx, it.tenantID, it.ID, state, step, *it.Outcome)
	}
	return q.Journal.Transition(ctx, it.tenantID, it.ID, state, step)
}

// Tenant 返回提交时绑定的租户，完成回调不能根据设备当前归属重算历史归属。
func (it *Item) Tenant() string { return it.tenantID }

// executeSafely 把单次任务崩溃转为失败，不能拖垮整个服务进程。
func (q *Queue) executeSafely(it *Item) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("任务内部异常: %v", value)
		}
	}()
	if q.h != nil && q.h.Controller() != nil {
		// 整趟设备任务持有同一会话，前置解锁、工作流、AI 和 MCP 都只借用。
		ctx := hub.WithSessionRun(it.ctx, it.tenantID, it.ID)
		controlled, release, acquireErr := q.h.Controller().AcquireWithin(ctx, it.DeviceID, it.tenantID, "dispatch:"+it.ID, "task", 5*time.Second)
		if acquireErr != nil {
			return fmt.Errorf("设备任务会话准备失败: %w", acquireErr)
		}
		defer release()
		it.ctx = controlled
	}
	if it.work != nil {
		return q.runWork(it)
	}
	return q.exec(it)
}

func (q *Queue) isCanceled(it *Item) bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return it.canceled
}

// CancelFor 只取消属于当前租户且全部设备仍在授权范围内的批次。
// 在途步骤只能协作取消；状态在执行器退出后才变为最终取消。
func (q *Queue) CancelFor(actor perm.Identity, resolve func(string) (string, string), batchID string) error {
	if !actor.Can(perm.DeviceControl) {
		return fmt.Errorf("批次不存在或无权操作")
	}
	allowed := false
	for _, batch := range q.BatchesFor(actor, resolve) {
		if batch.ID == batchID {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("批次不存在或无权操作")
	}
	q.mu.Lock()
	for _, batch := range q.batches {
		if batch.ID != batchID {
			continue
		}
		for _, item := range batch.Items {
			if item.State == Waiting || item.State == Working || item.State == Suspended {
				state := execution.Canceling
				if item.State == Waiting || item.State == Suspended {
					state = execution.Canceled
				}
				var cancelErr error
				if store, ok := q.Journal.(execution.DurableDispatchStore); ok {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					cancelErr = store.RequestCancelDispatch(ctx, item.tenantID, item.ID, "tenant:"+actor.TenantID+":"+actor.UserID)
					cancel()
				} else {
					cancelErr = q.record(item, state, item.Step)
				}
				if cancelErr != nil {
					q.mu.Unlock()
					return fmt.Errorf("取消保存失败: %w", cancelErr)
				}
				item.canceled = true
				q.finishPendingCancel(item)
				if item.cancel != nil {
					item.cancel()
				}
			}
		}
	}
	q.mu.Unlock()
	q.changed()
	return nil
}

// finishPendingCancel 在持久取消成功且持有队列锁时调用。
// 未领取项立即从等待链移除；在途项必须等执行器收尾后才能交接设备。
func (q *Queue) finishPendingCancel(item *Item) {
	if item.State != Waiting && item.State != Suspended {
		return
	}
	item.State, item.Ended = Canceled, time.Now().UnixMilli()
	item.Err = "任务已取消"
	item.work, item.steps, item.params = nil, nil, nil
	list := q.pending[item.DeviceID]
	kept := list[:0]
	for _, pending := range list {
		if pending != item {
			kept = append(kept, pending)
		}
	}
	for i := len(kept); i < len(list); i++ {
		list[i] = nil
	}
	if len(kept) == 0 {
		delete(q.pending, item.DeviceID)
	} else {
		q.pending[item.DeviceID] = kept
	}
}

// Batches 返回全部批次快照(新→旧)。
func (q *Queue) Batches() []*Batch {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := make([]*Batch, 0, len(q.batches))
	for _, batch := range q.batches {
		cp := *batch
		cp.Items = make([]*Item, 0, len(batch.Items))
		for _, item := range batch.Items {
			ic := *item
			ic.steps = nil
			ic.params = nil
			ic.work = nil
			if item.Outcome != nil {
				outcome := *item.Outcome
				outcome.Output = append(json.RawMessage(nil), outcome.Output...)
				if outcome.Success != nil {
					success := *outcome.Success
					outcome.Success = &success
				}
				ic.Outcome = &outcome
			}
			cp.Items = append(cp.Items, &ic)
		}
		out = append(out, &cp)
	}
	return out
}

func (q *Queue) BatchesFor(actor perm.Identity, resolve func(string) (string, string)) []*Batch {
	out := []*Batch{}
	for _, batch := range q.Batches() {
		if !actor.Can(perm.DeviceView) || batch.TenantID == "" || batch.TenantID != actor.TenantID || resolve == nil {
			continue
		}
		allowed := len(batch.Items) > 0
		for _, item := range batch.Items {
			tenant, group := resolve(item.DeviceID)
			if tenant == "" || !actor.CanTouchDevice(tenant, group) {
				allowed = false
				break
			}
		}
		if allowed {
			out = append(out, batch)
		}
	}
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
