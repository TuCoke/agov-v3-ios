# 05-2. `libSTKit.a` 全量 API 规格与底层系统框架映射

`libSTKit.a`（308 KB）是 AutoGo 2.0.9 iOS Go SDK 的底层 C/ObjC 静态桥库。结合 `archive-03/AutoGo/core/ios/STKit.h`（355 行完整注释头文件）与 `llvm-nm` 导出的 70+ 方法符号，完整梳理其行为规格，供我们核对和补齐 [ios/sdk/core](file:///e:/Code/autogov1-v3/ios/sdk/core) 自研 ObjC 实现。

---

## 1. 全量方法分组与底层实现机制

### 1.1 主屏与副屏零拷贝截屏
| 方法 | 底层系统机制 | 关键契约（复刻必守） |
|---|---|---|
| `+captureScreen` / `+captureScreenRaw:height:bytesPerRow:` | `CARenderServerRenderDisplay` → 内部复用 `IOSurface`（BGRA） | 零拷贝返回内部 `IOSurface` 指针，`bytesPerRow` 可能 `> width*4`；坐标系与渲染像素一致（如 Plus 机型 `1242x2208`） |
| `+mainCaptureState:counters:` | `CARenderServerGetDirtyFrameCount`（仅读元数据，不做 GPU 回读） | 输出 `geometry[4]` (`w, h, stride, rotation`) 与 `counters[7]` (`LCD dirty count, cleanup epoch, demand renders, background renders, background active, dirty-func available, virtual demand renders`) |
| `+mainCaptureGeometry:` / `+mainCaptureInto:...` | 同步直采进调用方借出缓冲区 | 返回码严格区分：`0` 成功、`-1` 不可用、`-2` 几何过期、`-3` 缓冲不足、`-4` 渲染失败、`-5` 截屏中发生旋转（**无隐式重试**） |
| **`+virtualCaptureInto:capacity:contextID:width:height:scale:counters:milliseconds:`** | **按远程 `contextID` 直采外部 App 源场景**（`CARenderServerRenderLayerWithContextID` / `IOSurface`） | 不请求宿主截图，直接将 BGRA 转为 straight-RGBA 写入调用方缓冲区；返回 `counters[2]` (`renderSeq, IOSurfaceSeed`) 与 `milliseconds[7]`（7 段精细耗时打点） |
| `+rawFrameStop` | 释放按需 `IOSurface` 并递增失效 `epoch` | 供退出或重置时回收显存 |

### 1.2 H.264 硬件编码推流
- `+h264SetCallback:`、`+h264SetEncoderParamsWithResolution:bitrate:framerate:`、`+h264StartEncoding`、`+h264StopEncoding`
- **关键细节**：
  1. 使用 `VideoToolbox` 硬件编码，输出帧格式统一为 **`[0x00 (1B BinaryTypeVideoStream)][Annex B 0x00000001 ...]`**（关键帧前带 SPS/PPS），与 Android 端 WebSocket 二进制协议 100% 一致；
  2. 编码循环内部调用 `CARenderServerGetDirtyFrameCount` 判断屏幕是否变化，**静止画面不编码不发包**（极大省电降发热）。

### 1.3 主屏触摸、物理按键与 Unicode 输入
- `+touchDownAtX:y:[finger:]` / `+touchMoveToX:y:[finger:]` / `+touchUpAtX:y:[finger:]`：`fingerIndex` `0..9`，基于 `IOHIDEvent` 系统级注入，坐标为截图同源渲染像素。
- `+keyDownWithPage:usage:` / `+keyUpWithPage:usage:`：HID Consumer Page (`0x0C`)，覆盖 `Home(0x40)`、`Power(0x30)`、`VolumeUp(0xE9)`、`VolumeDown(0xEA)`、`Mute(0xE2)`、`PlayPause(0xCD)`、`Play(0xB0)`、`Pause(0xB1)`、`NextTrack(0xB5)`、`PrevTrack(0xB6)`。
- `+inputText:`：直接通过 `IOHIDEventCreateUnicodeEvent` 注入中英文、Emoji 与长文本（要求目标输入框已有焦点）。

### 1.4 虚拟副屏 IPC 客户端
- `+vdisplayRequest:parameters:error:`、`+vdisplaySetTouchCallback:`、`+vdisplaySetFrameCallback:`
- 封装 `/tmp/autogo_overlay.sock` 连接管理、20s 超时、主线程拦截、`media-token`/`media-attach` 双通道握手、`AGVF/1` 40 字节帧解码与 8 帧/128 MiB 背压 FIFO（详见 `05-1`）。

### 1.5 应用管理（含 TrollStore & 越狱双安装器）
- 底层基于私有 `LSApplicationWorkspace` (`+_appWorkspace`) 与 `LSApplicationProxy` (`+_appProxyForBundleID:`)：
  - `+openApp:`、`+killApp:`、`+frontmostAppBundleID`、`+openURL:`
  - `+getAppListJSON:`、`+getAppName:`、`+getAppVersion:`、`+getAppBundlePath:`、`+getAppDataPath:`、`+isAppInstalled:`、`+getAppIcon:`
  - `+installApp:` 自动分流 **`+_trollStoreInstall:`**（IPA）与 **`+_jailbreakInstallDeb:`**（DEB）
  - `+uninstallApp:`、`+clearAppData:`

### 1.6 设备状态、网络控制与弹窗
- 屏幕信息：`+nativeSize`（横竖屏感知）、`+screenScale`、`+screenOrientation`（0 竖屏 / 1 横左 / 2 倒竖 / 3 横右）
- 锁屏控制：`+lockScreen`、`+unlockScreen`、`+isScreenLocked`
- 设备硬件：`+deviceModel`、`+systemVersion`、`+serialNumber`、`+batteryLevel`、`+batteryState`、`+isScreenOn`、`+screenBrightness`、`+totalMemory`、`+availableMemory`、`+keepScreenOn`、`+rebootDevice`
- **网络控制**：`+vpnStatus`、`+setVPNEnabled:`、`+setWiFiEnabled:`（依托 `com.apple.private.networkextension.configuration=super` 与 WiFi 私有接口）
- 剪贴板：`+setClipboard:`、`+getClipboard`（依托 `com.apple.Pasteboard.background-access` + `paste-unchecked` 后台静默读写，无粘贴弹窗！）
- 系统弹窗：`+showAlert:...`、`+showInputAlert:...`（`CFUserNotification` 或系统级浮窗）

### 1.7 全局系统级悬浮层（桌面及其他 App 均可见）
- **Console**（9 个方法）、**HUD**（9 个方法）、**Toast**（3 个方法：`+showSystemToast:x:y:durationMs:` / `+updateSystemToastText:` / `+dismissSystemToast`）
- 全部通过 **`CAContext` + `SBSAccessibilityWindowHostingController`** 挂到系统级窗口层级，无需主 App 在前台即可全屏显示。

### 1.8 Root 提权与看门狗（`persona-mgmt`）
- `+spawnAsRoot:`、`+spawnAsRoot:arguments:`、`+spawnAsRootWithWatchdog:arguments:interval:`、`+killWatchdogForPath:`、`+currentUID`、`+isRunningAsRoot`
- 依赖 `com.apple.private.persona-mgmt` / `persona.read` / `persona.write`，通过 `posix_spawnattr_set_persona_np(..., 99, 1)` + `uid=0` / `gid=0` 在 TrollStore 环境下直接以 `root` 身份拉起并守护 `agoverlayd` 等子进程。
