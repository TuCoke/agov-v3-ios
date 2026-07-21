package brain

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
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

// Start 启动一个任务。log 每步打点;onDone 结束回调(ok, 收尾说明)。
// 一台设备已有任务在跑时返回错误(不自动顶替,更安全)。
func (m *Manager) Start(deviceID, goal string, opts RunOptions,
	log func(kind, msg string), onDone func(ok bool, msg string)) error {

	cfg := ConfigFromEnv()
	if cfg.APIKey == "" || cfg.BaseURL == "" || cfg.Model == "" {
		return fmt.Errorf("MCP 执行未启用(缺 LLM_API_KEY/BASE_URL/MODEL)")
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
		var runErr error
		bridge, err := NewMCPBridge(ctx, cfg.MCPURL)
		if err != nil {
			runErr = err
		} else {
			model := NewOpenAIClient(cfg.BaseURL, cfg.APIKey, cfg.Model)
			b := New(cfg, model, bridge, log)
			b.MaxSteps = pickSteps(opts, cfg)
			runErr = b.RunControlled(ctx, Task{Goal: goal, DeviceID: deviceID}, opts,
				func() bool { return t.paused.Load() })
			bridge.Close()
		}

		m.mu.Lock()
		delete(m.tasks, deviceID)
		m.mu.Unlock()

		switch {
		case ctx.Err() != nil:
			onDone(false, "已停止")
		case runErr != nil:
			onDone(false, runErr.Error())
		default:
			onDone(true, "执行完成")
		}
	}()
	return nil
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
