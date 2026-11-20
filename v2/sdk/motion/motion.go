// Package motion 触控与按键注入(仿 AutoGo motion 包)。坐标一律归一化 0..1。
// 事件注入的真正实现在 inject.c(C:struct input_event 大小随架构自动正确);
// Go 只经 cgo 调用。找不到可用注入器时回退 `input` 命令(通用兜底)。
package motion

/*
#include <stdlib.h>
#include <errno.h>   // 失败按 -errno 回传:区分『前置检查失败可换通道』与『发了一半结果未知』
int  inj_open(const char* dev, int mx, int my, int pmax, int mmax);
int  inj_probe(void);
int  inj_slots(void);
int  inj_frame_n(int mask, const double *values);
int inj_reset(int force);
int inj_protocol(void);
int inj_axes(void);
int inj_busy(void);
int inj_slot_query(void);
int inj_owned(void);
void inj_close(void);
*/
import "C"

import (
	"context"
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
	"autogov1/v2/sdk/motion/curve"
	screenpkg "autogov1/v2/sdk/motion/screen"
	"autogov1/v2/sdk/shell"
)

var (
	// dpPx 1dp 对应多少像素(= dpi/160)。抖动幅度必须按 dp 而不是像素定义:
	// 手指落点误差是【物理量】,同样的像素数在 1080p 和 2K 屏上物理大小差一倍。
	dpPx    = 3.0
	haveInj bool // C 注入器可用；所有运行期触摸都由tMu串行保护。
)

// InputBackend 可由启动参数覆盖；测试制品也可通过链接参数设置默认值。
// 本轮内核默认C优先；可用-input-backend=java-first恢复Java优先。
// Contact与Frame供SDK调用方直接构造轨迹，底层契约由纯计算包统一维护。
type Contact = gesture.Contact
type Frame = gesture.Frame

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

// touchGesture 保存一次手势选定的通道、触点与方向快照。
// 点击、滑动、长按、双指和网页跟手共用这套选择、写帧、清理逻辑。
type touchGesture struct {
	command, backend string
	id               uint64
	started          time.Time
	mask             int // 每一位表示对应ID的触点是否按下。
	points           [gesture.MaxContacts][2]float64
	origin           [2]float64
	axes             [gesture.MaxContacts][6]float64
	rotation         int
}

var displayRotation atomic.Int32
var inputMetadata atomic.Value

// SetRotation跟随显示方向刷新；一次手势始终使用开始时的快照。
func SetRotation(rotation int) { displayRotation.Store(int32(rotation & 3)) }

var errInputNotSent = errors.New("触摸通道不可用，尚未发送")

// beginTouch 是唯一的触摸通道优先级入口；只在动作明确未发送时尝试下一层。
func beginTouch(command string, fingers int, x, y float64, initial ...gesture.Frame) (*touchGesture, error) {
	if math.IsNaN(x+y) || math.IsInf(x+y, 0) || x < 0 || x > 1 || y < 0 || y > 1 {
		return nil, errors.New("触摸坐标无效，动作未执行")
	}
	order := [3]string{"c_driver", "java_bridge", "shell_input"}
	if !CFirst() {
		order[0], order[1] = order[1], order[0]
	}
	g := &touchGesture{command: command, id: inputSequence.Add(1), started: time.Now(), origin: [2]float64{x, y}, rotation: int(displayRotation.Load())}
	for i := range g.axes {
		for a := range g.axes[i] {
			g.axes[i][a] = -1
		}
	}
	points := [gesture.MaxContacts][2]float64{{x, y}}
	mask, requiredAxes := 1, 0
	if len(initial) > 0 {
		mask, points = g.load(initial[0])
		for _, f := range initial {
			for _, p := range f.Contacts {
				for a, v := range []*float64{p.Pressure, p.TouchMajor, p.TouchMinor, p.WidthMajor, p.WidthMinor, p.Orientation} {
					if v != nil {
						requiredAxes |= 1 << (a + 2)
					}
				}
			}
		}
	}
	for _, backend := range order {
		if backend == "c_driver" {
			slots := 0
			if haveInj {
				slots = int(C.inj_slots())
			}
			if slots < fingers || requiredAxes & ^int(C.inj_axes()) != 0 {
				log.Printf("[input] gesture=%d backend=c_driver skipped=true available_slots=%d required_slots=%d", g.id, slots, fingers)
				continue
			}
		}
		if backend == "java_bridge" && requiredAxes != 0 {
			continue
		}
		if backend == "shell_input" && (fingers > 1 || command == "gesture") {
			continue
		} // shell不能假冒双指。
		if backend == "c_driver" && (C.inj_owned() != 0 || C.inj_busy() > 0) {
			return nil, errors.New("触屏存在未释放或人工触点，本次动作未开始；松手后重试或先核对输入状态")
		}
		if backend != "c_driver" && os.Getenv("AGENT_TOUCH_DEVICE") != "" {
			return nil, errors.New("指定物理触屏不可用，已阻止跨屏回退")
		}
		g.backend = backend
		log.Printf("[input] gesture=%d command=%s backend=%s phase=start", g.id, command, backend)
		err := g.frame(mask, points)
		if errors.Is(err, errInputNotSent) {
			log.Printf("[input] gesture=%d backend=%s not_sent=true fallback=true", g.id, backend)
			g.mask = 0
			continue
		}
		if err != nil {
			return nil, g.finish(err)
		}
		return g, nil
	}
	return nil, errors.New("没有满足触点数量及可选轴要求的输入通道，手势未执行")
}

func (g *touchGesture) failure(stage string) error {
	return &InputError{Backend: g.backend, Stage: stage}
}

// load保持已抬起触点的最后坐标，避免Java的up事件突然跳到原点。
func (g *touchGesture) load(frame gesture.Frame) (int, [gesture.MaxContacts][2]float64) {
	points := g.points
	mask := 0
	for _, p := range frame.Contacts {
		mask |= 1 << p.ID
		points[p.ID] = [2]float64{p.X, p.Y}
		for a, v := range []*float64{p.Pressure, p.TouchMajor, p.TouchMinor, p.WidthMajor, p.WidthMinor, p.Orientation} {
			g.axes[p.ID][a] = -1
			if v != nil {
				g.axes[p.ID][a] = *v
			}
		}
	}
	return mask, points
}

// frame将本帧全部触点合并到一次SYN_REPORT；通道在整段手势内不变。
func (g *touchGesture) frame(mask int, points [gesture.MaxContacts][2]float64) error {
	old := g.mask
	g.mask, g.points = mask, points // 先记可能写入的触点；丢回执也能尝试全部抬起。
	if g.backend == "shell_input" {
		return nil
	}
	stage := "move"
	if mask & ^old != 0 {
		stage = "down"
	} else if old & ^mask != 0 {
		stage = "up"
	}
	if g.backend == "c_driver" {
		var values [gesture.MaxContacts * 8]C.double
		for i := 0; i < gesture.MaxContacts; i++ {
			x, y := gesture.ToNatural(points[i][0], points[i][1], g.rotation)
			values[i*8], values[i*8+1] = C.double(x), C.double(y)
			for a, v := range g.axes[i] {
				values[i*8+2+a] = C.double(v)
			}
		}
		result := C.inj_frame_n(C.int(mask), (*C.double)(unsafe.Pointer(&values[0])))
		if result != 0 {
			if old == 0 && (result == -C.EBUSY || result == -C.EINVAL || result == -C.ENOSPC || result == -C.EOPNOTSUPP) {
				g.mask = 0
				return errors.New("C输入前置检查未通过，动作未开始")
			}
			g.mask = old | mask
			return g.failure(stage)
		}
		return nil
	}
	for i := range g.axes {
		if mask&(1<<i) != 0 {
			for _, v := range g.axes[i] {
				if v >= 0 {
					return g.failure("Java桥不支持显式可选轴")
				}
			}
		}
	}
	var first error
	sent := false
	for finger := 0; finger < gesture.MaxContacts; finger++ {
		bit := 1 << finger
		action := "m"
		if mask&bit != 0 && old&bit == 0 {
			action = "d"
		} else if mask&bit == 0 && old&bit != 0 {
			action = "u"
		} else if mask&bit == 0 {
			continue
		}
		x, y := px(points[finger][0], points[finger][1])
		ack, ok := utilsExec(action + " " + itoa(finger, x, y))
		if ok {
			sent = true
			continue
		}
		if old == 0 && !sent && (ack == ackNoBridge || ack == ackNotSent) {
			return errInputNotSent
		}
		if first == nil {
			first = g.failure(stage)
		}
		if mask != 0 {
			return first
		} // 写入中途失败立即停；清理时则继续抬起剩余手指。
	}
	if first != nil {
		g.mask = old | mask
	}
	return first
}

// finish 统一记录结果并清理；失败只清理当前通道，不重播动作。
func (g *touchGesture) finish(err error) error {
	if err == nil && g.backend == "shell_input" && g.mask != 0 {
		ax, ay := px(g.origin[0], g.origin[1])
		bx, by := px(g.points[0][0], g.points[0][1])
		line := "input tap " + itoa(ax, ay)
		if math.Abs(float64(ax-bx)) >= 12 || math.Abs(float64(ay-by)) >= 12 {
			line = "input swipe " + itoa(ax, ay, bx, by, max(50, int(time.Since(g.started)/time.Millisecond)))
		}
		err = g.shell(line)
	}
	if g.mask != 0 {
		if cleanup := g.frame(0, g.points); cleanup != nil {
			log.Printf("[input] gesture=%d cleanup_error=%v", g.id, cleanup)
			if err == nil {
				err = cleanup
			}
			_ = g.frame(0, g.points) // 同一通道再次抬起，不会重新按下。
		}
	}
	log.Printf("[input] gesture=%d command=%s backend=%s phase=end ok=%t elapsed_ms=%d error=%v", g.id, g.command, g.backend, err == nil, time.Since(g.started).Milliseconds(), err)
	return err
}

func (g *touchGesture) shell(line string) error {
	if err := shell.Run(line); err != nil {
		return g.failure("execute")
	}
	return nil
}

// runTouch 让完整手势共用互斥、优先级、日志和异常清理；网页跟手逐帧复用相同对象。
func runTouch(command string, fingers int, x, y float64, shellLine string, action func(*touchGesture) error) (err error) {
	if err = lockGesture(); err != nil {
		return err
	}
	defer tMu.Unlock()
	g, err := beginTouch(command, fingers, x, y)
	if err != nil {
		return err
	}
	err = g.failure("处理器异常") // action发生panic时仍按结果未知清理；panic继续交给命令层。
	defer func() { err = g.finish(err) }()
	if g.backend == "shell_input" {
		g.mask = 0
		return g.shell(shellLine)
	}
	return action(g)
}

// Init 记录屏幕尺寸与像素密度,打开并探测 /dev/input 注入器。返回是否拿到低延迟注入器。
// dpi 传 0 表示未知,按 xxhdpi(480)估。
func Init(screenW, screenH, dpi int) bool {
	screenpkg.Set(screenW, screenH)
	if dpi > 0 {
		dpPx = float64(dpi) / 160 // Android 定义:1dp = dpi/160 像素
	}
	haveInj = false
	for _, candidate := range touchCandidates() {
		cdev := C.CString(candidate.path)
		ok := C.inj_open(cdev, C.int(candidate.mx), C.int(candidate.my), C.int(candidate.pmax), C.int(candidate.mmax)) == 0 && C.inj_probe() == 0
		C.free(unsafe.Pointer(cdev))
		if !ok {
			C.inj_close()
			continue
		}
		haveInj = true
		inputMetadata.Store(map[string]any{"backend": "c_driver", "device": candidate.path, "maxContacts": int(C.inj_slots()), "protocol": int(C.inj_protocol()), "axisMask": int(C.inj_axes()), "physicalTouchQuery": C.inj_slot_query() != 0})
		log.Printf("[motion] C触屏就绪 device=%s slots=%d protocol=%d axes=%d", candidate.path, int(C.inj_slots()), int(C.inj_protocol()), int(C.inj_axes()))
		return true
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
func TapChecked(nx, ny float64) error { return pressChecked("tap", nx, ny, 30, true) }

func pressChecked(command string, nx, ny float64, hold int, tap bool) error {
	if Humanize {
		nx, ny = jitterPoint(nx, ny)
		if tap {
			hold = tapHoldMs()
		} else {
			hold += rndRange(-hold/8, hold/8+1)
		}
	}
	x, y := px(nx, ny)
	line := "input tap " + itoa(x, y)
	if !tap {
		line = "input swipe " + itoa(x, y, x, y, hold)
	}
	preTouchDelay()
	return runTouch(command, 1, nx, ny, line, func(g *touchGesture) error {
		time.Sleep(time.Duration(hold) * time.Millisecond)
		if tap && Humanize {
			g.points[0][0], g.points[0][1] = microMove(nx, ny)
			if g.backend == "c_driver" {
				return g.frame(1, g.points)
			}
		}
		return nil // runTouch统一抬起。
	})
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

// 【抬手前的减速只给"拖拽"】甩动(翻页)必须保留抬手瞬间的末速度:
// VelocityTracker 用最后约 100ms 的位移算速度, 一减速就判不出 fling
// (见 curve.Fling 的注释)。所以按【线速度】区分两种意图:
//
//	快 → 甩动,末段保持速度;  慢 → 拖拽,末段减速再停顿一下。
const (
	swipeTailFrames       = 2    // 拖拽收尾时用于减速的帧数
	swipeFlingMinPxPerSec = 1500 // 低于这个线速度按拖拽处理(甩动目标是 2500)
)

// swipeIsDrag 按真实像素线速度判断这次滑动是不是"拖到指定位置"。
func swipeIsDrag(x1, y1, x2, y2 float64, durMs int) bool {
	if durMs <= 0 {
		return false
	}
	w, h := screen()
	dist := math.Hypot((x2-x1)*float64(w), (y2-y1)*float64(h))
	return dist/(float64(durMs)/1000) < swipeFlingMinPxPerSec
}

// swipeTailPauseMs 减速后、抬手前的停顿:10~20ms。
// 真人到点后会"稳住"一下再抬手,这段零位移是拖拽里很稳定的真人特征。
func swipeTailPauseMs() int { return 10 + rndRange(0, 11) }

// decelerateTail 把最后 n 帧的位移逐帧收窄,模拟人手到点前的减速。
//
// 只收窄"接近终点的那几步",末帧仍然落在终点 —— 业务语义(滑到哪)不变。
// 步长比例取 0.72 → 0.90 → 1.0:先大步逼近、再小步对齐,视觉上是减速,
// 而不是匀速走到头。
func decelerateTail(points [][2]float64, n int) [][2]float64 {
	if n <= 0 || len(points) <= n+1 {
		return points
	}
	start := len(points) - n
	from := points[start-1]
	to := points[len(points)-1]
	profile := [3]float64{0.72, 0.90, 1.0}
	for i := 0; i < n; i++ {
		f := profile[min(i, len(profile)-1)]
		points[start+i] = [2]float64{
			from[0] + (to[0]-from[0])*f,
			from[1] + (to[1]-from[1])*f,
		}
	}
	return points
}

// Swipe 归一化滑动(整段原子)。
//
// durMs<=0 时按 flingTargetPxPerSec 和【设备真实分辨率】自己算 —— 上层
// (server/brain)不知道设备多大,也不该知道,它只表达"从哪滑到哪"。
func Swipe(x1, y1, x2, y2 float64, durMs int) {
	logInputError(SwipeChecked(x1, y1, x2, y2, durMs))
}

// SwipeChecked 返回注入结果，曲线与节奏仍使用现有轨迹算法。
func SwipeChecked(x1, y1, x2, y2 float64, durMs int) error {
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
	// 【起点也要抖】点击早就用 jitterPoint 抖了,滑动原来没有 —— 每次都从
	// 同一个像素起手,是最容易抓的自动化特征之一。这里按同样的 0.5dp 抖起点;
	// 终点不动,避免影响"滑到哪"的业务语义。
	sx, sy := x1, y1
	if Humanize {
		sx, sy = jitterPoint(x1, y1)
	}
	steps, minimum := durMs/16, 2
	if Humanize {
		steps, minimum = durMs/gesture.FrameMs(), 6
	}
	steps = max(steps, minimum)
	points := make([][2]float64, steps)
	if Humanize {
		points = humanPath(sx, sy, x2, y2, steps, durMs)
	} else {
		for i := range points {
			t := float64(i+1) / float64(steps)
			points[i] = [2]float64{sx + (x2-sx)*t, sy + (y2-sy)*t}
		}
	}
	tailPause := 0
	if Humanize && swipeIsDrag(sx, sy, x2, y2, durMs) {
		points = decelerateTail(points, swipeTailFrames)
		tailPause = swipeTailPauseMs()
	}
	ax, ay := px(sx, sy)
	bx, by := px(x2, y2)
	preTouchDelay()
	return runTouch("swipe", 1, sx, sy, "input swipe "+itoa(ax, ay, bx, by, durMs), func(g *touchGesture) error {
		if traceOn {
			log.Printf("[motion] trace %v", points)
		}
		if Humanize && g.backend == "c_driver" {
			for k, plant := 0, 1+int(rnd()*3); k < plant; k++ {
				time.Sleep(time.Duration(gesture.FrameMs()) * time.Millisecond)
				if err := g.frame(1, g.points); err != nil {
					return err
				}
			}
		}
		for _, p := range points {
			g.points[0] = p
			if err := g.frame(1, g.points); err != nil {
				return err
			}
			delay := time.Duration(durMs/steps) * time.Millisecond
			if Humanize {
				delay = stepDelay(durMs / steps)
			}
			time.Sleep(delay)
		}
		if tailPause > 0 {
			// 停在终点再抬手:真人到点后有几毫秒到二十几毫秒的"稳住"过程。
			time.Sleep(time.Duration(tailPause) * time.Millisecond)
		}
		return nil
	})
}

// TouchDown/Move/Up 供网页跟手，手势期间持有同一个通道对象。
var (
	tMu         sync.Mutex
	activeTouch *touchGesture
)

func lockGesture() error {
	tMu.Lock()
	if activeTouch != nil {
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

// TouchFrameChecked用于实时多指状态快照；空触点列表统一抬起，断线清理仍复用TouchUp。
func TouchFrameChecked(frame gesture.Frame) error {
	if frame.AtMS != 0 {
		return errors.New("实时触摸不能包含延迟")
	}
	if err := gesture.ValidateContacts(frame.Contacts); err != nil {
		return err
	}
	tMu.Lock()
	defer tMu.Unlock()
	if activeTouch == nil {
		if len(frame.Contacts) == 0 {
			return nil
		}
		required := 1
		for _, p := range frame.Contacts {
			required = max(required, p.ID+1)
		}
		first := frame.Contacts[0]
		var err error
		activeTouch, err = beginTouch("touch", required, first.X, first.Y, frame)
		return err
	}
	g := activeTouch
	if len(frame.Contacts) == 0 {
		activeTouch = nil
		return g.finish(nil)
	}
	mask, points := g.load(frame)
	if err := g.frame(mask, points); err != nil {
		activeTouch = nil
		return g.finish(err)
	}
	return nil
}

func TouchDownChecked(nx, ny float64) error {
	tMu.Lock()
	defer tMu.Unlock()
	if activeTouch != nil {
		err := activeTouch.finish(activeTouch.failure("重复down"))
		activeTouch = nil
		return err
	}
	var err error
	activeTouch, err = beginTouch("touch", 1, nx, ny)
	return err
}
func TouchMoveChecked(nx, ny float64) error {
	tMu.Lock()
	defer tMu.Unlock()
	if activeTouch == nil {
		return errors.New("触摸未按下，本次移动未执行")
	}
	g := activeTouch
	g.points[0] = [2]float64{nx, ny}
	if err := g.frame(1, g.points); err != nil {
		activeTouch = nil
		return g.finish(err)
	}
	return nil
}
func TouchUpChecked() error {
	tMu.Lock()
	defer tMu.Unlock()
	if activeTouch == nil {
		return nil
	}
	g := activeTouch
	activeTouch = nil
	return g.finish(nil)
}

// LongPressChecked 默认长按600ms，与点击共用按下、保持、抬起逻辑。
func LongPress(nx, ny float64, durMs int) { logInputError(LongPressChecked(nx, ny, durMs)) }
func LongPressChecked(nx, ny float64, durMs int) error {
	if durMs <= 0 {
		durMs = 600
	}
	return pressChecked("long_press", nx, ny, durMs, false)
}

// Pinch 双指缩放，半径为屏宽比例；C至少有两个slot时按统一优先级执行，否则尝试Java。
func Pinch(cnx, cny, fromR, toR float64, durMs int) bool {
	err := PinchChecked(cnx, cny, fromR, toR, durMs)
	logInputError(err)
	return err == nil
}
func PinchChecked(cnx, cny, fromR, toR float64, durMs int) error {
	radius := math.Max(fromR, toR)
	if math.IsNaN(cnx+cny+fromR+toR) || math.IsInf(cnx+cny+fromR+toR, 0) || fromR <= 0 || toR <= 0 || cnx-radius < 0 || cnx+radius > 1 || cny < 0 || cny > 1 {
		return errors.New("双指坐标或半径无效，两个触点必须位于屏幕内")
	}
	if durMs <= 0 {
		durMs = 300
	}
	steps := max(4, durMs/16)
	return runTouch("pinch", 2, cnx-fromR, cny, "", func(g *touchGesture) error {
		g.points[1] = [2]float64{cnx + fromR, cny}
		// 【两指错峰落下】第一根手指已经由 beginTouch 按下,这里等 1~3 帧
		// (默认 8ms/帧 → 8~24ms)再落第二根。真人两指不会在同一毫秒触屏,
		// 同帧落下是双指手势里最容易识别的机器特征之一。
		if Humanize {
			for k, n := 0, 1+rndRange(0, 3); k < n; k++ {
				time.Sleep(time.Duration(gesture.FrameMs()) * time.Millisecond)
			}
		}
		if err := g.frame(3, g.points); err != nil {
			return err
		}
		for i := 1; i <= steps; i++ {
			r := fromR + (toR-fromR)*float64(i)/float64(steps)
			g.points = [gesture.MaxContacts][2]float64{{cnx - r, cny}, {cnx + r, cny}}
			if err := g.frame(3, g.points); err != nil {
				return err
			}
			time.Sleep(time.Duration(durMs/steps) * time.Millisecond)
		}
		return nil
	})
}

// GestureChecked支持最多十指的完整状态帧，旋转、平移、拖拽和组合手势均用同一协议表达。
func GestureChecked(ctx context.Context, frames []gesture.Frame) (err error) {
	if err = gesture.ValidateFrames(frames); err != nil {
		return err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = lockGesture(); err != nil {
		return err
	}
	defer tMu.Unlock()
	first := frames[0].Contacts[0]
	required := 1
	for _, frame := range frames {
		for _, p := range frame.Contacts {
			required = max(required, p.ID+1)
		}
	}
	g, err := beginTouch("gesture", required, first.X, first.Y, frames...)
	if err != nil {
		return err
	}
	err = g.failure("处理器异常")
	defer func() { err = g.finish(err) }()
	if g.backend == "shell_input" {
		g.mask = 0
		return errors.New("通用轨迹需要C或Java逐帧通道，动作未执行")
	}
	started := time.Now()
	for _, frame := range frames[1:] {
		delay := time.Until(started.Add(time.Duration(frame.AtMS) * time.Millisecond))
		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return g.failure("轨迹已取消")
			case <-timer.C:
			}
		}
		if ctx.Err() != nil {
			return g.failure("轨迹已取消")
		}
		mask, points := g.load(frame)
		if err = g.frame(mask, points); err != nil {
			return err
		}
	}
	return nil
}

// ResetInput只释放本进程的触点；force=true显式清除设备全部触点，可用于核对后恢复残留状态。
func ResetInput(force bool) error {
	tMu.Lock()
	defer tMu.Unlock()
	var cleanup error
	if activeTouch != nil {
		g := activeTouch
		activeTouch = nil
		if g.backend == "shell_input" {
			g.mask = 0
		} // 重置只丢弃缓冲，不补发尚未执行的手势。
		cleanup = g.finish(nil)
		if g.backend == "c_driver" {
			cleanup = nil
		} // 后面的原生reset再次确认全部自有触点释放。
	}
	if haveInj && C.inj_reset(C.int(boolInt(force))) != 0 {
		return &InputError{Backend: "c_driver", Stage: "reset"}
	}
	return cleanup
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

// InputInfo返回实际协商到的能力；动作执行时不阻塞查询通道等待手势结束。
func InputInfo() map[string]any {
	out := map[string]any{"policy": InputBackend, "cAvailable": haveInj, "rotation": int(displayRotation.Load()), "maxContacts": gesture.MaxContacts}
	if metadata := inputMetadata.Load(); metadata != nil {
		for k, v := range metadata.(map[string]any) {
			out[k] = v
		}
	}
	if tMu.TryLock() {
		defer tMu.Unlock()
		out["activeGesture"] = activeTouch != nil
		if haveInj {
			out["ownedMask"] = int(C.inj_owned())
			out["foreignContacts"] = int(C.inj_busy())
		}
	} else {
		out["activeGesture"] = true
	}
	return out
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
