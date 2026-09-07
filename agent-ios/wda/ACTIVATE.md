# WDA 激活(结合爱思助手,免 Mac / 免 Xcode)

`wda.Driver` 只负责"对**已经跑起来并已转发到本机**的 WDA 发 WebDriver 请求"。
本文说清楚:怎么把 WDA 弄成"跑起来并转发到本机"这个前置状态。

## 为什么需要"激活"这一步

WDA(WebDriverAgent)= 一个 **XCUITest 测试包**(`WebDriverAgentRunner.app`),它**不是普通 App**:

- 在桌面点它的图标,一般**不会**让它监听 `:8100` —— XCUITest 包必须由设备上的系统组件
  **测试管理器 `testmanagerd`**,通过 **instruments / DTX 协议**"以测试身份"拉起,它才会
  启动内部的 HTTP server(默认 `:8100`)。
- 所以"激活 WDA"永远是**两步**:
  1. 把**签名好的** WDA 装到设备(并信任描述文件);
  2. 用**测试管理器**把它**拉起来**,再把设备的 `:8100` **转发到本机**。

## 三个部件各干什么

| 步骤 | 干的事 | 谁来干 |
|---|---|---|
| ① 签名 + 安装 | 把 `WebDriverAgentRunner.ipa` 用你的 Apple ID(免费 7 天 / 付费 1 年)重签、装到设备、信任证书 | **爱思助手**(免 Mac 最省事) |
| ② 拉起 XCTest + 转发 `:8100` | 说 usbmux→lockdown→instruments/DTX,以测试身份启动 runner,并 forward 8100 | **我们的 launcher(自研)** / 或临时借 go-ios / tidevice |
| ③ 发指令 | WebDriver HTTP 打 `127.0.0.1:8100` | 我们的 `wda.Driver` / `cmd/wdaflow` |

> **爱思助手的边界**:它负责第①步——免 Mac 的"签名 + 安装",这是没有 Mac 时最痛的部分。
> 它**不**负责第②步(拉起 XCTest)——那是 instruments 协议的活,归我们或 go-ios/tidevice。
> tidevice 官方原话就是"**模拟 xcodebuild 来启动 WDA**",本质就是替你说了这段 DTX 协议。

## 第①步:爱思助手签名 + 安装

1. Windows 装**爱思助手**,USB 连 iPhone,设备上点"信任此电脑"。
2. 准备一个 **`WebDriverAgentRunner.ipa`**(社区预编包,或借一台 Mac 用 Xcode 编一次导出;
   用免费 Apple ID 时,建议把 bundleId 改成你自己的后缀,如 `com.<你>.WebDriverAgentRunner`,避免和别人冲突)。
3. 爱思助手 → **应用游戏 → 导入安装** → 选这个 ipa。爱思会提示用 **Apple ID 签名**
   (免费个人账号即可,签出来 **7 天**有效;付费开发者账号 1 年)。
4. 装好后到设备:**设置 → 通用 → VPN与设备管理 → 信任**那个开发者证书。
5. 确认装上了:桌面出现 `WebDriverAgentRunner` 图标(**点它一般不会启动 HTTP 服务,这是正常的**,见上面"为什么")。

## 第②步:拉起 + 转发 `:8100`

这一步是我们要在 `agentios` 里自研的 **launcher**(usbmux → lockdown → instruments/DTX → 启动 runner + forward)。
在自研 launcher 落地前,可**临时**用现成工具把 WDA 拉起来:

**go-ios**(纯 Go,跨平台):

```bash
# 只给 bundleid,其余 test-runner-bundle-id / xctest-config 会自动推断
ios runwda --bundleid=com.<你>.WebDriverAgentRunner &
ios forward 8100 8100
```

**tidevice**(Python,阿里,Windows 首选):

```bash
tidevice xctest -B com.<你>.WebDriverAgentRunner.xctrunner   # 自动转发 8100
```

**验证第②步通了**:浏览器打开 `http://127.0.0.1:8100/status`,返回一段 JSON 就说明
WDA 已被拉起并转发到本机。

## 第③步:用我们的执行器跑脚本

`:8100` 一通,就用 `cmd/wdaflow`(纯 Go,GoLand 直接编,无 cgo/NDK):

```bash
go run ./cmd/wdaflow -wda http://127.0.0.1:8100                 # 无 -flow:内置 demo,截一张 demo.png 证明链路通
go run ./cmd/wdaflow -wda http://127.0.0.1:8100 -flow demo.json # 按脚本执行:tap/swipe/text/launch/screenshot/dump
```

flow JSON 形状见 `cmd/wdaflow/main.go` 顶部注释。

## iOS 17+ 的坑

iOS 17 起 `testmanagerd` 服务**改名**为 `com.apple.dt.testmanagerd.runner`,且拉起 XCTest
要走 **RemoteXPC / CoreDevice 隧道**(不再是老的 instruments 通道)。这意味着:

- 老的 instruments/DTX 拉起路径在 17+ 上不通;go-ios 需较新版本才支持 17+。
- 新机(17+)更建议走 `coredevice/` 后端(**免证书、无横幅**),不用 WDA 这套。
- `selector.go` 已按 iOS 版本自动挑:旧机优先 TrollStore、17+ 优先 CoreDevice、要证书/兜底才 WDA。

## 参考(只读原理,代码自研)

- Appium XCUITest Driver《Run Preinstalled WDA》、WebDriverAgent(BSD)
- go-ios `runwda` / DTX 编解码(MIT)、tidevice `xctest`(Apache-2.0)—— 都是"模拟 xcodebuild 拉起 WDA"的现成实现,原理参考、协议我们自己写。
