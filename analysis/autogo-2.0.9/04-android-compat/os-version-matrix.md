# 04-1. Android 全版本兼容矩阵（API 21 ~ API 37 / Android 5 ~ 17）

本章逐行梳理 AutoGo 2.0.9（`java-runtime` 中 `scrcpy` + `com.autogo.server.*`）针对不同 Android API 级别的隐藏接口差异与适配逻辑。复刻时，每一条分支都必须在我们自己的 Java/C 运行时中保留并建立回归用例。

---

## 1. 全版本分支总表（按 `Build.VERSION.SDK_INT` 递增）

| API 级别 | Android 版本 | 涉及模块 | AutoGo 2.0.9 实测兼容逻辑 | 复刻要点 |
|---|---|---|---|---|
| **API 25** | Android 7.1 (x86/x86_64 模拟器) | `WindowCapturePolicy`<br>`LegacyOwnedSurfaces`<br>`ScreenShot` | 1. 截屏走 30ms 轮询 `LegacyOwnedSurfaces.capture(w, h)`（替代直接 `SurfaceControl.screenshot`）并按旋转角旋转 `Bitmap`；<br>2. 动态代理 `WindowManager`，把脚本自身 `type 2000~2999` 悬浮窗改为 `type = 2018` 并追踪，实现“按层带截屏”防自身悬浮窗入镜。 | 若需兼容老旧 Android 7.1 模拟器（雷电/夜神老版），必须保留该路径 |
| **API 26+** | Android 8.0+ | `NativeOverlays`<br>`NativePreview`<br>`RenderWindowHost` | 悬浮窗类型由 `2003 (TYPE_SYSTEM_ALERT)` 切换为 `2038 (TYPE_APPLICATION_OVERLAY)`。 | 统一封装 `overlayWindowType()` |
| **API 28+** | Android 9.0+ | `ScreenShot`<br>`OverlayUI`<br>`NativePreview`<br>`WindowCapturePolicy` | 1. API >= 28 或 `arm64-v8a` 设备统一走 `ImageReader` 异步帧推送（替代 30ms `Bitmap` 轮询）；<br>2. 异形屏/刘海屏设置 `layoutInDisplayCutoutMode`（API 28~29 为 `1 SHORT_EDGES`，API 30+ 最大化时为 `3 ALWAYS`）；<br>3. x86/x86_64 模拟器在 API 28~33 走 `PRIVATE_FLAG_IS_ROUNDED_CORNERS_OVERLAY` 排除自身悬浮窗。 | 必做 |
| **API 29+** | Android 10+ | `VirtualDisplayManager`<br>`SurfaceControl`<br>`Device`<br>`touch.h` | 1. 虚拟副屏最低门槛 `SDK_INT >= 29`（flags = `0xC9` / `201`）；<br>2. 多屏触摸与 `uinput` 支持门槛 `SDK_INT >= 29`；<br>3. `SurfaceControl` 物理屏令牌改用 `getPhysicalDisplayIds` + `getPhysicalDisplayToken`（API < 29 用 `getBuiltInDisplay`）；<br>4. APK W^X 限制生效，解释器必须命名成 `libgoeval.so` 放在 `nativeLibraryDir`。 | 必做 |
| **API 30** | Android 11 | `ScreenCapture`<br>`AudioDirectCapture`<br>`NativePreview` | 1. `SurfaceControl.createDisplay("scrcpy", secure)`：`secure` 参数仅在 `API < 30` 或 `API == 30 && codename != "S"` 为 `true`，Android 12+ 强设 `false` 避免权限拒绝；<br>2. 系统音频直采 `AudioDirectCapture` 区分 `< 30`、`== 30`、`>= 31` 三种 `AudioRecord` 构造反射；<br>3. 虚拟屏 `inspect` 节点采集从 API 30+ 支持多窗口树。 | 必做 |
| **API 31+** | Android 12+ | `Workarounds`<br>`ShellWindowManager`<br>`ContentProvider`<br>`WindowManager`<br>`AudioDirectCapture` | 1. `Workarounds.fillConfigurationController()`：给伪造的 `ActivityThread` 注入 `ConfigurationController`，防止系统 UI / View 测量 NPE；<br>2. `ShellWindowManager.configureTrustedOverlay()`：给壳悬浮窗加 `PRIVATE_FLAG_TRUSTED_OVERLAY`（需 `INTERNAL_SYSTEM_WINDOW`），防止 Android 12+ 不可信触摸拦截（Untrusted Touch）；<br>3. `ContentProvider.call()` 方法签名新增 `AttributionSource` 重载；<br>4. `WindowManager` 旋转监听与冻结接口签名变化；<br>5. `FakeContext.getAttributionSource()` 必须返回 `uid=2000, package="com.android.shell"`。 | **极关键（无此补丁 Android 12+ 必崩或触摸失效）** |
| **API 33** | Android 13 | `VirtualDisplayManager` | 虚拟屏 `flags` 升级为 `0x3CC9` (`15561`)，适配 Android 13 新增的虚拟显示信任与所有权标志。 | 必做 |
| **API 34+** | Android 14+ | `ScreenShot`<br>`VirtualDisplayManager`<br>`DisplayHandoff`<br>`ShellWindowManager`<br>`WindowInputChannels`<br>`RenderWindowHost`<br>`PowerManager`<br>`DisplaySizeMonitor`<br>`Device` | 1. **主屏截屏大变更**：`SurfaceControl.createDisplay` 被移除，必须改用 `DisplayManager.createVirtualDisplay(name, w, h, 0, surface)`；<br>2. **虚拟屏 flags 升级**：`0xFCC9` (`64713`)；<br>3. **启用 `DisplayHandoff`**：通过 `cmd companiondevice` + `IVirtualDeviceManager` 创建原生 `VirtualTouchscreen` 并用 `am compat enable --no-kill 181136395` + `am display move-stack` 无重启迁移任务；<br>4. **`ShellWindowManager.prepare()`**：当 `uid == 0 \|\| uid == 2000` 时，反射替换 `WindowManagerGlobal.sWindowSession` 为动态代理 `InputBridge`，打通 Android 14+ Shell 进程原生 View 宿主与输入通道（`WindowInputChannels`）；<br>5. `DisplayControl` 拆分自 `SurfaceControl`（`Device.java` 检查 `hasGetPhysicalDisplayIdsMethod`）；<br>6. `PowerManager` 亮灭屏与 `DisplaySizeMonitor` 监听方式切换。 | **极关键（Android 14/15/16 稳定性分水岭）** |
| **API 36+** | Android 16+ | `Workarounds` | `preloadVendorUiLibraries()`：当 `uid == 0 \|\| uid == 2000` 时，尝试反射调用 `com.android.internal.os.ZygoteInitExtImpl.hookPreloadSharedLibraries()` 预加载 OEM UI 动态库，防止 `app_process` 创建 View 时缺库崩溃。 | 必做（面向 Android 16 新机） |
| **API 37+** | Android 17+ | `Workarounds`<br>`cloud17_policy.h` | 1. `Workarounds.initApplicationSharedMemory()`：在 `app_process` 中初始化 `com.android.internal.os.ApplicationSharedMemory`（`create` → `setInstance` → `closeFileDescriptor`）；<br>2. 云手机 `u:r:xu_daemon:s0` 域补齐 `surfaceflinger` 图形 IPC SELinux 权限（见 `04-2`）。 | 面向 Android 17 与云机前瞻兼容 |

---

## 2. `Workarounds.apply()` 必做初始化顺序（绝不可颠倒）

AutoGo 在 `com.autogo.server.Main.main()` 进入 `System.load()` 之前严格执行以下步骤：

1. **静态构造 `ActivityThread`**：反射 new `android.app.ActivityThread`，写入 `sCurrentActivityThread`，置 `mSystemThread = true`；
2. `initApplicationSharedMemory()`（API >= 37）；
3. `preloadVendorUiLibraries()`（API >= 36 且 uid 0/2000）；
4. `fillConfigurationController()`（API >= 31）；
5. `fillAppInfo()`（**非 ONYX 品牌**，伪造 `mBoundApplication.appInfo.packageName = "com.android.shell"`）；
6. `fillAppContext()`（伪造 `mInitialApplication` 的 `mBase = FakeContext.get()`）；
7. `initTypeface()`（检查 `DEFAULT`/`DEFAULT_BOLD`/`SANS_SERIF`/`SERIF`/`MONOSPACE` 及 0~3 样式，缺失时先调 `Typeface.loadPreinstalledSystemFontMap()`，仍缺失则降级 `SystemFonts.getSystemPreinstalledFontConfigFromLegacyXml` → `buildSystemFallback` → `buildSystemTypefaces` → `Typeface.setSystemFontMap`）。

> **复刻提醒**：我们当前的 `android/java` 缺少上述第 1~7 步中的绝大部分（尤其是 API 31/34/36/37 和字体/Context 伪装），直接引入上游 `scrcpy` 3.x 的 `Workarounds` + `FakeContext` + `wrappers/*` 并在独立类中叠加上述 AutoGo 扩展是最稳妥的做法。
