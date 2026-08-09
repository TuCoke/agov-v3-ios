// Package tasks —— 任务编排:把"一个脚本 + 一批设备 + 一池内容"变成可追踪的任务实例。
//
// 为什么需要这一层:原来的群控是广播式的(batch 把命令 fanout 到 N 台就结束),
// 即发即忘 —— 10 台里 3 台失败,控制台上看不出来。而养号这类场景真正需要的是
// 每台设备做**不同**的事(不同内容、各自的节奏),并且每台的成败要能单独追踪、单独重跑。
//
// 二级模型:
//
//	Job(作业)  = 脚本 + 设备集合 + 内容池
//	  └─ Task   = Job × 单台设备 × 一份内容   ← 可独立执行/重试/追踪的最小单元
//
// 执行模型(对标 STF 的 per-device worker):
//   - 同一台设备上的任务**串行**(devLock),绝不让两个任务同时操作一块屏幕
//   - 全局并发上限(sem),避免几十台一起跑把服务端和网络打满
//   - 失败自动重试 1 次,重试前先回主页重置环境,免得从上次的半截界面接着跑
//   - 人工一碰设备画面就暂停该设备的任务(人优先),恢复要显式点
package tasks

import (
	"fmt"
	"sync"
	"time"

	"autogov1/server/flows"
	"autogov1/server/hub"
	"autogov1/server/proto"
)

// State 任务实例状态。
type State string

const (
	Pending State = "pending" // 排队中
	Running State = "running" // 执行中
	OK      State = "ok"      // 成功
	Fail    State = "fail"    // 失败(已重试过)
	Paused  State = "paused"  // 被人工接管而暂停
)

// JobState 作业状态。
type JobState string

const (
	JobRunning JobState = "running"
	JobDone    JobState = "done"
	JobStopped JobState = "stopped"
)

// Task 一台设备上的一次执行。
type Task struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
	State    State  `json:"state"`
	Content  string `json:"content"`         // 分给这台的那份内容
	Tries    int    `json:"tries"`           // 已尝试次数(1=首次)
	Err      string `json:"err,omitempty"`   // 失败原因 / 中止原因
	Step     int    `json:"step,omitempty"`  // 当前第几步
	Steps    int    `json:"steps,omitempty"` // 总步数
}

// Job 一次批量派发。
type Job struct {
	ID      string   `json:"id"`
	Flow    string   `json:"flow"`
	VarName string   `json:"varName"` // 内容注入到哪个变量槽
	Created int64    `json:"created"` // 毫秒时间戳
	State   JobState `json:"state"`
	Tasks   []*Task  `json:"tasks"`
}

// 每台设备最多尝试次数:首次 + 重试 1 次。
const maxTries = 2

// 全局并发上限:同时有多少台设备在跑。
const concurrency = 5

// Manager 任务编排器。
type Manager struct {
	h *hub.Hub

	mu       sync.RWMutex
	jobs     []*Job
	seq      int
	devMu    map[string]*sync.Mutex // 每设备一把锁 —— 同设备任务串行
	takeover map[string]bool        // 被人工接管的设备(该设备上的任务应中止)
	stopped  map[string]bool        // 被手动停止的 Job

	sem chan struct{}

	// OnChange 状态有变化时回调(用于推给控制台)。
	OnChange func()
}

// New 建编排器。
func New(h *hub.Hub) *Manager {
	return &Manager{
		h:        h,
		devMu:    map[string]*sync.Mutex{},
		takeover: map[string]bool{},
		stopped:  map[string]bool{},
		sem:      make(chan struct{}, concurrency),
	}
}

// Jobs 返回作业快照(给控制台展示)。
func (m *Manager) Jobs() []*Job {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Job, 0, len(m.jobs))
	for _, j := range m.jobs {
		cp := *j
		cp.Tasks = make([]*Task, len(j.Tasks))
		for i, t := range j.Tasks {
			tc := *t
			cp.Tasks[i] = &tc
		}
		out = append(out, &cp)
	}
	return out
}

func (m *Manager) lockFor(deviceID string) *sync.Mutex {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l, ok := m.devMu[deviceID]; ok {
		return l
	}
	l := &sync.Mutex{}
	m.devMu[deviceID] = l
	return l
}

func (m *Manager) changed() {
	if m.OnChange != nil {
		m.OnChange()
	}
}

// Create 派发一批:一对一把内容分给设备,用完即止。
// 设备多于内容时,多出来的不派发(发布类场景重复内容是大忌)。
func (m *Manager) Create(flowName, varName string, deviceIDs []string, contents []string, names map[string]string) (*Job, error) {
	f, err := flows.Get(flowName)
	if err != nil {
		return nil, fmt.Errorf("脚本读取失败: %w", err)
	}
	if varName == "" && len(f.Vars) > 0 {
		varName = f.Vars[0] // 没指定就用第一个变量槽
	}
	n := len(deviceIDs)
	if len(contents) < n {
		n = len(contents)
	}
	if n == 0 {
		return nil, fmt.Errorf("没有可派发的任务(设备或内容为空)")
	}

	m.mu.Lock()
	// 清掉这些设备上遗留的"人工接管"标记。
	// 接管标记是设备级且持久的:不清的话,某台被接管过之后,它上面**新派发**的任务
	// 会在第一步就被判定为已接管、直接暂停 —— 那台设备等于永久报废。
	// 重新派发本身就是明确的人工意图,足以解除接管。
	for _, id := range deviceIDs {
		delete(m.takeover, id)
	}
	m.seq++
	job := &Job{
		ID:      fmt.Sprintf("job-%d", m.seq),
		Flow:    flowName,
		VarName: varName,
		Created: time.Now().UnixMilli(),
		State:   JobRunning,
	}
	for i := 0; i < n; i++ {
		id := deviceIDs[i]
		nm := names[id]
		if nm == "" {
			nm = id
		}
		job.Tasks = append(job.Tasks, &Task{
			DeviceID: id, Name: nm, State: Pending,
			Content: contents[i], Tries: 0, Steps: len(f.Steps),
		})
	}
	m.jobs = append([]*Job{job}, m.jobs...)
	m.mu.Unlock()

	m.h.Logf("", "info", "▶ 任务「%s」派发 %d 台(共选 %d 台 / %d 条内容)", flowName, n, len(deviceIDs), len(contents))
	m.changed()

	for _, t := range job.Tasks {
		go m.runTask(job, t, f)
	}
	return job, nil
}

// runTask 跑一台设备的一个任务:同设备串行 + 全局限并发 + 失败重试一次。
func (m *Manager) runTask(job *Job, t *Task, f *flows.Flow) {
	// 同设备串行:这台还有别的任务在跑就先等着,绝不并发操作同一块屏幕
	l := m.lockFor(t.DeviceID)
	l.Lock()
	defer l.Unlock()

	m.sem <- struct{}{} // 全局并发闸
	defer func() { <-m.sem }()

	for t.Tries < maxTries {
		if m.jobStopped(job.ID) {
			m.set(t, Paused, "整批已停止")
			return
		}
		if m.isTakenOver(t.DeviceID) {
			m.set(t, Paused, "人工接管,已暂停")
			return
		}
		t.Tries++
		m.set(t, Running, "")

		params := map[string]string{}
		if job.VarName != "" {
			params[job.VarName] = t.Content
		}

		err := flows.Run(m.h, f, t.DeviceID, params, func(step, total int) error {
			// 每步之前的闸门:人工接管 / 整批停止 → 立刻中止
			if m.isTakenOver(t.DeviceID) {
				return fmt.Errorf("人工接管")
			}
			if m.jobStopped(job.ID) {
				return fmt.Errorf("整批已停止")
			}
			t.Step = step + 1
			m.changed()
			return nil
		})

		if err == nil {
			m.set(t, OK, "")
			m.finishIfDone(job)
			return
		}
		if m.isTakenOver(t.DeviceID) || m.jobStopped(job.ID) {
			m.set(t, Paused, err.Error())
			m.finishIfDone(job)
			return
		}
		if t.Tries < maxTries {
			// 重试前把设备拉回主页:失败往往停在半截界面,直接重跑等于从错误状态接着走
			m.h.Logf(t.DeviceID, "warn", "任务失败(%v),回主页后重试", err)
			m.h.SendCmd(t.DeviceID, &proto.Cmd{Cmd: "key", Key: 3})
			time.Sleep(2 * time.Second)
			continue
		}
		m.set(t, Fail, err.Error())
		m.finishIfDone(job)
		return
	}
}

func (m *Manager) set(t *Task, s State, errMsg string) {
	m.mu.Lock()
	t.State = s
	t.Err = errMsg
	m.mu.Unlock()
	m.changed()
}

func (m *Manager) finishIfDone(job *Job) {
	m.mu.Lock()
	done := true
	for _, t := range job.Tasks {
		if t.State == Pending || t.State == Running {
			done = false
			break
		}
	}
	if done && job.State == JobRunning {
		job.State = JobDone
	}
	ok, fail := 0, 0
	for _, t := range job.Tasks {
		switch t.State {
		case OK:
			ok++
		case Fail:
			fail++
		}
	}
	flowName, jdone := job.Flow, done
	m.mu.Unlock()
	if jdone {
		m.h.Logf("", "ok", "■ 任务「%s」结束:%d 成功 / %d 失败", flowName, ok, fail)
	}
	m.changed()
}

// TakeOver 标记某设备被人工接管 —— 该设备上正在跑的任务会在下一步前中止。
// 这是"人优先"策略的落点:人想插手,通常正是因为任务出了问题。
func (m *Manager) TakeOver(deviceID string) {
	m.mu.Lock()
	already := m.takeover[deviceID]
	m.takeover[deviceID] = true
	running := false
	for _, j := range m.jobs {
		if j.State != JobRunning {
			continue
		}
		for _, t := range j.Tasks {
			if t.DeviceID == deviceID && (t.State == Running || t.State == Pending) {
				running = true
			}
		}
	}
	m.mu.Unlock()
	if running && !already {
		m.h.Logf(deviceID, "warn", "检测到人工操作,已暂停该设备上的任务")
		m.changed()
	}
}

// Resume 解除接管,允许重跑。
func (m *Manager) Resume(deviceID string) {
	m.mu.Lock()
	delete(m.takeover, deviceID)
	m.mu.Unlock()
	m.changed()
}

func (m *Manager) isTakenOver(deviceID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.takeover[deviceID]
}

func (m *Manager) jobStopped(id string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stopped[id]
}

// Stop 停止整批。
func (m *Manager) Stop(jobID string) {
	m.mu.Lock()
	m.stopped[jobID] = true
	for _, j := range m.jobs {
		if j.ID == jobID {
			j.State = JobStopped
		}
	}
	m.mu.Unlock()
	m.changed()
}

// RetryOne 重跑某台(失败或被接管后)。
func (m *Manager) RetryOne(jobID, deviceID string) {
	m.mu.Lock()
	delete(m.takeover, deviceID)
	delete(m.stopped, jobID)
	var job *Job
	var task *Task
	for _, j := range m.jobs {
		if j.ID != jobID {
			continue
		}
		job = j
		for _, t := range j.Tasks {
			if t.DeviceID == deviceID {
				task = t
			}
		}
	}
	if job == nil || task == nil {
		m.mu.Unlock()
		return
	}
	task.State = Pending
	task.Tries = 0
	task.Err = ""
	task.Step = 0
	job.State = JobRunning
	flowName := job.Flow
	m.mu.Unlock()

	f, err := flows.Get(flowName)
	if err != nil {
		m.set(task, Fail, "脚本读取失败: "+err.Error())
		return
	}
	m.changed()
	go m.runTask(job, task, f)
}
