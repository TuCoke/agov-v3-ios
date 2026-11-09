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
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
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

// InputBackend 可由启动参数覆盖；测试制品也可通过链接参数设置默认值。
// 本轮内核默认C优先；可用-input-backend=java-first恢复Java优先。
var InputBackend = "c-first"
var inputSequence atomic.Uint64

// CFirst 表示本次内核是否配置为优先使用C触摸驱动。
func CFirst() bool { return InputBackend == "c-first" }

// InputError 表示请求可能已经部分生效，调用方须核对结果，不能自动重播。
type InputError struct{ Backend, Stage string }

func (e *InputError) Error() string {
	return fmt.Sprintf("%s在%s阶段失败，触摸效果需核对", e.Backend, e.Stage)
}

// InputUncertain 区分结果未知与明确尚未开始的错误。
func InputUncertain(err error) bool { var e *InputError; return errors.As(err, &e) }

// 每个完整手势只记开始/结束，不逐帧刷日志；失败后只在同一通道抬起，绝不换通道重播。
func runCInput(command string, action func() error) (err error) {
	injMu.Lock()
	defer injMu.Unlock()
	id, started := inputSequence.Add(1), time.Now()
	returned := false
	log.Printf("[input] gesture=%d command=%s backend=c_driver phase=start", id, command)
	defer func() {
		if !returned && err == nil {
			err = &InputError{Backend: "c_driver", Stage: "处理器异常"}
		}
		if err != nil || !returned {
			log.Printf("[input] gesture=%d backend=c_driver cleanup_up=%d", id, int(C.inj_up()))
		}
		log.Printf("[input] gesture=%d command=%s backend=c_driver phase=end ok=%t elapsed_ms=%d error=%v", id, command, returned && err == nil, time.Since(started).Milliseconds(), err)
	}()
	err = action()
	returned = true
	return err
}

func cResult(stage string, code C.int) error {
	if code != 0 {
		return &InputError{Backend: "c_driver", Stage: stage}
	}
	return nil
}

func cPress(command string, nx, ny float64, hold int, move bool) error {
	return runCInput(command, func() error {
		if err := cResult("down", C.inj_down(C.double(nx), C.double(ny))); err != nil {
			return err
		}
		time.Sleep(time.Duration(hold) * time.Millisecond)
		if move {
			x, y := microMove(nx, ny)
			if err := cResult("move", C.inj_move(C.double(x), C.double(y))); err != nil {
				return err
			}
		}
		return cResult("up", C.inj_up())
	})
}

func cSwipe(x1, y1, x2, y2 float64, duration int) error {
	steps := duration / gesture.FrameMs()
	minimum := 6
	if !Humanize {
		steps = duration / 16
		minimum = 2
	}
	if steps < minimum {
		steps = minimum
	}
	base := duration / steps
	var points [][2]float64
	if Humanize {
		points = humanPath(x1, y1, x2, y2, steps, duration)
	} else {
		for i := 1; i <= steps; i++ {
			t := float64(i) / float64(steps)
			points = append(points, [2]float64{x1 + (x2-x1)*t, y1 + (y2-y1)*t})
		}
	}
	return runCInput("swipe", func() error {
		if err := cResult("down", C.inj_down(C.double(x1), C.double(y1))); err != nil {
			return err
		}
		if Humanize {
			for k, plant := 0, 1+int(rnd()*3); k < plant; k++ {
				time.Sleep(time.Duration(gesture.FrameMs()) * time.Millisecond)
				if err := cResult("plant", C.inj_move(C.double(x1), C.double(y1))); err != nil {
					return err
				}
			}
		}
		for _, point := range points {
			if err := cResult("move", C.inj_move(C.double(point[0]), C.double(point[1]))); err != nil {
				return err
			}
			if Humanize {
				time.Sleep(stepDelay(base))
			} else {
				time.Sleep(time.Duration(base) * time.Millisecond)
			}
		}
		return cResult("up", C.inj_up())
	})
}

func cUnavailable(command string) {
	if CFirst() && !haveInj {
		log.Printf("[input] command=%s policy=c-first c_available=false fallback=java_bridge reason=driver_unavailable", command)
	}
}

// tryJavaInput 只有明确尚未发送的请求允许换层，回执丢失按结果未知处理。
func tryJavaInput(command, start, up string, action func() error) (used bool, err error) {
	id, started := inputSequence.Add(1), time.Now()
	log.Printf("[input] gesture=%d command=%s backend=java_bridge phase=start", id, command)
	ack, ok := utilsExec(start)
	if !ok && (ack == ackNoBridge || ack == ackNotSent) {
		log.Printf("[input] gesture=%d command=%s backend=java_bridge phase=end ok=false not_sent=true fallback=true", id, command)
		return false, nil
	}
	returned := false
	defer func() {
		if !returned && err == nil {
			err = &InputError{Backend: "java_bridge", Stage: "处理器异常"}
		}
		if err != nil {
			_, clean := utilsExec(up)
			log.Printf("[input] gesture=%d backend=java_bridge cleanup_up=%t", id, clean)
		}
		log.Printf("[input] gesture=%d command=%s backend=java_bridge phase=end ok=%t elapsed_ms=%d error=%v", id, command, err == nil, time.Since(started).Milliseconds(), err)
	}()
	if !ok {
		return true, &InputError{Backend: "java_bridge", Stage: "start"}
	}
	err = action()
	returned = true
	return true, err
}

func javaStep(stage, line string) error {
	if _, ok := utilsExec(line); !ok {
		return &InputError{Backend: "java_bridge", Stage: stage}
	}
	return nil
}

func shellInput(command, line string) error {
	started := time.Now()
	err := shell.Run(line)
	log.Printf("[input] command=%s backend=shell_input ok=%t elapsed_ms=%d error=%v", command, err == nil, time.Since(started).Milliseconds(), err)
	if err != nil {
		return &InputError{Backend: "shell_input", Stage: "execute"}
	}
	return nil
}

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
	log.Printf("[motion] /dev/input 不可用，触摸将使用Java桥或shell回退")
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
	x, y, err := TapInsideChecked(x1, y1, x2, y2)
	logInputError(err)
	return x, y
}

// TapInsideChecked 在控件内部落点，并把注入错误交给调用方处理。
func TapInsideChecked(x1, y1, x2, y2 int) (int, int, error) {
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
	err := TapChecked(clamp01(float64(cx)/float64(w)), clamp01(float64(cy)/float64(h)))
	return cx, cy, err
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

func Tap(nx, ny float64) { logInputError(TapChecked(nx, ny)) }

// TapChecked 仅在确定桥请求尚未发送时允许回退；部分注入失败不能换通道重复点击。
func TapChecked(nx, ny float64) error {
	if err := lockGesture(); err != nil {
		return err
	}
	defer tMu.Unlock()
	hold := 30
	if Humanize {
		nx, ny = jitterPoint(nx, ny)
		hold = tapHoldMs()
	}
	x, y := px(nx, ny)
	preTouchDelay()
	if CFirst() && haveInj {
		return cPress("tap", nx, ny, hold, Humanize)
	}
	cUnavailable("tap")
	start, up := "d 0 "+itoa(x, y), "u 0 "+itoa(x, y)
	if !Humanize {
		start = "t " + itoa(x, y)
	}
	used, err := tryJavaInput("tap", start, up, func() error {
		if !Humanize {
			return nil
		}
		time.Sleep(time.Duration(hold) * time.Millisecond)
		ux, uy := x, y
		if Humanize {
			ux, uy = px(microMove(nx, ny))
		}
		return javaStep("up", "u 0 "+itoa(ux, uy))
	})
	if used {
		return err
	}
	if haveInj {
		return cPress("tap", nx, ny, hold, Humanize)
	}
	return shellInput("tap", "input tap "+itoa(x, y))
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
	logInputError(SwipeChecked(x1, y1, x2, y2, durMs))
}

// SwipeChecked 返回注入结果，曲线与节奏仍使用现有轨迹算法。
func SwipeChecked(x1, y1, x2, y2 float64, durMs int) error {
	if err := lockGesture(); err != nil {
		return err
	}
	defer tMu.Unlock()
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
	preTouchDelay()
	if CFirst() && haveInj {
		return cSwipe(x1, y1, x2, y2, durMs)
	}
	cUnavailable("swipe")
	ax, ay := px(x1, y1)
	bx, by := px(x2, y2)
	steps := durMs / gesture.FrameMs()
	if steps < 6 {
		steps = 6
	}
	var points [][2]float64
	if Humanize {
		points = humanPath(x1, y1, x2, y2, steps, durMs)
	}
	start, up := "d 0 "+itoa(ax, ay), "u 0 "+itoa(bx, by)
	if !Humanize {
		start = "s " + itoa(ax, ay, bx, by, durMs)
	}
	used, err := tryJavaInput("swipe", start, up, func() error {
		if !Humanize {
			return nil
		} // 桥已在一条请求中完成直线滑动。
		if traceOn {
			log.Printf("[motion] trace %v", points)
		}
		for _, p := range points {
			mx, my := px(p[0], p[1])
			if err := javaStep("move", "m 0 "+itoa(mx, my)); err != nil {
				return err
			}
			time.Sleep(stepDelay(durMs / steps))
		}
		return javaStep("up", up)
	})
	if used {
		return err
	}
	if haveInj {
		return cSwipe(x1, y1, x2, y2, durMs)
	}
	return shellInput("swipe", "input swipe "+itoa(ax, ay, bx, by, durMs))
}

// TouchDown/Move/Up 供网页跟手；按下时选定通道，移动和抬起绝不换通道。
var (
	tMu                sync.Mutex
	tsx, tsy, tlx, tly float64
	tst                time.Time
	touchTier          int // 0=空闲，1=Java，2=C，3=shell累积。
	touchID            uint64
	uLastX, uLastY     int
)

// 完整手势与跟手事件共享状态锁，避免一次点击插入尚未抬起的手势。
func lockGesture() error {
	tMu.Lock()
	if touchTier != 0 {
		tMu.Unlock()
		return errors.New("跟手触摸尚未结束，本次动作未开始")
	}
	return nil
}

func logInputError(err error) {
	if err != nil {
		log.Printf("[input] error=%v", err)
	}
}

func TouchDown(nx, ny float64) { logInputError(TouchDownChecked(nx, ny)) }
func TouchMove(nx, ny float64) { logInputError(TouchMoveChecked(nx, ny)) }
func TouchUp()                 { logInputError(TouchUpChecked()) }

// TouchDownChecked 不给重复按下创建第二个手指；异常按既定通道清理。
func TouchDownChecked(nx, ny float64) error {
	tMu.Lock()
	defer tMu.Unlock()
	if touchTier != 0 {
		return failTouchLocked(&InputError{Backend: "touch", Stage: "重复down"})
	}
	x, y := px(nx, ny)
	touchID, tst = inputSequence.Add(1), time.Now()
	tsx, tsy, tlx, tly = nx, ny, nx, ny
	uLastX, uLastY = x, y
	if CFirst() && haveInj {
		touchTier = 2
	} else {
		cUnavailable("touch")
		ack, ok := utilsExec("d 0 " + itoa(x, y))
		if ok {
			touchTier = 1
		} else if ack != ackNoBridge && ack != ackNotSent {
			touchTier = 1
			log.Printf("[input] gesture=%d command=touch backend=java_bridge phase=start", touchID)
			return failTouchLocked(&InputError{Backend: "java_bridge", Stage: "down"})
		} else if haveInj {
			touchTier = 2
		} else {
			touchTier = 3
		}
	}
	log.Printf("[input] gesture=%d command=touch backend=%s phase=start", touchID, touchBackend())
	if touchTier == 2 {
		injMu.Lock()
		err := cResult("down", C.inj_down(C.double(nx), C.double(ny)))
		injMu.Unlock()
		if err != nil {
			return failTouchLocked(err)
		}
	}
	return nil
}

func TouchMoveChecked(nx, ny float64) error {
	tMu.Lock()
	defer tMu.Unlock()
	var err error
	switch touchTier {
	case 0:
		return errors.New("触摸未按下，本次移动未执行")
	case 1:
		x, y := px(nx, ny)
		uLastX, uLastY = x, y
		err = javaStep("move", "m 0 "+itoa(x, y))
	case 2:
		injMu.Lock()
		err = cResult("move", C.inj_move(C.double(nx), C.double(ny)))
		injMu.Unlock()
	case 3:
		tlx, tly = nx, ny
	}
	if err != nil {
		return failTouchLocked(err)
	}
	return nil
}

func touchBackend() string {
	switch touchTier {
	case 1:
		return "java_bridge"
	case 2:
		return "c_driver"
	default:
		return "shell_input"
	}
}

// failTouchLocked 只做同通道抬起，shell尚未发送的缓冲手势直接丢弃。
func failTouchLocked(cause error) error {
	backend := touchBackend()
	var cleanup error
	if touchTier == 1 {
		cleanup = javaStep("cleanup_up", "u 0 "+itoa(uLastX, uLastY))
	}
	if touchTier == 2 {
		injMu.Lock()
		cleanup = cResult("cleanup_up", C.inj_up())
		injMu.Unlock()
	}
	log.Printf("[input] gesture=%d command=touch backend=%s phase=end ok=false elapsed_ms=%d error=%v cleanup_error=%v", touchID, backend, time.Since(tst).Milliseconds(), cause, cleanup)
	touchTier = 0
	return cause
}

func TouchUpChecked() error {
	tMu.Lock()
	defer tMu.Unlock()
	return finishTouchLocked()
}

func finishTouchLocked() error {
	if touchTier == 0 {
		return nil
	} // 断线清理可重复调用。
	backend := touchBackend()
	var err error
	switch touchTier {
	case 1:
		err = javaStep("up", "u 0 "+itoa(uLastX, uLastY))
	case 2:
		injMu.Lock()
		err = cResult("up", C.inj_up())
		injMu.Unlock()
	case 3:
		ax, ay := px(tsx, tsy)
		bx, by := px(tlx, tly)
		if math.Abs(float64(ax-bx)) < 12 && math.Abs(float64(ay-by)) < 12 {
			err = shellInput("touch", "input tap "+itoa(ax, ay))
		} else {
			dur := int(time.Since(tst) / time.Millisecond)
			if dur < 50 {
				dur = 50
			}
			err = shellInput("touch", "input swipe "+itoa(ax, ay, bx, by, dur))
		}
	}
	if err != nil {
		return failTouchLocked(err)
	}
	log.Printf("[input] gesture=%d command=touch backend=%s phase=end ok=true elapsed_ms=%d", touchID, backend, time.Since(tst).Milliseconds())
	touchTier = 0
	return nil
}

// LongPressChecked 默认长按600ms；通道选择与点击一致。
func LongPress(nx, ny float64, durMs int) { logInputError(LongPressChecked(nx, ny, durMs)) }
func LongPressChecked(nx, ny float64, durMs int) error {
	if err := lockGesture(); err != nil {
		return err
	}
	defer tMu.Unlock()
	if durMs <= 0 {
		durMs = 600
	}
	if Humanize {
		nx, ny = jitterPoint(nx, ny)
		durMs += rndRange(-durMs/8, durMs/8+1)
	}
	x, y := px(nx, ny)
	preTouchDelay()
	if CFirst() && haveInj {
		return cPress("long_press", nx, ny, durMs, false)
	}
	cUnavailable("long_press")
	up := "u 0 " + itoa(x, y)
	used, err := tryJavaInput("long_press", "d 0 "+itoa(x, y), up, func() error {
		time.Sleep(time.Duration(durMs) * time.Millisecond)
		return javaStep("up", up)
	})
	if used {
		return err
	}
	if haveInj {
		return cPress("long_press", nx, ny, durMs, false)
	}
	return shellInput("long_press", "input swipe "+itoa(x, y, x, y, durMs))
}

// Pinch 双指缩放:两指沿水平轴从 中心±fromR 移到 中心±toR(半径按屏宽比例)。
// toR<fromR=捏合缩小,toR>fromR=张开放大。仅 utils(多指 injectInputEvent)可用;
// 无 utils 返回 false(input/dev-input 单指兜底不支持真多点触控)。
func Pinch(cnx, cny, fromR, toR float64, durMs int) bool {
	err := PinchChecked(cnx, cny, fromR, toR, durMs)
	logInputError(err)
	return err == nil
}

// PinchChecked 当前C驱动仅单指；双指始终走Java，不以单指滑动假冒双指。
func PinchChecked(cnx, cny, fromR, toR float64, durMs int) error {
	if err := lockGesture(); err != nil {
		return err
	}
	defer tMu.Unlock()
	if durMs <= 0 {
		durMs = 300
	}
	cx, cy := px(cnx, cny)
	sw, _ := screen()
	fr, tr := int(fromR*float64(sw)), int(toR*float64(sw))
	log.Printf("[input] command=pinch policy=%s c_supported=false selected=java_bridge", InputBackend)
	used, err := tryJavaInput("pinch", "d 0 "+itoa(cx-fr, cy), "u 0 "+itoa(cx-tr, cy), func() (err error) {
		// 第二指即使回执丢失也可能已经按下，失败时仍须在同一通道尝试抬起。
		defer func() {
			if err != nil {
				_ = javaStep("cleanup_up1", "u 1 "+itoa(cx+tr, cy))
			}
		}()
		if err = javaStep("down1", "d 1 "+itoa(cx+fr, cy)); err != nil {
			return err
		}
		steps := durMs / 16
		if steps < 4 {
			steps = 4
		}
		for i := 1; i <= steps; i++ {
			t := float64(i) / float64(steps)
			r := int(float64(fr) + (float64(tr)-float64(fr))*t)
			if err = javaStep("move0", "m 0 "+itoa(cx-r, cy)); err != nil {
				return err
			}
			if err = javaStep("move1", "m 1 "+itoa(cx+r, cy)); err != nil {
				return err
			}
			time.Sleep(time.Duration(durMs/steps) * time.Millisecond)
		}
		if err = javaStep("up0", "u 0 "+itoa(cx-tr, cy)); err != nil {
			return err
		}
		return javaStep("up1", "u 1 "+itoa(cx+tr, cy))
	})
	if !used {
		return errors.New("Java桥不可用，双指手势未执行")
	}
	return err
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
