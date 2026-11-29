# AutoGo 2.0.3 虚拟屏幕（vdisplay）技术方向与核心逻辑

> 记录用，**暂不实现**。来源：AutoGo 2.0.3 构建期解出的 SDK（`workspace\projects\build-*\AutoGo\vdisplay\vdisplay.go` 与 `AutoGo\core\{core.go,core.h}`）。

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
| 虚拟屏 | 有（vdisplay） | 没有 |
| 预览 UI | imgui 原生窗口 | 无（只有 Web 端投屏） |
| 触摸注入 | `motion.*(…, displayId)` | 只有主屏，无 displayId 参数 |
| 投屏 | Java 编码器 + WebRTC | agent 采集 + 服务端 SFU |

## 6. 落地前置条件与风险

1. **强依赖 A5（启动器模型）**：只有 Go 跑在 app 进程里才有 JVM 可 JNI 调用；否则只能退回 dex 桥（两进程，帧传输要走 socket，延迟/内存都差）。
2. **VirtualDisplay 权限/版本**：Android 10+ 后台启动 Activity 受限；部分 ROM 对 `DisplayManager` 创建虚拟屏有额外限制；MIUI 需实测。
3. **帧内存**：1080p NRGBA 每帧 8 MB，必须"只留最新帧 + 用完即弃"，并限制帧率（ImageReader `maxImages=2`）。
4. **坐标一致性**：缩放/旋转/边距（marginX/marginY）三者叠加，必须和渲染时用同一套 scale，否则点偏。
5. **生命周期**：预览窗口关闭不能销毁虚拟屏；`Destroy` 必须同时注销 imgui 回调并释放 Java 侧资源。

## 7. 将来实现的最小验证路径（先不做）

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
