package motion

import (
	"encoding/binary"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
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
// UtilsDexPath 曾写死成 /data/local/tmp/autogov2/utils.dex —— 在【无 root 的 APK 壳】
// 场景下必然失败:壳把内核和 dex 铺在自己的外部私有目录(它写不进 /data/local/tmp),
// agent 也就跑在那儿;写死的路径既写不进去、app_process 也读不到 → err no_bridge →
// 桥编码器不可用 → 控制台"WebRTC 已连接但没画面"。这是"同一件事两套路径"的又一次复现。
//
// 现在的规则:**dex 跟内核放同一个目录**(= 正在运行的 bin 所在目录),因为壳铺内核和
// dex 用的是同一条决策;只有那个目录不可写(如 shell 身份手工部署)才退回旧路径。
var UtilsDexPath = resolveUtilsDexPath()

// resolveUtilsDexPath 决定 dex 放哪儿:
//  1. bin 同目录可写 → 用它(与内核同一布局,天然配套)
//  2. 否则退回 /data/local/tmp/autogov2(有 root / shell 部署的老布局)
func resolveUtilsDexPath() string {
	const fallback = "/data/local/tmp/autogov2/utils.dex"
	exe, err := os.Executable()
	if err != nil {
		return fallback
	}
	dir := filepath.Dir(strings.TrimSuffix(exe, " (deleted)"))
	if dir == "" || dir == "." {
		return fallback
	}
	probe := filepath.Join(dir, ".autogov-write-probe")
	f, err := os.OpenFile(probe, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return fallback
	}
	_ = f.Close()
	_ = os.Remove(probe)
	return filepath.Join(dir, "utils.dex")
}

var (
	uMu              sync.Mutex
	uConn            net.Conn // 到桥的 socket 连接
	uProc            *exec.Cmd
	uState           int           // 0=未初始化 1=就绪 2=不可用(不再重试)
	bridgeGeneration atomic.Uint64 // 辅助连接必须绑定当前桥进程，不能复用旧进程的 socket。
)

// utilsStart 确保 utils.dex 助手在跑且已连上(懒启动)。返回是否可用。调用方须持 uMu。
func utilsStart() bool {
	if uState == 1 {
		return true
	}
	if uState == 2 {
		return false
	}
	// 先杀旧桥,防孤儿占着 UiAutomation 连接(对标 AutoGo 启动时 pkill com.ags.Main)。
	_ = exec.Command("sh", "-c", "pkill -f com.autogov.utils.Utils >/dev/null 2>&1").Run()
	// 【顺手把别人的残留也清掉】。UiAutomation 全系统只有一个槽位(见 uislot.go),
	// 孤儿 scrcpy / 卡住的 uiautomator / atx-agent 占着它,我们的控件树和粘贴就全废,
	// 而投屏点击照常 —— 一半好一半坏,最难查(真机上就这么废过一次)。
	// 起桥前清一次是最省事的时机:等失败了再抢,那条命令已经错给上层了。
	// 只清名单里那几种已知残留,认不出的一律不动(绝不做"杀掉所有 app_process"这种事)。
	if killed := reclaimUiAutomationLocked("", true); len(killed) > 0 {
		log.Printf("[uislot] 起桥前清掉占着 UiAutomation 的残留:%s", strings.Join(killed, "、"))
	}
	// 拉起桥进程(它自己 LocalServerSocket 监听);stdio 丢弃,通信全走 socket。
	cmd := exec.Command("sh", "-c", "app_process -Djava.class.path="+UtilsDexPath+" / com.autogov.utils.Utils >/dev/null 2>&1")
	if err := cmd.Start(); err != nil {
		uState = 2
		log.Printf("[utils] 框架桥起不来: %v,回退 input/dev-input", err)
		return false
	}
	uProc = cmd
	// 连它监听的抽象 socket;桥 initInjector + bind 需要点时间,重试最多 ~5s。
	addr := &net.UnixAddr{Name: bridgeSocket, Net: "unix"}
	var conn net.Conn
	for i := 0; i < 100; i++ {
		c, err := net.DialUnix("unix", nil, addr)
		if err == nil {
			conn = c
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if conn == nil {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		uProc, uState = nil, 2
		log.Printf("[utils] 框架桥 socket 连不上,回退 input/dev-input")
		return false
	}
	uConn, uState = conn, 1
	bridgeGeneration.Add(1)
	log.Printf("[utils] 框架桥就绪(socket %s)", bridgeSocket)
	return true
}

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
func utilsExec(line string) (string, bool) {
	if lane := auxiliaryBridgeFor(line); lane != nil {
		return lane.exec(line)
	}
	uMu.Lock()
	defer uMu.Unlock()
	ack, ok := utilsExecLocked(line)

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
	if !ok && ack == ackNotSent {
		log.Printf("[utils] 桥连接已失效(命令未送达),重连后重试一次: %s", brief(line))
		ack, ok = utilsExecLocked(line)
	}

	if ok || !strings.Contains(ack, "no_uiautomation") {
		return ack, ok
	}
	if killed := reclaimUiAutomationLocked(ack, false); len(killed) > 0 {
		log.Printf("[uislot] 已抢回 UiAutomation(清掉:%s),重试一次: %s",
			strings.Join(killed, "、"), brief(line))
		return utilsExecLocked(line)
	}
	return ack, ok
}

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
func utilsExecLocked(line string) (string, bool) {
	if !utilsStart() {
		return ackNoBridge, false
	}
	_ = uConn.SetDeadline(time.Now().Add(6 * time.Second)) // ui.dump 含 waitForIdle,给宽点
	// 写请求帧
	body := []byte(line)
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(body)))
	frame := append(hdr[:], body...)
	written := 0
	for written < len(frame) {
		n, err := uConn.Write(frame[written:])
		written += n
		if err != nil || n == 0 {
			utilsDropLocked()
			if written == 0 {
				return ackNotSent, false
			}
			return ackLost, false // 部分写入不能冒充未发送并自动重放。
		}
	}
	// 读回执帧
	var rh [4]byte
	if _, err := io.ReadFull(uConn, rh[:]); err != nil {
		utilsDropLocked()
		return ackLost, false
	}
	n := binary.BigEndian.Uint32(rh[:])
	if n > maxFrameBytes {
		log.Printf("[utils] 回执帧长度异常 %d,断桥", n)
		utilsDropLocked()
		return ackLost, false
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(uConn, buf); err != nil {
		utilsDropLocked()
		return ackLost, false
	}
	ack := strings.TrimSpace(string(buf))
	return ack, strings.HasPrefix(ack, "ok")
}

// utilsCmd 发一条命令,只关心成败(注入类用)。
func utilsCmd(line string) bool { _, ok := utilsExec(line); return ok }

// UtilsExec 导出给 uiacc 等包:控件树 dump/click 走 utils(UiAutomation)。
func UtilsExec(line string) (string, bool) { return utilsExec(line) }

// UtilsGrabFrame 经桥让 Java 侧【进程内】截屏(SurfaceControl.screenshot),避开 screencap 起进程(~150ms)。
// 回执体是二进制帧 [4:w LE][4:h LE][w*h*4 RGBA],这里读原始字节(不当文本)。
// 返回像素区(RGBA,w*h*4)+ 宽高;桥不可用/截屏失败(如安全内容)返回 ok=false,调用方回退 screencap。
// 同步一问一答(uMu 串行),无并发 → 无需共享内存/防撕裂。
func UtilsGrabFrame() (rgba []byte, w, h int, ok bool) {
	uMu.Lock()
	defer uMu.Unlock()
	// 只在桥【已经连着】时才走 pull;没连就别为一帧去启动它 —— 启动+连接最多 5s,
	// 在 A14 等机型上桥可能慢/挂,会把每次找图找色/OCR 拖到超时。直接返回 false 让上层回退 screencap
	// (现代机 screencap ~200-300ms,够快)。桥由注入/控件树按需启动;起来了 pull 自然启用。
	if uState != 1 {
		return nil, 0, 0, false
	}
	_ = uConn.SetDeadline(time.Now().Add(6 * time.Second))
	body := []byte("cap.grab")
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(body)))
	if _, err := uConn.Write(append(hdr[:], body...)); err != nil {
		utilsDropLocked()
		return nil, 0, 0, false
	}
	var rh [4]byte
	if _, err := io.ReadFull(uConn, rh[:]); err != nil {
		utilsDropLocked()
		return nil, 0, 0, false
	}
	n := binary.BigEndian.Uint32(rh[:])
	if n > maxFrameBytes {
		log.Printf("[utils] cap.grab 帧长度异常 %d,断桥", n)
		utilsDropLocked()
		return nil, 0, 0, false
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(uConn, buf); err != nil {
		utilsDropLocked()
		return nil, 0, 0, false
	}
	if n < 8 { // "err" 或异常 → 回退
		return nil, 0, 0, false
	}
	fw := int(buf[0]) | int(buf[1])<<8 | int(buf[2])<<16 | int(buf[3])<<24
	fh := int(buf[4]) | int(buf[5])<<8 | int(buf[6])<<16 | int(buf[7])<<24
	if fw <= 0 || fh <= 0 || len(buf) != 8+fw*fh*4 {
		return nil, 0, 0, false
	}
	return buf[8:], fw, fh, true
}

// utilsDropLocked 运行中出错:关连接、杀桥、置未初始化(下次调用会尝试重启一次;失败则永久回退)。
func utilsDropLocked() {
	bridgeGeneration.Add(1)
	if uConn != nil {
		_ = uConn.Close()
		uConn = nil
	}
	if uProc != nil && uProc.Process != nil {
		_ = uProc.Process.Kill()
	}
	uProc = nil
	uState = 0
}

// UtilsAvailable 探测桥是否可用(可用于诊断/日志)。
func UtilsAvailable() bool {
	uMu.Lock()
	defer uMu.Unlock()
	return utilsStart()
}

func utilsTap(x, y int) bool {
	return utilsCmd("t " + strconv.Itoa(x) + " " + strconv.Itoa(y))
}
func utilsSwipe(x1, y1, x2, y2, durMs int) bool {
	if durMs <= 0 {
		durMs = 300
	}
	return utilsCmd("s " + itoa(x1, y1, x2, y2, durMs))
}
func utilsPointer(act string, fid, x, y int) bool {
	return utilsCmd(act + " " + strconv.Itoa(fid) + " " + strconv.Itoa(x) + " " + strconv.Itoa(y))
}
