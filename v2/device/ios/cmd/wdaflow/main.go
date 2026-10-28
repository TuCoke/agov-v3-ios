// wdaflow:基于 XCUITest(WebDriverAgent)的脚本执行器 + WDA 激活驱动。
//
// 主机侧纯 Go 程序(GoLand 直接编,无 cgo/NDK)。两件事:
//  1. 激活 WDA(可选 -activate):设备上装好签名 WDA 后,借现成拉起器(go-ios/tidevice)以测试身份
//     拉起 runner + 转发 :8100 到本机——这一步就是"激活"(装 ≠ 激活,见 ACTIVATE.md)。
//  2. 执行脚本:连已激活的 WDA,按一份 flow JSON 顺序执行动作(点击/滑动/输入/起 App/截图/取控件树)。
//
// 用法:
//
//	# 只跑脚本(WDA 已由别处激活并转发到本机):
//	wdaflow -wda http://127.0.0.1:8100 -flow x.json
//
//	# 一条命令:装签名 ipa → 激活 → 跑脚本(单设备可不给 -udid):
//	wdaflow -install WebDriverAgentRunner.ipa -activate -wdabundle com.you.WebDriverAgentRunner -flow x.json
//
//	# 只激活并保活(给脚本/控制台用,Ctrl-C 退出):
//	wdaflow -activate -wdabundle com.you.WebDriverAgentRunner -hold
//
// 签名 + 首次安装(免 Mac)用爱思助手;-install 只负责装【已签名】的 ipa。详见 agentios/wda/ACTIVATE.md。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"autogov1/v2/device/ios/driver"
	"autogov1/v2/device/ios/wda"
)

// Step 是一步动作。
type Step struct {
	Op       string `json:"op"`                 // tap/swipe/longpress/text/button/launch/sleep/screenshot/dump
	X        int    `json:"x,omitempty"`        //
	Y        int    `json:"y,omitempty"`        //
	X1       int    `json:"x1,omitempty"`       //
	Y1       int    `json:"y1,omitempty"`       //
	X2       int    `json:"x2,omitempty"`       //
	Y2       int    `json:"y2,omitempty"`       //
	MS       int    `json:"ms,omitempty"`       // 时长/时延(毫秒)
	Text     string `json:"text,omitempty"`     //
	BundleID string `json:"bundleId,omitempty"` //
	Name     string `json:"name,omitempty"`     // 按键名:home/volumeup/volumedown/lock
	Out      string `json:"out,omitempty"`      // 截图/控件树输出文件
}

// Flow 是一份脚本。
type Flow struct {
	WDA   string `json:"wda,omitempty"` // WDA 基址(命令行 -wda 优先)
	Steps []Step `json:"steps"`
}

func main() {
	wdaURL := flag.String("wda", "", "WDA 基址,如 http://192.168.1.5:8100(不激活、直接连已跑起来的 WDA 时用)")
	flowPath := flag.String("flow", "", "flow JSON 路径(省略且未 -hold 时跑内置 demo:截一张图)")
	activate := flag.Bool("activate", false, "先激活 WDA(借 go-ios/tidevice 拉起 runner + 转发端口),再跑脚本")
	install := flag.String("install", "", "先安装【已签名】的 ipa 路径(签名用爱思助手;此项只负责装)")
	udid := flag.String("udid", "", "目标设备 UDID(多设备必填;单设备可空)")
	wdaBundle := flag.String("wdabundle", "", "已安装的 WDA runner bundleId(go-ios 激活必填),如 com.you.WebDriverAgentRunner")
	toolName := flag.String("tool", "auto", "拉起器:auto/go-ios/tidevice")
	port := flag.Int("port", 8100, "本机转发端口(默认 8100)")
	hold := flag.Bool("hold", false, "激活后保活:跑完脚本(若有)后阻塞,保持 WDA 运行,Ctrl-C 退出")
	flag.Parse()

	// Ctrl-C 可取消(激活轮询、保活等待都受它控制)。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// 载入脚本(如给了 -flow)。
	base := *wdaURL
	var steps []Step
	if *flowPath != "" {
		raw, err := os.ReadFile(*flowPath)
		if err != nil {
			fatal("读取 flow 失败: %v", err)
		}
		var f Flow
		if err := json.Unmarshal(raw, &f); err != nil {
			fatal("解析 flow 失败: %v", err)
		}
		if base == "" {
			base = f.WDA
		}
		steps = f.Steps
	}

	// ① 可选安装(装已签名 ipa)。
	if *install != "" {
		tool, err := wda.ParseTool(*toolName)
		if err != nil {
			fatal("%v", err)
		}
		fmt.Printf("[wdaflow] 安装 ipa: %s\n", *install)
		if err := wda.Install(ctx, tool, *udid, *install); err != nil {
			fatal("安装失败: %v", err)
		}
		fmt.Println("[wdaflow] 安装完成 ✅")
	}

	// ② 可选激活(拉起 WDA + 转发端口),得到本机 baseURL。
	if *activate {
		tool, err := wda.ParseTool(*toolName)
		if err != nil {
			fatal("%v", err)
		}
		l, err := wda.NewLauncher(tool)
		if err != nil {
			fatal("%v", err)
		}
		defer l.Close()
		fmt.Printf("[wdaflow] 激活 WDA(tool=%s, port=%d)…\n", tool, *port)
		got, err := l.Activate(ctx, wda.ActivateOptions{
			UDID:        *udid,
			WDABundleID: *wdaBundle,
			LocalPort:   *port,
		})
		if err != nil {
			fatal("激活失败: %v", err)
		}
		base = got
		fmt.Printf("[wdaflow] 激活成功 ✅ WDA 就绪:%s/status\n", base)
	}

	if base == "" {
		base = fmt.Sprintf("http://127.0.0.1:%d", *port)
	}

	d := wda.New(base, driver.DeviceInfo{})
	defer d.Close()
	fmt.Printf("[wdaflow] 连接 WDA: %s\n", base)

	// 无脚本且未保活:内置 demo —— 截一张图证明链路通。
	if len(steps) == 0 && !*hold {
		steps = []Step{{Op: "screenshot", Out: "demo.png"}}
		fmt.Println("[wdaflow] 未给 -flow,跑内置 demo(截图 demo.png)")
	}

	for i, s := range steps {
		fmt.Printf("[%d/%d] %s\n", i+1, len(steps), describe(s))
		if err := run(ctx, d, s); err != nil {
			fatal("第 %d 步(%s)失败: %v", i+1, s.Op, err)
		}
	}
	if len(steps) > 0 {
		fmt.Println("[wdaflow] 脚本完成 ✅")
	}

	// ③ 保活:保持 WDA 运行,直到 Ctrl-C(激活的进程随本程序退出而回收)。
	if *hold {
		fmt.Println("[wdaflow] 保活中,WDA 保持运行。Ctrl-C 退出。")
		<-ctx.Done()
		fmt.Println("\n[wdaflow] 收到退出信号,回收拉起器…")
	}
}

func run(ctx context.Context, d driver.Driver, s Step) error {
	switch s.Op {
	case "tap":
		return d.Tap(ctx, s.X, s.Y)
	case "swipe":
		return d.Swipe(ctx, s.X1, s.Y1, s.X2, s.Y2, msDur(s.MS, 300))
	case "longpress":
		return d.LongPress(ctx, s.X, s.Y, msDur(s.MS, 1000))
	case "text":
		return d.InputText(ctx, s.Text)
	case "button":
		return d.PressButton(ctx, driver.Button(s.Name))
	case "launch":
		return d.LaunchApp(ctx, s.BundleID)
	case "sleep":
		time.Sleep(msDur(s.MS, 500))
		return nil
	case "screenshot":
		shot, err := d.Screenshot(ctx)
		if err != nil {
			return err
		}
		out := s.Out
		if out == "" {
			out = "screenshot.png"
		}
		return os.WriteFile(out, shot.Data, 0644)
	case "dump":
		tree, err := d.DumpTree(ctx)
		if err != nil {
			return err
		}
		out := s.Out
		if out == "" {
			out = "tree.json"
		}
		b, _ := json.MarshalIndent(tree, "", "  ")
		return os.WriteFile(out, b, 0644)
	default:
		return fmt.Errorf("未知动作 %q", s.Op)
	}
}

func describe(s Step) string {
	switch s.Op {
	case "tap":
		return fmt.Sprintf("tap (%d,%d)", s.X, s.Y)
	case "swipe":
		return fmt.Sprintf("swipe (%d,%d)->(%d,%d) %dms", s.X1, s.Y1, s.X2, s.Y2, s.MS)
	case "text":
		return fmt.Sprintf("text %q", s.Text)
	case "launch":
		return "launch " + s.BundleID
	case "button":
		return "button " + s.Name
	case "screenshot":
		return "screenshot -> " + s.Out
	case "dump":
		return "dump -> " + s.Out
	default:
		return s.Op
	}
}

func msDur(ms, def int) time.Duration {
	if ms <= 0 {
		ms = def
	}
	return time.Duration(ms) * time.Millisecond
}

func fatal(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "[wdaflow] "+format+"\n", a...)
	os.Exit(1)
}
