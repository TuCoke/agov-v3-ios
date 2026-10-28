// activator:自包含 WDA 激活器(纯 Go,把 go-ios 当库直调),对标 ascript-ios-active-v3.exe。
//
// 【它干什么】把设备上已装的 WDA(WebDriverAgentRunner,XCUITest 包)以测试身份拉起,
// 让它在设备上开 :8100。这一步就是"激活"(装 ≠ 激活;点图标不会起 :8100,必须测试管理器拉起)。
//
// 【和 ascript 的关系】逆向 ascript-ios-active-v3.exe 实锤:它是纯 Go + Wails GUI + 一份改过的 go-ios。
// 拉起就是 go-ios 的 testmanagerd.RunTestWithConfig(驱动 testmanagerd → 启动 runner)。本文件用同一个库、
// 同一条路(照 go-ios 自带 `runwda` 命令的写法)。
//
// 【关于"脱离/拔 USB"】读 go-ios 源码 xcuitestrunner.go 实锤:stock 版在 select 解除后会显式
// killTestRunner(pid) 把 WDA 杀掉,并 defer 关掉两条 testmanagerd 连接。所以:
//   - 保持本程序运行 = WDA 存活(goroutine 攥着连接阻塞着);
//   - iOS17 的连接走隧道(可 WiFi),所以拔 USB 不影响,能过 WiFi 继续控;
//   - 想做到"关掉本程序 WDA 还活着"(ascript 那样)= 需要 fork 掉 killTestRunner 那一步(见 README 的 P2)。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"autogov1/v2/device/ios/activator/wdadetach"

	"github.com/danielpaulus/go-ios/ios"
)

func main() {
	udid := flag.String("udid", "", "设备 UDID(多设备必填;单设备可空)")
	bundleID := flag.String("bundleid", "com.facebook.WebDriverAgentRunner.xctrunner", "WDA app bundleId")
	testBundleID := flag.String("testbundleid", "", "WDA runner bundleId(空=同 -bundleid)")
	xctestConfig := flag.String("xctestconfig", "WebDriverAgentRunner.xctest", "xctest 配置名")
	port := flag.Int("port", 8100, "WDA 端口(仅用于提示访问地址)")
	detach := flag.Bool("detach", false, "脱离模式:停止时不主动杀 WDA(KeepRunnerAlive),给脱机存活最大机会(须真机验证)")
	tunnelHost := flag.String("tunnel-host", "localhost", "iOS17+ 隧道 agent 地址(ios tunnel start)")
	tunnelPort := flag.Int("tunnel-port", 60105, "iOS17+ 隧道 agent 端口")
	flag.Parse()

	if *testBundleID == "" {
		*testBundleID = *bundleID
	}
	// 脱离模式:让我们 fork 的拉起逻辑在收工时不 killTestRunner。
	wdadetach.KeepRunnerAlive = *detach

	device, err := pickDevice(*udid)
	if err != nil {
		die("找设备失败: %v", err)
	}
	fmt.Printf("[activator] 设备: %s\n", device.Properties.SerialNumber)
	ver, verr := ios.GetProductVersion(device)
	if verr == nil {
		fmt.Printf("[activator] iOS: %s\n", ver)
	}

	// iOS 17+ 必须先接入 RemoteXPC 隧道(由管理员运行的 `ios tunnel start` 提供)。
	if verr == nil && ver.Major() >= 17 {
		fmt.Printf("[activator] iOS 17+,接入隧道(%s:%d)…\n", *tunnelHost, *tunnelPort)
		enriched, terr := enrichWithTunnel(device, *tunnelHost, *tunnelPort)
		if terr != nil {
			die("接入隧道失败: %v\n  → 先【以管理员身份】另开窗口跑:ios tunnel start\n  (iOS17+ 拉起 WDA 必须先有隧道;ios 命令来自 go-ios)", terr)
		}
		device = enriched
		fmt.Println("[activator] 隧道已接入 ✅")
	}

	fmt.Printf("[activator] 激活 WDA(bundle=%s, runner=%s, config=%s)…\n", *bundleID, *testBundleID, *xctestConfig)
	if *detach {
		fmt.Println("[activator] 脱离模式:停止时【不杀】WDA(对标 ascript 去掉 killTestRunner)。")
		fmt.Println("[activator]   ⚠️ 能否真脱机存活取决于 iOS testmanagerd,须真机验证;iOS17 走隧道(可 WiFi)机会最大。")
	} else {
		fmt.Println("[activator] 常规模式:退出/Ctrl-C 会杀掉 WDA。保持运行 = WDA 存活;拔 USB 走 WiFi 可继续控。")
		fmt.Println("[activator]   要脱机(停了还活)请加 -detach。")
	}

	// 照 go-ios 自带 runwda 的写法:后台 goroutine 跑 RunTestWithConfig(用我们带 KeepRunnerAlive 开关的 fork)。
	ctxWDA, stopWDA := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := wdadetach.RunTestWithConfig(ctxWDA, wdadetach.TestConfig{
			BundleId:           *bundleID,
			TestRunnerBundleId: *testBundleID,
			XctestConfigName:   *xctestConfig,
			Device:             device,
			Listener:           wdadetach.NewTestListener(os.Stdout, os.Stdout, os.TempDir()),
		})
		if err != nil {
			errCh <- err
		}
		stopWDA()
	}()

	fmt.Printf("[activator] WDA 拉起中… 就绪后设备网络内访问 http://<设备IP>:%d/status(回 JSON 即成功)\n", *port)
	fmt.Printf("[activator] USB 场景:另开 `ios forward %d 8100` 后访问 http://127.0.0.1:%d\n", *port, *port)

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		die("激活失败: %v", err)
	case <-ctxWDA.Done():
		die("WDA 进程意外结束(设备断开 / 未装 WDA / 签名过期?)")
	case s := <-c:
		fmt.Printf("\n[activator] 收到信号 %v,停止 WDA…\n", s)
		stopWDA()
	}
}

// pickDevice:给了 udid 用它,否则取第一台。
func pickDevice(udid string) (ios.DeviceEntry, error) {
	if udid != "" {
		return ios.GetDevice(udid)
	}
	list, err := ios.ListDevices()
	if err != nil {
		return ios.DeviceEntry{}, err
	}
	if len(list.DeviceList) == 0 {
		return ios.DeviceEntry{}, fmt.Errorf("没有检测到 iOS 设备(USB 连上并信任了吗?)")
	}
	return list.DeviceList[0], nil
}

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "[activator] "+format+"\n", a...)
	os.Exit(1)
}
