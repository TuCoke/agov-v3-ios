package capture

import "sync"

// Frame 是一帧屏幕采集结果,供 CV(找图/找色)复用:一次 screencap 出 RGB,
// 灰度按需(懒)派生。这样"一轮找多个目标"(找图要灰度、找色要 RGB)只截一次屏。
type Frame struct {
	RGB  []byte // 紧凑 RGB(w*h*3,行主序,左上原点)
	W, H int
	// Src 这一帧从哪来："live"=桥内进程截屏(快)，"screencap"=起进程(慢)。
	// 秒杀场景下这是最关键的指标：慢路径 200ms+，快路径应该只有几十毫秒。
	Src string

	grayOnce sync.Once
	gray     []byte
}

// Gray 懒派生灰度(w*h),多次调用只算一次。找图用。
func (f *Frame) Gray() []byte {
	f.grayOnce.Do(func() {
		n := f.W * f.H
		if n <= 0 || len(f.RGB) < n*3 {
			return
		}
		g := make([]byte, n)
		for i := 0; i < n; i++ {
			g[i] = byte((int(f.RGB[i*3])*299 + int(f.RGB[i*3+1])*587 + int(f.RGB[i*3+2])*114) / 1000)
		}
		f.gray = g
	})
	return f.gray
}

// LiveGrab 是"进程内取帧"钩子(pull,改进#6):由 main 启动时接到 motion.UtilsGrabFrame
// —— 经 utils 桥让已在跑的 Java 进程直接 SurfaceControl.screenshot,避开 screencap 起进程(~150ms)。
// 返回 RGBA 像素 + 宽高;nil/false(桥不可用/安全内容/该版本无此签名)则 Grab 回退 screencap。
// 用钩子而非直接 import motion:capture 是底层采集包,不该依赖 motion(桥所在包),避免层次纠缠。
var LiveGrab func() (rgba []byte, w, h int, ok bool)

// grabMu 串行化 screencap 回退路径:同一时刻只跑一个 screencap 进程(改进#1)。
// (活帧路径自带 uMu 串行,不经这里。)
var grabMu sync.Mutex

// Grab 抓一帧供找图找色统一取帧。先试进程内活帧(pull,快),不可用回退 screencap。
// 每次都是新鲜完整帧(不缓存跨请求,避免陈旧误判)。
func Grab() (*Frame, error) {
	if LiveGrab != nil {
		if rgba, w, h, ok := LiveGrab(); ok && w > 0 && h > 0 && len(rgba) == w*h*4 {
			// RGBA → 紧凑 RGB(丢 A;找色/找图统一用 3 字节 RGB)
			rgb := make([]byte, w*h*3)
			for i := 0; i < w*h; i++ {
				rgb[i*3] = rgba[i*4]
				rgb[i*3+1] = rgba[i*4+1]
				rgb[i*3+2] = rgba[i*4+2]
			}
			return &Frame{RGB: rgb, W: w, H: h, Src: "live"}, nil
		}
	}
	grabMu.Lock()
	defer grabMu.Unlock()
	rgb, w, h, err := ScreencapRGB()
	if err != nil {
		return nil, err
	}
	return &Frame{RGB: rgb, W: w, H: h, Src: "screencap"}, nil
}
