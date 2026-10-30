package motion

import (
	"net"
	"os/exec"

	"sync"
)

// maxFrameBytes 单帧上限(对标 AutoGo ControlServer 的 MAX_BODY_BYTES 校验):
// 超过=流错位/污染,断桥重来而非盲读。控件树再大也远不到 32MB。
const maxFrameBytes = 32 * 1024 * 1024

// bridgeSocket 桥的抽象命名空间 socket 名(对标 AutoGo 的 @ags.socket)。
// Java 侧 LocalServerSocket("autogov-bridge") 监听,Go 侧 DialUnix("@autogov-bridge") 连。
const bridgeSocket = "@autogov-bridge"

// utils 框架桥:agent(shell 身份)用 app_process 拉起 utils.dex(com.autogov.utils.Utils),
// 该进程 LocalServerSocket 监听 @autogov-bridge;agent 连上后经 socket 发命令、读回执。
// 注入走 InputManager.injectInputEvent(= AutoGo 方案:快、多指、不吃 INJECT_EVENTS、不用无障碍、跨 ROM);
// UiAutomation 走同一桥。桥不可用则各能力回退到 /dev/input 或 input 命令。
//
// 传输为什么用 Unix 抽象 socket(对标 AutoGo,取代原 stdin/stdout 管道):
//   - 不依赖子进程 stdio 是否可用;帧化(4 字节长度前缀)无行长/64KB 限制;
//   - 断连(agent 退出)Java 侧 read 得 EOF 自行退出,桥随 agent 生死(防孤儿占 UiAutomation)。
//
// LD_LIBRARY_PATH 已在 main 启动时 Unsetenv(见 main.go),故这里起 app_process 不会被污染。
// UtilsDexPath 导出:main 启动时把内嵌 utils.dex 释放到这里(对标 AutoGo //go:embed ags.dex)。
const UtilsDexPath = "/data/local/tmp/utils.dex"

var (
	uMu    sync.Mutex
	uConn  net.Conn // 到桥的 socket 连接
	uProc  *exec.Cmd
	uState int // 0=未初始化 1=就绪 2=不可用(不再重试)
)

// utilsStart 确保 utils.dex 助手在跑且已连上(懒启动)。返回是否可用。调用方须持 uMu。

// 先杀旧桥,防孤儿占着 UiAutomation 连接(对标 AutoGo 启动时 pkill com.ags.Main)。

// 【顺手把别人的残留也清掉】。UiAutomation 全系统只有一个槽位(见 uislot.go),
// 孤儿 scrcpy / 卡住的 uiautomator / atx-agent 占着它,我们的控件树和粘贴就全废,
// 而投屏点击照常 —— 一半好一半坏,最难查(真机上就这么废过一次)。
// 起桥前清一次是最省事的时机:等失败了再抢,那条命令已经错给上层了。
// 只清名单里那几种已知残留,认不出的一律不动(绝不做"杀掉所有 app_process"这种事)。

// 拉起桥进程(它自己 LocalServerSocket 监听);stdio 丢弃,通信全走 socket。

// 连它监听的抽象 socket;桥 initInjector + bind 需要点时间,重试最多 ~5s。

// utilsExec 发一条命令,返回完整回执 + 是否成功(回执以 "ok" 开头)。
//
// 【自愈:UiAutomation 槽位被别人占了就抢回来再试一次】。
// 那个槽位全系统只有一个(见 uislot.go),被孤儿 scrcpy / uiautomator / 我们自己的
// 孤儿桥占着时,控件树、粘贴、滚动、长按全部失效,而投屏和点击照常 ——
// 一半好一半坏,最难查。桥现在会明确回 "err no_uiautomation <原因>",
// 认出这一种就清掉残留进程重试,不再让整台机器废在那儿等人来查。
//
// 只重试【一次】:抢完还失败说明占槽的不是我们认识的东西(日志里已写明),
// 再试也是同样的结果。

// 【桥进程在我们不知情的时候没了 → 重连重试一次】
//
// 这是"设备闲久了第一次操作必然失败"的根因:桥被系统干掉(内存压力 LMK、
// doze/App Standby 冻结、或者被别的东西 pkill)之后,agent 这边 uState 还是"就绪"、
// 手里是个废连接。于是【下一条命令必然失败一次】,失败时才把状态清掉,
// 再下一条才会重新拉起桥 —— 表现就是"闲了很久,第一次粘贴报错,重试一下又好了",
// 而且事后完全复现不了(桥已经被重新拉起来了)。
//
// 【只在确定"没发出去"时重试】ackNotSent 是写 socket 就失败,一个字节都没送到;
// 而 ackLost 是发出去了、回执丢了 —— 那条命令可能已经执行了一半,重试会
// 粘贴两次 / 点击两次,还看不出来。这个区分是这段代码的全部要点。

// 传输层失败的三个哨兵值。【必须分清,因为能不能重试完全取决于它】:
//
//	ackNotSent   请求【没发出去】(桥进程已经不在了,写 socket 直接 EPIPE)→ 重试是安全的
//	ackLost      请求【已经发出去】但回执没收到 → 那条命令可能已经执行了一半,
//	             绝不能重试:粘贴会粘两次、点击会点两次,而且看不出来
//	ackNoBridge  桥根本起不起来 → 重试没有意义
const (
	ackNotSent  = ""
	ackLost     = "err bridge_lost"
	ackNoBridge = "err no_bridge"
)

// utilsExecLocked 真正的一问一答。调用方须持 uMu。
// 帧化:请求 [4 字节大端长度][UTF-8 body];回执同格式。串行(uMu),一问一答。

// ui.dump 含 waitForIdle,给宽点
// 写请求帧

// 写不进去 = 对面进程已经没了(unix socket 的对端关了,write 立刻 EPIPE)。
// 这条命令一个字节都没送到,重试完全安全 —— 交给上层重连后再来一次。

// 读回执帧

// utilsCmd 发一条命令,只关心成败(注入类用)。

// UtilsExec 导出给 uiacc 等包:控件树 dump/click 走 utils(UiAutomation)。
func UtilsExec(line string) (string, bool) { var r0 string; var r1 bool; return r0, r1 }

// UtilsGrabFrame 经桥让 Java 侧【进程内】截屏(SurfaceControl.screenshot),避开 screencap 起进程(~150ms)。
// 回执体是二进制帧 [4:w LE][4:h LE][w*h*4 RGBA],这里读原始字节(不当文本)。
// 返回像素区(RGBA,w*h*4)+ 宽高;桥不可用/截屏失败(如安全内容)返回 ok=false,调用方回退 screencap。
// 同步一问一答(uMu 串行),无并发 → 无需共享内存/防撕裂。
func UtilsGrabFrame() (rgba []byte, w, h int, ok bool) { return }

// 只在桥【已经连着】时才走 pull;没连就别为一帧去启动它 —— 启动+连接最多 5s,
// 在 A14 等机型上桥可能慢/挂,会把每次找图找色/OCR 拖到超时。直接返回 false 让上层回退 screencap
// (现代机 screencap ~200-300ms,够快)。桥由注入/控件树按需启动;起来了 pull 自然启用。

// "err" 或异常 → 回退

// utilsDropLocked 运行中出错:关连接、杀桥、置未初始化(下次调用会尝试重启一次;失败则永久回退)。

// UtilsAvailable 探测桥是否可用(可用于诊断/日志)。
func UtilsAvailable() bool { var r0 bool; return r0 }
