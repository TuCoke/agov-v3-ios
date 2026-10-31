package commands

// 把所有 OpenCV / OCR (cgo) 调用固定到同一个 OS 线程上。
//
// 【为什么必须这样】OpenCV 的 TBB 后端里，`cv::setNumThreads()` 会调用
// `tbb::task_arena::terminate()`，而 TBB 规定：**终止 arena 的必须是创建它的那个线程**，
// 否则直接 abort/段错误。PPOCR 在每次识别前都会调一次 setNumThreads(1)（见
// ppocr/native/ppocrv5.cpp:390），而命令是 `core.Go` 起的 goroutine —— Go 调度器
// 每轮都可能把它放到**不同的系统线程**上，于是：
//
//   第 1 次 OCR：线程 A 创建 arena
//   第 2 次 OCR：线程 B 调 setNumThreads → terminate → SIGSEGV
//
// 真机 tombstone 就是这么写的：
//   #00 libopencv_java4.so tbb::detail::r1::terminate(task_arena_base&)
//   #02 libopencv_java4.so cv::setNumThreads(int)
//   #03 libppocr.so        PPOCRv5::recognize(...)
// 表现是"密集 OCR 每七八次崩一次，进程直接没了、设备掉线"，看着像网络问题。
//
// 解法：所有 cgo 视觉调用都排进同一条队列，由【一个 LockOSThread 的 goroutine】
// 串行执行。这样 arena 永远在同一个线程上创建和终止。

import (
	"runtime"
)

var visionQ = make(chan func(), 64)

func init() {
	go func() {
		// 绑死一个系统线程：这个 goroutine 生命周期与进程相同，不会再被调度到别处
		runtime.LockOSThread()
		for f := range visionQ {
			f()
		}
	}()
}

// onVisionThread 在"视觉线程"上同步执行 f，返回时 f 已执行完。
//
// 注意：调用方可能已经持有 recogMu（识别闸），这里不要再加锁，否则两层锁顺序不一致会死锁。
func onVisionThread(f func()) {
	done := make(chan struct{})
	visionQ <- func() {
		defer close(done)
		f()
	}
	<-done
}
