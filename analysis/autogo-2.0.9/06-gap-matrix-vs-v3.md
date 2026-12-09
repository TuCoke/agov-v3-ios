# 06. AutoGo 2.0.9 vs 我们 v3 逐项差距矩阵（基线：`8db77f9`）

本表基于对 AutoGo 2.0.9（`7254e13f...`）与当前仓库 v3（提交 `8db77f9`）源码的逐项核对产出，按优先级分为 **P0（架构/能力硬缺口）**、**P1（兼容性与稳定性必补）**、**P2（体验与生态对齐）**。

---

## 1. 架构与工程交付差距总表

| 编号 | 模块 / 能力 | AutoGo 2.0.9 现状 | 我们 v3 现状 (`8db77f9`) | 优先级 | 复刻策略 |
|---|---|---|---|---|---|
| **G-01** | **Yaegi Go 源码解释器 + DAP 调试** | 完整支持：`libgoeval.so` (PIE) / `libgoeval.dylib` + `PreprocessSource`（无行号漂移 `//go:embed` 与变量解引用）+ 全 SDK/5 三方库符号 + `goevalextract` 动态提取用户三方库 + DAP 协议 | Android **完全缺失**（靠 ARM64 Delve）；iOS 仅验收宿主有受限 `agov ios push` 子集，无通用 DAP 解释器 | **P0** | 引入上游 Yaegi + 保留断点扩展 + 自研符号生成与 DAP 桥 |
| **G-02** | **Android APK 宿主壳打包** | 完整 `app-release` 壳（`libsu` + `Shizuku/Sui` + 无线激活 + 内置 `IME` + Rhino 原生 UI + 悬浮球 + `apkctl` 8989 服务端），支持 `-t apk[arm64,x86,x86_64]` 与 `-only-used-so` | `android/sdk/apkctl` 客户端已写，但**无 Android APK 宿主工程**，`tools/agov` 也未实现 APK 重打包与签名 | **P0** | 新建 `android/apk-host/` Gradle 工程 + `agov` APK 重打包/AXML 修补/签名 |
| **G-03** | **Android 多 ABI 与混淆** | 支持 `arm64-v8a` / `x86_64` / `x86` 原生与 APK，支持 `-g` (garble) 混淆 | `tools/agov/main.go` L816 硬限制仅 `arm64-v8a`，拒绝 `-g` 和 `-jni` | **P0** | 放开 `x86_64`/`x86` NDK 构建与 `garble` 集成（iOS 侧已有 `ensureGarble` 可复用） |
| **G-04** | **WebUI 自动注入启动链** | 原生模式自动混入 `showui_.go`，解释模式自动注入 `debugWebUIExports`（线程安全支持断点）；启动先于 `main()` 阻塞展示 | 双平台已有 `webui` 包，但启动入口 `export_.go` 未自动接管 `_showUi()` 流程 | **P0** | 统一 `agov` 构建期检测 `webui/ui.html` 自动注入启动包装 |
| **G-05** | **协作式业务暂停 (`businesspause`)** | `sync.Cond` + `epoch` 埋点在 `core` 业务边界，不冻结采集/渲染/控制通道 | Android 缺失；iOS `business_pause_ios.go` 是空函数，`worker.m` 暂停走 `SIGSTOP` | **P0** | 双平台接入 `internal/businesspause`，所有业务入口前加 `WaitIfPaused()` |
| **G-06** | **统一项目模型 (`init` 不分平台)** | 一次 `init` 生成统一项目 + `AutoGo.toml`，`-t` 选目标平台/格式 | `agov init` 与 `agov ios init` 分离，配置与目录结构不完全统一 | **P1** | 统一 `agov init` 与 `autogov.toml` 双平台配置模型 |
| **G-07** | **CLI 设备检查直连命令** | `devices` / `displays` / `screenshot [-d]` / `inspect [-d]`（Android 自动缓存 SF ID + 自动部署 `Collector` DEX；iOS 连 `:8820`） | 有 `devices` / `nodes`，但缺标准化 `displays`/`screenshot`/`inspect` CLI 契约（含虚拟屏 SF ID 缓存） | **P1** | 在 `tools/agov` 对齐标准 JSON/PNG 输出契约 |
| **G-08** | **OTA 热更新发布链** | 支持 OSS / COS / 123云盘 / 自建 `autogo-update-server`，客户端 `code==123` + `update` 原地自更新 | `launcher.go` 有 `code==123` 重启循环，但缺 `update` 解包替换与 CLI 上传发布命令 | **P2** | 补齐启动器原地更新机制与自建/对象存储发布命令 |

---

## 2. Android 平台核心差距明细

| 编号 | 领域 | AutoGo 2.0.9 实测实现 | 我们 v3 现状 | 优先级 |
|---|---|---|---|---|
| **A-01** | **Android 12~17 `Workarounds` & `FakeContext`** | 完整 `scrcpy` 底座 + API 37 `ApplicationSharedMemory` + API 36 `ZygoteInitExtImpl` + API 31 `ConfigurationController` + `ONYX` 跳过 + `initTypeface` 字体兜底 + 三星 `semclipboard` | `android/java` 仅含部分 `scrcpy` 音视频类，缺少 `Workarounds` / `FakeContext` / `wrappers/*` 完整兼容底座 | **P0** |
| **A-02** | **Root→Shell (`uid=2000`) 降权虚拟屏 Binder 服务** | `jni_.c` `fork` + 原始 syscall 降权到 `uid=2000` 跑 `com.autogo.binder.Main`，匿名管道保活自动清理 | `VirtualScreens.java` 在当前进程直接建虚拟屏，无降权 Binder 隔离 | **P0** |
| **A-03** | **Android 14+ `DisplayHandoff` 无重启任务交接** | `cmd companiondevice` + `IVirtualDeviceManager` 原生 `VirtualTouchscreen` + `am compat 181136395` + `am display move-stack` | 缺失（副屏目前仅支持冷启动，销毁前无完整任务交接与 compat 还原） | **P0** |
| **A-04** | **主屏截屏全版本适配 & 自愈** | API 34+ `DisplayManager.createVirtualDisplay`；API 28~33 `SurfaceControl`；API<28 轮询 Bitmap；三星 Fold2/3 5s 停帧重建；连续 3 帧 Alpha=0 `AG_RESTART` 自愈；API 25/28-33 x86 模拟器防自身悬浮窗污染 (`WindowCapturePolicy`) | 已有基础主副屏帧管线，但缺 Fold2/3 停帧重建、连续 Alpha=0 自愈、模拟器 `WindowCapturePolicy` 与 API 34+ 分支对齐 | **P1** |
| **A-05** | **强类型 JNI 方法表 + TLS Detach** | 38 个缓存 `jmethodID` 直调 + `pthread_key` 自动 Detach + `LD_LIBRARY_PATH=""` 隔离 + 16 桶 `screen_frame_store.h` | 当前走 `Utils.sdkExchange([B)[B` 单通道文本序列化，高频调用存在编解码与反复 Attach/Detach 开销 | **P1** |
| **A-06** | **入口生命周期收尾 (`export_.go`)** | `CST+8` 时区、`IMAGESINIT` 首帧等待、`SIGTERM/SIGINT` 与 `main()` 返回有序 `VdisplayDestroy(-1)` → `ReleaseInputDevices()` | [android/export_.go](file:///e:/Code/autogov1-v3/android/export_.go) 仅恢复环境变量和父进程监控，缺退出前副屏归还与 `uinput` 清理 | **P1** |
| **A-07** | **副屏 AAudio 单独静音 (`DirectAudioMute`)** | 反射 `AudioPlaybackConfiguration` 定位副屏 App 的 AAudio 音轨静默设音量 0，退出还原 1 | 缺失 | **P1** |
| **A-08** | **云手机 Android 17 策略 (`cloud17_policy`)** | 精准命中 `SDK=37 && uid=0 && u:r:xu_daemon:s0`，事务性增量补齐 3 条 SELinux 权限 | 缺失 | **P2** |
| **A-09** | **11 个缺失的公开 Go API** | `app.GetDataPath`/`GetInstallPath`、`device.SetVPNEnabled`/`SetWiFiEnabled`/`VpnStatus`、`files.*Plist*`(4)、`images.ReadFromResource`、`uiacc.GetSiblings`、`utils.ExecBinary` | 缺失（注：`audio` 采集在 v3 已实现） | **P1** |

---

## 3. iOS 平台核心差距明细

> 注：经核对 [application_support.m](file:///e:/Code/autogov1-v3/ios/runtime/app/application_support.m) 与 [virtual_digitizer.m](file:///e:/Code/autogov1-v3/ios/runtime/app/virtual_digitizer.m)，v3 iOS 已具备 `AGApplicationSupportServer` 和 `IOHIDVirtualServiceClientCreate` 骨架，但在**三进程解耦、稳定性权限、透明输入代理与全场景真机验收**上与 2.0.9 仍有明确差距：

| 编号 | 领域 | AutoGo 2.0.9 实测实现 | 我们 v3 现状 (`8db77f9`) | 优先级 |
|---|---|---|---|---|
| **I-01** | **三进程宿主架构拆分** | `AutoGoRunner` (主壳/8989/8820/动态补签) + `agoverlayd` (Root 守护 `/tmp/autogo_overlay.sock`) + `floatball` (独立悬浮球 + 节点助手) | 单 `AGScript.app` + `posix_spawn` helper/worker，无独立常驻 `agoverlayd` 守护与独立 `floatball` 进程 | **P0** |
| **I-02** | **Jetsam 豁免 + `roots.pem` + 完整 Entitlements** | `BypassJetsam()` + 全局 `roots.pem` 兜底 + 完整 `entitlements.plist`（含 `jetsam`/`memorystatus`/`lastUserEventTime`/`MobileInstallation`/`networkextension`） | `frontboard.entitlements` 缺少 `jetsam`/`memorystatus`/`lastUserEventTime`/`MobileInstallation`/`networkextension`；入口缺 `BypassJetsam()` 与 `roots.pem` | **P0** |
| **I-03** | **透明输入代理面板 (`CAFilter colorMatrix`) & 熔断状态机** | 隐藏/最小化预览时自动避开悬浮球挂载 `AGVContextMirrorView` + `CAFilter("colorMatrix")` 透明但可命中面板；全局 10 指状态机 + UP/reset 失败熔断保护 | 已有 `virtual_digitizer.m` 与单屏触摸基础，需核对隐藏预览 `CAFilter` 透明命中、避障矩形计算与全局 10 指熔断保护 | **P0** |
| **I-04** | **外部副屏源 Context 直采 (`virtualCaptureInto`) & 媒体背压管道** | `capture-target` 拿 `contextId` 后进程内 `CARenderServer` 零 IPC 直采 + `unix-media/1` (`AGVF/1` 40B 头, 8 帧/128 MiB 背压) 兜底 | 外部副屏原始帧/H.264、多副屏并发与微信完整页面尚未完成真机全验收 | **P0** |
| **I-05** | **防息屏 (`screenBlanked=1`) 与后台常亮** | `backboardd.lastUserEventTime` + `displaybrightness` + `lockassertion` + `IOPM` | 真机测试已暴露 `screenBlanked=1` 息屏问题，尚未彻底解决 | **P1** |
| **I-06** | **副屏 AX 记忆编辑框与 `input-text` 校验** | `_AGVRememberEditor` 记忆焦点与选区，插入后二次校验 `value`/`selectedTextRange` 变化，防重复写入 | 已有 `text_input.m` / `keyboard_panel.m`，需按 2.0.9 校验闭环做真机回归 | **P1** |
| **I-07** | **iOS 侧 `libgoeval.dylib` + 设备端动态签名** | 宿主 `_AGADBSignDylib` 就地补签推送的脚本/解释器，支持 `:8820` 远程源码调试与 DAP | 当前仅 USB `go-ios` 推送全量编译 ZIP，无设备端动态补签与完整 Yaegi DAP | **P1** |
| **I-08** | **应用安装/卸载/清数据 & VPN/WiFi 控制** | `STKit` 支持 `_trollStoreInstall:`、`_jailbreakInstallDeb:`、`clearAppData:`、`setVPNEnabled:`、`setWiFiEnabled:` | 需补齐缺失的 Entitlements 并逐项在真机验收 | **P1** |
