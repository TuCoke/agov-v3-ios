package brain

import (
	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"context"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"autogov1/v2/core/workflow/engine"
)

// RunOptions 单次任务的运行选项。
type RunOptions struct {
	Principal operation.Principal
	Periodic  bool // 周期/持续:不因"无进展"中止、放宽步数上限,靠手动停止
	MaxSteps  int  // 0=按默认(周期模式用更大上限)
}

type runningTask struct {
	run    execution.Run
	cancel context.CancelFunc
	paused atomic.Bool
}

// Manager 管理每台设备当前运行的 brain 任务(一台设备同时只一个),支持停止/暂停/继续。
type Manager struct {
	active  sync.WaitGroup
	closed  bool
	Journal execution.Store
	mu      sync.Mutex
	tasks   map[string]*runningTask
}

func NewManager() *Manager { return &Manager{tasks: map[string]*runningTask{}} }

// Start 启动一个任务。log 每步打点;onDone 结束回调(带结构化结局 RunResult)。
// 一台设备已有任务在跑时返回错误(不自动顶替,更安全)。
//
// token 是发起者的凭证，原样带给远程 MCP。独立异步入口不绑定网页请求生命周期；
// 已有任务调用必须使用 StartContext，继承根任务的会话、租约与取消信号。
//
// cfg 由调用方用 PickConfig 解析好再传进来,【不在这里读全局配置】。
// 原来这里是 ConfigFromEnv() —— 那意味着整个进程只能有一个模型,
// 两个任务想用不同模型时后一个会悄悄用上前一个的配置。
func (m *Manager) Start(deviceID, goal, token string, cfg Config, opts RunOptions,
	log func(kind, msg string), onDone func(res RunResult)) error {
	return m.StartContext(context.Background(), deviceID, goal, token, cfg, opts, log, onDone)
}

// StartContext 启动受根任务管理的 AI，不能重建空白上下文丢失执行权。
// 完成回调只在桥接器、控制会话和运行占位均收尾后触发。
func (m *Manager) StartContext(parent context.Context, deviceID, goal, token string, cfg Config, opts RunOptions,
	log func(kind, msg string), onDone func(res RunResult)) error {
	if parent == nil {
		return fmt.Errorf("AI运行缺少任务上下文")
	}
	if err := parent.Err(); err != nil {
		return err
	}
	if lease, ok := execution.DispatchLeaseFromContext(parent); ok && (lease.DeviceID != deviceID || lease.TenantID != opts.Principal.TenantID) {
		return fmt.Errorf("AI运行与继承的设备执行权不一致")
	}
	if run, ok := execution.RunFromContext(parent); ok && run.TenantID != opts.Principal.TenantID {
		return fmt.Errorf("AI运行与根任务租户不一致")
	}
	if log == nil {
		log = func(string, string) {}
	}

	if cfg.APIKey == "" || cfg.BaseURL == "" || cfg.Model == "" {
		return fmt.Errorf("模型配置不完整(接口地址/模型名/API Key 缺一不可)")
	}
	if cfg.MCPURL == "" {
		cfg.MCPURL = ConfigFromEnv().MCPURL
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return fmt.Errorf("AI执行器正在关闭")
	}
	if _, exists := m.tasks[deviceID]; exists {
		m.mu.Unlock()
		return fmt.Errorf("该设备已有任务在执行,请先停止")
	}
	ctx, cancel := context.WithCancel(parent)
	t := &runningTask{cancel: cancel}
	if err := m.createRun(t, deviceID, goal, cfg, opts); err != nil {
		cancel()
		m.mu.Unlock()
		return err
	}
	m.tasks[deviceID] = t
	ctx = operation.WithPrincipal(ctx, opts.Principal)
	// AI 子运行单独记账，但设备命令继续关联实际领取租约的根任务。
	if _, inherited := execution.RunFromContext(ctx); !inherited {
		ctx = execution.WithRun(ctx, opts.Principal.TenantID, t.run.ID)
	}
	m.active.Add(1)
	m.mu.Unlock()
	go func() {
		defer m.active.Done()
		res := RunResult{Outcome: OutcomeSetupFailed, SuccessBy: "none"}
		defer func() {
			if value := recover(); value != nil {
				buf := make([]byte, 8192)
				buf = buf[:runtime.Stack(buf, false)]
				log("err", fmt.Sprintf("任务内部崩溃: %v\n%s", value, buf))
				res = RunResult{Outcome: OutcomeCrashed, Err: fmt.Errorf("任务内部错误: %v", value), SuccessBy: "none"}
			}
			cancel()
			if err := m.finishRun(t, res); err != nil {
				res = RunResult{Outcome: OutcomeSetupFailed, Err: fmt.Errorf("%w: 运行结果保存失败，需要核对", devices.ErrExecutionUnknown), SuccessBy: "none"}
			}
			m.mu.Lock()
			if m.tasks[deviceID] == t {
				delete(m.tasks, deviceID)
			}
			m.mu.Unlock()
			// executeTask 的清理已完成，调用方此时才可以收尾根任务或启动下一任务。
			if onDone != nil {
				// 回调属于入口逻辑；回调异常也不能拖垮其他设备的任务。
				func() {
					defer func() {
						if value := recover(); value != nil {
							log("err", fmt.Sprintf("AI完成通知异常: %v", value))
						}
					}()
					onDone(res)
				}()
			}
		}()
		res = m.executeTask(ctx, t, deviceID, goal, token, cfg, opts, log)
	}()
	return nil
}

func (m *Manager) executeTask(ctx context.Context, task *runningTask, deviceID, goal, token string, cfg Config, opts RunOptions,
	log func(string, string)) RunResult {
	if err := m.startRun(task); err != nil {
		return RunResult{Outcome: OutcomeSetupFailed, Err: fmt.Errorf("运行领取保存失败: %w", err), SuccessBy: "none"}
	}
	executionCtx, bridge, release, err := openExecutionBridge(ctx, cfg.MCPURL, token, deviceID)
	if err != nil {
		return RunResult{Outcome: OutcomeSetupFailed, Err: err, SuccessBy: "none"}
	}
	defer release()
	defer bridge.Close()
	model := NewOpenAIClient(cfg.BaseURL, cfg.APIKey, cfg.Model)
	b := New(cfg, model, bridge, log)
	b.MaxSteps = pickSteps(opts, cfg)
	_ = b.RunControlled(executionCtx, Task{Goal: goal, DeviceID: deviceID}, opts,
		func() bool { return task.paused.Load() })
	return b.lastResult
}

func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	m.closed = true
	for _, task := range m.tasks {
		task.cancel()
	}
	m.mu.Unlock()
	done := make(chan struct{})
	go func() { m.active.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Running 返回当前有任务在跑的设备 id。
//
// 给前端【刷新后恢复状态】用:控制台的运行状态本来只存在浏览器的 useState 里,
// 一刷新就回到 idle,而后端任务还在跑 —— 于是停止按钮被 disabled 锁死,
// 眼看着它一直调模型却点不了停。真相只有服务端知道,得能问出来。
func (m *Manager) Running() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.tasks))
	for id := range m.tasks {
		ids = append(ids, id)
	}
	sort.Strings(ids) // 顺序稳定,免得前端列表每次刷新都跳
	return ids
}

// StopAll 停掉所有设备上的任务,返回停了几个。
//
// 存在的意义是【不依赖前端状态】的兜底闸门:哪怕浏览器那边什么都不知道
// (刷新过、换了标签页、setState 丢了),这一下也能把全部任务掐掉。
func (m *Manager) StopAll() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, t := range m.tasks {
		t.cancel()
		n++
	}
	// 不在这里 delete:每个任务的 goroutine 结束时会自己清理并回调 onDone,
	// 提前删掉的话那次回调就找不到自己的条目,状态反而对不上。
	return n
}

// Stop 停止某设备的任务。返回是否有任务被停。
func (m *Manager) Stop(deviceID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tasks[deviceID]; ok {
		t.cancel()
		return true
	}
	return false
}

// Pause 暂停/继续某设备的任务。返回是否有任务。
func (m *Manager) Pause(deviceID string, paused bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tasks[deviceID]; ok {
		t.paused.Store(paused)
		return true
	}
	return false
}

// RunOnce 同步跑一次任务,返回【成功执行过的动作轨迹】(供 B 编译成可复用 flow)。
//
// 和 Manager.Start 的区别:Start 是给交互式对话用的(异步、可停/可暂停、状态进 Manager);
// RunOnce 是给"学习"用的(同步、跑完就拿轨迹去编译入库)。共用同一套 brain 循环。
// 自带 panic 兜底 —— 一次学习崩了不该拖垮发起它的那条派发/请求。
func RunOnce(ctx context.Context, cfg Config, token, deviceID, goal string, opts RunOptions,
	log func(kind, msg string)) (trace []flows.TraceStep, err error) {
	trace, result := RunOnceResult(ctx, cfg, token, deviceID, goal, opts, log)
	return trace, result.Err
}

// RunOnceResult 保留学习任务的结构化结局，调用方不能将模型结束直接登记为已验证成功。
func RunOnceResult(ctx context.Context, cfg Config, token, deviceID, goal string, opts RunOptions,
	log func(kind, msg string)) (trace []flows.TraceStep, result RunResult) {
	if log == nil {
		log = func(string, string) {}
	}
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 8192)
			buf = buf[:runtime.Stack(buf, false)]
			log("err", fmt.Sprintf("⚠️ 学习任务内部崩溃(已兜住): %v\n%s", r, buf))
			result = RunResult{Outcome: OutcomeCrashed, Err: fmt.Errorf("学习任务内部错误: %v", r), SuccessBy: "none"}
		}
	}()
	if cfg.MCPURL == "" {
		cfg.MCPURL = ConfigFromEnv().MCPURL
	}
	executionCtx, bridge, release, e := openExecutionBridge(ctx, cfg.MCPURL, token, deviceID)
	if e != nil {
		return nil, RunResult{Outcome: OutcomeSetupFailed, Err: e, SuccessBy: "none"}
	}
	defer release()
	defer bridge.Close()
	model := NewOpenAIClient(cfg.BaseURL, cfg.APIKey, cfg.Model)
	b := New(cfg, model, bridge, log)
	b.MaxSteps = pickSteps(opts, cfg)
	_ = b.RunControlled(executionCtx, Task{Goal: goal, DeviceID: deviceID}, opts, nil)
	return b.lastTrace, b.lastResult
}

func pickSteps(opts RunOptions, cfg Config) int {
	if opts.MaxSteps > 0 {
		return opts.MaxSteps
	}
	if opts.Periodic {
		return 1000 // 周期模式:很高上限,靠手动停
	}
	if cfg.MaxSteps > 0 {
		return cfg.MaxSteps
	}
	return 15
}
