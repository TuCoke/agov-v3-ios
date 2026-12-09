# 07. v3 自主源码复刻分阶段实施蓝图

本蓝图将前 6 章的逆向分析与差距矩阵转化为**可直接执行、每阶段均可独立验收**的工程开发计划。所有实现遵循「**上游开源源码直用 + 私有机制按规格自有重写 + 真机回归闭环**」原则。

---

## 阶段总览（Phase 1 → Phase 5）

```text
Phase 1 (基建对齐与快赢)
  └─ 统一 core 收口、businesspause、补齐 Android 11 API、退出清理、iOS BypassJetsam/roots.pem/Entitlements
       │
Phase 2 (Android 全版本/多 ROM 兼容与虚拟屏底座)
  └─ 引入上游 scrcpy 3.x + Workarounds(API 25~37/OEM) + Root→Shell 降权 Binder + DisplayHandoff + 帧自愈
       │
Phase 3 (iOS 三进程架构与跨 App 虚拟屏全闭环)
  └─ 拆分 Runner/overlayd/floatball + AGVUIInitServer 微信验收 + CAFilter 隐藏触摸 + 源 Context 直采 + 防息屏
       │
Phase 4 (APK 宿主壳、多 ABI、WebUI 自动注入与 CLI 统一)
  └─ 新建 android/apk-host Gradle 工程 + agov 多 ABI/APK 重打包/garble + WebUI 自动注入 + displays/screenshot/inspect
       │
Phase 5 (Yaegi 源码解释器、DAP 断点调试与 OTA 热更新)
  └─ 独立 goeval 工程 (libgoeval.so/.dylib) + PreprocessSource + 动态第三方符号提取 + 标准 DAP + OTA 发布链
```

---

## Phase 1：跨平台契约对齐与低风险快赢（预计 1~2 周）

**目标**：先扫清所有低风险 API 缺口与稳定性隐患，建立统一抽象基础。

1. **统一 `businesspause` 检查点**：
   - 在 `android/sdk/internal/businesspause` 与 `ios/sdk/internal/businesspause` 实现统一的 `sync.Cond + epoch` 协作式暂停；
   - 在 `core` 业务调用入口（Shell、Motion 手势、Uiacc 查询）接入 `WaitIfPaused()`，确保 `apkctl` / 采集 / 渲染 / Binder 永不阻塞；
   - iOS `worker.m` 暂停优先走协作式检查点，不再在临界区硬发 `SIGSTOP`。
2. **补齐 Android 11 个缺失公开 API**：
   - `app.GetDataPath` / `GetInstallPath`
   - `device.SetVPNEnabled` / `SetWiFiEnabled` / `VpnStatus`
   - `files.ReadPlist` / `WritePlist` / `GetPlistValue` / `SetPlistValue`（直接复用 `ios/sdk/files/plist`）
   - `images.ReadFromResource`（读取 `autogo.rc` ZIP 内图片返回 `*image.NRGBA`）
   - `uiacc.GetSiblings`、`utils.ExecBinary`
   - 同步更新 `android/ide-sdk` 与 `ios/ide-sdk` 声明桩。
3. **补齐双平台入口生命周期收尾**：
   - [android/export_.go](file:///e:/Code/autogov1-v3/android/export_.go)：固定 `CST+8` 时区、`IMAGESINIT` 首帧等待、`SIGTERM`/`SIGINT` 与 `main()` 返回时按序 `VdisplayDestroy(-1)` → `ReleaseInputDevices()`；
   - iOS 入口：接入 `BypassJetsam()`（`memorystatus_control` + `proc_track_dirty`）与内嵌 `roots.pem` 全局 HTTPS 兜底；
   - 补齐 [ios/runtime/app/frontboard.entitlements](file:///e:/Code/autogov1-v3/ios/runtime/app/frontboard.entitlements) 中缺失的 `jetsam`/`memorystatus`/`lastUserEventTime`/`MobileInstallation`/`networkextension`/`mach-lookup` 权限组。
4. **验收标准**：双平台单测与交叉编译全绿；iOS 真机加载 PP-OCR + YOLO 连续跑 30 分钟不被 Jetsam 查杀；Android `Ctrl+C` / `agov stop` 后虚拟屏自动归还且 `/dev/uinput` 无残留节点。

---

## Phase 2：Android 全版本（API 25~37）与多 ROM / 虚拟屏深度兼容（预计 2~3 周）

**目标**：让 Android 运行时在真机（小米/OPPO/vivo/华为/荣耀/三星折叠屏）、模拟器（MuMu/雷电）和云手机上达到与 AutoGo 2.0.9 同等兼容度。

1. **引入官方上游 `scrcpy` 3.x 兼容底座**：
   - 将上游 `com.genymobile.scrcpy`（`AndroidVersions`, `FakeContext`, `Workarounds`, `wrappers/*`, `audio/*`, `video/*`）干净引入 `android/java`，保留 Apache-2.0 `LICENSE` 与上游 commit 记录；
   - 在独立扩展类中叠加 2.0.9 验证过的补丁：API 37 `ApplicationSharedMemory`、API 36 `ZygoteInitExtImpl`、API 31 `ConfigurationController`、ONYX 跳过、`initTypeface`、三星 `semclipboard`、荣耀 Android 14 `getBuildInDisplay`。
2. **升级强类型 JNI 方法表 + 16 桶零拷贝帧池**：
   - 按 `02-architecture-and-patterns.md` 方案，在 `android/sdk/internal/bridge` 逐步把高频调用（截屏/触摸/显示/副屏/音视频）迁移为缓存 `jmethodID` 直调 + TLS `pthread_key` 自动 Detach + `LD_LIBRARY_PATH=""` 隔离；
   - 引入 16 桶按 `displayId` 帧槽池与**主屏连续 3 帧 Alpha=0 自动重启截屏自愈**、三星 Fold2/3 5s 停帧重建、`WindowCapturePolicy`（x86/x86_64 模拟器 API 25 & API 28~33 截屏排除自身悬浮窗）。
3. **实现 Root→Shell (`uid=2000`) 降权虚拟屏 Binder 服务 + `DisplayHandoff`**：
   - C 层实现 `fork` + 原始 syscall 降权到 `uid=2000` + `owner_fd` 管道保活；
   - Java 层实现 `IAutoGoService` 等价 AIDL/Binder 服务、API 29/33/34 三档 `VirtualDisplay` flags、`setDisplayImePolicy(id, 0)`；
   - Android 14+ 实现 `DisplayHandoff`（`companiondevice` + `IVirtualDeviceManager` `VirtualTouchscreen` + `am compat 181136395` + `am display move-stack` 无重启接管与销毁归还）；
   - 补齐 `DirectAudioMute`（副屏 App AAudio 音轨独立静音与恢复）与 `ShellWindowManager`（API 31 `TRUSTED_OVERLAY` + API 34 `sWindowSession` 代理）。
4. **云手机策略模块**：
   - 在启动器中增加独立的 Android 17 `xu_daemon` 事务性最小权限检测模块（仅在精准命中时生效）。
5. **验收标准**：在 Android 10/12/14/15/16 真机（含 Root 与 ADB Shell 两种身份）及 MuMu/雷电 x86_64 模拟器上完成冒烟：截屏防悬浮窗污染、已打开 App 无重启迁入副屏与归还、副屏输入法就地弹出、副屏静音恢复、`uinput` 绑定校验不崩溃。

---

## Phase 3：iOS 三进程宿主架构与跨 App 虚拟屏全闭环（预计 2~3 周）

**目标**：彻底解决目前 iOS 真机未闭环的微信完整页面、多副屏、隐藏触摸、源 Context 直采、息屏与悬浮球问题。

1. **三进程拆分（对标 `AutoGoRunner` + `agoverlayd` + `floatball`）**：
   - 将 [ios/runtime/app](file:///e:/Code/autogov1-v3/ios/runtime/app) 拆分为 3 个独立编译目标并共同打包进 `.app`：
     - `AGRunner`：主 App UI、WebView 容器、`apkctl` (`127.0.0.1:8989`)、远程调试服务 (`:8820`)、Root 看门狗拉起守护；
     - `agoverlayd`：常驻 Root 守护进程，暴露双通道 Unix Socket（控制 JSON + `unix-media/1` `AGVF/1` 40B 媒体流），集中托管所有 FrontBoard 场景、Virtual Digitizer 与系统浮窗；
     - `floatball`：独立悬浮球进程（由 `agoverlayd` 挂到系统顶层），承载启停/暂停/日志/节点助手入口。
2. **对照 `05-3` / `05-4` 攻克 4 个真机硬骨头**：
   - **微信等复杂 App 托管**：核对 `AGApplicationSupportServer` 与 `agoverlayd` 反汇编（`init-server-arm64.txt` / `launch-arm64.txt` / `context-find-arm64.txt`）的每一步参数（`defaultSceneToken`、`UISDisplayContext`、`FBSMutableDisplayConfigurationRequest`、15s 等待 `CALayerHost contextId`）；
   - **隐藏/最小化预览脚本触摸**：实现 `AGVInputPresentation`（避开悬浮球寻找可用矩形 + `CAFilter("colorMatrix")` 视觉全透明但可 Hit-Test + 全局 10 指状态机与 UP 失败熔断）；
   - **源 Context 直采**：在 `ios/sdk/core` 实现 `virtualCaptureInto:contextID:`（零 IPC 拷贝直采外部 App 源 `CALayerHost`），配合 `unix-media/1` 兜底；
   - **防息屏（解决 `screenBlanked=1`）**：结合 `BKSHIDServicesResetUserEventTimer` / `lastUserEventTime` + `IOPM` 断言。
3. **验收标准**：iPhone 真机（TrollStore）同时开启 2~3 个副屏（含微信与抖音）：主屏切桌面/设置/后台时副屏持续渲染；隐藏预览下点击/滑动/输入文字准确；直采帧率与 H.264 编码达标；连续 15 分钟不息屏、不 Jetsam 被杀。

---

## Phase 4：Android APK 宿主壳、多 ABI、WebUI 自动注入与 CLI 统一（预计 2~3 周）

**目标**：让用户项目“一次编写，一键产出 Android 原生/APK（多 ABI）与 iOS IPA/DEB”，并完整支持三种 UI（WebUI / `apkctl` / ImGui）。

1. **新建 `android/apk-host/` 独立 Android Gradle 工程**：
   - 集成开源 `topjohnwu/libsu` + `RikkaApps/Shizuku-API` + 自研无线 ADB 激活服务；
   - 实现 `127.0.0.1:8989` `apkctl` 控制服务端（8 个命令 + `__autogo_lifecycle__` 暂停/恢复/停止）；
   - 内置悬浮球、WebView 容器（响应 `ShowUI`/`CloseUI`）、自定义输入法 `InputMethodService`（`ime` 广播输入）、Rhino View 宿主；
   - 输出基础壳 `app-release.apk` 供 `agov` 构建复用。
2. **扩展 `tools/agov` 构建与设备能力**（参考 `03-1` / `03-2` 的包拆分结构）：
   - 统一 `agov init`（双平台共享 `autogov.toml`）与 `agov configure -t android|ios`；
   - Android 放开 `arm64-v8a` / `x86_64` / `x86` 多 ABI 与 `-g` (garble) 混淆；
   - 实现 `agov build -t 'apk[...]' [-only-used-so] [-apk-shell <path>]`（AXML 清单修补、图标替换、`DT_NEEDED` 裁剪、`zipalign` + APK v1/v2 签名）；
   - 构建期检测 `webui/ui.html` 自动注入 `showui_.go`；
   - 对齐 `agov displays` / `screenshot [-d]` / `inspect [-d]`（含 Android SF ID 缓存 + 内置轻量 `Collector` DEX）。
3. **验收标准**：同一个示例项目执行 `agov build -t arm64-v8a`、`-t x86_64`、`-t 'apk[arm64-v8a]' -only-used-so -g`、`-t ipa`、`-t deb` 全部成功；安装的 APK 在无电脑 USB 情况下通过 Root/Shizuku 正常弹出 WebUI、悬浮球控制暂停/恢复并驱动自动化脚本。

---

## Phase 5：Yaegi 源码解释器、DAP 断点调试与 OTA 热更新（预计 2 周）

**目标**：实现秒级免编译快跑与标准 DAP 单步断点调试（无缝对接 OpenIDEA IDE）。

1. **新建 `tools/goeval/` 独立解释器工程**（产出 Android PIE `libgoeval.so` 与 iOS `libgoeval.dylib`）：
   - 引入上游 `traefik/yaegi` 并合入断点/单步/变量检查扩展；
   - 实现 `PreprocessSource`（包变量自动 `*` 解引用 + 无行号漂移的 `//go:embed` 原位改写 + `embedCompatFS`）；
   - 实现符号生成器（自动导出全部 `gomaton.dev/sdk/*` + 常用三方库 `gin`/`websocket`/`gjson`/`goqr`/`paho.mqtt`）；
   - 实现标准 **DAP 服务端**（`stdout` 隔离协议流，支持断点/单步/调用栈/变量查看）与**单线程安全 `debugWebUI` 桥**；
   - 在 `tools/agov` 集成 `debug_imports` + `goevalextract` 动态提取用户项目额外第三方库并缓存定制版 `libgoeval.so`。
2. **实现 `agov run -d` / `agov debug-adapter` / iOS 设备端动态补签**：
   - 运行结束自动清理设备端临时源码 ZIP。
3. **按需补齐 OTA 热更新闭环**：
   - 启动器支持 `update` 参数原地替换解压；`agov` 支持对接对象存储（OSS/COS）或自建轻量更新服务端。
4. **验收标准**：在 Android 真机与 iOS 真机上，修改 `main.go` 或 `webui/webui.go` 后 3 秒内触发 `-d` 源码运行；在 OpenIDEA 里打断点可正常暂停、单步、查看局部变量，且 WebUI 按钮回调内打断点不丢帧不串状态。
