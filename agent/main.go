// agent —— 设备端统一二进制(仿 AutoGo 按能力分包)。
// 分层:core=薄核心(会话+分发) / commands=命令桥接层 / 能力包=纯净能力。
// main 只做装配:解析参数 → 初始化 → 起会话(命令由 commands 的 init 自注册)。
// 也支持本地 -find 模式直接验证"找图→点击"闭环。
package main

import (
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

	"autogov1/agent/app"
	"autogov1/agent/capture"
	_ "autogov1/agent/commands" // 副作用:各能力在 init() 里把命令注册进 core
	"autogov1/agent/core"
	"autogov1/agent/device"
	"autogov1/agent/discovery"
	"autogov1/agent/images"
	"autogov1/agent/keepalive"
	"autogov1/agent/motion"
	"autogov1/agent/ppocr"
	"autogov1/agent/selfupdate"
	"autogov1/agent/transport"
)

const discoveryPort = 9092

const defaultServer = "ws://127.0.0.1:9091/agent"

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

func main() {
	// 关键:agent 靠 LD_LIBRARY_PATH 找 libopencv/libyolo,但该变量会被 input/svc 拉起的
	// app_process 继承,加载到不兼容的 libc++_shared.so 而静默失败。库已在 exec 时加载进内存,
	// 这里清掉只影响子进程。
	os.Unsetenv("LD_LIBRARY_PATH")

	// 释放内嵌的 utils.dex(框架桥)到固定路径,保证 dex 与本二进制配套(对标 AutoGo 内嵌 ags.dex)。
	ensureUtilsDex()

	// 找图找色取帧优先走 utils 桥的进程内截屏(pull,避开 screencap 起进程 ~150ms);
	// 桥不可用/截屏失败时 capture.Grab 自动回退 screencap(见 capture/frame.go)。
	capture.LiveGrab = motion.UtilsGrabFrame

	// 心跳带上前台应用包名(核心不依赖能力包,这里注入)。服务端/编排据此判断"现在在哪个 App"。
	core.ForegroundApp = app.Foreground

	def := defaultServer
	if env := os.Getenv("AGENT_SERVER"); env != "" {
		def = env
	}
	server := flag.String("server", def, "服务端 /agent 端点;可逗号分隔多个(按序尝试,靠前优先)")
	id := flag.String("id", "", "设备ID(默认序列号)")
	name := flag.String("name", "", "备注名")
	keepAlive := flag.Bool("keepalive", false, "启动即开息屏保活(唤醒锁+关doze,费电;也可控制台开关)")
	token := flag.String("token", os.Getenv("AGENT_TOKEN"), "公网服务端鉴权 token(与服务端 AUTOGO_TOKEN 一致;也可用 AGENT_TOKEN 环境变量)")
	findTpl := flag.String("find", "", "本地模式:模板 PNG 路径,找图并打印")
	doTap := flag.Bool("tap", false, "本地模式:命中后点击")
	thresh := flag.Float64("thresh", 0.7, "本地模式:置信阈值")
	ocrMode := flag.Bool("ocr", false, "本地模式:整屏 OCR 并打印(验证 libppocr)")
	ocrDraw := flag.Int("ocrdraw", 0, "本地模式:循环 N 次整屏 OCR,画标注框存 PNG(实时可视化验证)")
	heartbeat := flag.String("heartbeat", "", "定时写心跳文件(供无root APK壳判活/看护;agent活着才更新其mtime)")
	humanize := flag.Bool("humanize", true, "拟人化点击/滑动(曲线轨迹+速度缓动+时长与落点抖动);关掉走确定性直线,点小控件更准、可复现")
	bitrate := flag.Int("bitrate", capture.VideoBitRate, "投屏码率 bps;带宽紧张(公网/4G/多人同看)调低,局域网可调高")
	vwidth := flag.Int("vwidth", capture.VideoWidth, "投屏编码宽度上限;按设备比例等比缩")
	flag.Parse()

	transport.SetToken(*token) // 拨号时给每个端点带上 ?token=(公网服务端要求)

	device.Wake()
	w, h := device.Size()
	motion.Init(w, h, device.Density()) // 传 dpi:抖动幅度按 dp 算,跨分辨率才一致
	motion.Humanize = *humanize
	capture.VideoBitRate, capture.VideoWidth = *bitrate, *vwidth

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

	// 单例:同机只允许一个联网 agent。只有"地址已占用"才算已有 agent 在跑 → 退出,
	// 避免重复注册(控制台多出一台)。要换配置重启,请先杀掉旧 agent(launcher 会 pkill)。
	// 其它绑定错误(某些 ROM 禁抽象 socket)不能当重复 —— fail-open 继续跑,否则会误判 brick。
	if ok, err := singleton(); !ok {
		if errors.Is(err, syscall.EADDRINUSE) {
			log.Printf("已有 agent 在运行(单例锁被占用),本次退出。重启请先杀旧 agent。")
			return
		}
		log.Printf("[singleton] 抢锁异常(非地址占用),忽略并继续运行: %v", err)
	}

	// 自更新回滚检查:上一次切槽后没能走到「确认成功」,说明新内核没活下来 → 切回旧槽。
	//
	// 放在这么靠前的位置是有意的:越往后越可能卡在某个初始化里(so 加载、
	// OpenCV 初始化都可能因为版本不配套直接崩),那样这段代码根本执行不到,
	// 设备就永远停在起不来的新内核上了。抢完单例锁就检查,是能保证跑到的最早时机。
	//
	// 注意:回滚只改指针,本进程仍在跑刚更新的那个内核 —— 真正切回去要等下次启动。
	// 这没问题:能跑到这儿说明进程起来了,让它继续服务,下次重启自然回到旧槽。
	// 先对齐指针再判回滚:指针和实际运行的槽不一致时(切槽后没能重启就会这样),
	// 一切基于 active 的判断都是错的 —— 包括"哪个是备槽",而那个算错会在下次
	// 更新时把正在运行的内核整个删掉。真机上踩过。
	if fixed, run := selfupdate.Reconcile(); fixed {
		log.Printf("[update] active 指针与实际运行不一致,已按实际情况校正为槽 %s", run)
	}
	if rolled, back := selfupdate.RollbackIfPending(); rolled {
		log.Printf("[update] 新内核连续 %d 次未能确认成功,已回滚到槽 %s(下次启动生效)", 2, back)
	}
	// 连上服务端并注册成功 = 这次更新真的活下来了,清掉回滚标记让它落定。
	core.OnUpdateConfirmed = func() {
		if err := selfupdate.Confirm(); err != nil {
			log.Printf("[update] 确认更新落定失败(下次启动会回滚): %v", err)
		}
	}

	if *keepAlive {
		keepalive.On()
	}

	// 心跳:每 5s 更新心跳文件。无 root APK 壳读它:mtime 判活(agent 死了就不再更新→看护重拉);
	// 内容为 JSON,带当前连接态与端点(up/server),供壳显示"运行中 / 连到 X",并据此自动加载服务端地址。
	if *heartbeat != "" {
		// 端点文件跟心跳文件放同一个目录(APK 壳给的是 app 外部私有目录,读写都不受
		// /data/local/tmp 的 shell 私有权限限制 —— root 跑过一次就会把那儿的文件锁死)。
		core.EndpointsDir = filepath.Dir(*heartbeat)
		go func(p string) {
			for {
				up, ep := core.Connected()
				// 带上内核版本:APK 壳要显示"当前版本 / 是否最新",而它读不了
				// /data/local/tmp(shell 私有目录),没法自己去槽里翻 version 文件。
				// 心跳本来就是壳唯一能读到的 agent 状态出口,顺路捎上。
				_ = os.WriteFile(p, []byte(fmt.Sprintf(`{"ts":%d,"up":%t,"server":%q,"kernel":%q,"slot":%q}`,
					time.Now().Unix(), up, ep, selfupdate.CurrentVersion(), selfupdate.Active())), 0644)
				time.Sleep(5 * time.Second)
			}
		}(*heartbeat)
	}

	// 端点列表:逗号分隔,按序尝试(127.0.0.1=adb 优先 → 学到的 LAN 端点兜底)。
	// 启动先并入上次持久化的、服务端上报过的 LAN 端点 —— 重启没插 USB 也能直接连 LAN(B 方案)。
	endpoints := splitEndpoints(*server)
	endpoints = mergeEndpoints(endpoints, core.LoadPersistedEndpoints())
	s := core.NewSession(endpoints[0], *id, *name, w, h)
	log.Printf("agent 启动: %s %dx%d 端点=%v", s.Name, w, h, endpoints)
	// 打印自身指纹:APK 每次启动都会用 assets 里的 agent 覆盖 /data/local/tmp,
	// 手动 push 的新版会被悄悄换回旧版,而日志一模一样 —— 只能靠比对文件大小才发现。
	if exe, e := os.Executable(); e == nil {
		if fi, e := os.Stat(exe); e == nil {
			log.Printf("[build] 本体 %d 字节, mtime %s", fi.Size(), fi.ModTime().Format("2006-01-02 15:04:05"))
		}
	}

	// 永久重连:静态端点全不通时,UDP 广播自动发现服务端(换网/IP 变也能自己找到)。
	for {
		// 先并入服务端上报的 LAN 端点(默认排静态端点之后:插 USB 仍先走 adb,拔了才用 LAN 兜底)。
		endpoints = mergeEndpoints(endpoints, core.Learned())
		// 控制台点了"切到 ADB/WiFi/公网" → switch_conn 命令断连并留下意向,这里据此调整端点。
		// 关键:重排必须在合并 learned 之后——否则"切到 WiFi"时学到的 LAN 端点还没进列表,
		// 会被漏掉(表里只剩 127.0.0.1,重排了个寂寞,又连回 adb)。
		if via := core.TakePrefer(); via != "" {
			if strings.HasPrefix(via, "ws://") || strings.HasPrefix(via, "wss://") {
				endpoints = prependEndpoint(endpoints, via) // 切到公网:下发的地址加到最前
				log.Printf("[conn] 切到指定地址: %s(端点: %v)", via, endpoints)
			} else {
				endpoints = reorderPrefer(endpoints, strings.ToLower(via))
				log.Printf("[conn] 按切换请求重排端点(优先 %s): %v", via, endpoints)
			}
		}
		if runEndpoints(s, endpoints) {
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

// reorderPrefer 按 via 把匹配的端点排到前面(adb=回环优先;lan/wan/ip/wifi=非回环优先)。
// 没有匹配端点则保持原样(比如只配了 adb 却要切 WiFi)。匹配的排前、其余仍留作兜底。
func reorderPrefer(eps []string, via string) []string {
	var pref, rest []string
	for _, ep := range eps {
		if matchVia(ep, via) {
			pref = append(pref, ep)
		} else {
			rest = append(rest, ep)
		}
	}
	if len(pref) == 0 {
		return eps
	}
	return append(pref, rest...)
}

// matchVia 判断端点是否属于目标连接方式(靠 URL 里是否回环地址区分 adb / ip)。
func matchVia(ep, via string) bool {
	loop := strings.Contains(ep, "127.0.0.1") || strings.Contains(ep, "localhost") || strings.Contains(ep, "[::1]")
	switch via {
	case "adb":
		return loop
	case "lan", "wan", "ip", "wifi":
		return !loop
	default: // auto 等:不重排
		return false
	}
}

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
		motion.Tap(m.NX, m.NY)
		fmt.Printf("已点击 归一化(%.4f,%.4f)\n", m.NX, m.NY)
	} else if tap {
		fmt.Println("未达阈值,不点击")
	}
}

// localOCR 本地一次性验证 OCR:载模型 → screencap → 整屏识别 → 打印文字/坐标/耗时。
func localOCR() {
	const (
		dp = "/data/local/tmp/ocr_det.param"
		db = "/data/local/tmp/ocr_det.bin"
		rp = "/data/local/tmp/ocr_rec.param"
		rb = "/data/local/tmp/ocr_rec.bin"
	)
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

// localOCRDraw 循环 N 次:截屏 → OCR + 画标注框(序号:置信度)→ 存 PNG 到 /data/local/tmp/ocr_annot_i.png。
// 供"实时识别 + 标注框 + 可信度 + 坐标"可视化验证(拉回 PNG 看)。
func localOCRDraw(n int) {
	const (
		dp = "/data/local/tmp/ocr_det.param"
		db = "/data/local/tmp/ocr_det.bin"
		rp = "/data/local/tmp/ocr_rec.param"
		rb = "/data/local/tmp/ocr_rec.bin"
	)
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
		path := fmt.Sprintf("/data/local/tmp/ocr_annot_%d.png", i)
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
