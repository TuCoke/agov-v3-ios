// 本地内核(单机版)—— 一台手机上自己跑完整条链:
//
//	用户一句话 → brain(决策)→ MCP(工具)→ hub → agent 能力 → 真机动作
//
// 和云控版的唯一区别是 hub/mcp/brain 跑在【这台手机里】,不在服务器上。
// 截图和模型请求由手机直连模型厂商,不经我们的服务器(服务器只发授权票据)。
//
// 【为什么不改 agent/】agent 是已经在真机上服务的东西,给它加分支风险太大。
// 这边只引用它:能力靠 agent/commands 的 init() 自注册,主循环在 core.Session.Run()
// 里 —— 自己写一个 main 就够,agent/ 一个字节不用改。
//
// main 只做装配:
//  1. 和 agent 一样的能力初始化(hook 接线、utils.dex 释放、屏幕尺寸)
//  2. 起本地服务(hub + MCP + 给 APK 的本地 API),只绑回环
//  3. 起一个 core.Session 连【自己】的 hub —— 于是 agent 那套能力原封不动可用
package app

import (
	_ "autogov1/v2/adapters/models"
	_ "autogov1/v2/business/workflows"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	_ "autogov1/v2/agent/commands" // 副作用:各能力在 init() 里把命令注册进 core
	"autogov1/v2/agent/core"
	"autogov1/v2/agent/keepalive"
	"autogov1/v2/agent/pausegate"
	"autogov1/v2/agent/transport"
	"autogov1/v2/device/android/app"
	"autogov1/v2/device/android/capture"
	"autogov1/v2/device/android/info"
	"autogov1/v2/device/android/input"
)

// exitDuplicate 退出码:本机已经有内核在跑。看护脚本看到这个码【不要再重拉】——
// 用 0 的话它分不清"崩了"和"多余",会变成每 2 秒重启一次的死循环(真机上撞过)。
const exitDuplicate = 3

// singletonName 单例锁名。
//
// 【故意和云控 agent 用同一个名字】—— 本地内核和云控 agent 在一台手机上必须互斥:
// 两个进程会抢同一个 UiAutomation 槽位,抢输的那个控件树/粘贴/滚动全废,
// 而投屏和点击照常工作 —— 这是最难查的一类故障(见 docs/memory uiautomation-single-slot)。
// 共用锁名让"第二个内核起不来"变成一句明确的日志,而不是一堆诡异现象。
const singletonName = "@autogov1-agent"

var kernelLock net.Listener

// singleton 抢同机单例锁(抽象命名空间 unix socket,进程退出内核自动释放)。
// 抢不到分两种:地址已占用 = 确有内核在跑;其它错误(某些 ROM 禁抽象 socket)
// 【不能当重复】—— 否则一旦某 ROM 绑不了 socket,内核就永远起不来。
func singleton() (bool, error) {
	ln, err := net.Listen("unix", singletonName)
	if err != nil {
		return false, err
	}
	kernelLock = ln
	return true, nil
}

func Run() {
	// agent 靠 LD_LIBRARY_PATH 找 libopencv/libyolo,但该变量会被 input/svc 拉起的
	// app_process 继承,加载到不兼容的 libc++_shared.so 而静默失败。
	// 库已在 exec 时加载进内存,这里清掉只影响子进程。
	os.Unsetenv("LD_LIBRARY_PATH")

	// 崩溃兜底:上次 IME 会话没正常结束(切到 ADBKeyBoard 后进程被杀),
	// 重启时切回原输入法 —— 否则人对着无可见键盘的输入法打不了字。
	motion.IMERestoreIfInterrupted()

	// 没装 ADBKeyBoard 就自动装。【必须有这条 IME 路】——
	// 安卓的 shell 只能发 ASCII 键码,模型要打中文只能走能收 commitText 的输入法;
	// 粘贴在很多搜索框里不触发联想/搜索,所以粘贴只能当兜底。放后台别挡启动。
	go ensureADBKeyBoard()

	// 释放内嵌的 utils.dex(Java 框架桥),保证 dex 与本二进制配套。
	ensureUtilsDex()

	// 找图取帧优先走桥的进程内截屏(避开 screencap 起进程 ~150ms),失败自动回退。
	capture.LiveGrab = motion.UtilsGrabFrame

	// 核心不依赖能力包,这几个 hook 由 main 注入(和 agent/main.go 是孪生逻辑)。
	core.ForegroundApp = app.Foreground
	core.OnScreenSize = motion.SetScreen
	capture.CurrentScreen = device.CurrentSize

	id := flag.String("id", "", "设备ID(默认序列号)")
	name := flag.String("name", "", "备注名")
	apiAddr := flag.String("api", "127.0.0.1:9099", "给 APK 的本地 API 地址(只绑回环)")
	hubAddr := flag.String("hub", "127.0.0.1:9091", "本地 hub/MCP 地址(只绑回环)")
	apiToken := flag.String("apitoken", os.Getenv("GOMATON_API_TOKEN"),
		"本地 API 的口令(APK 传进来);为空=不校验(同机任何 App 都能发任务)")
	heartbeat := flag.String("heartbeat", "", "定时写心跳文件(APK 壳判活/看护)")
	keepAlive := flag.Bool("keepalive", false, "启动即开息屏保活")
	humanize := flag.Bool("humanize", true, "拟人化点击/滑动")
	flag.Parse()

	device.Wake()
	// 用【当前朝向】的尺寸:device.Size() 给物理尺寸,横屏启动时它仍报竖屏那组,
	// 坐标换算会整个偏掉。之后由心跳每 5s 刷新(core.OnScreenSize)。
	w, h := device.CurrentSize()
	motion.Init(w, h, device.Density())
	motion.Humanize = *humanize

	// 单例:本地内核和云控 agent 二选一(见 singletonName 的注释)。
	if ok, err := singleton(); !ok {
		if errors.Is(err, syscall.EADDRINUSE) {
			log.Printf("已有内核在运行(单例锁被占)。本地版和云控版不能同时跑 —— 先停掉另一个。")
			os.Exit(exitDuplicate)
		}
		log.Printf("[singleton] 抢锁异常(非地址占用),忽略并继续: %v", err)
	}

	// 停机闸 + 保活(和 agent 同款:控制台/APK 能落一个持久标志)
	pausegate.OnExit = func() {
		if keepalive.Active() {
			keepalive.Off()
		}
	}
	pausegate.Watch()
	keepalive.BridgeExec = motion.UtilsExec
	wantKA := *keepAlive || keepalive.Wanted()
	if wantKA {
		keepalive.SetWanted(true)
	}
	// root 机默认开保活:它不像非 root 那样怕被 LMK 杀。
	if wantKA || os.Geteuid() == 0 {
		keepalive.On()
	}

	// 心跳文件:APK 壳读它判活(mtime)+ 显示状态。它读不了 /data/local/tmp/autogov2,
	// 所以文件路径由壳指定(它自己的外部私有目录)。
	if *heartbeat != "" {
		core.EndpointsDir = filepath.Dir(*heartbeat)
		go func(p string) {
			for {
				up, ep := core.Connected()
				_ = os.WriteFile(p, []byte(fmt.Sprintf(
					`{"ts":%d,"up":%t,"server":%q,"kernel":"local","api":%q}`,
					time.Now().Unix(), up, ep, *apiAddr)), 0644)
				time.Sleep(5 * time.Second)
			}
		}(*heartbeat)
	}

	dev := *id
	if dev == "" {
		dev = device.Serial()
	}

	// 起本地服务:hub + MCP + 给 APK 的本地 API。必须在 Session 之前 ——
	// Session 要连的就是它。
	k := newKernel(dev, *hubAddr, *apiAddr, *apiToken)
	if err := k.start(); err != nil {
		log.Fatalf("本地服务起不来: %v", err)
	}

	// 起会话连【自己】的 hub。走 WS 而不是直接函数调用是有意的:
	// 这样 agent 的 79 个命令、投屏、控件树全都原封不动可用,一行适配都不用写。
	ws := "ws://" + *hubAddr + "/agent"
	transport.SetToken(*apiToken)
	s := core.NewSession(ws, dev, *name, w, h)
	core.EndpointsSnapshot = func() []string { return []string{ws} }
	log.Printf("本地内核启动: %s %dx%d hub=%s api=%s", s.Name, w, h, *hubAddr, *apiAddr)
	if exe, e := os.Executable(); e == nil {
		if fi, e := os.Stat(exe); e == nil {
			log.Printf("[build] 本体 %d 字节, mtime %s", fi.Size(), fi.ModTime().Format("2006-01-02 15:04:05"))
		}
	}

	// 永久重连。连的是回环,正常情况下不会断;真断了(比如本地服务被 OOM 杀了一半)
	// 就 1 秒后重试,别退出 —— 退出的话看护会重拉整个进程,连带把正在跑的任务也丢了。
	for {
		if err := s.Run(); err != nil {
			log.Printf("[conn] 本地 hub 断开(1s 后重连): %v", err)
		}
		time.Sleep(time.Second)
	}
}
