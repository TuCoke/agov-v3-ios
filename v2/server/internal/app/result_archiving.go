package app

import (
	"context"
	"log"
	"time"
)

// startResultArchiving 只读取持久运行日志更新数据库成果，不持有设备会话、不重放手机动作。
func startResultArchiving(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				work, cancel := context.WithTimeout(ctx, 10*time.Second)
				err := db.ProjectResultReports(work)
				cancel()
				if err != nil && ctx.Err() == nil {
					log.Printf("成果归档更新暂未完成，稍后重试: %v", err)
				}
			}
		}
	}()
	return done
}
