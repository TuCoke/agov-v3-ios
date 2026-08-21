---
name: ailin-ios-teardown
description: 拆 Ailin iOS 被控端(AilinCloudRunner.ipa):TrollStore式CoreTrust绕过+353god权限+IOKit直连实现免越狱Android级控制;薄壳云端下载真身
metadata: 
  node_type: memory
  type: reference
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-18T02:32:11.003Z
---

拆 `F:\dow\Ailin.ipa`(艾琳云控 iOS 被控端,com.ailin.iphone,3.3MB,构建于 iphoneos26.2 SDK / MinimumOS 13.0)。回答"iOS 怎么做设备控制"。和安卓那份 [[ailin-apk-teardown]] 同思路:**薄壳下载器 + 云端真身**。

**机制 = TrollStore 式,不是 WDA/不依赖越狱**:
- **免越狱安装**:`.app` 自带 `ldid`(2.3MB,用 `entitlements.plist` 的 **353 条 god 权限**重签成 `platform-application`)+ `ct_bypass`(213KB,绕 CoreTrust,引用 crl/ocsp.apple.com)+ `run`(编排:posix_spawn/chmod/ldid/ct_bypass,日志 /var/mobile/script.log,锁 /tmp/ailincloud_run.lock)+ `libiosexec.1.dylib`(execve//bin/sh/system 执行器)。
- **业务真身云端下载**:`run` 下 `ios-release` 三源热更新:`jgw.52ailin.com:7001/files/AilinV3.0/ios-release`(自家网关)、123pan、腾讯云COS。**ipa 里无业务逻辑**(同安卓 ailin.dex 套路)。

**控制原语(实锤二进制符号 + entitlement)**:
- 触控注入 = `IOHIDEventServiceFastPathUserClient` + `com.apple.private.hid.client.event-dispatch/event-monitor` → 系统级合成触摸。
- 整屏捕获 = `IOMobileFramebufferUserClient`+`IOSurfaceRootUserClient`+`IOSurfaceAcceleratorClient` + `com.apple.QuartzCore.global-capture`/`secure-capture` → 直读 framebuffer(含别的 App/受保护内容)。
- 拉/识别 App = `springboard/frontboard.launchapplications` + `frontmostApplication.bundleID`。
- 越权 = `platform-application`、`private.security.no-sandbox`、`task_for_pid-allow`+`system-task-ports`、`run-unsigned-code`+`disable-library-validation`、绝对路径读写、`asl.access_as_root`、`mis.trust.set`+`modify-anchor-certificates`(改安装信任)。
- 持久化 = `AilinCloudWidgetExtension.appex`(WidgetKit Timeline 后台唤醒)+ UIBackgroundModes + `ailincloud://` scheme。

**真身 `ios-release`(7.3MB,云端下载那份)拆开后石锤——之前"非cgo/数月重做"的判断错了,修正如下**:
- **就是 Go+cgo**(`go1.25.5`),**基于 `github.com/Dasongzi1366/AutoGo`**(AutoGo!和我们同源),`gorilla/websocket` 连服务端(`/ws` `/client`,dsbytebgp.52ailin.com / 101.34.84.120:9999)。
- AutoGo 包结构 = `app/core/device/files/https/images(+bmp/imaging)/ime/motion/utils` —— **就是我们 agent 的分包**([[agent-framework]] 仿 AutoGo)。
- **iOS 平台原语 = cgo→IOKit**(配方已知):点击/滑=`IOHIDEventSystemClientCreate`+`IOHIDEventCreateDigitizerFingerEvent`+`IOHIDEventSystemClientDispatchEvent`;文字=`IOHIDEventCreateKeyboardEvent`/`CreateUnicodeEvent`;截图=`CARenderServerRenderDisplay`→`IOSurfaceCreate/Lock/GetBaseAddress`读像素;拉App=springboard/frontboard。
- 端上有 `ailinALInterpreter`/`ailin_al.go`(脚本解释器,确定性决策,像 [[xianyu-autojs-pattern]]);`device_identity`/`boot_session_id`/`file_check_md5`(热更带校验)。

**修正后的可行度(高,已被实证)**:"cgo 打成 iOS 控制守护"不是理论,Ailin 生产在跑。我们做 iOS 被控端 = 给自家 agent 加 iOS 平台后端(4 个 cgo→IOKit 原语,配方已知)+ 那套 TrollStore 壳(ldid 盖权限+ct_bypass 装)签发;**上层(server/编排/控制台/MCP/LLM/flow)全复用**,可对着 AutoGo 真身源码([[read-autogo-source-first]])抄 IOKit 绑定。从"数月重做平台"修正为**数周级 PoC**。剩余真难点:IOKit 私有版本敏感、CoreTrust 安装吃 iOS 漏洞(苹果在堵、灰色)。安装壳拆解见本文件上半部分。
