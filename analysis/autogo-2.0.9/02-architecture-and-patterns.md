# 02. 核心架构与设计模式拆解

本章拆解 AutoGo 2.0.9 跨 Android / iOS 的核心软件架构与 7 个关键设计模式。我们在 v3 中对标复刻时，**应优先对齐这些设计模式与契约**，而不只是补齐零散的函数签名。

---

## 1. 模式一：`AutoGo/core` 统一平台收口层（Facade + Platform Split）

AutoGo 2.0.9 将所有公开业务包（`app`、`device`、`motion`、`uiacc`、`ime`、`media`、`hud`、`console`、`system`、`vdisplay`、`images`、`rhino`）做成**尽量无平台差异的薄封装**，把双平台所有系统交互统一收口进 `AutoGo/core`：

```text
用户脚本 (main.go)
   │  import "github.com/Dasongzi1366/AutoGo/{app,device,motion,uiacc,images,vdisplay,...}"
   ▼
公开业务包（大多仅含单个 platform-agnostic .go 文件）
   │  统一调用 core.AppLaunch / core.DeviceGetDisplayInfo / core.MotionTouchDown / core.NewUiaccBackend ...
   ▼
AutoGo/core（按 //go:build android 与 //go:build ios 一一对称拆分）
   ├── Android: core_android.h + jni_.c (38个缓存 jmethodID + 10个 Java→C native 回调 + uinput C 层)
   └── iOS:     core_ios.h + core_ios.m + libSTKit.a (C/ObjC 私有桥 + agoverlayd 请求通道 + uiacc_ax_ios.m)
```

**为什么这样设计更优**：
1. 业务包的单测、文档和 Yaegi 符号导出只需要针对一套统一签名维护；
2. 协作式暂停检查点（`core.WaitIfPaused()`）、错误日志规范、多屏 `displayId` 校验可以集中落在 `core` 边界；
3. 对比我们 v3 现状：Android 侧逻辑分散在 `internal/bridge`、`internal/dev`、`internal/frame`、`internal/inputdevice` 与各业务包中，导致跨平台契约和暂停检查点难以统一。复刻时建议在 `gomaton.dev/sdk/core` 统一收口。

---

## 2. 模式二：强类型 JNI 方法表 + TLS 自动 Detach（Android）

对比我们 v3 当前的 `Utils.sdkExchange([B)[B` 文本序列化单通道，AutoGo 2.0.9 在 `core_android.h` 中采用的是**强类型直调 JNI 方法表**：

1. **启动期一次性缓存 38 个静态 `jmethodID`**：
   - 全部挂载在单一入口类 `com/autogo/GoJni` 上（见 `core_android.h` L25-64），覆盖 `toast`、`alert`、`rhinoInit/Eval`、`appLaunch/GetIcon/GetList`、`deviceGetDisplayInfo/SetDisplayPower`、`touchDisplayInfo/Binding/DeviceDisplay`、`motionTouch*`/`motionSwipe*`/`motionKeyAction*`、`ime*`、`vdisplay*`、`nativeOverlay`、`shell`、`setEncoderParams`/`startEncoding`/`stopEncoding`/`startAudioEncoding`/`stopAudioEncoding`、`getNotification`。
   - **零文本编解码开销**，高频触摸/查屏/查询不产生临时字节数组和字符串拆分。
2. **POSIX TLS (`pthread_key_create`) 自动管理 JNI 线程附加**：
   - Go 协程调度在多个 OS 线程上运行。`get_jni_env()` 首次在某 OS 线程调 JNI 时执行 `AttachCurrentThread`，并把 `JavaVM*` 写入 `pthread_setspecific(thread_attached_key, jvm)`；直到该 OS 线程真正退出时才由 `detach_current_thread` destructor 自动 `DetachCurrentThread`。
   - 避免了每次 JNI 调用都 `Attach` + `Detach` 带来的巨大开销与 ART 线程抖动。
3. **环境变量隔离**：
   - `InitJni()` 成功缓存完 `GoJni` 后立即执行 `setenv("LD_LIBRARY_PATH", "", 1)`，防止脚本后续通过 `shell` 或子进程执行系统原生工具时，被脚本自解压目录中的 `libc++_shared.so` 等库劫持链接。

### 双向 JNI 边界总表

| 方向 | 入口数量 | 职责清单 |
|---|---|---|
| **Java → C / Go (`native` 方法)** | **10 个** | `GoMain()`、`ProcessImageReader(id, reader)`、`ProcessBitmap(id, bitmap)`、`ReleaseCaptureFrame(id)`、`ProcessH264Stream(id, bytes)`、`ProcessAudioStream(bytes, pts, isConfig)`、`AlertCallback(btnIdx)`、`VdisplayPreviewEvent(id, action, x, y)`、`startVirtualDisplayService(name, dex)`、`stopVirtualDisplayService()` |
| **Go / C → Java (`jmethodID`)** | **38 个** | `GoJni` 全部静态方法（按模块转发到 `Utils`、`ScreenShot`、`Touch`、`TouchDisplayBridge`、`OverlayUI`、`NativeOverlays`、`NativePreview`、`VirtualDisplayServiceClient`、`KeyTextInput`、`H264Server`、`AudioServer`、`scrcpy`） |

---

## 3. 模式三：按 `displayId` 分桶的零拷贝帧槽池与异常自愈（`screen_frame_store.h`）

AutoGo 2.0.9 解决“Java `ImageReader`/`Bitmap` 生命周期 ↔ Go 多协程高并发读图”的核心数据结构位于 `AutoGo/core/screen_frame_store.h`：

```text
Java 采集线程 (ImageReader.OnImageAvailable / ScreenShot)
   │  GoJni.ProcessImageReader(displayId, reader)
   │  └─ C 层直接调 reader.acquireLatestImage()，创建 GlobalRef 写入 bucket[displayId % 16]
   │     并立刻 close() + DeleteGlobalRef() 释放上一帧旧 Image（绝不积压 GraphicBuffer！）
   ▼
AGBucket[16]（每桶独立 pthread_mutex_t，单调递增 frame_sequence）
   │  Go 侧 images / ocr / yolo 调用 ag_pull_frame(id, seenSeq, &info, dst, w, h)
   ▼
按需拷贝状态机：
   • AG_UNCHANGED  (seen == slot->sequence)  ──▶ 零拷贝直接命中 Go 侧复用缓存
   • AG_SIZE       (dst 尺寸不匹配或为 NULL) ──▶ 返回新宽高，Go 扩容缓冲区后再拉
   • AG_NEW        (复制完成)                ──▶ 直接 GetDirectBufferAddress memcpy（stride==row 整块复制，否则按行复制）；非 Direct 兜底 duplicate()+get()
   • AG_BAD_ALPHA  (主屏 (10,10) 像素 Alpha==0)
   • AG_RESTART    (主屏连续 3 帧 Alpha==0)  ──▶ 触发 Go 侧调用 GoJni.restartScreenCapture() 自动重建录屏！
```

**设计亮点（必须复刻）**：
- **绝不把裸像素指针跨 JNI 暴露给 Go**：避免 `Image.close()` 后 UAF 崩溃；
- **锁序严防死锁**：`ReleaseCaptureFrame` 先在 C 桶锁内摘除槽位并解锁，再回调 Go `DropScreenCache(id)`，避免 C 锁与 Go 缓存锁 AB-BA 死锁；
- **坏帧自愈（连续 3 帧 Alpha=0 自动重启截屏）**：专门解决部分 Android 机型锁屏/切换分辨率后 `SurfaceControl` 持续吐出全透明黑帧的顽疾。

---

## 4. 模式四：协作式业务暂停状态机（`businesspause`）

位于 `AutoGo/internal/businesspause/pause_android.go` 与 `core/business_pause_*.go`：

- **机制**：使用 `sync.Mutex` + `sync.Cond` + 单调递增 `epoch`，提供 `SetPaused(bool)`、`Wait()`、`Snapshot() (paused, epoch)`。
- **核心原则（源码注释明确约束）**：
  > *Capture, rendering, Binder and lifecycle/control receivers must not wait here.*
  - 只有**用户业务调用入口**（`core.Shell`、`motion.*` 触摸手势前、锁获取前）调用 `core.WaitIfPaused()`；
  - 采集线程、ImGui 渲染线程、Binder 服务、`apkctl` 控制通道（`127.0.0.1:8989`）**永不阻塞**，因此暂停期间宿主随时可以下发 `resume` / `stop`、悬浮球可拖动、截图/节点检查依然可用；
  - 对比 `SIGSTOP` 冻结进程：彻底杜绝“冻结在持锁状态导致整个进程/输入设备死锁”的风险。

---

## 5. 模式五：严格的启动初始化与退出收尾契约

### Android 启动与退出全链路

```text
1. C 启动器 (Release/main.c)
   ├─ 解压内嵌 ZIP (miniz) → <CDIR>/classes.dex & libAutoGo.so 重命名为 <CPATH>.dex / .so
   ├─ 检查 "update" 参数 → 若为自更新调用，解压完毕即 exit(0)
   ├─ 设置环境变量：APPARGS、APPRUNPATH
   ├─ 执行 autogo_cloud17_prepare()（云手机环境策略预处理）
   ├─ 启动 app_process64/32 -Djava.class.path=<dex> / com.autogo.server.Main
   │   （若 APPPID 存在：按配置走日志文件代理或重定向 /dev/null）
   └─ 退出码 == 123 → chmod 755 <CPATH> && <CPATH> update → 下一轮循环原地重启！

2. Java 入口 (com.autogo.server.Main)
   ├─ Utils.setupExceptionHandler()      // 捕获未处理异常并标准化输出
   ├─ Utils.initMainLooper()             // 准备主线程 Looper
   ├─ Workarounds.apply()                // ★ scrcpy ROM 兼容补丁（必须在系统服务访问前执行）
   ├─ Runtime.addShutdownHook(Utils.vdisplayDestroyAll)
   ├─ System.load(getenv("APPRUNPATH") + ".so")
   ├─ GoJni.GoMain()                     // 启动 Go 协程运行用户脚本
   └─ Looper.loop()

3. Go 入口 (platforms/android/export_.go :: GoMain)
   ├─ 固定时区 time.Local = CST+8
   ├─ 监听 SIGTERM / SIGINT → 顺序执行：core.VdisplayDestroy(-1) → core.ReleaseInputDevices() → os.Exit(143/130)
   ├─ 调用 _showUi()（存在 webui/ui.html 时自动阻塞展示 WebUI，用户关闭后继续）
   ├─ 若 IMAGESINIT=="1" → 轮询 core.ScreenFrameReady(0) 直到主屏首帧就绪
   ├─ 执行用户 main()
   └─ 正常返回后：core.VdisplayDestroy(-1) → core.ReleaseInputDevices() → os.Exit(0)
```

### iOS 启动全链路

```text
1. 原生壳入口 (platforms/ios/shell/scriptloader.m)
   ├─ BypassJetsam()                     // 调用 memorystatus_control + proc_track_dirty 解除 Jetsam 内存杀
   ├─ dispatch_async 全局队列执行 GoMain()，结束后 exit(0)
   └─ 主线程 [[NSRunLoop mainRunLoop] run]

2. Go 入口 (platforms/ios/export_.go :: GoMain)
   ├─ runtimeenv.Prepare(os.Args[0])     // 切换工作目录到可执行文件目录并建立资源路径
   ├─ 固定时区 time.Local = CST+8
   ├─ enableGlobalHTTPSFallback()        // 注入 //go:embed roots.pem 作为全局 x509.SetFallbackRoots + http.DefaultTransport
   ├─ 调用 _showUi()（通过 Darwin Notify "com.autogo.webview.show" / "close" 通知宿主 WebView）
   └─ 执行用户 main()
```

---

## 6. 模式六：多进程隔离（Android Root→Shell 降权 & iOS 三进程拆分）

| 平台 | 隔离形态 | 解决的根因问题 |
|---|---|---|
| **Android** | 主脚本进程（可能为 `uid=0 root`）通过 `jni_.c` `fork` 子进程 → 原始 syscall 降权到 `uid=2000 shell` → `execve app_process com.autogo.binder.Main` | Android 14+ 对 `uid=0` 调用 `DisplayManager` 创建虚拟屏或跨用户 Binder 存在权限/上下文拒绝；降权为 `shell` 身份运行独立 Binder 虚拟屏服务，并用匿名管道 `owner_fd` 监听主进程生死（主进程意外被杀则子进程立刻清理临时 DEX 并退出）。 |
| **iOS** | **`AutoGoRunner`**（主 App UI/WebView/脚本管理）<br>+<br>**`agoverlayd`**（后台特权守护：FrontBoard 场景、Virtual Digitizer、跨 App AX、多副屏帧）<br>+<br>**`floatball`**（独立悬浮球进程） | 避免主 App 进入后台被挂起导致 FrontBoard 场景/悬浮窗消失；避免脚本崩溃拖垮悬浮球与场景恢复；权限最小化与生命周期解耦。 |

---

## 7. 模式七：三种 UI 形态与宿主控制协议分层

AutoGo 2.0.9 将 UI 能力严格分成三层，互不耦合：

1. **WebUI（配置页 / 表单）**：编译期自动注入 `showui_.go`，内嵌 `webui/ui.html` + `webui/static/autogo-ui.js`，脚本启动先于 `main()` 阻塞展示；Android 壳内走 `apkctl.ShowUI(url)`、独立二进制走系统浏览器、iOS 走 Darwin 通知唤醒宿主 WebView。
2. **应用壳原生 UI（`apkctl`）**：Go 通过本机 TCP `127.0.0.1:8989` 长度前缀二进制协议与宿主通信（8 个命令：`RunJS`/`ShowUI`/`CloseUI`/`MoveBall`/`SetPID`/`Alert`/`InputAlert`/`Toast`），在宿主进程内通过 JS 操作 Android 原生 View / iOS UIKit，事件回传 Go。
3. **ImGui（`imgui`）**：不走宿主壳与事件桥，Go 在独立渲染线程直接驱动 `cimgui`（Android `libimgui.so` GLESv3 / iOS `libimgui.a` Metal），适用于游戏辅助悬浮面板、实时调试监控。
