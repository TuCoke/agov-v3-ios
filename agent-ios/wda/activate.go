// activate.go:WDA 的"激活驱动"。
//
// 【什么叫激活】设备上装好签名的 WDA(XCUITest runner)后,点图标并不会让它监听 :8100——
// XCUITest 包必须由系统的测试管理器 testmanagerd,通过 instruments/DTX 协议"以测试身份"
// 拉起,它才会起 HTTP server。这个"拉起 + 把 :8100 转发到本机"的动作,就是激活。装 ≠ 激活。
//
// 【为什么现在借现成拉起器】按"稳定 + 兼容性高"的要求,激活这一步用经过多版本 iOS、大量真机
// 打磨过的现成拉起器(go-ios / tidevice)最稳——它们本质就是"模拟 xcodebuild 说 instruments/DTX
// 协议"。这层是管道不是护城河。等拿到 iOS 真机,再自研纯 Go 的 DTX 拉起器换掉本实现,Launcher
// 接口不变(见文件末 selfLauncher 占位)。
package wda

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// Launcher 是"激活驱动"的统一接口:把设备上已装的 WDA 拉起来 + 转发到本机,返回本机 baseURL。
// 上层只认这个接口;底下用哪种拉起器(现成的 go-ios/tidevice,还是将来自研的纯 Go DTX)无感。
type Launcher interface {
	// Activate 激活 WDA:拉起 XCUITest runner 并把 :8100 转发到本机,
	// 阻塞到 /status 可达(或 ctx/超时结束),返回本机可达的 baseURL(如 http://127.0.0.1:8100)。
	Activate(ctx context.Context, opt ActivateOptions) (baseURL string, err error)
	// Close 停掉拉起器进程、释放端口转发。
	Close() error
}

// ActivateOptions 是激活参数。
type ActivateOptions struct {
	UDID         string        // 目标设备 UDID(多设备必填;单设备可留空)
	WDABundleID  string        // 已安装的 WDA runner bundleId,如 com.you.WebDriverAgentRunner(go-ios 必填)
	LocalPort    int           // 本机转发端口,默认 8100
	ReadyTimeout time.Duration // 等 /status 就绪的超时,默认 90s
}

func (o *ActivateOptions) withDefaults() {
	if o.LocalPort == 0 {
		o.LocalPort = 8100
	}
	if o.ReadyTimeout == 0 {
		o.ReadyTimeout = 90 * time.Second
	}
}

// Tool 指定用哪个现成拉起器。ToolAuto 会按 PATH 自动探测。
type Tool int

const (
	ToolAuto     Tool = iota // 自动探测:优先 go-ios,再 tidevice
	ToolGoIOS                // go-ios 的 `ios` 命令
	ToolTidevice             // 阿里 tidevice
)

func (t Tool) String() string {
	switch t {
	case ToolGoIOS:
		return "go-ios"
	case ToolTidevice:
		return "tidevice"
	default:
		return "auto"
	}
}

// ParseTool 把字符串("auto"/"go-ios"/"tidevice")转成 Tool。
func ParseTool(s string) (Tool, error) {
	switch s {
	case "", "auto":
		return ToolAuto, nil
	case "go-ios", "goios", "ios":
		return ToolGoIOS, nil
	case "tidevice":
		return ToolTidevice, nil
	default:
		return ToolAuto, fmt.Errorf("wda: 未知拉起器 %q(可选 auto/go-ios/tidevice)", s)
	}
}

// managedProc 是一个长驻子进程 + 一个"是否已退出"的原子标志(waiter goroutine 置位,跨平台)。
type managedProc struct {
	cmd    *exec.Cmd
	exited atomic.Bool
}

// cliLauncher 用现成命令行工具(go-ios / tidevice)激活 WDA。零 Go 依赖:只 os/exec 调外部二进制。
type cliLauncher struct {
	tool Tool
	bin  string // 解析到的二进制路径

	mu     sync.Mutex
	procs  []*managedProc // 需要在 Close 时干掉的长驻进程(runner、forward)
	stderr bytes.Buffer   // 汇总子进程 stderr,失败时回给调用方
}

// NewLauncher 创建一个"激活驱动"。tool=ToolAuto 时按 PATH 自动探测可用工具。
// 找不到任何现成拉起器时返回错误(并提示怎么装 / 怎么走手动路径)。
func NewLauncher(tool Tool) (Launcher, error) {
	switch tool {
	case ToolGoIOS:
		bin, err := lookGoIOS()
		if err != nil {
			return nil, err
		}
		return &cliLauncher{tool: ToolGoIOS, bin: bin}, nil
	case ToolTidevice:
		bin, err := lookTidevice()
		if err != nil {
			return nil, err
		}
		return &cliLauncher{tool: ToolTidevice, bin: bin}, nil
	default: // ToolAuto
		if bin, err := lookGoIOS(); err == nil {
			return &cliLauncher{tool: ToolGoIOS, bin: bin}, nil
		}
		if bin, err := lookTidevice(); err == nil {
			return &cliLauncher{tool: ToolTidevice, bin: bin}, nil
		}
		return nil, errors.New("wda: 未找到任何现成拉起器(go-ios 的 `ios` 或 `tidevice`)。" +
			"装其一即可(go-ios: https://github.com/danielpaulus/go-ios ;tidevice: pip install tidevice)," +
			"或按 ACTIVATE.md 手动拉起后直接用 wda.New(baseURL)")
	}
}

// lookGoIOS 找 go-ios 的可执行文件。
// 【两个名字都要认】GitHub Releases 下载的叫 `ios`(.exe);而 `go install github.com/danielpaulus/go-ios@vX`
// 装出来的按模块末段命名、叫 `go-ios`(.exe) —— 只找 `ios` 会让 go install 的用户莫名"找不到拉起器"。
func lookGoIOS() (string, error) {
	for _, name := range []string{"ios", "go-ios"} {
		if bin, err := exec.LookPath(name); err == nil {
			return bin, nil
		}
	}
	return "", errors.New("wda: 未找到 go-ios(试过 `ios` 和 `go-ios`)。装它:go install github.com/danielpaulus/go-ios@v1.3.2 ,或从 https://github.com/danielpaulus/go-ios 下 Releases")
}

// lookTidevice 找 tidevice:先找 PATH 上的 tidevice(.exe),再退回 `python -m tidevice`。
func lookTidevice() (string, error) {
	if bin, err := exec.LookPath("tidevice"); err == nil {
		return bin, nil
	}
	if _, err := exec.LookPath("python"); err == nil {
		return "python -m tidevice", nil // 特判:见 tideviceArgs
	}
	return "", errors.New("wda: 未找到 tidevice(装它:pip install tidevice)")
}

// Install 用现成工具把一个【已签名】的 ipa 装到设备(一次性,非长驻)。
// 注意:go-ios / tidevice 只负责"装",不负责"签名"——签名请用爱思助手(免 Mac)或 Mac/Xcode。
// tool=ToolAuto 时自动探测。udid 多设备必填。
func Install(ctx context.Context, tool Tool, udid, ipaPath string) error {
	l, err := NewLauncher(tool)
	if err != nil {
		return err
	}
	cl, ok := l.(*cliLauncher)
	if !ok {
		return errors.New("wda: 该拉起器不支持 Install")
	}
	var name string
	var args []string
	switch cl.tool {
	case ToolGoIOS:
		name = cl.bin
		args = []string{"install", "--path=" + ipaPath}
		if udid != "" {
			args = append(args, "--udid="+udid)
		}
	case ToolTidevice:
		if cl.bin == "python -m tidevice" {
			name = "python"
			args = []string{"-m", "tidevice"}
		} else {
			name = cl.bin
		}
		if udid != "" {
			args = append(args, "-u", udid)
		}
		args = append(args, "install", ipaPath)
	default:
		return fmt.Errorf("wda: 不支持的拉起器 %v", cl.tool)
	}
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wda: 安装 ipa 失败(%s %v): %w\n%s", name, args, err, tailStr(string(out), 800))
	}
	return nil
}

func (l *cliLauncher) Activate(ctx context.Context, opt ActivateOptions) (string, error) {
	opt.withDefaults()
	l.mu.Lock()
	defer l.mu.Unlock()

	switch l.tool {
	case ToolGoIOS:
		if opt.WDABundleID == "" {
			return "", errors.New("wda: go-ios 拉起需要 WDABundleID(已安装的 WDA runner bundleId)")
		}
		// ① 拉起 runner:ios runwda --bundleid=<b> [--udid=<u>]
		runArgs := []string{"runwda", "--bundleid=" + opt.WDABundleID}
		if opt.UDID != "" {
			runArgs = append(runArgs, "--udid="+opt.UDID)
		}
		if err := l.spawn(l.bin, runArgs...); err != nil {
			return "", err
		}
		// ② 端口转发:ios forward <localPort> 8100 [--udid=<u>]
		fwdArgs := []string{"forward", strconv.Itoa(opt.LocalPort), "8100"}
		if opt.UDID != "" {
			fwdArgs = append(fwdArgs, "--udid="+opt.UDID)
		}
		if err := l.spawn(l.bin, fwdArgs...); err != nil {
			return "", err
		}
	case ToolTidevice:
		// tidevice xctest 会自动把 WDA 转发到本机 8100。tidevice 的端口固定 8100(如需别的端口用 go-ios)。
		if opt.LocalPort != 8100 {
			return "", fmt.Errorf("wda: tidevice 固定转发到 8100,不支持 LocalPort=%d(改用 go-ios,或把 LocalPort 设 8100)", opt.LocalPort)
		}
		name, args := l.tideviceArgs(opt)
		if err := l.spawn(name, args...); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("wda: 不支持的拉起器 %v", l.tool)
	}

	baseURL := "http://127.0.0.1:" + strconv.Itoa(opt.LocalPort)
	if err := l.waitReady(ctx, baseURL, opt.ReadyTimeout); err != nil {
		l.killAll()
		return "", err
	}
	return baseURL, nil
}

// tideviceArgs 组 tidevice 命令:tidevice [-u UDID] xctest [-B BUNDLE]。
// bin 可能是 "python -m tidevice"(见 lookTidevice),此处拆开。
func (l *cliLauncher) tideviceArgs(opt ActivateOptions) (name string, args []string) {
	var head []string
	if l.bin == "python -m tidevice" {
		name = "python"
		head = []string{"-m", "tidevice"}
	} else {
		name = l.bin
	}
	if opt.UDID != "" {
		head = append(head, "-u", opt.UDID)
	}
	head = append(head, "xctest")
	if opt.WDABundleID != "" {
		head = append(head, "-B", opt.WDABundleID)
	}
	return name, head
}

// spawn 起一个长驻子进程,记下来供 Close 收尾;stderr 汇总到 l.stderr;
// 起一个 waiter goroutine 在进程退出时置 exited(供 allProcsExited 非阻塞判断,跨平台)。
func (l *cliLauncher) spawn(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stderr = &l.stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("wda: 启动拉起器失败 %s %v: %w", name, args, err)
	}
	mp := &managedProc{cmd: cmd}
	l.procs = append(l.procs, mp)
	go func() {
		_ = cmd.Wait()
		mp.exited.Store(true)
	}()
	return nil
}

// waitReady 轮询 <baseURL>/status,直到返回 200 且是合法 JSON(WDA 起来了),或超时/取消。
func (l *cliLauncher) waitReady(ctx context.Context, baseURL string, timeout time.Duration) error {
	hc := &http.Client{Timeout: 3 * time.Second}
	deadline := time.Now().Add(timeout)
	tick := time.NewTicker(1 * time.Second)
	defer tick.Stop()
	for {
		if l.probe(ctx, hc, baseURL+"/status") {
			return nil
		}
		// 子进程若已全部退出,说明拉起失败,别再空等。
		if l.allProcsExited() {
			return fmt.Errorf("wda: 拉起器进程提前退出,激活失败;stderr:\n%s", tailStr(l.stderr.String(), 800))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
			if time.Now().After(deadline) {
				return fmt.Errorf("wda: 等 WDA /status 就绪超时(%s);stderr:\n%s", timeout, tailStr(l.stderr.String(), 800))
			}
		}
	}
}

func (l *cliLauncher) probe(ctx context.Context, hc *http.Client, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := hc.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return json.Valid(buf.Bytes())
}

// allProcsExited 在有子进程且全部退出时返回 true(据此判定拉起失败,别空等到超时)。
func (l *cliLauncher) allProcsExited() bool {
	if len(l.procs) == 0 {
		return false
	}
	for _, p := range l.procs {
		if !p.exited.Load() {
			return false
		}
	}
	return true
}

// Close 干掉所有长驻进程。
func (l *cliLauncher) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.killAll()
	return nil
}

func (l *cliLauncher) killAll() {
	for _, p := range l.procs {
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
	}
	l.procs = nil
}

// tailStr 返回字符串末尾至多 n 字节(错误信息里贴 stderr 用,别太长)。
func tailStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}

// selfLauncher 是将来自研纯 Go DTX 拉起器的占位(有 iOS 真机后实现,替换 cliLauncher)。
// 届时:usbmux → lockdown → instruments/DTX → 以测试身份启动 runner + 端口转发,全标准库零依赖。
// 现在返回 ErrNotImplemented,不假装可用。
type selfLauncher struct{}

// ErrSelfLauncherNotReady 表示自研 DTX 拉起器尚未实现(需 iOS 真机联调)。
var ErrSelfLauncherNotReady = errors.New("wda: 自研 DTX 拉起器未实现(等 iOS 真机),现阶段用 NewLauncher 走 go-ios/tidevice")

func (selfLauncher) Activate(context.Context, ActivateOptions) (string, error) {
	return "", ErrSelfLauncherNotReady
}
func (selfLauncher) Close() error { return nil }
