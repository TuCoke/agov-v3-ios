# activator — 自包含 WDA 激活器(纯 Go,对标 ascript-ios-active)

把设备上已装的 WDA(WebDriverAgentRunner,XCUITest 包)**以测试身份拉起**,让它在设备上开 `:8100`。
这一步就是"激活"——**装 ≠ 激活**(点图标不会起 :8100,必须被系统测试管理器 testmanagerd 拉起)。

> 独立 Go 子模块(自带 `go.mod`,单独引 `go-ios`),**不污染核心 `agentios` 的零依赖**。

## 逆向 ascript-ios-active-v3.exe 的结论(本实现的依据)

对 `ascript-ios-active-v3.exe` 静态逆向(`go version -m` + 字符串)实锤:

- **纯 Go**(CGO 关),Windows GUI 用 **Wails**;模块名 `goios-active`。
- **底座 = 一份拷进去改过的 `go-ios`**:包树 `ios/testmanagerd`、`ios/instruments`、`ios/appservice`、`dtx` 一模一样;依赖也是 go-ios 原班(quic-go / gvisor / wintun / howett-plist / zeroconf / pkcs12)。
- **自带 `zsign.exe`** 做签名(`SignIPA`/`ParseP12`/`ParseProvision`/`InstallIPA`)——**它自己签 WDA,连爱思助手都不用**。
- **iOS 17+** 靠 go-ios 的**隧道**(QUIC RemoteXPC + zeroconf 发现)。
- 拉起 WDA = go-ios 的 `RunXCUIWithBundleIdsCtx`(新版叫 `RunTestWithConfig`)→ 驱动 testmanagerd 启动 runner。

**所以我们照它做:同一个库(go-ios)、同一条路。** 本实现用 go-ios 当库,照 go-ios 自带 `runwda` 命令写。

## "脱离 / 拔 USB 还活着"到底怎么回事(源码实锤)

读 go-ios `ios/testmanagerd/xcuitestrunner.go`(iOS17 路径 `runXUITestWithBundleIdsXcode15Ctx`):

1. 开**两条**到 testmanagerd 的 DTX 连接(conn1/conn2),`defer Close()`。
2. 拉起 runner → 授权 → `startExecutingTestPlan`。
3. **阻塞在 `select`**:等 `conn1/conn2.Closed()` / `Listener.Done()` / `ctx.Done()`。
4. 任一触发 → **第 473 行显式 `killTestRunner(pid)` 主动杀掉 WDA**。

结论:
- **保持本程序运行 = WDA 存活**(goroutine 攥着连接阻塞着,没触发 kill)。
- **iOS17 的连接走隧道(可 WiFi)**,所以**拔 USB 不影响**,能过 WiFi 继续控。
- 想做到**"关掉本程序 WDA 还活着"**(ascript 那样)→ 见下面 P2:**去掉 killTestRunner + 不主动关连接**。ascript 的 `StartWDA` 就是这么改的(它还用 `wdaCtxs` 存会话、`StopWDA` 才主动杀)。

## 现在这版能到哪一步(诚实)

- ✅ 用 go-ios 把 WDA 拉起(照 `runwda` 范例);**保持运行时 WDA 存活**,拔 USB(iOS17 隧道走 WiFi)可继续。
- ✅ **脱离 fork 已实现(编译级)**:`wdadetach/` 是 go-ios `testmanagerd` 包的 vendored 副本 + 一处补丁——
  加了开关 `KeepRunnerAlive`,`-detach` 时收工**不再 `killTestRunner`**(对标 ascript 去掉 kill 那一处)。
  `go build`/`go vet` 全过。
- ⚠️ **去掉 kill 只是必要条件**:WDA 能否在控制会话彻底断开后**真存活**,取决于 iOS testmanagerd 是否回收
  runner——**只能真机验证**,我们没设备,故属"编译通过、行为待真机确认"。
- 🔴 **P2 真·脱机能用(离电脑还能干活)还差"引擎上机"**:光 WDA 活着不够,得有东西在设备上驱动它;
  普通 App 会被 iOS 挂起,只有 XCTest 进程不被挂起 → 要把引擎塞进 XCTest 壳(**须 Mac/Xcode 编**)。
  这块 Windows 做不了。
- 🔴 **P3(自签+安装)**:照 ascript 集成 `zsign` + `ios install`,做到不依赖爱思助手。

## 用法

```bash
# 单设备,默认 bundleId(用你签名安装 WDA 时的那个)
go run .  -bundleid com.you.WebDriverAgentRunner.xctrunner

# 多设备指定 udid
go run .  -udid <UDID> -bundleid com.you.WebDriverAgentRunner.xctrunner

# 参数
#   -udid          设备 UDID(多设备必填)
#   -bundleid      WDA app bundleId(默认 com.facebook.WebDriverAgentRunner.xctrunner)
#   -testbundleid  runner bundleId(空=同 -bundleid)
#   -xctestconfig  默认 WebDriverAgentRunner.xctest
#   -port          提示访问端口(默认 8100)
```

拉起后:
- **USB**:另开 `ios forward 8100 8100`,访问 `http://127.0.0.1:8100/status`(回 JSON = 成功)。
- **WiFi(拔 USB)**:同网段访问 `http://<设备IP>:8100/status`。

然后用上层的 `agent-ios/wda`(`wda.New(baseURL)`)或 `cmd/wdaflow` 发指令。

## iOS 17/18 完整跑通步骤(有真机时)

前置(一次性):
1. 设备 USB 连电脑,点"信任此电脑"。
2. **开开发者模式**:设置 → 隐私与安全性 → 开发者模式 → 打开 → 重启。
3. **签名安装 WDA**:爱思助手导入 `WebDriverAgentRunner.ipa`,用 Apple ID 签名安装,信任证书。记下 bundleId。
4. 装 go-ios CLI(用来起隧道):`go install github.com/danielpaulus/go-ios@v1.3.2`(得到 `go-ios.exe`)。

跑:
```bash
# ① 【管理员】终端:起 iOS17+ 隧道 agent(建虚拟网卡,需管理员)
go-ios tunnel start

# ② 另一个终端:激活(脱离模式,停时不杀 WDA)
go run .  -detach -bundleid com.你.WebDriverAgentRunner.xctrunner

# ③ 验证 WDA 起来了(USB):再开一个终端转发后浏览器看
go-ios forward 8100 8100      # 然后开 http://127.0.0.1:8100/status,回 JSON = 成功
```

验"脱机":激活成功后,`-detach` 模式下 Ctrl-C 停掉 activator,看设备上 WDA 是否还活着
(浏览器/curl 再打 status)。**这一步就是我们要在真机上确认的核心。**

## 构建前置

- **go-ios 最新版要求 Go ≥ 1.26**;本机若是 1.25,`GOTOOLCHAIN=auto` 会自动拉 go1.26 工具链
  (被 `GOSUMDB=off` 挡时,设 `GOSUMDB=sum.golang.google.cn` 或升级本机 Go)。
- 设备侧仍需先装好**签名的** WDA(爱思助手或 Mac;见 `../wda/ipa/README.md`)。

## 参考

- go-ios(MIT):`ios/testmanagerd/xcuitestrunner.go`、`cmd_device_testing.go`(runwda 范例)
- ascript-ios-active-v3.exe 逆向记录(见本仓库对话/记忆 `ios-agent-plan`)
