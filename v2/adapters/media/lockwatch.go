package webrtc

import (
	"log"
	"runtime"
	"sync/atomic"
	"time"
)

// dsLock 是 deviceStream.mu 的加锁入口,抢不到锁时把【现场】打进日志。
//
// 【为什么需要它】媒体网关卡死过一次:所有 subscribe 停在 ds.mu 上,
// 但从协程栈里看不到"谁持有它"(持锁者往往阻塞在别处,栈里没有 Lock 帧)。
// 靠读代码猜了两轮都没定论,所以用 TryLock 把"抢不到"这一刻的完整栈抓下来 ——
// 持有者一定在里面,不用再猜。
//
// 只在抢不到时打一次全栈(用 flag 去重),不影响正常路径的性能。
var dsLockStacks int32

func dsLock(ds *deviceStream) {
	if ds.mu.TryLock() {
		return
	}
	// 短暂争锁属于正常并发，只有等待超过三秒才异步抓栈。
	// 不能在 RTP 热路径一次 TryLock 失败就同步导出全部协程。
	start := time.Now()
	timer := time.AfterFunc(3*time.Second, func() {
		if atomic.AddInt32(&dsLockStacks, 1) <= 2 {
			buf := make([]byte, 1<<20)
			n := runtime.Stack(buf, true)
			log.Printf("[诊断] 媒体锁等待超过三秒(设备 %s):\n%s", ds.deviceID, buf[:n])
		}
	})
	ds.mu.Lock()
	timer.Stop()
	if d := time.Since(start); d > 3*time.Second {
		log.Printf("[诊断] ds.mu 等了 %v 才拿到(设备 %s)", d.Round(time.Millisecond), ds.deviceID)
	}
}
