package core

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"autogov1/v2/agent/kernel"
	"autogov1/v2/protocol"
)

var journalOnce sync.Once
var localJournal *kernel.Journal
var journalError error

// 原生动作不能强杀；跨重连也必须等待旧处理器确实结束。
var actionSerial sync.Mutex

func executionJournal() (*kernel.Journal, error) {
	journalOnce.Do(func() {
		localJournal, journalError = kernel.Open(filepath.Join(filepath.Dir(endpointsFile()), "execution-journal"))
		if journalError == nil {
			journalError = localJournal.Prune(time.Now().Add(-24 * time.Hour))
		}
	})
	return localJournal, journalError
}

func registeredCommands() []string {
	names := []string{"command_cancel", "command_result"}
	for name := range registry {
		names = append(names, name)
	}
	return protocol.NormalizeCommands(names)
}

func writeReceipt(ctx *Ctx, r protocol.CommandReceipt) {
	_ = ctx.Conn.WriteJSON(map[string]any{"type": "op_result", "deviceId": ctx.ID, "id": r.ID, "ok": r.OK, "msg": r.Msg, "data": r.Data, "state": r.State})
}

// Reply 是所有命令结果的出口，持久化结束后才向云端报告返回。
func (ctx *Ctx) Reply(id string, ok bool, msg string, data any) {
	if ctx.complete != nil {
		ctx.complete("returned", ok, msg, data)
		return
	}
	writeReceipt(ctx, protocol.CommandReceipt{ID: id, State: "returned", OK: ok, Msg: msg, Data: data})
}

// ReplyUnknown 用于动作已开始但无法确认是否完成的场景，不能伪称确定失败并自动重试。
func (ctx *Ctx) ReplyUnknown(id, msg string, data any) {
	if ctx.complete != nil {
		ctx.complete("unknown", false, msg, data)
		return
	}
	writeReceipt(ctx, protocol.CommandReceipt{ID: id, State: "unknown", OK: false, Msg: msg, Data: data})
}

// Go 统一捕获异步命令异常，避免一个处理器使整个 Agent 退出。
func Go(ctx *Ctx, f func()) {
	if ctx.workers != nil {
		ctx.workers.Add(1)
	}
	go func() {
		if ctx.workers != nil {
			defer ctx.workers.Done()
		}
		defer func() {
			if recover() != nil {
				ctx.unknown("设备处理器异常，效果待核对")
			}
		}()
		if ctx.Context != nil && ctx.Context.Err() != nil {
			ctx.Reply("", false, "原会话已结束，命令未开始", nil)
			return
		}
		f()
	}()
}

func (ctx *Ctx) unknown(msg string) {
	if ctx.complete != nil {
		ctx.complete("unknown", false, msg, nil)
	}
}

func executeRecorded(base *Ctx, journal *kernel.Journal, c Cmd) {
	actionSerial.Lock()
	defer actionSerial.Unlock()
	if c.Fence > 0 && base.Context.Err() == nil && (c.DeadlineAt <= 0 || time.Now().UnixMilli() < c.DeadlineAt) {
		if err := journal.AcceptFence(c.Fence, c.ID); err != nil {
			if receipt, cancelErr := journal.Cancel(c.ID); cancelErr == nil {
				receipt.Msg = "写入栅栏已失效或不可持久保存，动作未开始"
				writeReceipt(base, receipt)
			}
			return
		}
	}
	if base.Context.Err() != nil || (c.DeadlineAt > 0 && time.Now().UnixMilli() >= c.DeadlineAt) {
		r, err := journal.Cancel(c.ID)
		if err == nil {
			writeReceipt(base, r)
		}
		return
	}
	started, err := journal.Start(c.ID)
	if err != nil {
		writeReceipt(base, protocol.CommandReceipt{ID: c.ID, State: "unknown", Msg: "设备执行日志不可写，未启动动作"})
		return
	}
	if !started {
		r, err := journal.Result(c.ID)
		if err == nil {
			writeReceipt(base, r)
		}
		return
	}
	ctx := *base
	var workers sync.WaitGroup
	ctx.workers = &workers
	done := make(chan struct{})
	var once sync.Once
	ctx.complete = func(state string, ok bool, msg string, data any) {
		once.Do(func() {
			defer close(done)
			r, err := journal.Complete(c.ID, state, ok, msg, data)
			if err != nil {
				r = protocol.CommandReceipt{ID: c.ID, State: "unknown", Msg: "设备已执行但结果无法落盘，需核对"}
			}
			writeReceipt(base, r)
		})
	}
	func() {
		defer func() {
			if value := recover(); value != nil {
				ctx.unknown(fmt.Sprintf("命令处理异常(%T)，需核对效果", value))
			}
		}()
		dispatch(&ctx, c)
	}()
	// 取消只停止后续执行；已进入原生函数的动作仍要等待真实回执，不能提前释放串行锁。
	<-done
	workers.Wait()
}
