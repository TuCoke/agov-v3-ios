# agent-ios — iOS 被控端(三后端,不越狱)

> 目录/模块名 `agent-ios`(module `autogov1/agent-ios`);Go 包名仍是 `agentios`(包名不能带连字符,惯例)。

统一在一个 `driver.Driver` 接口下,提供三条控制 iPhone 的腿。**全部标准库、零外部依赖**——协议参考开源实现,由我们自己写(和自研 `libyolo.so` 一个思路,不引第三方包)。

上层(hub / MCP / flow / brain)只认 `driver.Driver`,底下用哪条腿无感。

## 三个后端

| | `wda/` | `coredevice/` | `trollstore/` |
|---|---|---|---|
| 定位 | 要证书·正式 | 不用证书 | 不用证书 |
| 原理 | WebDriverAgent(XCUITest)HTTP | CoreDevice UniversalHID(dtuhidd) | 自研 cgo→IOKit agent |
| iOS | 全版本 | **17+** | **14–16.6.1** |
| 设备上装什么 | 1 个 WDA app | **啥都不装** | 我们的 agent(TrollStore 签) |
| 证书 | 要(免费 7 天 / 付费 1 年) | **不要** | **不要**(漏洞永久签) |
| 横幅 | 有 "Automation Running" | **无** | **无** |
| 控件树 | ✅ `/source` | ❌(走视觉) | ❌(走视觉) |
| 现成度 | 高 | 逆向态(需真机联调) | 中(需 Mac+iOS SDK) |

`selector.go` 的 `Pick(info, opt)` 按设备 iOS 版本自动挑:旧机优先 TrollStore、新机优先 CoreDevice、要证书/兜底用 WDA。

## 目录

```
agent-ios/
├── driver/            统一接口 Driver + 共享类型(Node/DeviceInfo/Screenshot/Button)
├── wda/               WDA 后端(标准库 HTTP 客户端,说 WebDriver 协议)
├── coredevice/        CoreDevice HID 后端
│   ├── hid.go         HID 报文构造(touchscreen/digitizer/keyboard)—— 已自研,字节级实现
│   ├── keymap.go      ASCII → HID 键码 —— 已自研
│   ├── driver.go      driver.Driver 实现(点击/滑动/键盘/截图/起 App)
│   └── conn.go        RemoteXPC 传输接口 Conn + 未连接占位 Unconnected
├── trollstore/        TrollStore 后端
│   ├── driver.go      host 侧:HTTP 指挥设备上的 agent
│   └── onagent/       设备侧原语(跑在 iPhone 上)
│       ├── primitives_ios.go   cgo→IOKit(仅 iOS 构建;触摸已写,截图/起App 待 ObjC 桥)
│       └── primitives_stub.go  非 iOS 桩(保证本机可编译)
└── selector.go        按 iOS 版本挑后端
```

## 当前实现状态(诚实标注)

| 部件 | 状态 |
|---|---|
| `driver` 统一接口 | ✅ 完成 |
| `wda` 的 HTTP 控制客户端(tap/swipe/text/screenshot/source/launch/button) | ✅ 完成,可直接对一个**已拉起并转发到本机**的 WDA 使用 |
| `wda` 的"激活"(免 Xcode 拉起 WDA + 端口转发) | ✅ 已实现:`activate.go` 的 `Launcher` 借现成拉起器(go-ios/tidevice)拉起+转发+轮询就绪;`activate.bat`/`ACTIVATE.md`/`ipa/README.md`。纯 Go DTX 自研版待 iOS 真机 |
| `coredevice` 的 HID 报文/键映射/driver 组装 | ✅ 完成(字节级已实现) |
| `coredevice` 的 RemoteXPC 传输(`Conn` 的真实现) | ⏳ 待自研 + 真机联调(usbmux→lockdown→RSD→QUIC 隧道→RemoteXPC) |
| `trollstore` host 侧 driver | ✅ 完成 |
| `trollstore` 设备侧触摸原语(IOHIDEvent) | 🔬 参考实现(需 Mac+iOS SDK 编译、真机核对私有符号) |
| `trollstore` 设备侧截图/起 App(ObjC 桥)+ agent HTTP main | ⏳ 待做 |

`go build ./... && go vet ./... && go fmt ./...` 本机全过(EXIT=0)。凡"待做/待自研"的能力,调用点会返回 `driver.ErrNotImplemented` 或 `ErrNotSupported`,**不会假装成功**。

## 怎么用

```go
info := driver.DeviceInfo{UDID: "...", IOSMajor: 16, IOSFull: "16.6.1"}
drv, err := agentios.Pick(info, agentios.Options{
    PreferNoCert:      true,
    TrollStoreBaseURL: "http://127.0.0.1:6100", // 旧机:设备上的 TrollStore agent
    // CoreDeviceConn: myConn,                  // 新机 17+:自研 RemoteXPC 传输
    // WDABaseURL:     "http://127.0.0.1:8100", // 兜底:已拉起的 WDA
})
if err != nil { log.Fatal(err) }
defer drv.Close()

drv.Tap(ctx, 200, 400)
shot, _ := drv.Screenshot(ctx)   // 干净单帧,喂视觉/模型
```

也可以绕过 selector 直接用某个后端:`wda.New(url, info)` / `coredevice.New(conn)` / `trollstore.New(url)`。

## 下一步(按零证书优先)

1. **coredevice 传输**:自研 RemoteXPC(参考 pymobiledevice3 `remote/`),把 `Conn` 接上真机 → CoreDevice HID 就能零证书无横幅点击(iOS 17+)。
2. **trollstore 设备侧**:Mac 上编 `onagent`(补 CARenderServer 截图 + FBSSystemService 起 App 的 ObjC 桥),打成 app 用 TrollStore 签 → 旧机零证书无横幅。
3. **wda 传输**:自研 usbmux 拉起 WDA + 端口转发,让 WDA 后端不依赖外部手段。
4. **投屏**:三后端都先用 `Screenshot` 单帧;实时流后续接(WDA MJPEG / CoreDevice H.265 / ReplayKit)。

## 参考(只读原理,代码自研)

WebDriverAgent(BSD)、go-ios(MIT)、gwda、pymobiledevice3(`remote/core_device/hid_service.py` 等)、devicehubctl、MirrorUE、AutoGo/Ailin iOS 真身。详见 `docs/ios-plan.md`。
