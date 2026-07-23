package commands

// findGate 限制同时进行的"找图/找色"数量,防止高频猛调时开出无上限协程 + 并发起多个
// screencap 进程(改进#1:修表里那个并发资源 bug)。容量 2 = 一个在跑(持 capture.grabMu
// 截屏+匹配)、一个可排队;再多的直接跳过回 busy,由调用方按节奏重试(而不是把设备拖垮)。
var findGate = make(chan struct{}, 2)

// acquireFind 非阻塞占一个找图名额;占不到返回 false(调用方应回 busy 并放弃本次)。
func acquireFind() bool {
	select {
	case findGate <- struct{}{}:
		return true
	default:
		return false
	}
}

// releaseFind 释放名额(defer 调用)。
func releaseFind() { <-findGate }
