package motion

import (
	"encoding/binary"
	"io"
	"log"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"sync"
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
// UtilsDexPath 导出:main 启动时把内嵌 utils.dex 释放到这里(对标 AutoGo //go:embed ags.dex)。
const UtilsDexPath = "/data/local/tmp/utils.dex"

var (
	uMu    sync.Mutex
	uConn  net.Conn // 到桥的 socket 连接
	uProc  *exec.Cmd
	uState int // 0=未初始化 1=就绪 2=不可用(不再重试)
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
	log.Printf("[utils] 框架桥就绪(socket %s)", bridgeSocket)
	return true
}

// utilsExec 发一条命令,返回完整回执 + 是否成功(回执以 "ok" 开头)。
// 帧化:请求 [4 字节大端长度][UTF-8 body];回执同格式。串行(uMu),一问一答。
func utilsExec(line string) (string, bool) {
	uMu.Lock()
	defer uMu.Unlock()
	if !utilsStart() {
		return "", false
	}
	_ = uConn.SetDeadline(time.Now().Add(6 * time.Second)) // ui.dump 含 waitForIdle,给宽点
	// 写请求帧
	body := []byte(line)
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(body)))
	if _, err := uConn.Write(append(hdr[:], body...)); err != nil {
		utilsDropLocked()
		return "", false
	}
	// 读回执帧
	var rh [4]byte
	if _, err := io.ReadFull(uConn, rh[:]); err != nil {
		utilsDropLocked()
		return "", false
	}
	n := binary.BigEndian.Uint32(rh[:])
	if n > maxFrameBytes {
		log.Printf("[utils] 回执帧长度异常 %d,断桥", n)
		utilsDropLocked()
		return "", false
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(uConn, buf); err != nil {
		utilsDropLocked()
		return "", false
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
