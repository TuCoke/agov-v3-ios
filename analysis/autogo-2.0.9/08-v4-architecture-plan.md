# 08. AutoGov v4 架构设计与演进方案（基于 v3 资产 + AutoGo 2.0.9 逆向基准）

本文结合我们仓库当前的 **v3 代码资产（`8db77f9`）** 与 **AutoGo 2.0.9 全量逆向分析（`01`~`07`）**，给出 **v4 的完整技术架构、目录重构方案、核心模块演进路线、v3 资产去留清单、兼容与交付标准**。

> **核心指导原则**：
> 1. **不推倒重来**：最大化复用 v3 已经跑通且可控的自研底座（Go CLI `agov`、`tools/ios-sign`、C/ObjC 视觉与底层桥、iOS `AGApplicationSupportServer` & `virtual_digitizer`、Android `uinput` & 音频采集、`internal/idehost`）；
> 2. **1:1 对齐 AutoGo 2.0.9 的成功设计模式与兼容深度**：把 v3 目前最痛的 5 个架构短板一次性补齐（统一双平台项目与 `core` 收口、Android 全版本/多 ROM/Root 降权虚拟屏 + APK 壳、iOS 三进程解耦 + 隐藏触摸 + 源 Context 直采、Yaegi 免编译解释器 + DAP 调试、WebUI 自动注入）；
> 3. **100% 自有源码 + 上游开源组件直用**：上游开源库明确版本与许可证隔离存放，绝不依赖任何闭源第三方二进制（如 `libSTKit.a`、`app-release` 原始 DEX）。

---

## 一、v3 现有资产盘点：保留 / 升级 / 重构 / 新增

| 模块 | v3 现有代码（`8db77f9`） | v4 处置 | 说明 |
|---|---|---|---|
| **双平台 Go SDK 模块名与公开 API** | `android/sdk` + `ios/sdk` (`gomaton.dev/sdk`) + `ide-sdk` 空声明桩 | **保留并统一收口** | 保持 `gomaton.dev/sdk` 导入不变；将双平台业务包统一收口到 `core` 契约，补齐 Android 11 个缺失 API 与 `businesspause` |
| **原生 AI / 视觉 / 图形库** | `android/native/{imgui,ppocr,yolo,preview}`、`ios/native/vision`、`ios/imgui` | **保留并升级版本** | 对齐 Dear ImGui `1.92.4`、OpenCV `4.10.0`、NCNN，支持 Android 三 ABI (`arm64-v8a`/`x86_64`/`x86`) + iOS `arm64` |
| **Android `Utils.java` (112 KB 单体)** | `android/java/com/autogov/utils/Utils.java` + 零散 `scrcpy` 类 | **彻底拆解重构** | 替换为**官方上游 `scrcpy 3.x` 兼容底座** + 模块化 `dev.agov.server.*` + Root→Shell 降权 `dev.agov.binder.*` |
| **Android JNI 与帧通道** | `display_android.c` (`sdkExchange` 文本串行单通道) + `native_frames_android.c` | **升级为强类型 JNI** | 升级为缓存静态 `jmethodID` 方法表 + POSIX TLS 自动 Detach + 16 桶零拷贝帧池（含 3 帧 Alpha=0 自愈） |
| **Android 启动器** | `android/Release/launcher.go` (Go `//go:embed`，仅 ARM64) | **升级扩展** | 保留纯 Go 单文件自解压架构，扩展支持 `x86_64`/`x86`、`-e` 可选内嵌 `.so`、`APPPID` 日志代理、`update` 原地自更新、云手机 `cloud17` 策略 |
| **Android APK 宿主壳** | **v3 缺失**（仅有 `android/sdk/apkctl` 客户端） | **全新建设** | 新建 `android/apk-host/` Gradle 工程（`libsu` + `Shizuku/Sui` + 无线激活 + 内置 `IME` + Rhino UI + 悬浮球 + `apkctl:8989`） |
| **iOS 自研 ObjC 底层桥** | `ios/sdk/core/*.m` (~210 KB 自研替代 `libSTKit.a`) + `ios/sdk/uiacc/axcore.m` | **保留并补强** | 补齐 `virtualCaptureInto:contextID:` 源 Context 直采、H.264 脏帧检测、`BypassJetsam`、`roots.pem`、`spawnAsRootWithWatchdog` |
| **iOS 运行时宿主** | `ios/runtime/app/`（已有 `application_support.m` / `frontboard_scene.m` / `virtual_digitizer.m` / `display_host.m`） | **拆分为三进程架构** | 复用核心 `.m` 逻辑，拆为 `AGRunner` + `agoverlayd` + `floatball` 三目标；补齐 `/tmp/agov_overlay.sock` 双通道、`CAFilter("colorMatrix")` 隐藏触摸、防息屏与完整 Entitlements |
| **Go CLI (`tools/agov`)** | 扁平 `package main` (~35 文件)，Android/iOS 初始化分离，`tools/ios-sign` 很成熟 | **模块化重构 + 补全** | 保留 `ios-sign` / `kit` / `mobile` / `ios_ci`，按 `internal/{cli,project,device,toolchain,hotupdate}` 拆分；统一 `agov init` + `agov.toml`、补齐 APK 重打包/签名、多 ABI、garble、`displays`/`screenshot`/`inspect` |
| **Yaegi 解释器 + DAP 调试** | **v3 缺失**（Android 走 Delve，iOS 仅受限 `push`） | **全新建设** | 新建 `runtime/goeval/` 产出 `libgoeval.so` (PIE) & `libgoeval.dylib`，支持 `-run` 秒级快跑、`-dap` 断点调试、`PreprocessSource`、`goevalextract` 动态三方库符号与单线程 `debugWebUI` |

---

## 二、v4 仓库目录架构设计

保持仓库职责清晰、**上游开源与自有代码严格分离**、双平台共享统一规范：

```text
autogov-v4/
├── sdk/
│   ├── android/                    # Android 真实 Go SDK (gomaton.dev/sdk)
│   │   ├── core/                   # ★ 统一平台收口层 (强类型 JNI 方法表 + TLS + 16桶帧池 + uinput + businesspause)
│   │   ├── internal/               # idehost, businesspause, frame, inputdevice 等
│   │   └── {app,apkctl,console,device,dotocr,files,https,hud,images,ime,imgui,media,motion,opencv,plugin,ppocr,resource,rhino,storages,system,uiacc,utils,vdisplay,webui,yolo}/
│   ├── ios/                        # iOS 真实 Go SDK (gomaton.dev/sdk)
│   │   ├── core/                   # ★ 统一平台收口层 (自研 ObjC 桥替代 STKit + agoverlayd IPC 客户端 + businesspause)
│   │   ├── internal/               # idehost, businesspause, framebus, vdisplayhost 等
│   │   └── {同名 24 个公开包}/
│   └── ide-stubs/                  # 统一 IDE 补全声明桩（一份跨平台空声明，构建期自动换身）
│
├── runtime/
│   ├── android-java/               # Android 设备端运行时 DEX
│   │   ├── scrcpy/                 # [Tier 1 开源直用] 上游 scrcpy 3.x (Workarounds/FakeContext/wrappers/音视频)
│   │   └── agov/                   # [Tier 2 自研]
│   │       ├── GoJni.java          # 统一 38 方法 + 10 native 回调入口
│   │       ├── server/             # Main, ScreenShot, Touch, TouchDisplayBridge, vdisplay(DisplayHandoff/DirectAudioMute/NativePreview), window(WindowCapturePolicy/ShellWindowManager/Mirrors), overlay, ime
│   │       ├── binder/             # Root→Shell (uid=2000) 降权虚拟屏 AIDL/Binder 服务
│   │       └── inspect/            # 轻量独立 Collector DEX (供 agov inspect 自动部署)
│   ├── android-launcher/           # 自解压多 ABI 启动器 (arm64/x86_64/x86 + update 自更新 + APPPID 日志代理 + cloud17 策略)
│   ├── android-apk-host/           # [新增] 标准 Gradle APK 宿主工程 (libsu + Shizuku + 无线激活 + IME + Rhino UI + 悬浮球 + apkctl:8989)
│   ├── ios-shell/                  # [拆分重构] iOS 三进程宿主 (产出 AGRunner.app/)
│   │   ├── shared/                 # 公共 IPC 帧/签名探测/AX 工具/Entitlements
│   │   ├── runner/                 # AGRunner: 主 UI、WebView、apkctl(8989)、远程调试(8820)、动态补签、Root 看门狗
│   │   ├── overlayd/               # agoverlayd: /tmp/agov_overlay.sock 双通道、AGApplicationSupportServer、FrontBoard、Virtual Digitizer、CAFilter 隐藏触摸、AX input-text
│   │   ├── floatball/              # floatball: 独立系统级悬浮球 + 节点助手
│   │   └── scriptloader/           # 脚本入口壳 (BypassJetsam + roots.pem + 调 GoMain)
│   └── goeval/                     # [新增] 跨平台 Yaegi 源码解释器 + DAP 调试引擎
│       ├── yaegi/                  # [Tier 1 开源直用] 上游 traefik/yaegi + 断点/单步扩展
│       ├── eval.go                 # -run <zip|.go> / -dap <zip> + PreprocessSource (无行号漂移)
│       ├── dap.go                  # 标准 DAP 协议服务端 (stdout 协议流隔离)
│       ├── webui_bridge.go         # 单线程安全调试态 WebUI 桥
│       └── symbols/                # SDK 符号生成器 + 预置 5 大三方库 + 动态 project_extra_symbols
│
├── native/
│   ├── android/                    # CMake/NDK 构建：libimgui, libopencv_{core,imgproc,imgcodecs}, libncnn, libppocr, libyolo, libpreview (arm64/x86_64/x86)
│   └── ios/                        # iPhoneOS 构建：libagov_{imgui,opencv,ncnn,ppocr,yolo}.a
│
├── tools/
│   ├── agov/                       # 重构后的统一 Go CLI（参考 autogo.exe 50 文件分层）
│   │   ├── cmd/agov/main.go
│   │   └── internal/{cli,project,device,toolchain,hotupdate,workdir}/
│   ├── ios-sign/                   # 保留 v3 成熟自研 Go Mach-O 签名器（补齐 DER entitlements 校验）
│   └── goevalextract/              # 动态扫描用户项目额外三方 Go 模块并生成 Yaegi 符号
│
├── third_party/                    # 开源依赖登记与参考归档（不参与自动链接）
└── analysis/autogo-2.0.9/          # Phase 0 逆向规格文档（本目录）
```

---

## 三、五大核心子系统 v4 技术方案

### 1. 统一双平台项目与 `core` + `businesspause` 架构

- **统一初始化与配置**：合并 v3 的 `agov init` 与 `agov ios init` 为单一 `agov init`，生成统一 `resources/META-INF/agov.toml`（含 Android/iOS 包名、应用名、版本、图标、悬浮球、权限、构建开关），一份项目目录通过 `-t` 编译全部目标：
  - `-t arm64-v8a` / `-t x86_64` / `-t x86`（可选 `-e` 内嵌依赖 `.so`）
  - `-t apk` / `-t 'apk[arm64-v8a,x86_64]'`（可选 `-only-used-so`、`-apk-shell <path>`）
  - `-t ios` / `-t ipa` / `-t deb`
  - 全目标通用 `-g`（内置 `garble` 混淆）
- **统一 `core` 收口层 + 协作式暂停**：
  - 所有公开业务包统一依赖 `core`，双平台差异收敛在 `core/*_android.go` 与 `core/*_ios.go`；
  - 全部用户业务动作（Shell、Motion、Uiacc、Images 关键入口）前植入 `core.WaitIfPaused()`；
  - 采集、渲染、Binder、IPC 控制通道、悬浮球永不等待暂停锁，彻底取代 iOS `SIGSTOP` 硬暂停。
- **WebUI 自动注入双轨一致**：
  - 原生构建检测存在 `webui/ui.html` 时，自动生成并注入 `showui_.go` 在 `main()` 前阻塞展示（APK 壳走 `apkctl.ShowUI`、Android 独立二进制走浏览器、iOS 走 Darwin 通知唤醒宿主 WebView）；
  - Yaegi 解释/调试模式自动注册 `webuibridge`，所有前端回调串行回到解释器主线程，支持在按钮回调内打断点单步调试。

---

### 2. Android v4：全版本兼容底座 + Root 降权虚拟屏 + APK 宿主壳

1. **拆分 112 KB `Utils.java`，建立“上游 `scrcpy 3.x` + 自研扩展”双层 Java 架构**：
   - `runtime/android-java/scrcpy/` 保持干净的上游 `scrcpy 3.x`，方便后续跟随 Android 16/17 升级；
   - 启动序列严格执行：`setupExceptionHandler` → `initMainLooper` → `Workarounds.apply()`（含 API 37 `ApplicationSharedMemory`、API 36 OPLUS `ZygoteInitExtImpl`、API 31 `ConfigurationController`、ONYX 跳过、`initTypeface` 字体兜底）→ `FakeContext`（`com.android.shell` + `AttributionSource(2000)` + 三星 `semclipboard`）→ 注册 ShutdownHook → `System.load` → `GoJni.GoMain()` → `Looper.loop()`。
2. **强类型 JNI + 16 桶零拷贝帧池**：
   - 保留 v3 的进程内运行模式，将高频桥接从 `sdkExchange` 字节数组编解码升级为缓存 `jmethodID` 方法表 + POSIX TLS 自动 Detach + `LD_LIBRARY_PATH=""` 清洗；
   - 实现 16 桶按 `displayId` 帧槽池，内置**主屏连续 3 帧 Alpha=0 自动重启截屏自愈**、三星 Fold2/3 (`SM-F916`/`SM-F926`) 5 秒停帧自动重建、以及 x86/x86_64 模拟器 `WindowCapturePolicy`（API 25 `type=2018` 层带截屏 + API 28~33 `PRIVATE_FLAG_IS_ROUNDED_CORNERS_OVERLAY` 排除自身悬浮窗）。
3. **Root→Shell (`uid=2000`) 降权 Binder 服务 + `DisplayHandoff` + `DirectAudioMute`**：
   - 当 `getuid() == 0` 时，C 层 `fork` + 原始 syscall `setgroups/setresgid/setresuid(2000)` 拉起独立 `dev.agov.binder.Main` 托管虚拟屏，用 `owner_fd` 管道保障主进程死亡即刻自动清理；
   - API 29/33/34 三档 `VirtualDisplay` flags（`0xC9`/`0x3CC9`/`0xFCC9`）+ `setDisplayImePolicy(id, 0)`；
   - Android 14+ 接入 `DisplayHandoff`（`cmd companiondevice` + `IVirtualDeviceManager` `VirtualTouchscreen` + `am compat 181136395` + `am display move-stack` 实现已运行 App 无重启迁入与退出归还）；
   - 接入 `DirectAudioMute`（副屏 AAudio 音轨独立静音与退出恢复）与 `ShellWindowManager`（API 31 `TRUSTED_OVERLAY` + API 34 `sWindowSession` 代理）。
4. **独立 Android APK 宿主壳 (`runtime/android-apk-host/`)**：
   - 集成开源 `libsu` + `Shizuku-API` + 自研无线 ADB 激活服务，支持无电脑免 USB 启动脚本；
   - 内置 `127.0.0.1:8989` `apkctl` 服务端（8 命令 + `__autogo_lifecycle__`）、原生悬浮球、WebView、自定义输入法 `IME`（广播直输中文/Emoji）、Rhino 原生 View 宿主；
   - `agov build -t 'apk[...]'` 原生实现 AXML 清单修补（包名/应用名/版本）、图标替换、`-only-used-so` `DT_NEEDED` 裁剪、`zipalign` 与 v1/v2 签名。

---

### 3. iOS v4：复用 v3 底层代码，升级三进程守护架构

**重点**：v3 已自研约 210 KB `ios/sdk/core/*.m` 与 `application_support.m` / `frontboard_scene.m` / `virtual_digitizer.m`，v4 直接在其上做**进程拆分与协议升级**，不做无谓重写：

1. **三进程拆包 (`AGRunner.app/`)**：
   - **`AGRunner`**：主 App UI、WebView (`com.agov.webview.show/close`)、`apkctl` (`127.0.0.1:8989`)、远程调试服务 (`:8820` + 设备端动态签名推送上来的脚本/`libgoeval.dylib`)、以及通过 `persona-mgmt` Root 看门狗拉起守护 `agoverlayd` 与 `floatball`。
   - **`agoverlayd`**：常驻 Root 守护进程，复用并升级 v3 的 `AGApplicationSupportServer`、`frontboard_scene.m`、`virtual_digitizer.m`、`display_host.m`：
     - 监听 `/tmp/agov_overlay.sock`，实现 **控制 JSON + `unix-media/1` (`AGVF/1` 40B 头, 8 帧/128 MiB 背压)** 双通道与 Peer PID 所有权绑定（断连自动清理虚拟屏）；
     - 补齐隐藏/最小化预览触摸的 **`AGVInputPresentation` + `CAFilter("colorMatrix")`** 视觉隐身可命中面板、避障矩形计算与全局 10 指 UP 失败熔断；
     - 完善 `input-text`（AX 记忆编辑框 + 插入后二次校验 `value`/`selectedTextRange` 防重复输入）。
   - **`floatball`**：独立系统级悬浮球进程（由 `agoverlayd` 通过 `SBSAccessibilityWindowHostingController` 托管），集成节点助手（`AXSweepNodesJSON`）与调试开关。
2. **源 Context 零 IPC 直采与稳定性补齐**：
   - 在 `ios/sdk/core/capture_ios.m` 实现 `virtualCaptureInto:contextID:`（先调 `capture-target` 拿 `contextId`，进程内直接 `CARenderServer` 渲染 `IOSurface` 转 RGBA，免去跨进程拷贝）；
   - 在 `scriptloader` 入口第一行接入 **`BypassJetsam()`**（`memorystatus_control` + `proc_track_dirty`），Go 入口接入 **`//go:embed roots.pem`** 全局证书兜底；
   - 补齐 `entitlements.plist` 缺失的 6 组关键权限（`jetsam`/`memorystatus`、`backboardd.lastUserEventTime`/`displaybrightness`/`lockassertion`、`persona.read/write`、`MobileInstallation`、`networkextension=super`、`mach-lookup`），结合 `BKSHIDServicesResetUserEventTimer` 根治 `screenBlanked=1` 息屏问题。

---

### 4. Yaegi 解释器 (`libgoeval.so/.dylib`) + 标准 DAP 调试

1. **独立可复用引擎 `runtime/goeval/`**：
   - 基于上游 `traefik/yaegi` 合入断点/单步/帧作用域调试扩展；
   - Android 编译为 **PIE 可执行文件命名为 `libgoeval.so`**（满足 Android 10+ W^X 可执行目录要求），iOS 编译为 **`libgoeval.dylib`**（由 `AGRunner` 就地补签拉起）；
   - 实现 `PreprocessSource`（包变量自动 `*` 解引用 + 不增删行的 `//go:embed` 原位改写 + `embedCompatFS`），保证源码日志和断点行号 100% 精确；
   - 预置全量 `gomaton.dev/sdk/*` + 常用 5 大三方库符号（`gin`/`websocket`/`gjson`/`goqr`/`paho.mqtt`）；通过 `tools/goevalextract` 自动扫描项目额外第三方 `import` 生成 `project_extra_symbols.go` 并缓存定制解释器。
2. **标准 DAP 调试替换繁重的 Delve**：
   - `agov run -d -s SERIAL` → 推送源码 ZIP 给设备端 `libgoeval` 3 秒内秒启，结束自动清理设备端源码；
   - `agov debug-adapter -s SERIAL` → 标准 Microsoft DAP 协议流直连 OpenIDEA IDE 调试面板，Android 与 iOS 共享一套断点、单步、调用栈与变量查看体验。

---

### 5. `agov` CLI 与 OpenIDEA IDE 集成边界

为后续平滑对接 `autoagent-ide-v3`（OpenIDEA），v4 提前锁定 CLI 稳定契约：

| 命令 | 标准输出 / 协议 | 消费方 |
|---|---|---|
| `agov init` / `agov configure -t android\|ios` | 统一 `agov.toml` JSON 读写 | OpenIDEA 项目向导 & 构建设置页 |
| `agov build -t <target> [...]` | 进度与最终产物路径 | OpenIDEA 构建/打包面板 |
| `agov devices` | JSON 数组 (`serial`, `platform`, `model`, `state`) | OpenIDEA 设备选择器 |
| `agov displays -s SERIAL` | JSON 数组 (`id`, `width`, `height`，主屏 + 虚拟屏) | OpenIDEA 投屏/图色/节点助手 |
| `agov screenshot -s SERIAL [-d ID]` | 原始 PNG 二进制流（Android SF ID 缓存，失效报错不回退） | OpenIDEA 图色助手 & AI Agent |
| `agov inspect -s SERIAL [-d ID]` | UTF-8 JSON 控件树（Android 自动部署轻量 `Collector` DEX） | OpenIDEA 节点助手 & AI Agent |
| `agov deploy` / `run [-d]` / `prepare-run` / `start` / `stop` | 实时日志流与退出码 | OpenIDEA 运行工具栏 |
| `agov debug-adapter -s SERIAL` | 标准 DAP `Content-Length` 协议流 | OpenIDEA 断点调试器 |

---

## 四、分阶段实施里程碑与强制验收门禁（10~12 周全量落地）

建议在仓库切出 `v4` 开发分支（或按里程碑合入），**每个 Milestone 必须过自动化单测 + 真机验收门禁才能进下一阶段**：

| 阶段 | 周期 | 核心交付 | 强制验收门禁 |
|---|---|---|---|
| **M1：契约与稳定性底座** | 第 1~2 周 | • 统一 `core` 收口 + 双平台 `businesspause`<br>• 补齐 Android 11 个缺失 API & `export_.go` 退出清理<br>• iOS `BypassJetsam` + `roots.pem` + 补全 Entitlements<br>• `tools/agov` 内部包重构 + 统一 `agov init` / `agov.toml` | • 双平台 `go test` / 交叉编译全绿<br>• Android 强停无残留副屏/uinput<br>• iOS 加载 OCR+YOLO 跑 30 分钟不 Jetsam 被杀 |
| **M2：Android 全版本/多 ROM 与虚拟屏** | 第 3~5 周 | • 引入上游 `scrcpy 3.x` + API 25~37 `Workarounds`/`FakeContext`<br>• 强类型 JNI 方法表 + 16 桶帧池（3 帧 Alpha=0 自愈 + Fold2/3 停帧重建 + `WindowCapturePolicy`）<br>• Root→Shell (`uid=2000`) 降权 Binder + Android 14+ `DisplayHandoff` + `DirectAudioMute` | • 真机覆盖 Android 10/12/14/15/16（Root + Shell 双身份）<br>• MuMu / 雷电 x86_64 模拟器截屏无悬浮窗污染、虚拟屏点击不崩<br>• 已打开 App 无重启迁入副屏、副屏静音、退出无损归还主屏 |
| **M3：iOS 三进程架构与副屏全闭环** | 第 6~8 周 | • 拆分 `AGRunner` + `agoverlayd` + `floatball`<br>• `/tmp/agov_overlay.sock` 双通道 + 源 Context `virtualCaptureInto` 直采<br>• `CAFilter("colorMatrix")` 隐藏预览触摸 + 10 指熔断状态机<br>• `input-text` AX 校验 + 根治 `screenBlanked=1` 防息屏 | • TrollStore 真机同时跑 2~3 副屏（含微信完整页面 + 抖音）<br>• 主屏切桌面/设置/后台时副屏持续渲染与交互<br>• 隐藏预览点击/滑动/输入文字 100% 准确<br>• 连续 15 分钟常亮不息屏 |
| **M4：Android APK 宿主壳、多 ABI 与 WebUI** | 第 9~10 周 | • `runtime/android-apk-host/` Gradle 工程（`libsu`/`Shizuku`/无线激活/悬浮球/WebView/`IME`/Rhino/`apkctl:8989`）<br>• `agov build -t 'apk[arm64,x86_64,x86]' -only-used-so -g`<br>• 双平台 WebUI `showui_.go` 自动注入<br>• `displays`/`screenshot`/`inspect` CLI 协议对齐 | • 同一项目一键编出 Android 3 ABI 原生、裁剪混淆 APK、iOS IPA 与 DEB<br>• APK 脱离电脑经 Root/Shizuku 正常弹 WebUI、悬浮球暂停/恢复（不卡死通道） |
| **M5：Yaegi 解释器、DAP 调试与 OTA** | 第 11~12 周 | • `runtime/goeval/` 产出 `libgoeval.so` (PIE) & `libgoeval.dylib`<br>• `PreprocessSource` + `goevalextract` 动态三方库缓存 + 标准 DAP + `debugWebUI`<br>• `agov run -d` / `agov debug-adapter` + iOS `:8820` 动态补签<br>• 启动器 `update` 原地自更新 + OTA 发布链 | • Android / iOS 真机 `-d` 源码运行 3 秒内启动，退出自动清理设备源码<br>• OpenIDEA 通过 `debug-adapter` 命中主逻辑与 WebUI 回调断点、单步与查看变量无行号漂移 |

---

## 五、二次全量盲区核查补齐清单（确保 100% 对标无遗漏）

对照 `autogo-docs/`（23 份官方文档）、`archive-02~05` 全部非 Go 资产、`AutoGo.toml`、`Info.plist` 与 `autogo-update-server.zip` 逐项复核后，以下 **8 项隐蔽但关键的组成**必须一并纳入 v4 一次性规划：

| 补齐项 | AutoGo 2.0.9 实测细节 | v4 落地实现方案 | 归属里程碑 |
|---|---|---|---|
| **1. WebUI 前端组件栈与 Go 强类型控件层** | `archive-05/webui/` 内置 **Vue 3 + Vant + `@form-create/vant`**（MIT，存放于 `webui/static/autogo-vant/`）、桥接脚本 `autogo-ui.js`，以及 Go 侧生成文件 `controls.go` / `control_properties.go` / `widget_api.go`（供 OpenIDEA 拖拽设计器 `design.json → ui.html` 与手写 HTML 双模式共用） | 在 `agov init` 项目模板中完整提供 `webui/static/agov-vant/`（MIT 开源直用）+ 自研 `agov-ui.js` + Go 控件类型定义 `controls.go`/`control_properties.go`/`widget_api.go`，支持 `Bind(page, on)` 与设计器托管生成 | **M4** |
| **2. 统一项目配置 `agov.toml` 全字段契约** | `AutoGo.toml` 包含公共段（`appPackage`、`appName`、`autoRun`）、`[android]`（`showFloatingBall`、`recordLog`、`activationWaitingText`）、`[android.build]`（`target`、`abis`、`obfuscate`）、`[ios.build]`（`target`、`obfuscate`） | `agov init` / `agov configure` 严格对齐同构 TOML Schema，APK 壳与 iOS 宿主打包期直接读取这些字段控制悬浮球显隐、自动启动、日志录制与激活提示文案 | **M1 / M4** |
| **3. iOS `Info.plist` 隐藏系统键（保活与 BoardServices 前置）** | `AutoGoRunner.app/Info.plist` 关键配置：<br>• **`BSServiceDomains.com.apple.frontboard`**（声明 `workspace-service`、`system-service`、`DerivedServiceRestrictions` 含 `applicationSupportService`）<br>• **`UIBackgroundModes`**（9 项：`audio`/`voip`/`location`/`fetch`/`processing`/`bluetooth-central` 等）+ `BGTaskSchedulerPermittedIdentifiers` + `UIBackgroundFetchIntervalMinimum=60`<br>• `CFBundleURLSchemes` + `HideAtLaunch=true` + `UIFileSharingEnabled=true` | 在 `runtime/ios-shell/runner/Info.plist` 模板中完整补齐 `BSServiceDomains`、`UIBackgroundModes`、`BGTaskScheduler`、URL Schemes 与文件共享键，与 `BypassJetsam` + `Entitlements` 形成完整后台保活组合拳 | **M1 / M3** |
| **4. 资源包 `agov.rc` 格式规范 + `images` 完整算法集** | `resources/autogo.rc`（与 `resources/assets/` 分离）：内置 `images/*.png\|bmp`、`fonts.txt`（默认点阵字库）、自定义字库 `*.txt`、`find-colors.txt`、`compare-colors.txt`；`images` 支持 `ReadFromResource`、多点找色/比色资源直读、灰度/阈值/自适应阈值/二值化及 `match.c` FFT/DFT 找图引擎 | 锁定 `agov.rc` ZIP 内部结构（兼容 OpenIDEA 图色/资源编辑器），在 `sdk/{android,ios}/images` 对齐全部 29 个方法与高速模板匹配引擎 | **M1** |
| **5. `NativeOverlayWindow` 统一抽象 (`console` + `hud`)** | `AutoGo/core/native_overlay*.go` 把 `console` 和 `hud` 统一抽象为 `NativeOverlayWindow`（含文本截断保护 8192B、跨平台 ID 分配与可见性状态机），Android 走 `NativeOverlays.java`、iOS 走 `CAContext + SBSAccessibilityWindowHostingController` | 在 `sdk/{android,ios}/core` 统一 `NativeOverlayWindow` 抽象，消除 `console`/`hud` 两套重复实现 | **M1** |
| **6. Android `ime` 防重放双通道 & `app`/`device` 隐藏技巧** | • `ime_keyboard_broadcast_android.go`：Unix Socket 优先 + 宿主内置 `IME` (`autogo_ime.xml`) 广播兜底，严格维护 `handled` 标志避免失败重放导致双倍输入<br>• `device_vpn_android.go`：通过 Rhino 调系统 VPN 接口启停已有 VPN 且不破坏始终开启配置<br>• `app_browser_android.go`：4 级降级命令解析当前用户默认浏览器包名 | 在 `sdk/android/core` 补齐 `ime` 防重放分发器、Rhino-based VPN 控制与默认浏览器探测 | **M2** |
| **7. OTA 热更新服务端（跨平台 `linux-amd64` + `windows-amd64`）** | `autogo-update-server.zip` 内含完整单文件 Go 服务端源码（`main.go` 5.8KB + `config.json`）、Linux/Windows 双端可执行文件与 `install-linux.sh`（systemd >= 247 + `firewall-cmd`/`ufw`/`nftables` 自动开端口） | 新建 `tools/update-server/` 自主实现轻量 Go OTA 服务端 + 一键部署脚本，配套 `tools/agov/internal/hotupdate/`（自建服务 + OSS/COS/网盘上传）与启动器 `code==123` + `update` 自更新 | **M5** |
| **8. 离线工具链便携包 (`toolchains.json`) + 标准化 SDK 文档与 AI Skill** | 随 OpenIDEA 分发内置零配置工具链清单 `toolchains.json`（Go / NDK / JDK / D8 / LLVM / iPhoneOS.sdk / garble / adb / go-ios），以及 23 份结构化 `sdk/*.md` 文档和 Agent `SKILL.md` | 升级 v3 现有的 `agov kit package` 产出标准 `toolchains.json` 离线包；用 `agov sdk-docs` 自动从 `ide-stubs` 生成完整 23 份 SDK 文档与 AI Agent Skill，做到开发者与 AI 助手开箱即用 | **M4 / M5** |

---

## 六、关键风险与规避措施

1. **Android 厂商 ROM 碎片化风险**：引入官方上游 `scrcpy 3.x` 作为只读上游底座，所有厂商/版本补丁都以独立策略类注册并配机型检测单元测试，避免再次长出 112 KB 的单体 `Utils.java`。
2. **iOS 私有 API 跨版本（iOS 15/16/17）漂移风险**：所有 FrontBoard / BoardServices / IOKit / AX 调用均保留运行时 `dlsym` / `respondsToSelector:` 探测与明确错误诊断（延续 v3 `application_support.m` 的良好实践），绝不静默返回假成功。
3. **Yaegi 与原生 Go 行为不一致风险**：所有示例工程（`examples/`）在 CI 中同时纳入「原生编译」与「Yaegi 解释」双轨冒烟校验，确保同一份脚本两套运行方式行为完全一致。
4. **开源合规边界**：`third_party/LICENSES.md` 登记全部 Tier 1 开源库（`scrcpy`、`imgui`、`opencv`、`ncnn`、`paddleocr`、`yaegi`、`oto/oboe`、`libsu`、`shizuku`、`rhino`、`sqlite3`、`plist`）的版本与许可证；`third_party/autogo-reference/` 仅作离线只读参考，CI 强制校验不参与任何构建与打包产物。
