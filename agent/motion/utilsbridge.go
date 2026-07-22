package motion

import (
	"bufio"
	"io"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// utils 框架桥:agent(shell 身份)用 app_process 常驻拉起 utils.dex(com.autogov.utils.Utils),
// 经管道发注入命令、读一行 ok/err。注入走 InputManager.injectInputEvent(= AutoGo 方案:
// 快、多指、不吃 INJECT_EVENTS、不用无障碍、跨 ROM)。桥不可用(没部署 utils.dex / app_process 起不来)
// 则各注入函数回退到 /dev/input 或 input 命令。
//
// LD_LIBRARY_PATH 已在 main 启动时 Unsetenv(见 main.go),故这里起 app_process 不会被污染。
const utilsDex = "/data/local/tmp/utils.dex"

var (
	uMu    sync.Mutex
	uIn    io.WriteCloser
	uLines chan string
	uProc  *exec.Cmd
	uState int // 0=未初始化 1=就绪 2=不可用(不再重试)
)

// utilsStart 确保 utils.dex 助手在跑(懒启动)。返回是否可用。调用方须持 uMu。
func utilsStart() bool {
	if uState == 1 {
		return true
	}
	if uState == 2 {
		return false
	}
	cmd := exec.Command("sh", "-c", "app_process -Djava.class.path="+utilsDex+" / com.autogov.utils.Utils")
	stdin, e1 := cmd.StdinPipe()
	stdout, e2 := cmd.StdoutPipe()
	if e1 != nil || e2 != nil || cmd.Start() != nil {
		uState = 2
		log.Printf("[utils] 框架桥起不来,回退 input/dev-input")
		return false
	}
	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	select {
	case l, ok := <-lines:
		if ok && strings.TrimSpace(l) == "ready" {
			uIn, uLines, uProc, uState = stdin, lines, cmd, 1
			log.Printf("[utils] 框架桥就绪(injectInputEvent)")
			return true
		}
	case <-time.After(3 * time.Second):
	}
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	uState = 2
	log.Printf("[utils] 框架桥无 ready 应答,回退 input/dev-input")
	return false
}

// utilsExec 发一行命令,返回完整回执 + 是否成功(回执以 "ok" 开头)。
// 带 payload 的命令(如 ui.dump 回 "ok <base64>")用它;注入类用下面的 utilsCmd。
func utilsExec(line string) (string, bool) {
	uMu.Lock()
	defer uMu.Unlock()
	if !utilsStart() {
		return "", false
	}
	if _, err := uIn.Write([]byte(line + "\n")); err != nil {
		utilsDropLocked()
		return "", false
	}
	select {
	case ack, ok := <-uLines:
		if !ok {
			utilsDropLocked()
			return "", false
		}
		ack = strings.TrimSpace(ack)
		return ack, strings.HasPrefix(ack, "ok")
	case <-time.After(5 * time.Second): // ui.dump 含 waitForIdle,给宽点
		utilsDropLocked()
		return "", false
	}
}

// utilsCmd 发一行命令,只关心成败(注入类用)。
func utilsCmd(line string) bool { _, ok := utilsExec(line); return ok }

// UtilsExec 导出给 uiacc 等包:控件树 dump/click 走 utils(UiAutomation)。
func UtilsExec(line string) (string, bool) { return utilsExec(line) }

// utilsDropLocked 运行中出错:杀掉、置未初始化(下次调用会尝试重启一次;重启失败则永久回退)。
func utilsDropLocked() {
	if uProc != nil && uProc.Process != nil {
		_ = uProc.Process.Kill()
	}
	uIn, uProc = nil, nil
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
