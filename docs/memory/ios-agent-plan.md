---
name: ios-agent-plan
description: "iOS被控端方案定档:主线=WDA(XCUITest)+go-ios(纯Go驱动)免越狱;TrollStore/IOKit当第二实现;完整方案见docs/ios-plan.md"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-09-03T03:51:51.284Z
---

**iOS 被控端 —— 方案定档(2026-09-02,读穿 5 个开源项目核心代码后)。完整方案 = `docs/ios-plan.md`。**

**两条技术路线(接口边界卡好,可插拔):**
- **主线(免越狱)= WDA + go-ios**:iOS 是"两段式"——主机侧 go-ios(纯 Go,MIT,**直接 import 当库**,不用像 sonic 那样 exec 子进程)负责装/拉 WDA、端口转发、原生截图、iOS17 隧道;设备侧 WDA(XCUITest runner,BSD)开 HTTP :8100 暴露 tap/swipe/keys/source/screenshot,adapter 就是个 ~200 行 HTTP 客户端(照 go-ios `cmd_ui.go`)。**运行时全程免 Mac**;唯一门槛=苹果开发者证书签 WDA(Mac 编一次,或 go-ios 纯 Go 重签验证零 Mac)。代价:有"Automation Running"横幅关不掉、无全局返回键、分发规模化受苹果限制(自有设备农场 OK/用户自装难)。
- **第二实现(将来)= TrollStore/IOKit**(即 [[ailin-ios-teardown]] 那套 Go+cgo→IOKit 4 原语):无横幅、系统级、但需越狱式旧机(iOS14-16.6.1)。放同一个 driver interface 后面,上层无感。

**点击原理(三条口子同一思路=合成硬件触摸事件,区别在从哪个门注入)**:安卓=/dev/input;WDA=`XCPointerEventPath`(按下→抬起)→`testmanagerd`(闭源,WDA 里 `FBW3CActionsSynthesizer.m`+`FBXCTestDaemonsProxy.m`);CoreDevice=HID 报文→dtuhidd;TrollStore=IOHIDEvent 直写。

**pymobiledevice3 CoreDevice(iOS17+ 观察项,非主线)**:Python,能**原生**免 WDA 做 HID 点击(`hid_service.py`)+ H.265 投屏(`display_service.py`)+ 截图 —— 但①逆向嗅探态不稳②HID 需一路视频流当鉴权门③**H.265 投屏运动撕裂、客户端修不了**(`MOTION_TEAR_FINDINGS.md` 实测:只有苹果进程内解码器不撕)。定位=惊艳但太生,不押;只在 iOS17 隧道 go-ios 不稳时把它 `tunneld` 当 HTTP sidecar 借隧道。

**投屏(分两用途)**:①喂模型=单帧截图(WDA `/screenshot`,干净、与撕裂无关);②人看的实时流=**MJPEG 起步**(全版本、永不撕、前端 `<img>`,照 sonic 抽帧)→ 要低带宽高清再上 **ReplayKit H.264**(工作量大,见 [[ios-screencast-methods]])→ CoreDevice H.265 因撕裂不当主力。

**接入**:新增 `server/iosdevice` 包(driver interface + WDA client + MJPEG 转发 + 控件树归一化成 uiacc 形状,照 ghost `normalize_wda_xml`),对 hub 伪装成安卓同款 device → **MCP/flow/brain/控制台零改**。

**现状(2026-09-03 更新)**:主机侧纯 Go 已在仓库落地成独立模块 `agent-ios/`(module `autogov1/agent-ios`,不在 server 里):`driver` 统一接口 + 三后端 wda/coredevice/trollstore,`go build/vet` 本机全过、**不需要真机**——所以 iOS 不是完全搁置,主机侧能持续推进,真机只卡 PoC/联调。**WDA『激活』已实现**:`wda/activate.go` 的 `Launcher` 接口,按用户定的『稳定+兼容性高』**exec 现成拉起器 go-ios/tidevice**(拉起 XCUITest runner+转发 8100+轮询 /status 就绪),`Install()` 装已签名 ipa。⚠️与本备忘早先『直接 import go-ios 当库』**不同**:当前 agentios 走『零外部 Go 依赖、协议自己写』(像 libyolo),故激活是 `os/exec` 外部二进制作**稳定过渡**,`selfLauncher` 占位=等 iOS 真机再自研纯 Go DTX(usbmux→lockdown→instruments/DTX)换掉,接口不变。爱思助手只管签名安装(**装≠激活**:XCUITest 包点图标不起 :8100,必须测试管理器以测试身份拉起)。Windows 一键=`agent-ios/wda/activate.bat`(顶部改 BUNDLE)+`activate.ps1`;IPA 获取/签名/安装=`agent-ios/wda/ipa/README.md`(不放二进制,签名绑 Apple ID+设备,爱思重签);激活原理=`agent-ios/wda/ACTIVATE.md`。iOS17+ testmanagerd 改名走 RemoteXPC,老 instruments 不通→新机走 coredevice。**仍无 iOS 真机**;5 个决策点待拍板(目标 iOS 版本/分发模型/投屏质量/驱动语言/横幅可否接受)。参考仓库浅克隆 scratchpad:goios/wda/pmd3/sonic/sib/ghost/fbwda/tidev。关联 [[ailin-ios-teardown]] [[ios-agent-guide]] [[ios-screencast-methods]] [[read-autogo-source-first]]。

**2026-09-03 续:逆向 ascript-ios-active-v3.exe + 落地 WDA 激活器。** 用户主攻"WDA 模式脱机使用"(拔电脑还能跑)。逆向那个 exe(`go version -m`+字符串)实锤:**纯 Go(CGO 关)+ Wails GUI + 一份拷进去改过的 go-ios**(包树 ios/testmanagerd·instruments·appservice·dtx 一致),**自带 zsign.exe 自签 WDA(连爱思助手都不用)**,iOS17 走 go-ios 隧道(quic/gvisor/wintun)。已建 `agent-ios/activator/`(独立子模块,引 go-ios v1.3.2,照 go-ios `runwda` 范例调 `testmanagerd.RunTestWithConfig` 拉起 WDA;`go build/vet` 过,但 go-ios v1.3.2 要 Go≥1.26,本机 1.25 靠 `GOTOOLCHAIN=auto`+`GOSUMDB=sum.golang.google.cn` 自动拉 go1.26.8)。**"脱离/不被杀"从 go-ios 源码钉死**:`ios/testmanagerd/xcuitestrunner.go:473` 收工时显式 `killTestRunner(pid)` 杀 WDA;**脱离=去掉这一处**(ascript 就这么改的)。已实现:`activator/wdadetach/` 整包拷贝 go-ios testmanagerd + 加开关 `KeepRunnerAlive` 门住那处 kill,`-detach` 生效,编译级通过。**但两道硬件墙没法绕**:①"去 kill 只是必要条件",WDA 能否真在会话断开后存活取决于 testmanagerd,**须 iOS 真机验证**;②真·脱机"还能用"要引擎上机(普通 App 被 iOS 挂起、只有 XCTest 进程不被挂,故引擎须塞进 XCTest 壳)**须 Mac/Xcode 编**。结论:主机侧脱离代码已到位且编译过,落地卡"一台旧 iOS 真机 + 一台 Mac"。

**⚠️ Windows 跑 go-ios 的硬前置(2026-09-03 实测踩)**:必须有 **Apple Mobile Device Service(usbmuxd,监听 127.0.0.1:27015)**,否则 `go-ios list` 报 `dial tcp 127.0.0.1:27015: 目标计算机积极拒绝`。**爱思助手用它自己那套驱动、不提供这个服务** —— 只装爱思不够。装法三选一:apple.com 的 iTunes 64 位完整包(最稳)/ Microsoft Store 的「Apple 设备」/ 用 7-Zip 解开 iTunes64Setup.exe 单独装 `AppleMobileDeviceSupport64.msi`;装完 `services.msc` 确认 Apple Mobile Device Service 在跑(启动类型设自动),再插拔手机点信任。一键脚本 `agent-ios/ios-test.bat` 已内置这项检查(缺了直接给明确提示)。
