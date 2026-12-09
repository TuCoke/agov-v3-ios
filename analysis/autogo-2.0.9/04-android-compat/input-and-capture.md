# 04-4. Android 输入注入、帧采集、H.264 与系统音频链路

本章对照 `AutoGo/core/touch.h`、`TouchDisplayBridge.java`、`Touch.java`、`ScreenShot.java`、`screen_frame_store.h` 与 `scrcpy` 音视频服务，梳理四条核心高吞吐数据链路。

---

## 1. 双轨触摸注入链路（内核 `uinput` 优先 + 框架 `InputManager` 兜底）

### 1.1 内核级 `uinput` 路径（`AutoGo/core/touch.h` + `TouchDisplayBridge.java`）
- **10 指多点触控槽位管理**：`DEFAULT_MAX_SLOTS = 10`，维护 `touch_contact`（`finger_id`、`tracking_id`、`major`/`minor` 接触面积微扰 `17~18` 仿真手指指纹）、单调时间戳 `CLOCK_MONOTONIC`。
- **精确视口坐标映射（`parse_touch_viewport_values`）**：
  - 自动解析系统 `Viewport INTERNAL: displayId=0, orientation=..., deviceSize=[...], logicalFrame=[...], physicalFrame=[...]`；
  - 按 4 个旋转方向（0/90/180/270）缓存 `viewports[4]`，同一手势从 DOWN 到 UP 锁定同一份视口快照，防止旋转瞬间坐标跳变。
- **虚拟副屏端口精确绑定（`TouchDisplayBridge.java`）**：
  - 虚拟 `uinput` 设备使用唯一端口前缀 `autogo_touch_<seq>`；
  - Java 侧反射 `android.hardware.input.InputManagerGlobal`（旧版回退 `InputManager`），兼容两个方法名：
    1. `addUniqueIdAssociationByPort(port, displayUniqueId)` / `removeUniqueIdAssociationByPort(port)`（Android 14+）
    2. `addUniqueIdAssociation(port, displayUniqueId)` / `removeUniqueIdAssociation(port)`（Android 11~13）
  - 通过 `InputDevice.getAssociatedDisplayId()` 反向确认内核创建的虚拟触摸设备确实已关联到目标 `displayId`，否则不启用虚拟屏 `uinput`（防止错点到主屏或 MuMu 等模拟器崩溃！）。
  - 注册 JVM ShutdownHook `autogo-touch-release` 自动清理所有注册过的 `autogo_touch_*` 端口绑定。

### 1.2 Java 框架兜底路径（`Touch.java`）
- 使用 `scrcpy` 的 `PointersState`（最多 10 指，正确合成 `ACTION_DOWN(0)`、`ACTION_UP(1)`、`ACTION_MOVE(2)`、`ACTION_POINTER_DOWN(5)`、`ACTION_POINTER_UP(6)`）。
- `MotionEvent.obtain(..., source = 4098 /* SOURCE_TOUCHSCREEN */, ...)`，配合 `InputManager.setDisplayId(event, displayId)` 投递到指定屏幕，再调用 `inputManager.injectInputEvent(event, INJECT_INPUT_EVENT_MODE_ASYNC=0)`。
- 内置纳秒级精准定时的线性滑动 `swipe` 与随机扰动二阶贝塞尔滑动 `swipeWithBezier`。

---

## 2. 屏幕采集与零拷贝帧池（`ScreenShot.java` + `screen_frame_store.h`）

1. **主屏采集（`displayId = 0`）**：
   - **Android 14+ (API >= 34)**：通过主线程 Handler 调用 `DisplayManager.createVirtualDisplay("AutoGoScreenCapture", w, h, 0, imageReader.getSurface())`（`ImageReader` `maxImages=3`, `RGBA_8888`）。
   - **Android 9~13 (API 28~33) 或 arm64**：优先 `SurfaceControl.createDisplay("AutoGoScreenCapture", false)` + Transaction 绑定 `ImageReader`；异常时自动回退 `DisplayManager.createVirtualDisplay`。
   - **Android < 28 非 arm64**：30ms 轮询 `SurfaceControl.screenshot`（API 25 模拟器走 `LegacyOwnedSurfaces.capture`）→ 按旋转修正 → `GoJni.ProcessBitmap`。
   - **分辨率/旋转监听**：200ms 周期检查 `dm.getDisplayInfo(0)` 宽高变化或 `captureRestartRequested` 标记，动态 `ReleaseCaptureFrame(0)` 并重建 `ImageReader` + `VirtualDisplay`。
2. **副屏采集（`displayId > 0`）**：
   - `VirtualDisplayManager` 创建的 `ImageReader` 回调直接走 `ScreenShot.processImage(reader, displayId)` → `GoJni.ProcessImageReader(displayId, reader)`，进入同一套 16 桶 `screen_frame_store.h` 帧池！
3. **自愈与性能优化**：
   - Go 侧持缓存与 `sequence`，帧未变化返回 `AG_UNCHANGED` 零拷贝复用；
   - 主屏连续 3 帧 `(10,10)` Alpha==0 → `AG_RESTART` 自动触发 `ScreenShot.restartCapture()`；
   - 三星 Z Fold2/Fold3 5 秒停帧自动重建。

---

## 3. H.264 视频推流与系统音频采集

- **H.264 编码（`H264Server.java` + `CallbackSurfaceEncoder.java` + `GoJni.ProcessH264Stream`）**：
  - 复用 `scrcpy` 的 `SurfaceCapture` + `MediaCodec` 硬件 AVC 编码器，支持按 `displayId` 独立启停（`startEncoding(id)` / `stopEncoding(id)`）及动态配置分辨率/码率/帧率（`setEncoderParams(res, bitrate, fps)`）；
  - 编码输出经 `GoJni.ProcessH264Stream(displayId, byte[])` → Go `WriteH264Stream`。
- **系统音频采集（`AudioServer.java` + `AudioDirectCapture.java` + `CallbackAudioEncoder.java` + `GoJni.ProcessAudioStream`）**：
  - 复用 `scrcpy` 的 `AudioDirectCapture`（兼容 API < 30 / == 30 / >= 31 三种隐藏 `AudioRecord` 构造方式，捕获系统播放音频 `REMOTE_SUBMIX` / `PLAYBACK`）；
  - 编码为 AAC 包，携带 `pts` 与 `isConfig` 标志经 `GoJni.ProcessAudioStream(bytes, pts, isConfig)` → Go `WriteAudioStream`。

---

## 4. 文本输入体系（`ime` 三层方案）

AutoGo 2.0.9 在 `core/ime_android.go` + `ime_keyboard_android.go` + `ime_keyboard_broadcast_android.go` + `KeyTextInput.java` 提供了完整输入体系：
1. **剪贴板直写 + 粘贴**：经 `FakeContext` 包装的 `ClipboardManager`（含三星 `semclipboard`）读写剪贴板；
2. **宿主内置输入法（`com.auto.go.IME`）**：通过广播向 APK 壳的自定义 IME 发送 UTF-8 文本（支持任意中文/Emoji，不污染剪贴板）；
3. **物理键码逐字输入（`KeyTextInput.java`）**：通过 `InputManager` 注入 `KeyEvent`（支持指定 `displayId` 副屏输入）。
