package core

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"autogov1/v2/protocol"
)

type queuedCommand struct {
	command Cmd
	at      time.Time
}

// commandLane 的工作数与排队数固定；同一通道保序，不在接收循环等待执行。
type commandLane struct {
	mu      sync.Mutex
	queue   []queuedCommand
	limit   int
	maxAge  time.Duration
	wake    chan struct{}
	done    chan struct{}
	ctx     context.Context
	execute func(Cmd)
	expired func(Cmd)
}

func newCommandLane(ctx context.Context, limit int, age time.Duration, execute, expired func(Cmd)) *commandLane {
	l := &commandLane{ctx: ctx, limit: limit, maxAge: age, wake: make(chan struct{}, 1), done: make(chan struct{}), execute: execute, expired: expired}
	go l.run()
	return l
}

func (l *commandLane) offer(c Cmd) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx.Err() != nil {
		return false
	}
	n := len(l.queue)
	if n > 0 {
		last := &l.queue[n-1]
		// 只合并相邻移动，不能越过按下/抬起；有回执的请求一律不合并。
		move := c.ID == "" && c.Cmd == "touch" && c.Action == 2 && last.command.ID == "" && last.command.Cmd == "touch" && last.command.Action == 2
		key := c.ID == "" && c.Cmd == "video_key" && last.command.ID == "" && last.command.Cmd == "video_key"
		lifecycle := c.ID == "" && last.command.ID == "" && c.Cmd == last.command.Cmd && (c.Cmd == "video_start" || c.Cmd == "video_stop")
		if move || key || lifecycle {
			// 保留最早排队时间，持续移动不能掩盖已经积压的输入。
			last.command = c
			return true
		}
	}
	if n >= l.limit {
		return false
	}
	l.queue = append(l.queue, queuedCommand{command: c, at: time.Now()})
	select {
	case l.wake <- struct{}{}:
	default:
	}
	return true
}

func (l *commandLane) run() {
	defer close(l.done)
	for {
		if l.ctx.Err() != nil {
			return
		}
		l.mu.Lock()
		if len(l.queue) == 0 {
			l.mu.Unlock()
			select {
			case <-l.ctx.Done():
				return
			case <-l.wake:
			}
			continue
		}
		item := l.queue[0]
		l.queue[0] = queuedCommand{}
		l.queue = l.queue[1:]
		l.mu.Unlock()
		if l.maxAge > 0 && time.Since(item.at) > l.maxAge {
			l.expired(item.command)
			continue
		}
		if l.ctx.Err() == nil {
			l.execute(item.command)
		}
	}
}

// executeAuxiliary 等待 core.Go 启动的实际工作退出；处理器不能绕过通道额度。
func executeAuxiliary(ctx *Ctx, c Cmd) {
	var workers sync.WaitGroup
	ctx.workers = &workers
	if c.ID != "" {
		ctx.complete = func(state string, ok bool, msg string, data any) {
			writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: state, OK: ok, Msg: msg, Data: data})
		}
	}
	func() {
		defer func() {
			if value := recover(); value != nil {
				log.Printf("[命令通道] %s 处理器异常(%T)", c.Cmd, value)
				if c.ID != "" {
					ctx.Reply(c.ID, false, "处理器异常", nil)
				}
			}
		}()
		if ctx.Context.Err() == nil {
			dispatch(ctx, c)
		}
	}()
	workers.Wait()
	ctx.workers = nil
	ctx.complete = nil
}

func mediaCommand(c Cmd) bool {
	switch c.Cmd {
	case "video_start", "video_stop", "video_key", "webrtc_answer", "webrtc_ice":
		return true
	}
	return false
}

func laneFull(name string) error {
	return fmt.Errorf("%s通道积压，关闭旧会话以避免执行过期指令", name)
}

// 给刚结束的原生动作少量收尾时间；不在 WS 接收线程等待，也不无限排队。
func acquireRealtime(ctx context.Context) bool {
	if actionSerial.TryLock() {
		return true
	}
	timer := time.NewTimer(100 * time.Millisecond)
	defer timer.Stop()
	tick := time.NewTicker(2 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return false
		case <-tick.C:
			if actionSerial.TryLock() {
				return true
			}
		}
	}
}
