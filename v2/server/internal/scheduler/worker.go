// Package scheduler 负责定时触发的有界并发和生命周期，存储认领及业务授权由装配方提供。
package scheduler

import (
	"context"
	"sync"
	"time"
)

type Job struct {
	TenantID string
	ID       string
	Token    string
	Execute  func(context.Context)
}
type Source func(context.Context, int) ([]Job, error)
type activeJob struct {
	token  string
	cancel context.CancelFunc
}
type Worker struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	active sync.WaitGroup
	slots  chan struct{}
	mu     sync.Mutex
	runs   map[string]activeJob
	source Source
}

func Start(source Source, concurrency int) *Worker {
	if concurrency < 1 {
		concurrency = 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := &Worker{ctx: ctx, cancel: cancel, done: make(chan struct{}), slots: make(chan struct{}, concurrency), runs: map[string]activeJob{}, source: source}
	go w.loop()
	return w
}
func (w *Worker) loop() {
	defer close(w.done)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-w.ctx.Done():
			w.active.Wait()
			return
		case <-ticker.C:
		}
		capacity := cap(w.slots) - len(w.slots)
		if capacity == 0 {
			continue
		}
		jobs, err := w.source(w.ctx, capacity)
		if err != nil {
			continue
		}
		for _, job := range jobs {
			if w.ctx.Err() != nil {
				break
			}
			if job.Execute == nil {
				continue
			}
			key := job.TenantID + "\x00" + job.ID
			ctx, cancel := context.WithCancel(w.ctx)
			w.mu.Lock()
			_, exists := w.runs[key]
			if !exists {
				w.runs[key] = activeJob{job.Token, cancel}
			}
			w.mu.Unlock()
			if exists {
				cancel()
				continue
			}
			w.slots <- struct{}{}
			w.active.Add(1)
			go func(job Job) {
				defer func() {
					_ = recover()
					cancel()
					w.mu.Lock()
					if current := w.runs[key]; current.token == job.Token {
						delete(w.runs, key)
					}
					w.mu.Unlock()
					<-w.slots
					w.active.Done()
				}()
				job.Execute(ctx)
			}(job)
		}
	}
}
func (w *Worker) Cancel(tenant, id string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if job, ok := w.runs[tenant+"\x00"+id]; ok {
		job.cancel()
	}
}
func (w *Worker) Shutdown(ctx context.Context) error {
	w.cancel()
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
