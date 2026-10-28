// Package screen 保存当前屏幕尺寸并做归一化坐标 → 像素的换算。
//
// 单独成包有两个理由:
//
//  1. 能测。motion 包用 cgo(事件注入在 inject.c),在没有 C 工具链的机器上
//     整包被跳过,里面的逻辑就永远测不到 —— 和 motion/curve 抽出来的理由一样。
//  2. 尺寸是【会变的状态】,不是常量。放在一个明确的地方,谁读谁写一目了然。
//
// 为什么它必须可变:屏幕会转。竖屏 1440×3200 转横屏后是 3200×1440,
// 而这个值原来只在 agent 启动时读一次就一路用到底 —— 打开强制横屏的 App 后,
// 归一化坐标仍按竖屏换算,(0.5,0.1) 会落到完全不同的像素上,表现为"点不中"。
package screen

import "sync"

var (
	mu   sync.RWMutex
	w, h = 1080, 1920
)

// Set 更新屏幕尺寸(旋转后调用)。
//
// 拒绝非法值:device.Size() 在 ROM 异常或 shell 超时时可能返回 0,
// 写进去会让之后所有坐标都算成 0 —— 每一次点击都打在左上角,
// 而且没有任何报错,只会表现为"突然全点不中了"。
func Set(nw, nh int) {
	if nw <= 0 || nh <= 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	w, h = nw, nh
}

// Get 读当前屏幕尺寸(并发安全:写来自心跳,读来自每一次点击/滑动)。
func Get() (int, int) {
	mu.RLock()
	defer mu.RUnlock()
	return w, h
}

// Px 归一化坐标 → 像素。
func Px(nx, ny float64) (int, int) {
	cw, ch := Get()
	return int(nx * float64(cw)), int(ny * float64(ch))
}
