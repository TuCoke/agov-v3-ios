// Package motion 触控与按键注入(仿 AutoGo motion 包)。坐标一律归一化 0..1。
// 事件注入的真正实现在 inject.c(C:struct input_event 大小随架构自动正确);
// Go 只经 cgo 调用。找不到可用注入器时回退 `input` 命令(通用兜底)。
package motion

import (
	"context"

	/*
	   #include <stdlib.h>
	   int  inj_open(const char* dev, int mx, int my, int pmax, int mmax);
	   int  inj_probe(void);
	   int  inj_down(double nx, double ny);
	   int  inj_move(double nx, double ny);
	   int  inj_up(void);
	   void inj_close(void);
	*/

	"os"

	"sync"
	"time"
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
func Init(screenW, screenH, dpi int) bool { var r0 bool; return r0 }

// Android 定义:1dp = dpi/160 像素

// HasInjector 是否有低延迟注入器。
func HasInjector() bool { var r0 bool; return r0 }

// screen 读当前屏幕尺寸。真身在 motion/screen 子包(那儿能跨平台测)。

// SetScreen 更新屏幕尺寸。屏幕旋转后必须调,否则归一化坐标会算到错的像素上。
//
// 为什么不在每次点击前现读:`wm size` 是一次 shell 往返(几十毫秒),
// 而点击是最高频的操作,加在这条路上等于给每个动作都上税。
// 旋转是低频事件,搭心跳(5s)的车刷新足够 —— 代价是转屏后最多 5s 内
// 的点击可能还按旧朝向算,但那几秒里人/模型通常也还在等页面稳定。
func SetScreen(w, h int) {}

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

// rndRange 返回 [lo, hi) 内的随机整数。

// humanPath 生成拟人化轨迹(二阶贝塞尔 + 缓动采样)。
// 控制点取中点沿垂线偏移 3%~8% 距离、方向随机 —— 手指绕关节运动本来就走弧线,
// 直线反而是不自然的。返回归一化坐标点序列。

// 垂线单位向量:控制点偏移和手部震颤都沿它
// 同点滑动(长按)没有垂线可言,退化成直线

// 生理震颤:人手有 8~12Hz 的微幅抖动。这一条来自一个反直觉的研究结论 ——
// 人偏好的运动是"略粗糙于最小急动度"的,数学上完美平滑的轨迹反而不像人手。
// 沿【垂线】方向叠加,避免干扰主方向上的进度分布。

// 0.35dp,同样按物理尺寸而非固定像素

// 时间进度(线性)
// 位移进度用【甩动】剖面:抬手时还有速度,翻页/切视频才认。
// 不能用最小急动度(curve.Ease):它把末速度减到 0,安卓判定不了 fling。

// gauss 标准正态随机数,截断到 ±2σ。
// 为什么用正态而不是均匀:FFitts law(Fitts 定律的手指触摸版)指出,手指点击存在
// 一个【与目标大小无关的绝对误差项】,且近似正态分布 —— 真人落点的散布本来就是这个形状。
// 截断是为了掐掉长尾:偶发的大偏移会把小控件点飞。

// jitterPoint 落点散布:目标点 + N(0,σ),σ 按【像素】定义。
//
// 必须按像素而不是归一化:屏幕不是正方形,同一个归一化 σ 在 1440×2560 上
// 会让纵向偏移是横向的 1.8 倍(原来 σ=0.002 → 横 2.9px / 纵 5.1px),
// 纵向密排的列表项很容易被点到隔壁行。
//
// σ=0.5dp 配 ±2σ 截断 ⇒ 最大偏移 1dp。按 dp 定义才能跨分辨率一致:
// 1080p(≈2x)约 ±2px、2K(≈3x)约 ±3px —— 物理尺寸相同,而不是像素数相同。
// 这个量级足够消除"每次点同一像素",又远小于任何可点控件(最小可点区通常 48dp)。

// microMove 抬手位置相对按下点的微移(真人按下到抬起,手指会轻微滑动)。
// 幅度压到 0.3dp:down 与 up 距离一旦接近系统 touch slop(通常 8dp),
// 点击会被判成拖动。

// tapHoldMs 按压时长:真人 tap 大致 45~130ms,原来恒定 30ms。

// stepDelay 采样间隔加 ±25% 抖动:真实触摸事件受系统调度影响,间隔不可能齐整。

func Tap(nx, ny float64) {}

// 落点微抖

// ① injectInputEvent(utils.dex,AutoGo 方案,首选)

// 必须走逐点接口:桥内置的 tap 把按压时长写死了,控制不了

// 抬手位置在按下点上做亚像素微移。不能再调 jitterPoint —— 那是在已抖过的点上
// 再抖一次,down/up 距离会翻倍并逼近 touch slop,点击可能被系统判成拖动。

// ② /dev/input

// 同上:抬手前的微移,不是二次抖动

// ③ 兜底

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
func Swipe(x1, y1, x2, y2 float64, durMs int) {}

// 时长本身也别每次一模一样

// 点太少画不出曲线,反而更像折线

// 打中点坐标:轨迹是曲线时它会偏离两端连线(垂直滑动尤其明显 —— 中点 x 不等于起点 x)。
// 走桥注入时事件不经过 /dev/input,getevent 抓不到,这行是唯一能看见轨迹的地方。

// MOTION_TRACE=1 时打完整轨迹。中点那行看不出最小急动度(它和二次缓动在中段几乎重合,
// 差异在两端的加减速)也看不出 1px 级的震颤,只有逐点序列能验。默认不开,免得刷屏。

// ① 桥:必须逐点发,桥内置的 swipe 是直线匀速插值,曲线走不了

// ② /dev/input

// ① injectInputEvent(utils.dex,首选)

// ② /dev/input:直线匀速

// ③ 兜底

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

func TouchDown(nx, ny float64) {}

// ① utils 真按下

// ② /dev/input

// ③ input 累积

func TouchMove(nx, ny float64) {}

func TouchUp() {}

// 几乎没动 = 点击

// 移动了 = 滑动(起点→终点直线)

// LongPress 归一化长按(默认 600ms)。① utils 按下→保持→抬起;② /dev/input;③ input 同点长 swipe。
func LongPress(nx, ny float64, durMs int) {}

// 长按时长也别每次分毫不差

// ① utils(injectInputEvent),按下后必须走同层抬起

// ② /dev/input

// ③ 同点长 swipe = 长按

// Pinch 双指缩放:两指沿水平轴从 中心±fromR 移到 中心±toR(半径按屏宽比例)。
// toR<fromR=捏合缩小,toR>fromR=张开放大。仅 utils(多指 injectInputEvent)可用;
// 无 utils 返回 false(input/dev-input 单指兜底不支持真多点触控)。
func Pinch(cnx, cny, fromR, toR float64, durMs int) bool { var r0 bool; return r0 }

// 首指按下失败=无 utils,放弃

// Key 按键。**系统/物理键**(导航 HOME/BACK/最近任务、电源、音量、静音、相机、菜单)由系统策略层
// (PhoneWindowManager)处理,injectInputEvent 常"返回成功却不生效"——实测 MI5X:HOME/电源/音量
// 注入无反应,且因注入"返回成功"→ 不再回退 → 彻底失效(控制台 音量/电源/亮屏 键点了没反应就是这个坑,
// socket 桥修稳后暴露)。故这些键直接走 `input keyevent`(实测有效、跨 ROM 稳:input keyevent 26 真切屏)。
// 其它键(字母/回车/媒体等)走 injectInputEvent 快,失败回退 input。
func Key(code int) {}

// HOME / BACK / 最近任务
// 音量+ / 音量- / 静音
// 电源
// 相机
// 菜单

// Text 输入文本。① 优先 utils.dex 的 UiAutomation ACTION_SET_TEXT(写当前焦点输入框,
// 支持中文/任意字符);② 回退 `input text`(仅 ASCII:空格转 %s,单引号包裹防注入)。
// Text 输入文字。优先 utils 桥的 ui.input(走框架 API,中文可用、自动找焦点),
// 桥不可用再回退 shell 的 input text。
//
// 返回实际生效的方式;两条路都不通返回 error —— 没有输入焦点、输入法被 ROM 拦
// 都是真实会发生的故障,原来是 `_ = shell.Run(...)` 把错误吞掉,
// 调用方只能一律假设"输入成功",错了也不知道。
func Text(s string) (string, error) { var r0 string; var r1 error; return r0, r1 }

// 桥有回执、只是这次没成 —— 和"桥连不上"是两回事,必须分开报。
//
// 真机上最常见的就是【当前没有输入焦点】(模型上一步按了返回键把键盘收了,
// 或者压根没点输入框)。原来这里把回执丢掉、一律退到 input text,中文再撞 255,
// 最后报出来的是"桥不可用,input text 也失败: exit status 255" ——
// 排查方向直接被带到桥和 adb 上,而真正要做的只是先点一下输入框。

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

// ClipPaste 把文本写进系统剪贴板再发粘贴键,用来输入中文。
//
// 全程 shell,不碰 utils 桥 —— 这是桥挂掉后唯一还能输中文的路径。
// 前提和 ui.input 一样:当前得有输入焦点(先点一下输入框)。
// KEYCODE_PASTE = 279。老机型(Android<10)没有 cmd clipboard,这里会如实报错。
func ClipPaste(s string) error { var r0 error; return r0 }

// 等粘贴落到输入框再动剪贴板 —— 立刻清会把还没读到的内容清掉。
// 这两步(等 + 清)是照 AutoGo ime.InputText 的做法补的。

// 清空剪贴板:发布的正文常有几百字,留在剪贴板里既是痕迹,
// 也会在用户下次手动粘贴时冒出来。清掉失败不算输入失败,所以忽略错误。

// isASCII 判断能否走 shell 的 input text —— 它只认 ASCII。

// 以下接口与V2原生输入实现同步；此包仅用于SDK编辑补全。
var InputBackend = "c-first"

type InputError struct{ Backend, Stage string }

func (e *InputError) Error() string                              { return "" }
func CFirst() bool                                               { return false }
func InputUncertain(error) bool                                  { return false }
func SetRotation(int)                                            {}
func TapChecked(float64, float64) error                          { return nil }
func TapInsideChecked(int, int, int, int) (int, int, error)      { return 0, 0, nil }
func SwipeChecked(float64, float64, float64, float64, int) error { return nil }
func LongPressChecked(float64, float64, int) error               { return nil }
func PinchChecked(float64, float64, float64, float64, int) error { return nil }
func TouchDownChecked(float64, float64) error                    { return nil }
func TouchMoveChecked(float64, float64) error                    { return nil }
func TouchUpChecked() error                                      { return nil }
func TouchFrameChecked(Frame) error                              { return nil }
func GestureChecked(context.Context, []Frame) error              { return nil }
func ResetInput(bool) error                                      { return nil }
func InputInfo() map[string]any                                  { return nil }

// 轨迹数据结构与原生SDK导出的别名保持字段一致，stub不依赖服务端模块。
type Contact struct {
	ID          int      `json:"id"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	Pressure    *float64 `json:"pressure,omitempty"`
	TouchMajor  *float64 `json:"touchMajor,omitempty"`
	TouchMinor  *float64 `json:"touchMinor,omitempty"`
	WidthMajor  *float64 `json:"widthMajor,omitempty"`
	WidthMinor  *float64 `json:"widthMinor,omitempty"`
	Orientation *float64 `json:"orientation,omitempty"`
}
type Frame struct {
	AtMS     int       `json:"atMs"`
	Contacts []Contact `json:"contacts"`
}
