# wda — WebDriverAgent 后端(要证书·正式)

通过设备上一个签名的 WDA(XCUITest runner)的 HTTP 接口(默认 :8100)控制 iPhone。**全 iOS 版本、现成稳、有控件树**;代价:要证书(免费 Apple ID 7 天 / 付费 $99 一年)、屏幕有 "Automation Running" 横幅。

**协议我们自己用标准库 net/http 实现**(参考 go-ios `cmd_ui.go` 与 WDA 路由),不引 gwda 等第三方。

## 已实现(可直接用)

对一个**已拉起并转发到本机**的 WDA:
- `Tap` → `POST /session/{id}/wda/tap/0` {x,y}
- `Swipe` → `POST /session/{id}/wda/dragfromtoforduration`
- `LongPress` → `POST /session/{id}/wda/touchAndHold`
- `InputText` → `POST /session/{id}/wda/keys`
- `PressButton` → `/wda/homescreen` `/wda/lock` `/wda/pressButton`
- `LaunchApp` → `POST /session/{id}/wda/apps/launch`
- `Screenshot` → `GET /screenshot`(base64 PNG)
- `DumpTree` → `GET /source?format=json`,归一化成 `driver.Node`(name↔id、label↔text、rect↔bounds)

session 懒创建(`POST /session`)。

## 激活(拉起 WDA + 端口转发)—— 已实现

装好签名 WDA 后,点图标并不会起 :8100;必须由系统测试管理器以测试身份拉起。这一步就是"激活"。

- `activate.go` 里的 **`Launcher`**(激活驱动)负责:拉起 XCUITest runner + 把 :8100 转发到本机,
  轮询 `/status` 到就绪,返回本机 `baseURL`。
- 按**"稳定 + 兼容性高"**的要求,现阶段用经过多版本 iOS/真机打磨的现成拉起器(**go-ios / tidevice**)
  作后端(它们本质是"模拟 xcodebuild 说 instruments/DTX")。等有 iOS 真机,再自研纯 Go 的 DTX 拉起器
  换掉(`selfLauncher` 占位,接口不变)。
- `Install(ctx, tool, udid, ipa)`:装【已签名】ipa(只装不签;签名用爱思助手)。
- Windows 一键:`activate.bat`(双击,改顶部 BUNDLE)/ `activate.ps1`。签名安装+激活的完整流程见 `ACTIVATE.md`、`ipa/README.md`。

## 待做

- **自研纯 Go DTX 拉起器**(替换现成工具,零外部依赖):usbmux→lockdown→instruments/DTX→启动 runner+转发。需 iOS 真机联调。
- 投屏:WDA MJPEG(:9100)后续接实时流;现用 `Screenshot` 单帧。

## 用法

```go
// A. WDA 已激活并转发到本机 → 直接发指令:
d := wda.New("http://127.0.0.1:8100", driver.DeviceInfo{UDID: "...", IOSFull: "17.5"})
defer d.Close()
d.Tap(ctx, 200, 400)

// B. 程序内激活(拉起 WDA + 转发),拿到本机 baseURL:
l, _ := wda.NewLauncher(wda.ToolAuto)
defer l.Close()
base, err := l.Activate(ctx, wda.ActivateOptions{
    UDID:        "<UDID>",                       // 单设备可空
    WDABundleID: "com.you.WebDriverAgentRunner", // go-ios 必填
})
d := wda.New(base, driver.DeviceInfo{})
```

命令行:`go run ./cmd/wdaflow -activate -wdabundle com.you.WebDriverAgentRunner -hold`(激活并保活)。
