package brain

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"autogov1/server/flows"
)

// RunOptions 单次任务的运行选项。
type RunOptions struct {
	Periodic bool // 周期/持续:不因"无进展"中止、放宽步数上限,靠手动停止
	MaxSteps int  // 0=按默认(周期模式用更大上限)
}

type runningTask struct {
	cancel context.CancelFunc
	paused atomic.Bool
}

// Manager 管理每台设备当前运行的 brain 任务(一台设备同时只一个),支持停止/暂停/继续。
type Manager struct {
	mu    sync.Mutex
	tasks map[string]*runningTask
}

func NewManager() *Manager { return &Manager{tasks: map[string]*runningTask{}} }

// Start 启动一个任务。log 每步打点;onDone 结束回调(带结构化结局 RunResult)。
// 一台设备已有任务在跑时返回错误(不自动顶替,更安全)。
//
// token 是发起者的凭证,原样带给 MCP —— 任务跑在自己的 goroutine 里,
// 用的是 context.Background()(它得活过发起它的那个请求),身份不会自己跟过来,
// 必须显式传。传空 = 匿名,只在本地开发说得通。
//
// cfg 由调用方用 PickConfig 解析好再传进来,【不在这里读全局配置】。
// 原来这里是 ConfigFromEnv() —— 那意味着整个进程只能有一个模型,
// 两个任务想用不同模型时后一个会悄悄用上前一个的配置。
func (m *Manager) Start(deviceID, goal, token string, cfg Config, opts RunOptions,
	log func(kind, msg string), onDone func(res RunResult)) error {

	if cfg.APIKey == "" || cfg.BaseURL == "" || cfg.Model == "" {
		return fmt.Errorf("模型配置不完整(接口地址/模型名/API Key 缺一不可)")
	}
	if cfg.MCPURL == "" {
		cfg.MCPURL = ConfigFromEnv().MCPURL
	}

	m.mu.Lock()
	if _, exists := m.tasks[deviceID]; exists {
		m.mu.Unlock()
		return fmt.Errorf("该设备已有任务在执行,请先停止")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t := &runningTask{cancel: cancel}
	m.tasks[deviceID] = t
	m.mu.Unlock()

	go func() {
		// 【绝不能让一个任务的 panic 拖垮整个服务进程】——它会带走所有设备/别的用户,
		// systemd 再拉起,表现成"服务每隔几分钟 502 一次"的崩溃循环(踩过)。
		// 兜住 panic:打印栈(定位真因)、清理占位、当作失败收场,服务照常活着。
		defer func() {
			if r := recover(); r != nil {
				buf := make([]byte, 8192)
				buf = buf[:runtime.Stack(buf, false)]
				log("err", fmt.Sprintf("⚠️ 任务内部崩溃(已兜住,服务不受影响): %v\n%s", r, buf))
				m.mu.Lock()
				delete(m.tasks, deviceID)
				m.mu.Unlock()
				onDone(RunResult{Outcome: OutcomeCrashed,
					Err: fmt.Errorf("任务内部错误: %v", r), SuccessBy: "none"})
			}
		}()

		// res 是这趟的结构化结局。RunControlled 内部把它攒在 Brain.lastResult 上
		// (和 lastTrace 同一套路,见 orchestrator),这里事后取出来 —— 从而不必改
		// RunControlled 的返回签名。连 MCP 都没连上时循环根本没跑,单独造一个结局。
		var res RunResult
		bridge, err := NewMCPBridge(ctx, cfg.MCPURL, token)
		if err != nil {
			res = RunResult{Outcome: OutcomeSetupFailed, Err: err, SuccessBy: "none"}
		} else {
			model := NewOpenAIClient(cfg.BaseURL, cfg.APIKey, cfg.Model)
			b := New(cfg, model, bridge, log)
			b.MaxSteps = pickSteps(opts, cfg)
			// 返回的 error 已被 lastResult.Err 收下,这里只认 lastResult:
			// 它连"被停止/超步数/打转"都分得清,而 error 分不清。
			_ = b.RunControlled(ctx, Task{Goal: goal, DeviceID: deviceID}, opts,
				func() bool { return t.paused.Load() })
			res = b.lastResult
			bridge.Close()
		}

		m.mu.Lock()
		delete(m.tasks, deviceID)
		m.mu.Unlock()

		onDone(res)
	}()
	return nil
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
	if log == nil {
		log = func(string, string) {}
	}
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 8192)
			buf = buf[:runtime.Stack(buf, false)]
			log("err", fmt.Sprintf("⚠️ 学习任务内部崩溃(已兜住): %v\n%s", r, buf))
			err = fmt.Errorf("学习任务内部错误: %v", r)
		}
	}()
	if cfg.MCPURL == "" {
		cfg.MCPURL = ConfigFromEnv().MCPURL
	}
	bridge, e := NewMCPBridge(ctx, cfg.MCPURL, token)
	if e != nil {
		return nil, e
	}
	defer bridge.Close()
	model := NewOpenAIClient(cfg.BaseURL, cfg.APIKey, cfg.Model)
	b := New(cfg, model, bridge, log)
	b.MaxSteps = pickSteps(opts, cfg)
	rerr := b.RunControlled(ctx, Task{Goal: goal, DeviceID: deviceID}, opts, nil)
	return b.lastTrace, rerr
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
