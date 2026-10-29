package devices

import (
	"context"
	"sync"
	"time"
)

// Manual 原子取得一组设备的人工控制权。取消旧自动会话后，必须等它退出才能发送。
// release 表示本次发送已退出，随后开始计算空闲时间，不会在网络写入期间提前过期。
func (c *Controller) Manual(ctx context.Context, devices []string, tenant, owner string, idle time.Duration) (func(), error) {
	if owner == "" || idle <= 0 {
		return nil, ErrControlBusy
	}
	unique := map[string]bool{}
	for _, device := range devices {
		if device != "" {
			unique[device] = true
		}
	}
	if len(unique) == 0 {
		return nil, ErrControlBusy
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return nil, ErrControlClosed
		}
		blocked := false
		for device := range unique {
			if active := c.current[device]; active != nil {
				if active.session.Mode == "manual" && active.session.Owner == owner && active.session.TenantID == tenant && !active.end {
					continue
				}
				blocked = true
				if active.session.Mode != "manual" {
					active.cancel()
				}
			}
		}
		if !blocked {
			claimed := map[string]*entry{}
			for device := range unique {
				e := c.current[device]
				if e == nil {
					e = &entry{session: ControlSession{ID: newSessionID(), DeviceID: device, TenantID: tenant, Owner: owner, Mode: "manual", CreatedAt: time.Now().UnixMilli()}, cancel: func() {}}
					c.current[device] = e
				}
				if e.timer != nil {
					e.timer.Stop()
				}
				e.generation++
				e.calls++
				e.end = false
				claimed[device] = e
			}
			c.notify()
			c.mu.Unlock()
			var once sync.Once
			return func() {
				once.Do(func() {
					c.mu.Lock()
					defer c.mu.Unlock()
					for device, e := range claimed {
						if c.current[device] != e {
							continue
						}
						e.calls--
						if e.calls > 0 {
							continue
						}
						if e.end {
							delete(c.current, device)
							c.notify()
							continue
						}
						generation := e.generation
						e.timer = time.AfterFunc(idle, func() {
							c.mu.Lock()
							defer c.mu.Unlock()
							if c.current[device] == e && e.calls == 0 && e.generation == generation {
								delete(c.current, device)
								c.notify()
							}
						})
					}
				})
			}, nil
		}
		changed := c.changed
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		}
	}
}

func (c *Controller) EndManual(device, owner string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.current[device]; e != nil && e.session.Mode == "manual" && e.session.Owner == owner {
		e.end = true
		if e.calls == 0 {
			if e.timer != nil {
				e.timer.Stop()
			}
			delete(c.current, device)
			c.notify()
		}
	}
}

// ManualContext 只将当前持有的人工会话绑定到操作上下文，不能凭客户端参数伪造控制权。
func (c *Controller) ManualContext(ctx context.Context, device, tenant, owner string) (context.Context, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.current[device]
	if e == nil || e.calls < 1 || e.session.Mode != "manual" || e.session.Owner != owner || e.session.TenantID != tenant {
		return nil, ErrControlBusy
	}
	return context.WithValue(ctx, sessionKey{c, device}, e.session.ID), nil
}
