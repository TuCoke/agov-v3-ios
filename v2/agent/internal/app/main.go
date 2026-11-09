// agent —— 设备端统一二进制(仿 AutoGo 按能力分包)。
// 分层:core=薄核心(会话+分发) / commands=命令桥接层 / 能力包=纯净能力。
// main 只做装配:解析参数 → 初始化 → 起会话(命令由 commands 的 init 自注册)。
// 也支持本地 -find 模式直接验证"找图→点击"闭环。
package app

import (
	"autogov1/v2/device/android/layout"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	_ "autogov1/v2/agent/commands" // 副作用:各能力在 init() 里把命令注册进 core
	"autogov1/v2/agent/core"
	"autogov1/v2/agent/discovery"
	"autogov1/v2/agent/keepalive"
	"autogov1/v2/agent/localapi"
	"autogov1/v2/agent/pausegate"
	"autogov1/v2/agent/selfupdate"
	"autogov1/v2/agent/transport"
	"autogov1/v2/device/android/app"
	"autogov1/v2/device/android/capture"
	"autogov1/v2/device/android/images"
	"autogov1/v2/device/android/info"
	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/ocr"
)

const discoveryPort = 9092

const defaultServer = "ws://127.0.0.1:9091/agent"

// exitDuplicate 退出码:本机已经有 agent 在跑(单例锁被占),本进程是多余的。
// 看护脚本看到这个码就【不要再重拉】—— 用 0 的话它分不清"崩了"和"多余",
// 会变成每 2 秒重启一次的死循环。
const exitDuplicate = 3

// rejectBackoff 被服务端【主动拒绝接入】(名额满/已移除/别人的设备)后的退避间隔。
// 这类拒绝是账号级的,秒级重连纯属白连 + 刷屏;等用户去控制台恢复/换卡,退避到点自然会再连上。
const rejectBackoff = 60 * time.Second

// agentLock 单例锁:占着抽象命名空间 socket,进程存活期间一直持有(不可被 GC/关闭)。
var agentLock net.Listener

// singleton 抢占同机单例锁(抽象命名空间 unix socket,系统级、跨 uid、进程退出内核自动释放)。
// 抢到=本机唯一 agent;抢不到分两种:
//   - 地址已占用(EADDRINUSE):确有 agent 在跑 → 返回 (false, err) 让调用方退出;
//   - 其它错误(部分 ROM/SELinux 禁抽象 socket、权限不足):**不能据此判定重复** →
//     返回 (false, err) 但调用方会 fail-open 继续跑。否则一旦某 ROM 绑不了 socket,
//     就会把"绑定失败"误判成"已有实例"从而每次都退出 → 整机 agent 起不来(brick)。
func singleton() (bool, error) {
	ln, err := net.Listen("unix", "@autogov1-agent") // 前导 @ = Linux 抽象命名空间,无文件残留
	if err != nil {
		return false, err
	}
	agentLock = ln
	return true, nil
}

func Run() {
	// 关键:agent 靠 LD_LIBRARY_PATH 找 libopencv/libyolo,但该变量会被 input/svc 拉起的
	// app_process 继承,加载到不兼容的 libc++_shared.so 而静默失败。库已在 exec 时加载进内存,
	// 这里清掉只影响子进程。
	os.Unsetenv("LD_LIBRARY_PATH")

	// 崩溃兜底:若上次 IME 会话没正常结束(切到 ADBKeyBoard 后 agent 挂了/被杀),
	// 重启时把输入法切回原值 —— 否则人对着无可见键盘的 ADBKeyBoard 打不了字。
	motion.IMERestoreIfInterrupted()

	// 释放内嵌的 utils.dex(框架桥)到固定路径,保证 dex 与本二进制配套(对标 AutoGo 内嵌 ags.dex)。
	ensureUtilsDex()

	// 没装 ADBKeyBoard 就自动装(会话式 IME 靠它;放后台,别挡启动/连服务端)。
	go ensureADBKeyBoard()

	// 找图找色取帧优先走 utils 桥的进程内截屏(pull,避开 screencap 起进程 ~150ms);
	// 桥不可用/截屏失败时 capture.Grab 自动回退 screencap(见 capture/frame.go)。
	capture.LiveGrab = motion.UtilsGrabFrame

	// 心跳带上前台应用包名(核心不依赖能力包,这里注入)。服务端/编排据此判断"现在在哪个 App"。
	core.ForegroundApp = app.Foreground
	// 心跳顺带把当前屏幕尺寸刷进 motion —— 屏幕会转,而 Init 那次只是启动快照。
	// 不刷的话:横屏 App 里归一化坐标仍按竖屏换算,点全落在错的位置。
	core.OnScreenSize = func(w, h int) { motion.SetScreen(w, h); motion.SetRotation(device.Rotation()) }
	// 投屏编码尺寸跟随手机朝向:转屏稳定后 capture 会重开编码流(对标 scrcpy 的 reset)。
	// 【注入的是"真实尺寸",不是"编码尺寸"】。
	// 旧版这里返回 core.VideoSize(w,h,capture.VideoWidth) —— 一个按【全局默认宽度】
	// 算出来的编码尺寸。后果:任何用非默认宽度起的流,拿它做转屏判断都会立刻误判
	// (两个值天然不等),表现是每隔几秒无故重开一次流。
	// 真实尺寸才是和"屏幕转没转"一一对应的量;各条流按自己的 spec.TargetW 重算编码尺寸。
	capture.CurrentScreen = device.CurrentSize

	def := defaultServer
	if env := os.Getenv("AGENT_SERVER"); env != "" {
		def = env
	}
	server := flag.String("server", def, "服务端 /agent 端点;可逗号分隔多个(按序尝试,靠前优先)")
	id := flag.String("id", "", "设备ID(默认序列号)")
	name := flag.String("name", "", "备注名")
	keepAlive := flag.Bool("keepalive", false, "启动即开息屏保活(唤醒锁+关doze,费电;也可控制台开关)")
	token := flag.String("token", os.Getenv("AGENT_TOKEN"), "公网服务端鉴权 token(与服务端 AUTOGO_V2_TOKEN 一致;也可用 AGENT_TOKEN 环境变量)")
	findTpl := flag.String("find", "", "本地模式:模板 PNG 路径,找图并打印")
	doTap := flag.Bool("tap", false, "本地模式:命中后点击")
	thresh := flag.Float64("thresh", 0.7, "本地模式:置信阈值")
	ocrMode := flag.Bool("ocr", false, "本地模式:整屏 OCR 并打印(验证 libppocr)")
	ocrDraw := flag.Int("ocrdraw", 0, "本地模式:循环 N 次整屏 OCR,画标注框存 PNG(实时可视化验证)")
	heartbeat := flag.String("heartbeat", "", "定时写心跳文件(供无root APK壳判活/看护;agent活着才更新其mtime)")
	humanize := flag.Bool("humanize", true, "拟人化点击/滑动(曲线轨迹+速度缓动+时长与落点抖动);关掉走确定性直线,点小控件更准、可复现")
	inputBackend := flag.String("input-backend", motion.InputBackend, "触摸通道优先级: java-first 或 c-first")
	bitrate := flag.Int("bitrate", capture.VideoBitRate, "投屏码率 bps;带宽紧张(公网/4G/多人同看)调低,局域网可调高")
	// -vwidth 保留但默认 0(自动按屏幕长边算)。控制台【不再暴露这一项】——
	// 一个固定宽度不可能同时适配竖屏/超长屏/横屏,让用户选只会选出更差的值。
	// 这个开关只留给排查问题时手动压尺寸用。
	vwidth := flag.Int("vwidth", capture.VideoWidth, "投屏编码宽度上限(0=按屏幕自动,推荐);>0 强制,仅排查用")
	// 帧率建流时定死(MediaCodec 的 KEY_FRAME_RATE),所以只能在这里或建流命令里给。
	vfps := flag.Int("vfps", capture.VideoFPS, "投屏帧率;手机 UI 20 够用,高了只是把码率摊薄")
	flag.Parse()
	if *inputBackend != "java-first" && *inputBackend != "c-first" {
		log.Fatal("input-backend只允许java-first或c-first")
	}
	motion.InputBackend = *inputBackend

	transport.SetToken(*token) // 拨号时给每个端点带上 ?token=(公网服务端要求)

	device.Wake()
	// 用【当前朝向】的尺寸:device.Size() 给的是物理尺寸,横屏启动时它仍报竖屏那组,
	// 坐标换算会整个偏掉。之后由心跳每 5s 刷新(core.OnScreenSize)。
	w, h := device.CurrentSize()
	motion.Init(w, h, device.Density()) // 传 dpi:抖动幅度按 dp 算,跨分辨率才一致
	motion.SetRotation(device.Rotation())
	motion.Humanize = *humanize
	log.Printf("[input] policy=%s c_available=%t humanize=%t", motion.InputBackend, motion.HasInjector(), motion.Humanize)
	capture.VideoBitRate, capture.VideoWidth, capture.VideoFPS = *bitrate, *vwidth, *vfps

	// 本地模式:直接验证 找图→点击 闭环(一次性,不联网,不占单例锁)
	if *findTpl != "" {
		localFind(w, h, *findTpl, *doTap, *thresh)
		return
	}
	// 本地模式:整屏 OCR(验证 libppocr + 模型)
	if *ocrMode {
		localOCR()
		return
	}
	// 本地模式:循环 OCR + 画标注框存 PNG(实时可视化)
	if *ocrDraw > 0 {
		localOCRDraw(*ocrDraw)
		return
	}

	// 停机闸:用户勾了「停止内核」就自己退,不等外面来杀。
	//
	// 【放在单例锁之前】落闸时本进程压根不该活着,更不该去抢那把锁 ——
	// 抢了再退,中间那一小段会把正常 agent 的重启挡在 EADDRINUSE 上。
	// 也放在本地模式之后:那几个模式不联网、就地跑完就退,和"停机"无关。
	//
	// 【退出前必须还原保活】。保活改的是【系统设置】,不随进程消失:
	// 屏幕永不熄、Doze 被压着。不还原的话"停止内核"之后手机屏幕还亮着,
	// 内核是停了,电照掉 —— 用户会觉得停了个寂寞。
	// 先问 Active():保活本来就没开时调 Off() 等于擅自改人家的息屏设置。
	pausegate.OnExit = func() {
		if keepalive.Active() {
			log.Printf("[pause] 还原保活设置(屏幕自动熄屏 / 恢复 Doze)")
			keepalive.Off()
		}
	}
	pausegate.Watch()

	// 单例:同机只允许一个联网 agent。只有"地址已占用"才算已有 agent 在跑 → 退出,
	// 避免重复注册(控制台多出一台)。要换配置重启,请先杀掉旧 agent(launcher 会 pkill)。
	// 其它绑定错误(某些 ROM 禁抽象 socket)不能当重复 —— fail-open 继续跑,否则会误判 brick。
	if ok, err := singleton(); !ok {
		if errors.Is(err, syscall.EADDRINUSE) {
			log.Printf("已有 agent 在运行(单例锁被占用),本次退出。重启请先杀旧 agent。")
			// 【用一个专门的退出码,别用 0】看护脚本(`while true; do agent.bin; sleep 2; done`)
			// 分不清"崩了要重拉"和"本来就多余",于是每 2 秒重启一次、每次都撞在单例锁上,
			// 日志被刷满、白耗电。真机上撞过两次(mi5x 和 xiaomi14 都留过这种僵尸看护)。
			// 看护脚本据此 break(见 aa.bat / 一键安装.bat 里的 `[ $? = 3 ] && break`)。
			os.Exit(exitDuplicate)
		}
		log.Printf("[singleton] 抢锁异常(非地址占用),忽略并继续运行: %v", err)
	}

	// 自更新回滚检查：新版连续未获注册确认时恢复备份，并立即执行恢复后的内核。
	//
	// 放在这么靠前的位置是有意的:越往后越可能卡在某个初始化里(so 加载、
	// OpenCV 初始化都可能因为版本不配套直接崩),那样这段代码根本执行不到,
	// 设备就永远停在起不来的新内核上了。抢完单例锁就检查,是能保证跑到的最早时机。
	//
	// 在改变版本文件之前记录本进程实际映像，不能冒称已运行磁盘上的新版本。
	_ = selfupdate.RunningIdentity()
	core.KernelIdentity = selfupdate.RunningIdentity
	rolled, back, err := selfupdate.RollbackIfPendingDetailed()
	if err != nil {
		log.Printf("[update] 回滚状态无法安全处理: %v", err)
		os.Exit(1)
	}
	if rolled {
		log.Printf("[update] 已恢复旧版 %s，立即切换到恢复后的内核", back)
		if err := selfupdate.Restart(); err != nil {
			log.Printf("[update] 启动恢复内核失败: %v", err)
			os.Exit(1)
		}
	}
	stopUpdateDeadline, err := selfupdate.StartPendingDeadline(3*time.Minute, func() {
		log.Printf("[update] 新内核未在期限内获得注册确认，重新启动以推进回滚检查")
		if err := selfupdate.Restart(); err != nil {
			log.Printf("[update] 重启失败: %v", err)
			os.Exit(1)
		}
	})
	if err != nil {
		log.Printf("[update] 安装确认期限失败: %v", err)
		os.Exit(1)
	}
	core.OnUpdateConfirmed = func() {
		if err := selfupdate.Confirm(); err != nil {
			log.Printf("[update] 确认更新落盘失败: %v", err)
		} else {
			stopUpdateDeadline()
		}
	}

	// 本地配置页(127.0.0.1:6099)。
	//
	// 【为什么需要】模块自带的 webroot 页靠 KernelSU 的 ksu.exec 改配置，
	// Magisk 上没有这个接口 → 用面具刷的机器改不了卡密，只能插线或者让售后远程弄。
	// 这里由 agent 自己发页面、自己读写配置，不依赖任何管理器。
	//
	// 放在这个位置(抢完单例锁、回滚检查之后)是有意的：撞单例的重复进程不该再占端口；
	// 而它失败的代价只是"配置页打不开"，不能挡住联网，所以是 goroutine + 失败只记日志。
	go localapi.Serve(localapi.Deps{
		CfgDir:  configDir(),
		LogPath: logPath(),
		Kernel:  func() string { return selfupdate.RunningIdentity().Version },
		Alive:   func() bool { return true },
	})

	// 保活:启动参数带了,【或者】用户之前在控制台开过(状态落在设备上的一个文件里)。
	//
	// 【为什么要看那个文件】守护重拉 agent 用的是【装机时定死的命令行】,它不知道你
	// 后来在控制台点过什么。只看启动参数的话有两个丢法:
	//   · 停止内核再恢复 —— 用户明确说了"取消勾选需要保活",这条必须成立
	//   · agent 被 LMK 杀掉后守护重拉 —— 同样会悄悄丢掉
	// 两种都表现为"我明明开着保活,它自己没了",而且完全看不出是谁关的。
	// 保活的 CPU/WiFi 锁优先走 utils.dex 桥的 framework 锁(PARTIAL_WAKE_LOCK / WifiLock,
	// 全机型通用,比只写 /sys/power/wake_lock 可靠),桥不可用时 keepalive 自动回退 sysfs/settings。
	keepalive.BridgeExec = motion.UtilsExec

	// root 机【默认】开保活:它不像非 root 那样怕被 LMK 杀,wakelock/Doze 白名单也压得住,
	// 没理由让用户去控制台点一下才在线。euid==0 覆盖所有 root 自启方式(Magisk service.sh /
	// KernelSU / su / aa.bat root 分支),不用每个脚本各加一遍 -keepalive。
	//
	// SetWanted【只由显式开关写】(启动参数 / 控制台),不被 euid 污染 —— 这样用户在控制台
	// "关保活"的意图仍然记得住(euid 只影响本次是否 On,不改持久状态)。
	wantKA := *keepAlive || keepalive.Wanted()
	if wantKA {
		keepalive.SetWanted(true)
	}
	if wantKA || os.Geteuid() == 0 {
		keepalive.On()
	}

	// 心跳:每 5s 更新心跳文件。无 root APK 壳读它:mtime 判活(agent 死了就不再更新→看护重拉);
	// 内容为 JSON,带当前连接态与端点(up/server),供壳显示"运行中 / 连到 X",并据此自动加载服务端地址。
	if *heartbeat != "" {
		// 端点文件跟心跳文件放同一个目录(APK 壳给的是 app 外部私有目录,读写都不受
		// /data/local/tmp/autogov2 的 shell 私有权限限制 —— root 跑过一次就会把那儿的文件锁死)。
		core.EndpointsDir = filepath.Dir(*heartbeat)
		go func(p string) {
			for {
				up, ep := core.Connected()
				// 带上内核版本:APK 壳要显示"当前版本 / 是否最新",而它读不了
				// /data/local/tmp/autogov2(shell 私有目录),没法自己去翻版本文件。
				// 心跳本来就是壳唯一能读到的 agent 状态出口,顺路捎上。
				//
				// 【必须用 RunningIdentity,不能用 CurrentVersion】后者只读 bin 旁边的
				// .ver 文件;无 root 的 APK 壳把内核铺在自己的外部私有目录里、从不写 .ver,
				// 于是心跳里 kernel 永远是空串,壳就一直显示"内核 未标版本"(模拟器实测)。
				// RunningIdentity 优先用编进二进制的 BuildVersion,任何布局下都有真版本。
				_ = os.WriteFile(p, []byte(fmt.Sprintf(`{"ts":%d,"up":%t,"server":%q,"kernel":%q}`,
					time.Now().Unix(), up, ep, selfupdate.RunningIdentity().Version)), 0644)
				time.Sleep(5 * time.Second)
			}
		}(*heartbeat)
	}

	// 端点列表:逗号分隔,按序尝试(127.0.0.1=adb 优先 → 学到的 LAN 端点兜底)。
	// 启动先并入上次持久化的、服务端上报过的 LAN 端点 —— 重启没插 USB 也能直接连 LAN(B 方案)。
	endpoints := splitEndpoints(*server)
	endpoints = mergeEndpoints(endpoints, core.LoadPersistedEndpoints())
	// 【回环端点永远保留一个在末尾】。
	//
	// 装机时通常只写一个服务端地址(公网),于是端点表里压根没有 127.0.0.1 ——
	// 控制台的「切到 ADB」按钮就永远不可能成功。真机上撞过:一台无 root 手机
	// 只有 wss://frpc… 一个端点,点"切到本地"一直转"连接中"(旧版还会先把连接断掉)。
	//
	// 放在【最后】是有意的:没插 USB / 没建 adb reverse 时它会快速失败(~1s)再往下走,
	// 代价可忽略;而插着线的时候,"切到 ADB"立刻就有目标可切。
	endpoints = mergeEndpoints(endpoints, []string{defaultServer})
	s := core.NewSession(endpoints[0], *id, *name, w, h)
	s.RequireFence = true
	log.Printf("agent 启动: %s %dx%d 端点=%v", s.Name, w, h, endpoints)
	// 打印自身指纹:APK 每次启动都会用 assets 里的 agent 覆盖 /data/local/tmp/autogov2,
	// 手动 push 的新版会被悄悄换回旧版,而日志一模一样 —— 只能靠比对文件大小才发现。
	if exe, e := os.Executable(); e == nil {
		if fi, e := os.Stat(exe); e == nil {
			log.Printf("[build] 本体 %d 字节, mtime %s", fi.Size(), fi.ModTime().Format("2006-01-02 15:04:05"))
		}
	}

	// 让 switch_conn 在【断连之前】能看到当前端点表(见 core.SwitchPossible)。
	// 闭包捕获的是 endpoints 这个变量本身,所以每轮循环合并进来的新端点它都看得到。
	core.EndpointsSnapshot = func() []string { return endpoints }

	// chosen 用户最后一次明确选的地址(控制台点「切到 ADB/WiFi/公网」)。
	//
	// 【它只影响"先试谁",绝不改写 endpoints】老实现是每次切换都把 endpoints 永久重排一次,
	// 于是切换效果会累积——切过 WiFi 再切公网,公网掉线会跑回 WiFi。
	// 一个变量、每次覆盖、每轮临时拼到最前:切两次和切一次的行为完全一样。
	chosen := ""
	// justSwitched 这一轮是不是刚收到切换请求。是的话【只连 chosen 那一个】,
	// 让"切换"真的是切换,而不是"把它排前面然后可能连到别处去"。
	justSwitched := false

	// 永久重连:静态端点全不通时,UDP 广播自动发现服务端(换网/IP 变也能自己找到)。
	for {
		// 先并入服务端上报的 LAN 端点(默认排静态端点之后:插 USB 仍先走 adb,拔了才用 LAN 兜底)。
		endpoints = mergeEndpoints(endpoints, core.Learned())
		if u := core.TakeSwitch(); u != "" {
			chosen, justSwitched = u, true
		}

		// 刚切换:只连选中的那一个。连上过就正常往下走;连不上如实说,并退回原表 ——
		// 【必须有这个退路】否则一次误点(比如切到一个不通的 LAN)就把设备永久扔在离线里。
		if justSwitched {
			justSwitched = false
			if runEndpoints(s, []string{chosen}) {
				continue // 连上过又掉线 → 重头再试(下面那轮会把 chosen 排最前)
			}
			log.Printf("[conn] 切到 %s 没连上,退回原有端点(选择仍保留,下一轮先试它)", chosen)
		}

		// 常规轮次:选中的那个排最前,其余按原顺序 —— 【临时拼,不写回 endpoints】。
		order := endpoints
		if chosen != "" {
			order = prependEndpoint(endpoints, chosen)
		}
		if runEndpoints(s, order) {
			continue // 曾连上过(掉线)→ 重头再试
		}
		log.Printf("[conn] 静态端点均未连上,UDP 广播发现服务端…")
		if url, ok := discovery.Discover(discoveryPort, 1500*time.Millisecond); ok {
			log.Printf("[conn] UDP 发现服务端: %s", url)
			if runEndpoints(s, []string{url}) {
				continue
			}
		} else {
			log.Printf("[conn] UDP 未发现服务端(需与服务端同一局域网)")
		}
		time.Sleep(2 * time.Second)
	}
}

// splitEndpoints 把逗号分隔的端点串拆成列表(去空白;空则回退默认)。
func splitEndpoints(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = []string{defaultServer}
	}
	return out
}

// mergeEndpoints 把 extra 里尚未出现的端点追加到 base 末尾(保序去重)。
// 学到的 LAN 端点排在静态端点(如 127.0.0.1)之后:插 USB 时先走 adb,拔了才用 LAN 兜底。
func mergeEndpoints(base, extra []string) []string {
	seen := make(map[string]bool, len(base))
	for _, e := range base {
		seen[e] = true
	}
	for _, e := range extra {
		if e = strings.TrimSpace(e); e != "" && !seen[e] {
			base = append(base, e)
			seen[e] = true
		}
	}
	return base
}

// prependEndpoint 把指定地址放到端点列表最前(去重)。用于"切到公网":服务端下发 frpc 地址,
// agent 加进列表并优先连它;连不上仍会退回原有 adb/LAN 端点(安全兜底)。
func prependEndpoint(eps []string, url string) []string {
	out := []string{url}
	for _, ep := range eps {
		if ep != url {
			out = append(out, ep)
		}
	}
	return out
}

// 端点分类与重排都在 core(core/endpoints.go)—— switch_conn 命令处理器也要用同一份判定,
// 而它在 commands 包里。判定散成两份的后果:"切到 WiFi 命中公网地址"那类 bug 只修得掉一半。

// runEndpoints 依次尝试每个端点。某端点曾连上过(会话跑了 >5s 才断)返回 true——
// 让外层重头再试(下次仍先试 adb)。全部快速失败返回 false(交给 UDP 发现兜底)。
func runEndpoints(s *core.Session, endpoints []string) bool {
	for _, ep := range endpoints {
		s.Server = ep
		log.Printf("[conn] 尝试端点: %s", ep)
		start := time.Now()
		err := s.Run()
		if time.Since(start) > 5*time.Second {
			log.Printf("[conn] 端点 %s 掉线(将重头再试): %v", ep, err)
			return true
		}
		// 服务端【主动拒绝接入】(名额满/已被移除/是别人的设备):这是账号级的,换端点也一样,
		// 重连更是白连。所以打人话 + 退避,别再每 3 秒空连刷屏。等被移除的设备去控制台恢复/换卡后,
		// 退避到点自然会再试上。
		if code, reason, ok := transport.RejectReason(err); ok {
			log.Printf("[拒绝] 服务端拒绝接入(%d):%s —— 重连无用,%v 后再试", code, reason, rejectBackoff)
			time.Sleep(rejectBackoff)
			return false
		}
		log.Printf("[conn] 端点 %s 连不上: %v", ep, err)
	}
	return false
}

func localFind(w, h int, tplPath string, tap bool, thresh float64) {
	tplPNG, err := os.ReadFile(tplPath)
	if err != nil {
		log.Fatalf("读模板失败: %v", err)
	}
	t0 := time.Now()
	gray, gw, gh, err := capture.ScreencapGray()
	if err != nil {
		log.Fatalf("截图失败: %v", err)
	}
	capT := time.Since(t0)
	t1 := time.Now()
	m, err := images.FindImage(gray, gw, gh, tplPNG, thresh)
	if err != nil {
		log.Fatalf("找图失败: %v", err)
	}
	fmt.Printf("屏幕 %dx%d 截图 %v | 找图 %v | 命中(%d,%d) 归一化(%.4f,%.4f) 置信=%.4f found=%v\n",
		gw, gh, capT.Round(time.Millisecond), time.Since(t1).Round(time.Millisecond),
		m.X, m.Y, m.NX, m.NY, m.Score, m.Found)
	if tap && m.Found {
		if err := motion.TapChecked(m.NX, m.NY); err != nil {
			log.Printf("本地点击失败: %v", err)
			return
		}
		fmt.Printf("已点击 归一化(%.4f,%.4f)\n", m.NX, m.NY)
	} else if tap {
		fmt.Println("未达阈值,不点击")
	}
}

// localOCR 本地一次性验证 OCR:载模型 → screencap → 整屏识别 → 打印文字/坐标/耗时。
func localOCR() {
	// 模型路径遵循唯一布局规则:跟内核同目录(layout.Dir())。
	dp, db, rp, rb := layout.File("ocr_det.param"), layout.File("ocr_det.bin"),
		layout.File("ocr_rec.param"), layout.File("ocr_rec.bin")
	t0 := time.Now()
	if err := ppocr.Load(dp, db, rp, rb, 640); err != nil {
		log.Fatalf("OCR 模型加载失败: %v", err)
	}
	loadT := time.Since(t0)
	t1 := time.Now()
	rgb, w, h, err := capture.ScreencapRGB()
	if err != nil {
		log.Fatalf("截图失败: %v", err)
	}
	capT := time.Since(t1)
	t2 := time.Now()
	res, err := ppocr.Detect(rgb, w, h)
	if err != nil {
		log.Fatalf("OCR 失败: %v", err)
	}
	fmt.Printf("屏 %dx%d | 载模型 %v | 截图 %v | OCR %v | %d 段文字\n",
		w, h, loadT.Round(time.Millisecond), capT.Round(time.Millisecond),
		time.Since(t2).Round(time.Millisecond), len(res))
	for _, r := range res {
		fmt.Printf("  (%.3f,%.3f) 分%.2f  %q\n", r.CX, r.CY, r.Score, r.Text)
	}
}

// localOCRDraw 循环 N 次:截屏 → OCR + 画标注框(序号:置信度)→ 存 PNG 到 /data/local/tmp/autogov2/ocr_annot_i.png。
// 供"实时识别 + 标注框 + 可信度 + 坐标"可视化验证(拉回 PNG 看)。
func localOCRDraw(n int) {
	// 模型路径遵循唯一布局规则:跟内核同目录(layout.Dir())。
	dp, db, rp, rb := layout.File("ocr_det.param"), layout.File("ocr_det.bin"),
		layout.File("ocr_rec.param"), layout.File("ocr_rec.bin")
	if err := ppocr.Load(dp, db, rp, rb, 640); err != nil {
		log.Fatalf("OCR 模型加载失败: %v", err)
	}
	for i := 0; i < n; i++ {
		rgb, w, h, err := capture.ScreencapRGB()
		if err != nil {
			log.Printf("帧%d 截图失败: %v", i, err)
			continue
		}
		t := time.Now()
		res, err := ppocr.Annotate(rgb, w, h) // 就地在 rgb 上画框
		if err != nil {
			log.Printf("帧%d OCR 失败: %v", i, err)
			continue
		}
		// rgb(w*h*3)→ RGBA → PNG
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for p := 0; p < w*h; p++ {
			img.Pix[p*4] = rgb[p*3]
			img.Pix[p*4+1] = rgb[p*3+1]
			img.Pix[p*4+2] = rgb[p*3+2]
			img.Pix[p*4+3] = 255
		}
		path := layout.File(fmt.Sprintf("ocr_annot_%d.png", i))
		f, err := os.Create(path)
		if err == nil {
			_ = png.Encode(f, img)
			_ = f.Close()
		}
		fmt.Printf("帧%d: %d 段文字, OCR %v -> %s\n", i, len(res), time.Since(t).Round(time.Millisecond), path)
		for _, r := range res {
			fmt.Printf("   [%.3f,%.3f] 分%.2f  %q\n", r.CX, r.CY, r.Score, r.Text)
		}
	}
}

// configDir 返回需要"人可编辑"的配置目录。
//
// 面具模块把 server/token/id 放在 /data/adb/gomaton（模块卸载也不丢，service.sh 每次都读它）；
// 其它部署形态没有那个目录，就退回到 agent 自己的 conf 子目录，保证本地配置页在哪儿都能用。
func configDir() string {
	if st, err := os.Stat("/data/adb/gomaton"); err == nil && st.IsDir() {
		return "/data/adb/gomaton"
	}
	return filepath.Join(layout.Dir(), "conf")
}

// logPath 返回当前进程日志的落点，本地配置页用它判断"现在连没连上"。
//
// 模块/一键安装把 stdout 重定向到 /data/local/tmp/agent.log；APK 壳写到应用自己的目录。
// 找不到现成的就返回空串，页面显示"未知"而不是瞎猜。
func logPath() string {
	for _, p := range []string{
		"/data/local/tmp/agent.log",
		filepath.Join(layout.Dir(), "agent.log"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}
