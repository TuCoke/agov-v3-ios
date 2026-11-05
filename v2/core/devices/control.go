// Package devices 维护设备运行时控制权，不实现具体平台动作。
package devices

import (
	"context"
	"crypto/rand"
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrControlBusy = errors.New("设备控制权尚未释放")
var ErrControlClosed = errors.New("设备控制服务已关闭")

type ControlSession struct {
	ID        string `json:"id"`
	RunID     string `json:"runId,omitempty"`
	DeviceID  string `json:"deviceId"`
	TenantID  string `json:"-"`
	Owner     string `json:"owner"`
	Mode      string `json:"mode"`
	CreatedAt int64  `json:"createdAt"`
}
type entry struct {
	session    ControlSession
	cancel     context.CancelFunc
	timer      *time.Timer
	calls      int
	generation uint64
	end        bool
}
type sessionKey struct {
	controller *Controller
	device     string
}

// Controller 为同一进程内所有流程、工具与人工入口共用。取消旧会话后必须等执行器退出，不能立刻抢占。
type Controller struct {
	// BeforeAcquire 在认领后、返回控制权前检查持久隔离；人工控制不隐式解除隔离。
	BeforeAcquire   func(context.Context, string, string) error
	mu              sync.Mutex
	current         map[string]*entry
	changed         chan struct{}
	closed          bool
	blocked         map[string]uint64
	blockGeneration uint64
}

func NewController() *Controller {
	return &Controller{current: map[string]*entry{}, changed: make(chan struct{}), blocked: map[string]uint64{}}
}

// Block 在持久化失败时仍保持进程内保护；不取消必要的人工检查会话。
func (c *Controller) Block(device string) uint64 {
	_, version := c.BlockWithPrevious(device)
	return version
}

func (c *Controller) BlockWithPrevious(device string) (uint64, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	previous := c.blocked[device]
	c.blockGeneration++
	c.blocked[device] = c.blockGeneration
	c.notify()
	return previous, c.blockGeneration
}

func (c *Controller) BlockVersion(device string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.blocked[device]
}

// ClearBlockVersion 防止较早的人工核对或迟到通知清除更新的不确定动作。
func (c *Controller) ClearBlockVersion(device string, version uint64) bool {
	return c.RestoreBlockVersion(device, version, 0)
}

func (c *Controller) RestoreBlockVersion(device string, version, previous uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.blocked[device] != version {
		return false
	}
	if previous == 0 {
		delete(c.blocked, device)
	} else {
		c.blocked[device] = previous
	}
	c.notify()
	return true
}
func newSessionID() string    { return "cs" + rand.Text() }
func (c *Controller) notify() { close(c.changed); c.changed = make(chan struct{}) }

// Acquire 在函数返回的 release 被调用前独占设备，ctx 取消会通知执行器但不会提前释放控制权。
func (c *Controller) Acquire(ctx context.Context, device, tenant, owner, mode string) (context.Context, func(), error) {
	return c.acquire(ctx, ctx, device, tenant, owner, mode)
}

// AcquireWithin 只限制排队时间，不把短排队超时误用为整个工具的执行时限。
func (c *Controller) AcquireWithin(ctx context.Context, device, tenant, owner, mode string, wait time.Duration) (context.Context, func(), error) {
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	return c.acquire(ctx, waitCtx, device, tenant, owner, mode)
}

func (c *Controller) acquire(ctx, waitCtx context.Context, device, tenant, owner, mode string) (context.Context, func(), error) {
	if device == "" || owner == "" || mode == "manual" {
		return nil, nil, ErrControlBusy
	}
	for {
		if err := waitCtx.Err(); err != nil {
			return nil, nil, err
		}
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return nil, nil, ErrControlClosed
		}
		active := c.current[device]
		if c.blocked[device] != 0 {
			c.mu.Unlock()
			return nil, nil, ErrDeviceHeld
		}
		if active != nil && ctx.Value(sessionKey{c, device}) == active.session.ID {
			c.mu.Unlock()
			if active.session.TenantID != tenant {
				return nil, nil, ErrControlBusy
			}
			return ctx, func() {}, nil
		}
		if active == nil {
			child, cancel := context.WithCancel(ctx)
			e := &entry{session: ControlSession{ID: "cs" + rand.Text(), RunID: sessionRunID(ctx, tenant), DeviceID: device, TenantID: tenant, Owner: owner, Mode: mode, CreatedAt: time.Now().UnixMilli()}, cancel: cancel}
			c.current[device] = e
			c.notify()
			c.mu.Unlock()
			var once sync.Once
			release := func() {
				once.Do(func() {
					cancel()
					c.mu.Lock()
					if c.current[device] == e {
						delete(c.current, device)
						c.notify()
					}
					c.mu.Unlock()
				})
			}
			if c.BeforeAcquire != nil {
				if err := c.BeforeAcquire(waitCtx, tenant, device); err != nil {
					release()
					return nil, nil, err
				}
			}
			return context.WithValue(child, sessionKey{c, device}, e.session.ID), release, nil
		}
		changed := c.changed
		c.mu.Unlock()
		select {
		case <-waitCtx.Done():
			return nil, nil, waitCtx.Err()
		case <-changed:
		}
	}
}

func (c *Controller) Owns(ctx context.Context, device string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	active := c.current[device]
	return active != nil && ctx.Value(sessionKey{c, device}) == active.session.ID
}

// OwnedSession 只读取与可信上下文绑定的会话，不能凭用户提供的会话标识取得控制权。
func (c *Controller) OwnedSession(ctx context.Context, device string) (ControlSession, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	active := c.current[device]
	if active == nil || ctx.Value(sessionKey{c, device}) != active.session.ID {
		return ControlSession{}, false
	}
	return active.session, true
}

// CancelSession 仅通知指定代次停止，不能提前删除仍在原生执行中的控制会话。
// ResetDevice 作废某台设备上的控制会话。设备重连/连接被替换时调用:
// 旧会话属于旧连接,留着只会在后台继续续租,把设备的写入权永久占住。
func (c *Controller) ResetDevice(device string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.current[device]
	if e == nil {
		return
	}
	e.cancel()
	if e.timer != nil {
		e.timer.Stop()
	}
	delete(c.current, device)
	c.notify()
}

func (c *Controller) CancelSession(device, id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if active := c.current[device]; active != nil && active.session.ID == id {
		active.cancel()
		if active.session.Mode == "manual" {
			active.end = true
			if active.calls == 0 {
				if active.timer != nil {
					active.timer.Stop()
				}
				delete(c.current, device)
				c.notify()
			}
		}
	}
}

func (c *Controller) Sessions() []ControlSession {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]ControlSession, 0, len(c.current))
	for _, e := range c.current {
		out = append(out, e.session)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DeviceID < out[j].DeviceID })
	return out
}
func (c *Controller) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	for _, e := range c.current {
		e.cancel()
		if e.timer != nil {
			e.timer.Stop()
		}
	}
	c.current = map[string]*entry{}
	c.notify()
}
