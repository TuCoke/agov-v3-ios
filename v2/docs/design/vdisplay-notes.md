# AutoGo 2.0.3 虚拟屏幕（vdisplay）技术方向与核心逻辑

> 以下记录 AutoGo 的参考设计。来源：AutoGo 2.0.3 构建期解出的 SDK（`workspace\projects\build-*\AutoGo\vdisplay\vdisplay.go` 与 `AutoGo\core\{core.go,core.h}`）。

## AGOV SDK 的虚拟屏

Android 11 及以上可通过 `gomaton.dev/sdk/vdisplay` 创建副屏。每个句柄属于创建它的桥连接，连接断开会释放该连接持有的副屏。应用可按包名启动，也可指定 `包名/Activity`。系统或目标应用拒绝启动时，由 `LaunchAppWithError` 返回原因。

```go
screen, err := vdisplay.CreateWithError(640, 480, 160)
if err != nil {
    return err
}
defer screen.Destroy()

if err := screen.LaunchAppWithError("com.android.settings/.MiuiSettings"); err != nil {
    return err
}
// 等待 Activity 出现后调用 screen.Nodes()，用目标节点的 CenterX/CenterY 点击。
```

- `Capture` 通过 ImageReader 取副屏最近一帧，首帧尚未到达时返回错误。
- `Nodes` 仅取副屏显示 ID 对应的无障碍窗口。Android 12 会跳过普通私有虚拟屏，因此创建时让系统可发现显示器，同时启用仅自身内容与销毁时关闭任务。
- `Click` 校验副屏坐标，向该屏的 ID 注入触摸并读取 Android 回执。设备若因权限拒绝触摸按下，只会尝试对副屏同坐标下的可点击无障碍控件执行点击。无法定位控件、句柄过期或屏幕已销毁时返回错误。
- APK 宿主的 ImGui 面板已接入 `apkctl.Session.Preview(contextID, frame)`。脚本可以把 `Capture()` 的帧持续发送给宿主。队列保留最新帧，GLES3 线程上传纹理，ImGui 按原比例绘制。
- 宿主通过 `Next()` 发送 `preview.tap` 事件，`ContextID` 标识预览来源，`Message` 为 `x,y` 副屏像素坐标。留白内点击不转发。脚本可用对应句柄的 `Click(x,y)` 执行。预览还未接旋转、拖动和多指事件。
- APK 内的帧生产取决于脚本运行身份和可用采集后端。独立 ADB 脚本与 APK 各自拥有会话，已启动的 ADB 副屏不会自动出现在 APK 面板。

## 新版 ARM64 的原生窗口路径

新版 `libimgui.so` 的本地符号包含 `ANativeWindowCreator::Create`、`UpdateWindowInfo` 和 `AInputEventDispatcher::DispatchLoop`。库中可见多版本 `SurfaceComposerClient::createSurface`、`SurfaceControl::getSurface`、`Transaction::setInputWindowInfo` 及 `InputConsumer::consume` 的解析目标。渲染导入包含 `eglCreateWindowSurface` 和 `eglSwapBuffers`。原生后端在加载该库并启动渲染循环的进程中创建窗口和处理输入。在 2b93586 上，AutoGo CLI 编译了 ARM64 测试脚本，启动命令退出 13。通过 ADB 直接执行同一产物后成功。外层 `autogo` PID 25685 经 shell 启动 `app_process64 ... com.autogo.server.Main` PID 25688。运行时日志和系统输入记录确认后者既执行 Go 脚本，也拥有 `CImGui Android#1`。身份为 UID 2000，SELinux `u:r:shell:s0`。AutoGo 预览的实际触摸回调带副屏 ID 18。

2b93586 上的普通 `TYPE_APPLICATION_OVERLAY` 测试窗口创建在显示器 0，但系统报告 `mAppOpVisibility=false` 和 `Surface: shown=false`。显式使用 ADB 对应包名时，MIUI 在 AppOps 调用中返回异常。两次测试均未更改设备权限。后续通过临时 JNI 夹具，将我们 SDK 创建的副屏 20 和实时 RGBA 帧接到设备上已有的 AutoGo ImGui 后端。主屏截图确认两个预览同时可见。该夹具仅用于真机验证，后端仍由设备上的 AutoGo 库提供。我们的预览只对命中图像且在图像内释放的按下事件生成副屏命令。MIUI 拒绝了 ADB 合成点击，真实触摸验收以测试日志为准。

## 1. 定位

- 应用内**虚拟显示器**（VirtualDisplay），用来把 App 跑在一块不可见的屏幕上（多开、后台运行、免打扰）。
- 预览只是**调试/操作入口**：用 imgui 开一个窗口，把虚拟屏画面贴上去，鼠标/触摸事件再映射回去。
- 它**不是投屏协议**：和 WebRTC 那套（`startEncoding`/`setEncoderParams`/SFU）是两条独立链路。

## 2. 技术栈（关键点）

```
Go（跑在 Android app 进程内）
  └─ cgo → JNI → com.autogo.GoJni（Java 静态方法）
        ├─ vdisplayCreate(w,h,dpi) → DisplayManager.createVirtualDisplay + ImageReader
        ├─ ImageReader 回调 → 位图 → JNI 回调回 Go（imagesProcess）
        ├─ appLaunch(pkg, displayId) → ActivityOptions.setLaunchDisplayId
        ├─ vdisplayGetList() → JSON（displayId + 顶部包名）
        └─ vdisplayDestroy(displayId)
```

要点：**Go 和 Java 在同一个进程**（app 进程），JNI 直接拿 `JNI_GetCreatedJavaVMs` 的 JVM，不存在跨进程 socket 桥。

## 3. 核心链路

### 3.1 创建

```
vdisplay.Create(w, h, dpi)
  → core.VdisplayCreate → JNI vdisplayCreate (III)I 返回 displayId（<1 失败）
  → Go 侧建 Vdisplay{displayId, imgW/H, 预览窗口默认 50,80}
  → imgui.Init()
```

### 3.2 取帧（Java → Go）

```
Java: ImageReader.setOnImageAvailableListener
  → acquireLatestImage() → RGBA_8888 位图
  → 回调 Go：core 里 displayId>0 时走 vdisplayImageCallback(img, displayId)
Go:   imagesProcess(img, displayId) → vdisplayMap[displayId].img = img（只留最新一帧）
```

- 每块虚拟屏一个 ImageReader，尺寸 = 创建时的 w/h
- 只保留最新帧（`img` 单槽），预览渲染后置 nil，避免堆积
- 帧是 `image.NRGBA`（1080p 一帧约 8 MB，需注意 GC）

### 3.3 预览渲染（imgui）

```go
ShowPreviewWindow(rotated) → imgui.VdisplayRegister(displayId, renderVdisplay)
renderVdisplay:
  if v.img != nil { v.texture = imgui.CreateTextureNrgba(v.img); v.img = nil }  // 纹理必须在 imgui 线程创建
  窗口大小/位置只强制设置一次（值置 -100 后交给用户拖动）
  AddImage / AddImageQuad（旋转 90° 时用四个顶点重排）
  InvisibleButton 覆盖整块画面 → 检测 hover/click/drag/release
```

### 3.4 触摸映射（窗口 → 虚拟屏）

```go
realX = (mouseX - contentX) / scaleX
realY = (mouseY - contentY) / scaleY
if rotated { realX, realY = realY, imgHeight - realX }   // 90° 旋转换算

Down  → touchCallback(x,y,ActionDown,displayId) + motion.TouchDown(x,y,0,displayId)
Move  → ... ActionMove + motion.TouchMove
Up    → ... ActionUp   + motion.TouchUp
```

- `motion.TouchDown/Move/Up/Click` 都带 `displayId` 参数 → 事件注入到指定虚拟屏
- 回调给业务层，便于做录制/坐标纠正

### 3.5 启动应用 / 列表 / 销毁

```
LaunchApp(pkg) → JNI appLaunch(String,int) → Java 在该 displayId 上启动 Activity
GetList()      → JNI vdisplayGetList() → JSON → []VdisplayInfo{DisplayId, TopPackage}
SetTitle / SetPreviewWindowSize / SetPreviewWindowPos / HidePreviewWindow
Destroy()      → imgui 注销 + JNI vdisplayDestroy(displayId)
```

## 4. Java 侧需要实现的方法（JNI 签名，从 core.h 方法表提取）

| 方法 | 签名 | 作用 |
|---|---|---|
| `vdisplayCreate` | `(III)I` | 建 VirtualDisplay + ImageReader，返回 displayId |
| `vdisplayDestroy` | `(I)V` | 释放 |
| `vdisplayGetList` | `()Ljava/lang/String;` | 返回 JSON（displayId + 顶部包名） |
| `appLaunch` | `(Ljava/lang/String;I)Z` | 在指定 display 上启动应用 |
| `deviceGetDisplayInfo` | `(I)[I` | 指定 display 的宽高/密度 |
| `setEncoderParams` / `startEncoding` | `(III)V` / `(I)V` | 投屏编码（相邻能力，不属于虚拟屏） |
| `imagesInit` / `setProcessState` | `()V` / `(I)V` | 初始化与前后台状态 |

## 5. 与我们的差异

| 维度 | 他们 | 我们（现状） |
|---|---|---|
| 运行模型 | Go 在 app 进程内，JNI 直连 | Go 可执行文件 + `utils.dex` 桥（跨进程 socket） |
| 虚拟屏 | 有（vdisplay） | SDK 已提供副屏生命周期和基础操作 |
| 预览 UI | imgui 原生窗口 | 无（只有 Web 端投屏） |
| 触摸注入 | `motion.*(…, displayId)` | 副屏通过所属句柄的 `Click` 操作 |
| 投屏 | Java 编码器 + WebRTC | agent 采集 + 服务端 SFU |

## 6. 落地前置条件与风险

1. **运行模型**：当前由独立 dex 桥管理显示器及帧，Go 按需通过分帧 socket 获取图像。宿主内嵌运行模型可评估 JNI 帧回调。
2. **VirtualDisplay 权限/版本**：Android 10+ 后台启动 Activity 受限；部分 ROM 对 `DisplayManager` 创建虚拟屏有额外限制；MIUI 需实测。
3. **帧内存**：1080p NRGBA 每帧 8 MB，必须"只留最新帧 + 用完即弃"，并限制帧率（ImageReader `maxImages=2`）。
4. **坐标一致性**：缩放/旋转/边距（marginX/marginY）三者叠加，必须和渲染时用同一套 scale，否则点偏。
5. **生命周期**：预览窗口关闭不能销毁虚拟屏；`Destroy` 必须同时注销 imgui 回调并释放 Java 侧资源。

## 7. 预览和多屏后续验证

```
v1  单块 720x1280 虚拟屏：创建 → 取帧 → imgui 预览 → 点击映射（验证 JNI/帧/坐标）
v2  列表/销毁/旋转/启动应用（LaunchApp）
v3  多屏并发 + 帧率上限 + 与 WebRTC 投屏共存（同一帧源两种消费）
```

## 8. 记录来源

```
C:\Users\hb\AppData\Local\Temp\ag203-src5\build-2588217609\AutoGo\vdisplay\vdisplay.go
C:\Users\hb\AppData\Local\Temp\ag203-src5\build-2588217609\AutoGo\core\core.go
C:\Users\hb\AppData\Local\Temp\ag203-src5\build-2588217609\AutoGo\core\core.h
```

### 免安装主屏预览验收

- 真机 2b93586（Android 12 / API 31）上，独立 `app_process` 以 shell UID 2000 通过 WindowManager 挂载主屏预览探针。系统窗口列表同时报告对应 Window 和 Surface，探针正常退出并清理窗口。
- 该 ROM 的独立进程使用 TextView 时触发原生字体初始化断言。预览窗口优先使用无文本系统控件的宿主，标题由 ImGui 绘制。
- 后续真机预览默认走免安装路径。把副屏帧送入独立进程的 ImGui 渲染目标，并通过 `displayId` 回传输入。探针仅验证窗口和 Surface；实时帧和触控仍须合并验收。

- 免安装 EGL 探针在 2b93586 通过：普通 View 挂载到 WindowManager 后创建子 SurfaceControl，Surface 经 JNI 转为 ANativeWindow，原生 Dear ImGui 绘制后 eglSwapBuffers 成功（460 × 240）。探针使用静态测试帧。
- 同机 SurfaceView 构造时，useBlastAdapter 通过 Settings.Global 读取配置。Settings Provider 收到包名 android，而实际调用进程是 shell UID 2000，抛出 SecurityException。AutoGo 的原生 SurfaceComposerClient 路径没有经过该 Java 构造路径。我们的普通 View 加子 SurfaceControl 已通过静态帧验证，实时帧和触点待验收。

### 免安装原生后端的对齐范围

本机参考 APK 的 ARM64 `assets/arm64-v8a/libimgui.so` 与 2b93586 上用于此前测试的 `/data/local/tmp/libimgui.so` SHA-256 一致。符号表确认以下生命周期：

| 环节 | 参考实现中可确认的行为 | AGOV 对齐目标 |
| --- | --- | --- |
| 创建和关闭 | `ANativeWindowCreator::Create` / `Destroy`，缓存对应 SurfaceControl | 私有原生后端管理窗口和 Surface；关闭时按所有权释放 |
| 绘制 | `eglCreateWindowSurface` / `eglSwapBuffers` | 复用已真机验证的 EGL/ImGui 窗口渲染入口 |
| 输入区域 | `UpdateWindowInfo`、`UpdateTouchableRegions` | 独立输入窗口绑定到实际画面区域；副屏坐标映射保留原 displayId |
| 输入生命周期 | `DispatchOnSeparateThread`、`GetNextInputEvent`、`FinishInputEvent` | 事件消费与回执成对；销毁时取消手势并结束输入循环 |

公开 SDK 目录提供接口和头文件，未找到这些私有类的实现源码。符号不能确认各 Android 版本的结构布局、动态解析分支或 InputChannel 创建失败时的处理。不要把已通过的 Java View 探针或静态 EGL 测试计为原生窗口后端验收。正式版以原生窗口和输入链路为目标，继续使用自有源码。

### 接口核对与验收记录

本机 AutoGo SDK 需要 displayId 的功能包括 app.Launch、device.GetDisplayInfo、motion 的触摸和按键、images 的截图与图色、uiacc.New、dotocr、ppocr、opencv 找图及 yolo.Detect。Vdisplay 实例保存 ID，对象上的启动、预览配置和销毁沿用该 ID。AGOV 的 images 图色和 yolo.Detect 等签名仍待对齐。

2b93586 通过独立 Go SDK 验收：副屏 49 创建，点击设置入口 (320,131) 后节点从 79 变为 27；连续取帧和销毁后失效通过，清理后无 AGOV 副屏。此结果与 Java 预览夹具的注入失败分别记录，不能相互替代。

视频预览实现跟踪：原生 ImGui 后端已有旋转、全屏恢复、折叠、拖动缩放及 +/- 缩放；帧头给出实际副屏宽高，用于纹理、比例与坐标映射。显示分辨率和窗口像素尺寸分别管理，预览旋转不更改 Android 副屏的实际分辨率。Go 的 SetTitle/SetPreviewWindowSize/SetPreviewWindowPos 到免安装后端仍未接通，原生触摸缺少配套 ImGuiTouchHelper，尚未完整验收。
