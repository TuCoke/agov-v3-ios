// Package gesture 是拟人化手势的【参数层】:按压时长、落指前停顿、时长抖动、
// 落点偏移。只做纯计算,不碰设备、不注入事件。
//
// 【为什么单独拎出来】这些参数原来散在 motion.go 里,而 motion.go 依赖 cgo 和
// /dev/input,只能在 linux/androoid 上编译 —— 于是"落点会不会跑出控件""时长抖动
// 是不是真的只有 ±8%"这类约束没法在开发机上测,只能上真机撞。
// 抽成纯计算包后,约束可以直接用单测钉住,两边(agent 与 SDK)也共用同一份参数,
// 不会出现"改了 agent、SDK 还是老样子"。
package gesture

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

var (
	mu  sync.Mutex // math/rand 的全局源并发不安全,注入可能并发进来
	rng = rand.New(rand.NewSource(time.Now().UnixNano()))
)

// Float 返回 [0,1) 随机数。
func Float() float64 {
	mu.Lock()
	defer mu.Unlock()
	return rng.Float64()
}

// Between 返回 [lo, hi) 内的随机整数。
func Between(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + int(Float()*float64(hi-lo))
}

// Gauss 标准正态随机数,截断到 ±2σ。
//
// 用正态而不是均匀:FFitts law(手指版 Fitts 定律)指出手指点击存在一个与目标
// 大小无关的绝对误差项,近似正态;截断是为了掐掉长尾,免得偶尔的大偏移把落点带出控件。
func Gauss() float64 {
	mu.Lock()
	defer mu.Unlock()
	for i := 0; i < 8; i++ {
		if v := rng.NormFloat64(); math.Abs(v) <= 2 {
			return v
		}
	}
	return 0
}

// Hold 一次点击的按压时长:50~120ms。
//
// 低于 50ms 时部分 ROM 会把这次触摸判成系统手势/误触(尤其带边缘返回手势的机型);
// 高于 120ms 又逼近各家 300~500ms 的长按判定下限,余量不够。
func Hold() int { return Between(50, 120) }

// PreDelay 落指前的准备停顿:30~120ms。
//
// 机器注入是"算完坐标立刻按下",事件间隔严丝合缝;真人抬手→看屏幕→再落指之间
// 必然有一段无事件的空白,这段空白在事件流里是最稳定的自动化特征之一。
func PreDelay() time.Duration {
	return time.Duration(Between(30, 120)) * time.Millisecond
}

// JitterDur 手势时长抖动 ±8%:同一个手势两次不该分毫不差。
func JitterDur(durMs int) int {
	if durMs <= 0 {
		return durMs
	}
	return durMs + Between(-durMs/12, durMs/12+1)
}

// InnerOffset 在控件的一条边上取落点偏移(像素)。
//
//   - 偏移不超过边长的 1/5,且最多 12px;
//   - 短于 24px 的边不偏 —— 这个尺度上任何偏移都可能出界或被判成误触;
//   - 偏移按正态取、截断在 ±limit,保证落点始终在控件内部。
func InnerOffset(size int) int {
	if size < 24 {
		return 0
	}
	limit := size / 5
	if limit > 12 {
		limit = 12
	}
	if limit < 1 {
		return 0
	}
	off := int(math.Round(Gauss() * float64(limit) / 2)) // ±2σ = limit
	if off > limit {
		return limit
	}
	if off < -limit {
		return -limit
	}
	return off
}
