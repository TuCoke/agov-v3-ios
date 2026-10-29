package app

import (
	"context"
	"log"
	"time"
)

func startArtifactRetention(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			for {
				batchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				removed, err := artifacts.Sweep(batchCtx, time.Now())
				cancel()
				if err != nil {
					if ctx.Err() == nil {
						log.Print("过期执行证据清理未完成，将在下一轮重试")
					}
					break
				}
				if removed < 100 {
					break
				}
			}
			orphanCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			if err := db.SweepOrphanArtifactBlobs(orphanCtx); err != nil && ctx.Err() == nil {
				log.Print("共享证据孤儿清理未完成，将在下一轮重试")
			}
			cancel()
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return done
}
