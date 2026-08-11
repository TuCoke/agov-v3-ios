package commands

import (
	"runtime/debug"
	"sync"
	"time"
)

// recogMu 保证同一时刻只有【一个】识别在跑(找图/找色/OCR/YOLO/比色…)。
//
// 原来是"容量 2 的丢弃闸",但多路识别【并发】会把 agent 撞崩:
//   - native 层(ppocr/opencv/ncnn)并发调用不安全;
//   - 两条识别管线各持一帧(1440×3200 RGBA≈18MB)+ 各自工作缓冲,峰值内存翻倍,易被系统 OOM 杀。
//
// 典型触发:后台弹窗守卫每 ~1.5s OCR 一次,同时主流程也 OCR → 两路并发 → 崩。
//
// 改成【阻塞互斥】:并发的识别请求排队等待(不丢步、不并发),峰值内存只 1 帧。
// 调用方多是自循环/顺序发起,不会堆积;真高频也是有序排队而非拖垮/崩溃。
var recogMu sync.Mutex

// lastFree 上次把空闲内存还给系统的时刻(节流用;仅在持 recogMu 时读写,无需额外锁)。
var lastFree time.Time

// acquireFind 阻塞直到拿到唯一识别名额;永远返回 true(不再丢弃)。
// 保留 bool 返回是为了不改各命令的调用点(if !acquireFind(){...} 分支现在恒不触发)。
func acquireFind() bool { recogMu.Lock(); return true }

// releaseFind 释放识别名额,并【及时把空闲内存还给系统】。
//
// 为什么在这里还内存:识别峰值内存大(整帧 RGB≈14MB + 活帧 RGBA 18MB + native 缓冲),
// 且帧不跨请求缓存,死帧要等下次 GC 才回收 → 常驻 RSS 一路爬高。重内存 App(短视频等)
// 前台时,非 root 的 agent(shell uid,优先级低)极易被 Android 低内存杀手(LMK)优先
// 杀掉(静默、无 panic,日志直接停在某次 OCR 前)。做完识别马上 FreeOSMemory 压低常驻 RSS,
// 显著降低被 LMK 盯上的概率。(彻底根治非 root 常驻仍需 APK 前台服务看护 + 看护重启。)
//
// 节流:高频找图循环里最多每 1s 触发一次(FreeOSMemory 内含一次 GC),避免每帧都 GC 拖慢;
// 且在解锁【之后】执行,不占用 recogMu,不挡下一次识别取锁。
func releaseFind() {
	doFree := time.Since(lastFree) > time.Second
	if doFree {
		lastFree = time.Now()
	}
	recogMu.Unlock()
	if doFree {
		debug.FreeOSMemory()
	}
}
