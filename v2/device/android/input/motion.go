// Package motion 触控与按键注入(仿 AutoGo motion 包)。坐标一律归一化 0..1。
// 事件注入的真正实现在 inject.c(C:struct input_event 大小随架构自动正确);
// Go 只经 cgo 调用。找不到可用注入器时回退 `input` 命令(通用兜底)。
package motion

/*
#include <stdlib.h>
int  inj_open(const char* dev, int mx, int my, int pmax, int mmax);
int  inj_probe(void);
int  inj_down(double nx, double ny);
int  inj_move(double nx, double ny);
int  inj_up(void);
void inj_close(void);
*/
import "C"

import (
	"encoding/base64"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"autogov1/v2/core/gesture"
	"autogov1/v2/device/android/input/curve"
	screenpkg "autogov1/v2/device/android/input/screen"
	"autogov1/v2/device/android/system/shell"
)

var (
	// dpPx 1dp 对应多少像素(= dpi/160)。抖动幅度必须按 dp 而不是像素定义:
	// 手指落点误差是【物理量】,同样的像素数在 1080p 和 2K 屏上物理大小差一倍。
	dpPx    = 3.0
	haveInj bool       // C 注入器可用(打开且探针写成功)
	injMu   sync.Mutex // 串行化注入器访问:C inj_* 用全局状态,并发手势会交错错乱
)

// Init 记录屏幕尺寸与像素密度,打开并探测 /dev/input 注入器。返回是否拿到低延迟注入器。
// dpi 传 0 表示未知,按 xxhdpi(480)估。
func Init(screenW, screenH, dpi int) bool {
	screenpkg.Set(screenW, screenH)
	if dpi > 0 {
		dpPx = float64(dpi) / 160 // Android 定义:1dp = dpi/160 像素
	}
	dev, mx, my, pmax, mmax := findTouchDevice()
	if dev != "" {
		cdev := C.CString(dev)
		ok := C.inj_open(cdev, C.int(mx), C.int(my), C.int(pmax), C.int(mmax)) == 0 && C.inj_probe() == 0
		C.free(unsafe.Pointer(cdev))
		if ok {
			haveInj = true
			log.Printf("[motion] /dev/input 注入器就绪 (%s max %dx%d pmax=%d mmax=%d)", dev, mx, my, pmax, mmax)
			return true
		}
		C.inj_close()
	}
	log.Printf("[motion] /dev/input 不可用,回退 input 命令")
	return false
}

// HasInjector 是否有低延迟注入器。
func HasInjector() bool { return haveInj }

// screen 读当前屏幕尺寸。真身在 motion/screen 子包(那儿能跨平台测)。
func screen() (int, int) { return screenpkg.Get() }

// SetScreen 更新屏幕尺寸。屏幕旋转后必须调,否则归一化坐标会算到错的像素上。
//
// 为什么不在每次点击前现读:`wm size` 是一次 shell 往返(几十毫秒),
// 而点击是最高频的操作,加在这条路上等于给每个动作都上税。
// 旋转是低频事件,搭心跳(5s)的车刷新足够 —— 代价是转屏后最多 5s 内
// 的点击可能还按旧朝向算,但那几秒里人/模型通常也还在等页面稳定。
func SetScreen(w, h int) { screenpkg.Set(w, h) }

func px(nx, ny float64) (int, int) { return screenpkg.Px(nx, ny) }

// Tap 归一化点击(整个点击原子:down+抬起间不容其它手势插入)。
// ---- 拟人化(轨迹与节奏)----
//
// 机器注入和真人手指的差别,统计上最容易被抓的是【轨迹形状】和【速度分布】:
// 我们原来是直线 + 匀速 + 等间隔采样 + 固定按压时长 + 每次点同一像素,
// 这几项连起来是极强的自动化特征。这里补上曲线、缓动、抖动。
//
// 只做"怎么动",不做"停多久" —— 随机停顿属于语义层(biz 的随机下滑已在做),
// 下沉到这里会让每个调用平白慢几百毫秒。
var (
	// Humanize 拟人化开关。关掉走原来的确定性直线路径:点小控件更准、调试可复现。
	Humanize = true
	// traceOn 逐点轨迹输出(环境变量 MOTION_TRACE=1)。只用于验证轨迹模型,默认关。
	traceOn = os.Getenv("MOTION_TRACE") == "1"
	rngMu   sync.Mutex // math/rand 全局源非并发安全,注入可能并发进来
)

func rnd() float64 {
	rngMu.Lock()
	defer rngMu.Unlock()
	return rand.Float64()
}

// rndRange 返回 [lo, hi) 内的随机整数。
func rndRange(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + int(rnd()*float64(hi-lo))
}

// humanPath 生成拟人化轨迹(二阶贝塞尔 + 缓动采样)。
// 控制点取中点沿垂线偏移 3%~8% 距离、方向随机 —— 手指绕关节运动本来就走弧线,
// 直线反而是不自然的。返回归一化坐标点序列。
func humanPath(x1, y1, x2, y2 float64, steps, durMs int) [][2]float64 {
	dx, dy := x2-x1, y2-y1
	dist := math.Hypot(dx, dy)
	cx, cy := (x1+x2)/2, (y1+y2)/2
	var nvx, nvy float64 // 垂线单位向量:控制点偏移和手部震颤都沿它
	if dist > 1e-6 {     // 同点滑动(长按)没有垂线可言,退化成直线
		nvx, nvy = -dy/dist, dx/dist
		// 控制点偏移:原来 3~8%。实测真人路径偏离两端连线 0.03~0.22 屏、
		// 横向漂移可达 0.37 屏 —— 3~8% 出来的轨迹"太顺"。放到 10~25%,
		// 再配合下面按帧叠加的低频摆动,才落进真人那个区间。
		off := dist * (0.10 + rnd()*0.15)
		if rnd() < 0.5 {
			off = -off
		}
		cx += nvx * off
		cy += nvy * off
	}
	// 生理震颤:人手有 8~12Hz 的微幅抖动。这一条来自一个反直觉的研究结论 ——
	// 人偏好的运动是"略粗糙于最小急动度"的,数学上完美平滑的轨迹反而不像人手。
	// 沿【垂线】方向叠加,避免干扰主方向上的进度分布。
	sw, _ := screen()
	tremAmp := 0.35 * dpPx / float64(sw) // 0.35dp,同样按物理尺寸而非固定像素
	tremFreq := 8 + rnd()*4
	tremPhase := rnd() * 2 * math.Pi
	durSec := float64(durMs) / 1000
	// 低频摆动(0.7~1.5Hz、两端渐隐):真手滑动的横向漂移主要来自这一层,
	// 8~12Hz 微震颤只是叠在上面的细节。实现与约束见 core/gesture.Wander。
	wander := gesture.Wander(steps, dist)

	pts := make([][2]float64, 0, steps)
	for i := 1; i <= steps; i++ {
		p := float64(i) / float64(steps) // 时间进度(线性)
		// 位移进度用【甩动】剖面:抬手时还有速度,翻页/切视频才认。
		// 不能用最小急动度(curve.Ease):它把末速度减到 0,安卓判定不了 fling。
		t := curve.Fling(p)
		u := 1 - t
		x := u*u*x1 + 2*u*t*cx + t*t*x2
		y := u*u*y1 + 2*u*t*cy + t*t*y2
		trem := math.Sin(2*math.Pi*tremFreq*p*durSec+tremPhase) * tremAmp
		sway := 0.0
		if i-1 < len(wander) {
			sway = wander[i-1]
		}
		lateral := trem + sway
		// 夹在屏幕内:垂直滑动时横向漂移再真,也不能漂出边缘(会触发返回手势)
		pts = append(pts, [2]float64{clamp01(x + nvx*lateral), clamp01(y + nvy*lateral)})
	}
	return pts
}

// gauss 标准正态随机数,截断到 ±2σ。
// 为什么用正态而不是均匀:FFitts law(Fitts 定律的手指触摸版)指出,手指点击存在
// 一个【与目标大小无关的绝对误差项】,且近似正态分布 —— 真人落点的散布本来就是这个形状。
// 截断是为了掐掉长尾:偶发的大偏移会把小控件点飞。
func gauss() float64 {
	rngMu.Lock()
	defer rngMu.Unlock()
	for i := 0; i < 8; i++ {
		if v := rand.NormFloat64(); math.Abs(v) <= 2 {
			return v
		}
	}
	return 0
}

// jitterPoint 落点散布:目标点 + N(0,σ),σ 按【像素】定义。
//
// 必须按像素而不是归一化:屏幕不是正方形,同一个归一化 σ 在 1440×2560 上
// 会让纵向偏移是横向的 1.8 倍(原来 σ=0.002 → 横 2.9px / 纵 5.1px),
// 纵向密排的列表项很容易被点到隔壁行。
//
// σ=0.5dp 配 ±2σ 截断 ⇒ 最大偏移 1dp。按 dp 定义才能跨分辨率一致:
// 1080p(≈2x)约 ±2px、2K(≈3x)约 ±3px —— 物理尺寸相同,而不是像素数相同。
// 这个量级足够消除"每次点同一像素",又远小于任何可点控件(最小可点区通常 48dp)。
func jitterPoint(nx, ny float64) (float64, float64) {
	const sigmaDp = 0.5
	s := sigmaDp * dpPx
	w, h := screen()
	return clamp01(nx + gauss()*s/float64(w)),
		clamp01(ny + gauss()*s/float64(h))
}

// microMove 抬手位置相对按下点的微移(真人按下到抬起,手指会轻微滑动)。
// 幅度压到 0.3dp:down 与 up 距离一旦接近系统 touch slop(通常 8dp),
// 点击会被判成拖动。
func microMove(nx, ny float64) (float64, float64) {
	const dDp = 0.3
	s := dDp * dpPx
	w, h := screen()
	return clamp01(nx + gauss()*s/float64(w)),
		clamp01(ny + gauss()*s/float64(h))
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// 手势参数(按压时长、落指前停顿、时长抖动、落点偏移)在 core/gesture 里,
// 那里是纯计算、有单测钉住上下限;这里只负责"什么时候用"和"开关是否打开"。

// tapHoldMs 一次点击的按压时长:50~120ms(原来恒定 30ms)。
func tapHoldMs() int { return gesture.Hold() }

// preTouchDelay 落指前的准备停顿:30~120ms。
//
// 只加在"一次新触摸的开始"(tap/swipe/long_press),不加在连续跟手的 TouchMove 上 ——
// 连续手势中途停顿会直接改变手势本身。
func preTouchDelay() {
	if !Humanize {
		return
	}
	time.Sleep(gesture.PreDelay())
}

// jitterDurMs 手势时长抖动 ±8%:同一个手势两次的耗时不该分毫不差。
func jitterDurMs(durMs int) int {
	if !Humanize {
		return durMs
	}
	return gesture.JitterDur(durMs)
}

// TapInside 在控件矩形内取一个落点,而不是永远点几何中心。
// 返回实际使用的像素落点,便于调用方记录"点在哪"(排查点不中时用)。
//
// 【为什么必须限制在矩形里】jitterPoint 是按全屏 σ 抖的(0.5dp),对宽高几十像素的
// 小控件来说,抖动可能把落点推到控件外面 —— 表现就是"偶尔点不中",控件越小越频繁。
func TapInside(x1, y1, x2, y2 int) (int, int) {
	if x2 < x1 {
		x1, x2 = x2, x1
	}
	if y2 < y1 {
		y1, y2 = y2, y1
	}
	cx := (x1 + x2) / 2
	cy := (y1 + y2) / 2
	if Humanize {
		cx += gesture.InnerOffset(x2 - x1)
		cy += gesture.InnerOffset(y2 - y1)
	}
	w, h := screen()
	Tap(clamp01(float64(cx)/float64(w)), clamp01(float64(cy)/float64(h)))
	return cx, cy
}

// stepDelay 采样间隔加 ±25% 抖动:真实触摸事件受系统调度影响,间隔不可能齐整。
func stepDelay(base int) time.Duration {
	if base < 1 {
		base = 1
	}
	d := base + rndRange(-base/4, base/4+1)
	if d < 1 {
		d = 1
	}
	return time.Duration(d) * time.Millisecond
}

func Tap(nx, ny float64) {
	hold := 30
	if Humanize {
		nx, ny = jitterPoint(nx, ny) // 落点微抖
		hold = tapHoldMs()
	}
	x, y := px(nx, ny)
	preTouchDelay() // 落指前的空白:30~120ms
	// ① injectInputEvent(utils.dex,AutoGo 方案,首选)
	if Humanize {
		// 必须走逐点接口:桥内置的 tap 把按压时长写死了,控制不了
		if utilsPointer("d", 0, x, y) {
			time.Sleep(time.Duration(hold) * time.Millisecond)
			// 抬手位置在按下点上做亚像素微移。不能再调 jitterPoint —— 那是在已抖过的点上
			// 再抖一次,down/up 距离会翻倍并逼近 touch slop,点击可能被系统判成拖动。
			ux, uy := px(microMove(nx, ny))
			utilsPointer("u", 0, ux, uy)
			return
		}
	} else if utilsTap(x, y) {
		return
	}
	if haveInj { // ② /dev/input
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		time.Sleep(time.Duration(hold) * time.Millisecond)
		if Humanize {
			jx, jy := microMove(nx, ny) // 同上:抬手前的微移,不是二次抖动
			C.inj_move(C.double(jx), C.double(jy))
		}
		C.inj_up()
		injMu.Unlock()
		return
	}
	_ = shell.Run("input tap " + strconv.Itoa(x) + " " + strconv.Itoa(y)) // ③ 兜底
}

// flingTargetPxPerSec 滑动的目标速度(像素/秒)。
//
// 定【速度】而不是定时长,是因为同一个归一化距离在不同分辨率上像素数差一倍:
// 0.44 屏高在 720×1600 上是 704px,在 1440×3200 上是 1408px。固定 300ms 的话
// 前者 2347px/s、后者 4693px/s —— 一个手势在两台机器上快慢差一倍。
// 定住速度,各分辨率的手感才一致,这也是真人的样子(手指线速度和屏幕大小无关)。
//
// 2500px/s 是真机对照实验定出来的:1440×3200 上 300ms 滑 864px(=2880px/s)
// 能稳定翻页,1254ms 滑同样距离(=689px/s)翻不动 —— 我们的桥和系统原生
// `input swipe` 都翻不动,所以不是注入的问题,是速度不够。取 2500 留了点余量。
const flingTargetPxPerSec = 2500

// 时长钳位:太短不像人手(也容易被系统当成误触),太长退化成拖拽、翻不动页。
const (
	minSwipeMs = 150
	maxSwipeMs = 600
)

// Swipe 归一化滑动(整段原子)。
//
// durMs<=0 时按 flingTargetPxPerSec 和【设备真实分辨率】自己算 —— 上层
// (server/brain)不知道设备多大,也不该知道,它只表达"从哪滑到哪"。
func Swipe(x1, y1, x2, y2 float64, durMs int) {
	if durMs <= 0 {
		sw, sh := screen()
		dx := (x2 - x1) * float64(sw)
		dy := (y2 - y1) * float64(sh)
		durMs = int(math.Hypot(dx, dy) / flingTargetPxPerSec * 1000)
		if durMs < minSwipeMs {
			durMs = minSwipeMs
		} else if durMs > maxSwipeMs {
			durMs = maxSwipeMs
		}
	}
	if Humanize {
		durMs = jitterDurMs(durMs) // 时长 ±8%,别每次都分毫不差
	}
	ax, ay := px(x1, y1)
	bx, by := px(x2, y2)
	preTouchDelay() // 落指前的空白:30~120ms

	if Humanize {
		// 每帧间隔按面板上报率来(默认 8ms≈120Hz,可用 AUTOGO_FRAME_MS 覆盖)。
		// 原来写死 16ms:1.2 秒的滑动只有 75 帧,而实测这块面板是 8.2ms/帧(146 帧),
		// 事件密度只有真手的一半。
		frame := gesture.FrameMs()
		steps := durMs / frame
		if steps < 6 { // 点太少画不出曲线,反而更像折线
			steps = 6
		}
		pts := humanPath(x1, y1, x2, y2, steps, durMs)
		base := durMs / steps
		// 打中点坐标:轨迹是曲线时它会偏离两端连线(垂直滑动尤其明显 —— 中点 x 不等于起点 x)。
		// 走桥注入时事件不经过 /dev/input,getevent 抓不到,这行是唯一能看见轨迹的地方。
		if m := pts[len(pts)/2]; true {
			log.Printf("[motion] 拟人滑动 %d点/%dms 起(%.3f,%.3f) 中(%.3f,%.3f) 末(%.3f,%.3f)",
				len(pts), durMs, x1, y1, m[0], m[1], x2, y2)
		}
		// MOTION_TRACE=1 时打完整轨迹。中点那行看不出最小急动度(它和二次缓动在中段几乎重合,
		// 差异在两端的加减速)也看不出 1px 级的震颤,只有逐点序列能验。默认不开,免得刷屏。
		if traceOn {
			var sb strings.Builder
			for _, p := range pts {
				fmt.Fprintf(&sb, "%.4f/%.4f ", p[0], p[1])
			}
			log.Printf("[motion] trace %s", sb.String())
		}
		// ① 桥:必须逐点发,桥内置的 swipe 是直线匀速插值,曲线走不了
		if utilsPointer("d", 0, ax, ay) {
			for _, p := range pts {
				mx, my := px(p[0], p[1])
				utilsPointer("m", 0, mx, my)
				time.Sleep(stepDelay(base))
			}
			utilsPointer("u", 0, bx, by)
			return
		}
		if haveInj { // ② /dev/input
			injMu.Lock()
			C.inj_down(C.double(x1), C.double(y1))
			// 落指后先"按住不动" 1~3 帧(约 8~24ms):真人按下到开始移动之间
			// 有一段几乎没有位移的时间,我们原来是按下即走,事件流里少了这一段。
			plant := 1 + int(rnd()*3)
			for k := 0; k < plant; k++ {
				time.Sleep(time.Duration(gesture.FrameMs()) * time.Millisecond)
				C.inj_move(C.double(x1), C.double(y1))
			}
			for _, p := range pts {
				C.inj_move(C.double(p[0]), C.double(p[1]))
				time.Sleep(stepDelay(base))
			}
			C.inj_up()
			injMu.Unlock()
			return
		}
	} else {
		if utilsSwipe(ax, ay, bx, by, durMs) { // ① injectInputEvent(utils.dex,首选)
			return
		}
		if haveInj { // ② /dev/input:直线匀速
			steps := durMs / 16
			if steps < 2 {
				steps = 2
			}
			injMu.Lock()
			C.inj_down(C.double(x1), C.double(y1))
			for i := 1; i <= steps; i++ {
				t := float64(i) / float64(steps)
				C.inj_move(C.double(x1+(x2-x1)*t), C.double(y1+(y2-y1)*t))
				time.Sleep(time.Duration(durMs/steps) * time.Millisecond)
			}
			C.inj_up()
			injMu.Unlock()
			return
		}
	}
	_ = shell.Run("input swipe " + itoa(ax, ay, bx, by, durMs)) // ③ 兜底
}

// TouchDown/Move/Up 供网页鼠标事件连续跟手。按手势起始选定一层,后续 Move/Up 走同一层:
//   - ① utils(injectInputEvent):真·逐事件触摸(首选,AutoGo 方案)。
//   - ② /dev/input(C 注入器):真·逐事件触摸。
//   - ③ input 命令:无 down/move/up 原语,累积 down→(move)→up,抬起合成一次 tap/swipe(单段直线)。
var (
	tMu       sync.Mutex
	tActive   bool
	tsx, tsy  float64 // 起点(归一化)
	tlx, tly  float64 // 最新点(归一化)
	tst       time.Time
	touchTier int // 本次手势用哪层:1=utils 2=/dev/input 3=input累积
	uLastX    int // utils 层最近像素点(TouchUp 用,因 TouchUp 无坐标)
	uLastY    int
)

func TouchDown(nx, ny float64) {
	x, y := px(nx, ny)
	if utilsPointer("d", 0, x, y) { // ① utils 真按下
		touchTier, uLastX, uLastY = 1, x, y
		return
	}
	if haveInj { // ② /dev/input
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		injMu.Unlock()
		touchTier = 2
		return
	}
	touchTier = 3 // ③ input 累积
	tMu.Lock()
	tActive = true
	tsx, tsy, tlx, tly = nx, ny, nx, ny
	tst = time.Now()
	tMu.Unlock()
}
func TouchMove(nx, ny float64) {
	switch touchTier {
	case 1:
		x, y := px(nx, ny)
		uLastX, uLastY = x, y
		utilsPointer("m", 0, x, y)
	case 2:
		injMu.Lock()
		C.inj_move(C.double(nx), C.double(ny))
		injMu.Unlock()
	default:
		tMu.Lock()
		tlx, tly = nx, ny
		tMu.Unlock()
	}
}
func TouchUp() {
	switch touchTier {
	case 1:
		utilsPointer("u", 0, uLastX, uLastY)
		touchTier = 0
		return
	case 2:
		injMu.Lock()
		C.inj_up()
		injMu.Unlock()
		touchTier = 0
		return
	}
	touchTier = 0
	tMu.Lock()
	if !tActive {
		tMu.Unlock()
		return
	}
	tActive = false
	sx, sy, lx, ly, st := tsx, tsy, tlx, tly, tst
	tMu.Unlock()
	ax, ay := px(sx, sy)
	bx, by := px(lx, ly)
	dx := ax - bx
	if dx < 0 {
		dx = -dx
	}
	dy := ay - by
	if dy < 0 {
		dy = -dy
	}
	if dx < 12 && dy < 12 { // 几乎没动 = 点击
		_ = shell.Run("input tap " + strconv.Itoa(ax) + " " + strconv.Itoa(ay))
		return
	}
	dur := int(time.Since(st) / time.Millisecond) // 移动了 = 滑动(起点→终点直线)
	if dur < 50 {
		dur = 50
	}
	_ = shell.Run("input swipe " + itoa(ax, ay, bx, by, dur))
}

// LongPress 归一化长按(默认 600ms)。① utils 按下→保持→抬起;② /dev/input;③ input 同点长 swipe。
func LongPress(nx, ny float64, durMs int) {
	if durMs <= 0 {
		durMs = 600
	}
	if Humanize {
		nx, ny = jitterPoint(nx, ny)
		durMs += rndRange(-durMs/8, durMs/8+1) // 长按时长也别每次分毫不差
	}
	x, y := px(nx, ny)
	preTouchDelay()                // 落指前的空白:30~120ms
	if utilsPointer("d", 0, x, y) { // ① utils(injectInputEvent),按下后必须走同层抬起
		time.Sleep(time.Duration(durMs) * time.Millisecond)
		utilsPointer("u", 0, x, y)
		return
	}
	if haveInj { // ② /dev/input
		injMu.Lock()
		C.inj_down(C.double(nx), C.double(ny))
		time.Sleep(time.Duration(durMs) * time.Millisecond)
		C.inj_up()
		injMu.Unlock()
		return
	}
	_ = shell.Run("input swipe " + itoa(x, y, x, y, durMs)) // ③ 同点长 swipe = 长按
}

// Pinch 双指缩放:两指沿水平轴从 中心±fromR 移到 中心±toR(半径按屏宽比例)。
// toR<fromR=捏合缩小,toR>fromR=张开放大。仅 utils(多指 injectInputEvent)可用;
// 无 utils 返回 false(input/dev-input 单指兜底不支持真多点触控)。
func Pinch(cnx, cny, fromR, toR float64, durMs int) bool {
	if durMs <= 0 {
		durMs = 300
	}
	cx, cy := px(cnx, cny)
	sw, _ := screen()
	fr := int(fromR * float64(sw))
	tr := int(toR * float64(sw))
	if !utilsPointer("d", 0, cx-fr, cy) { // 首指按下失败=无 utils,放弃
		return false
	}
	utilsPointer("d", 1, cx+fr, cy)
	steps := durMs / 16
	if steps < 4 {
		steps = 4
	}
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		r := int(float64(fr) + (float64(tr)-float64(fr))*t)
		utilsPointer("m", 0, cx-r, cy)
		utilsPointer("m", 1, cx+r, cy)
		time.Sleep(time.Duration(durMs/steps) * time.Millisecond)
	}
	utilsPointer("u", 0, cx-tr, cy)
	utilsPointer("u", 1, cx+tr, cy)
	return true
}

// Key 按键。**系统/物理键**(导航 HOME/BACK/最近任务、电源、音量、静音、相机、菜单)由系统策略层
// (PhoneWindowManager)处理,injectInputEvent 常"返回成功却不生效"——实测 MI5X:HOME/电源/音量
// 注入无反应,且因注入"返回成功"→ 不再回退 → 彻底失效(控制台 音量/电源/亮屏 键点了没反应就是这个坑,
// socket 桥修稳后暴露)。故这些键直接走 `input keyevent`(实测有效、跨 ROM 稳:input keyevent 26 真切屏)。
// 其它键(字母/回车/媒体等)走 injectInputEvent 快,失败回退 input。
func Key(code int) {
	switch code {
	case 3, 4, 187, // HOME / BACK / 最近任务
		24, 25, 164, // 音量+ / 音量- / 静音
		26, // 电源
		27, // 相机
		82: // 菜单
		_ = shell.Run("input keyevent " + strconv.Itoa(code))
		return
	default:
		if utilsCmd("k " + strconv.Itoa(code)) {
			return
		}
		_ = shell.Run("input keyevent " + strconv.Itoa(code))
	}
}

// Text 输入文本。① 优先 utils.dex 的 UiAutomation ACTION_SET_TEXT(写当前焦点输入框,
// 支持中文/任意字符);② 回退 `input text`(仅 ASCII:空格转 %s,单引号包裹防注入)。
// Text 输入文字。优先 utils 桥的 ui.input(走框架 API,中文可用、自动找焦点),
// 桥不可用再回退 shell 的 input text。
//
// 返回实际生效的方式;两条路都不通返回 error —— 没有输入焦点、输入法被 ROM 拦
// 都是真实会发生的故障,原来是 `_ = shell.Run(...)` 把错误吞掉,
// 调用方只能一律假设"输入成功",错了也不知道。
func Text(s string) (string, error) {
	ack, ok := utilsExec("ui.input " + base64.StdEncoding.EncodeToString([]byte(s)))
	if ok {
		return "桥 ui.input", nil
	}

	// 桥有回执、只是这次没成 —— 和"桥连不上"是两回事,必须分开报。
	//
	// 真机上最常见的就是【当前没有输入焦点】(模型上一步按了返回键把键盘收了,
	// 或者压根没点输入框)。原来这里把回执丢掉、一律退到 input text,中文再撞 255,
	// 最后报出来的是"桥不可用,input text 也失败: exit status 255" ——
	// 排查方向直接被带到桥和 adb 上,而真正要做的只是先点一下输入框。
	if ack != "" {
		return "", fmt.Errorf("输入没生效(桥回执:%s)—— 多半是当前没有输入焦点,先点一下输入框再输入", ack)
	}

	// 桥不可用 + 非 ASCII = 目前【没有】可用手段,如实报错,不要假装有兜底。
	//
	// 这里原先退到"纯 shell 剪贴板 + 粘贴",但那条路是我按网上"Android 10+ 支持
	// cmd clipboard"的说法写的,实测是误传:Android 9 和 Android 14 上
	// `cmd clipboard` 都返回 No shell command implementation ——
	// ClipboardManagerService 注册了 shell 入口却没实现它,任何版本都用不了。
	//
	// 能设系统剪贴板的只有 Java ClipboardManager(即我们的桥,AutoGo 也走这条)
	// 或 root 的 service call。所以桥挂掉时中文确实没路,唯一的独立方案是
	// 输入法(ADBKeyboard),那需要装 APK + 切输入法,还没做。
	// 与其给个走不通的兜底让人以为有退路,不如把出路写在错误里。
	if !isASCII(s) {
		if err := ClipPaste(s); err != nil {
			return "", fmt.Errorf("桥不可用,中文无法输入:%v —— "+
				"shell 设不了系统剪贴板(cmd clipboard 未实现),需要修复桥或改用输入法方案(ADBKeyboard)", err)
		}
		return "剪贴板粘贴", nil
	}
	arg := strings.ReplaceAll(s, " ", "%s")
	arg = "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
	if out, err := shell.Out("input text " + arg); err != nil {
		return "", fmt.Errorf("桥不可用,input text 也失败: %v %s", err, strings.TrimSpace(out))
	}
	return "shell input text", nil
}

// ClipPaste 把文本写进系统剪贴板再发粘贴键,用来输入中文。
//
// 全程 shell,不碰 utils 桥 —— 这是桥挂掉后唯一还能输中文的路径。
// 前提和 ui.input 一样:当前得有输入焦点(先点一下输入框)。
// KEYCODE_PASTE = 279。老机型(Android<10)没有 cmd clipboard,这里会如实报错。
func ClipPaste(s string) error {
	arg := "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	if out, err := shell.Out("cmd clipboard set-text " + arg); err != nil {
		return fmt.Errorf("设剪贴板失败: %v %s", err, strings.TrimSpace(out))
	}
	if err := shell.Run("input keyevent 279"); err != nil {
		return fmt.Errorf("发粘贴键失败: %v", err)
	}
	// 等粘贴落到输入框再动剪贴板 —— 立刻清会把还没读到的内容清掉。
	// 这两步(等 + 清)是照 AutoGo ime.InputText 的做法补的。
	time.Sleep(80 * time.Millisecond)
	// 清空剪贴板:发布的正文常有几百字,留在剪贴板里既是痕迹,
	// 也会在用户下次手动粘贴时冒出来。清掉失败不算输入失败,所以忽略错误。
	_ = shell.Run("cmd clipboard clear 2>/dev/null || cmd clipboard set-text ''")
	return nil
}

// isASCII 判断能否走 shell 的 input text —— 它只认 ASCII。
func isASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return false
		}
	}
	return true
}

func itoa(v ...int) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, " ")
}
