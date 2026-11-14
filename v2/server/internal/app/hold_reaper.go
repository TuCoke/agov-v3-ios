package app

import (
	"context"
	"log"
	"time"
)

// startHoldReaper 兜底回收"未核对"的设备锁。
//
// 【为什么需要这条后台任务】
// 正常路径上，任务结束（FinishDispatch）和控制会话结束（ReleaseControlLease）
// 会把该任务自己留下的锁释放掉。但有几种情况没人收尾：
//
//	· 进程重启/崩溃，在途任务的收尾代码根本没跑到
//	· MCP 工具调用（tools=agent）这类短命令没有"任务结束"事件
//	· 调用方超时断开，命令回执永远不回来
//
// 这些残留会让设备一直停在 unknown，之后每条命令都返回
// execution_resource_unavailable —— 线上就是这么"越用越锁"的。
//
// 【只回收 unknown，且要过冷却期】pending 可能真的还在途；90 秒足够覆盖
// 正常命令的往返，也不会把刚出问题、正准备人工核对的记录抢走。
func startHoldReaper(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				reapCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				n, err := db.ReapUnknownHolds(reapCtx, 90*time.Second)
				cancel()
				switch {
				case err != nil:
					log.Printf("[hold] 回收未核对设备锁失败: %v", err)
				case n > 0:
					log.Printf("[hold] 已回收 %d 条超时未核对的设备锁（90s 冷却）", n)
				}
			}
		}
	}()
	return done
}
