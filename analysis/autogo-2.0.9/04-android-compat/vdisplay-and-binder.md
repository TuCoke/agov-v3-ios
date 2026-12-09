# 04-3. Android 虚拟副屏、Root→Shell 降权 Binder 服务与任务交接

本章拆解 AutoGo 2.0.9 在 Android 上实现**稳定后台副屏、无重启接管已运行 App、多屏隔离输入法、副屏静音与安全退出归还**的全套机制。这是 AutoGo 2.0.9 相比我们 v3 当前实现领先最明显的部分。

---

## 1. Root 进程降权到 Shell (`uid=2000`) 托管虚拟屏的完整机制

### 为什么必须降权？
在 Android 14+ 设备上，如果脚本以 `root (uid=0)` 身份直接调用 `DisplayManager.createVirtualDisplay`、`cmd companiondevice` 或 `IVirtualDeviceManager`，系统会因调用方 UID 与 `com.android.shell (uid=2000)` 不一致而拒绝或导致权限检查失败。

### AutoGo 2.0.9 的双进程 Binder 架构
涉及 4 个文件协同：`jni_.c` (L20-124) + `VirtualDisplayServiceClient.java` + `com/autogo/binder/Main.java` + `AutoGoService.java`：

```text
Root 主进程 (uid=0, com.autogo.server.Main)
  │  1. 启动预热或首次创建副屏：VirtualDisplayServiceClient.getOrStart()
  │     生成唯一服务名："autogo-vdisplay-<pid>-<nanoHex>"
  │  2. 调 native GoJni.startVirtualDisplayService(serviceName, dexPath)
  ▼
C 层安全降权 fork (jni_.c)
  │  • 创建临时目录 /data/local/tmp/autogo-vdisplay-XXXXXX，复制 classes.dex
  │  • fchown(2000, 2000) + fchmod(0444)，目录 chown(2000, 2000) chmod(0700)
  │    （确保即使 root 主进程被 SIGKILL，shell 子进程也有权清理自己的临时目录！）
  │  • pipe2(owner, O_CLOEXEC)：把写端留在 root 进程，读端 dup2 到子进程 STDIN
  │  • fork() 后在子进程里用原始 Linux syscall 降权（避开 libc 多线程凭证传播死锁）：
  │      syscall(SYS_setgroups, 0, NULL)
  │      syscall(SYS_setresgid, 2000, 2000, 2000)
  │      syscall(SYS_setresuid, 2000, 2000, 2000)
  │  • execve("/system/bin/app_process64", ["-Djava.class.path=<dex>", "/", "com.autogo.binder.Main", serviceName, dexPath])
  ▼
Shell 子进程 (uid=2000, com.autogo.binder.Main)
  │  • 注册 Binder 服务 ServiceManager.addService(serviceName, AutoGoService.getService())
  │  • 后台线程阻塞读 STDIN (owner pipe) → 一旦读到 EOF（主进程崩溃或退出）立刻销毁全部虚拟屏、删除临时 DEX 并退出！
  ▼
Root 主进程通过 ServiceManager.checkService(serviceName) 轮询连接（10s 超时）
  • 校验 IAutoGoService.Version() == "3.0-vdisplay"
  • 通过 Binder IPC 远程调用：vdisplayCreate(w, h, dpi) / vdisplayDestroy(id) / startApp(pkg, id)
```

---

## 2. 虚拟屏创建、IME 策略与多版本 Flags（`VirtualDisplayManager.java`）

1. **按 API 精确设置 Flags**：
   - API 29~32：`0xC9` (`201`)
   - API 33：`0x3CC9` (`15561`)
   - API 34+：`0xFCC9` (`64713`)
2. **ImageReader 配置**：`ImageReader.newInstance(w, h, PixelFormat.RGBA_8888 (1), maxImages=2)`，配合独立 `HandlerThread("ImageReaderThread")`。
3. **输入法就地弹出**：创建成功后立即调用 `ServiceManager.getWindowManager().setDisplayImePolicy(displayId, 0)`（`DISPLAY_IME_POLICY_LOCAL`），避免在副屏点输入框时键盘弹到主屏干扰操作。
4. **生命周期钩子**：
   - `Main.java` 注册 JVM ShutdownHook `Utils.vdisplayDestroyAll()`；
   - `export_.go` 在 `SIGTERM`/`SIGINT` 和 `main()` 正常结束时均优先调用 `core.VdisplayDestroy(-1)`，确保**先归还任务再销毁虚拟屏，再释放 uinput**。

---

## 3. Android 14+ 原生虚拟触摸屏 + 无重启任务交接（`DisplayHandoff.java` + `RuntimeTaskState.java`）

这是 AutoGo 2.0.9 在 Android 14+ 上最精妙的工程设计之一：

### 3.1 准备阶段（`DisplayHandoff.prepare`）
1. 获取当前用户 `am get-current-user`；
2. 生成随机本地管理 MAC 地址（`02:XX:XX:XX:XX:XX`），执行：
   ```sh
   cmd companiondevice associate <user> com.android.shell <mac> android.app.role.COMPANION_DEVICE_APP_STREAMING
   ```
   并从 `cmd companiondevice list <user>` 解析出 `associationId`；
3. 反射获取 `IVirtualDeviceManager`（系统服务 `"virtualdevice"`），调用 `createVirtualDevice(associationId, VirtualDeviceParams("AutoGoDisplay-<id>"))`；
4. 调用 `createVirtualTouchscreen(VirtualTouchscreenConfig(w, h, associatedDisplayId=id, vendorId=0x1234, productId=1))` —— **直接为该虚拟屏注册系统级虚拟触摸屏**！
5. 执行一次 `virtualDisplay.resize(w, h, dpi+1)` → 休眠 500ms → `resize(w, h, dpi)` → 休眠 500ms，强制刷新系统显示管线。

### 3.2 无重启迁移已运行 App（`DisplayHandoff.launch(pkg)`）
1. **兼容性标志开启（免杀进程）**：
   - 通过 `dumpsys platform_compat` 与 `IPlatformCompat` 检查 `ChangeId = 181136395`（`FORCE_NON_RESIZE_APP` / 窗口适配变更），若尚未覆盖则执行：
     `am compat enable --no-kill 181136395 <pkg>`（记录引用计数，释放时用 `am compat reset --no-kill 181136395 <pkg>` 复原，**不破坏用户原有手动配置**）；
2. **探测任务栈**：解析 `am stack list`（`RuntimeTaskState.findTask`）：
   - 已在本副屏 → 直接返回成功；
   - 已在其他副屏 → 报错拒绝抢占；
   - 在主屏 (display 0) → 查 `dumpsys activity activities <pkg>` 验证 Activity 兼容性（`dpi`、`smallestDp`），若兼容则执行：
     `am display move-stack <rootTaskId> <displayId>` 并二次校验确认已迁入；
   - 否则走 `Device.startApp(pkg, displayId, true)` 直接在目标副屏冷启动。
3. **销毁归还（`release()`）**：销毁虚拟屏前把运行在副屏的 Task 迁回主屏或安全释放、关闭 `VirtualTouchscreen` & `VirtualDevice`、解绑 `companiondevice`、还原 `am compat`。

---

## 4. 副屏音频静音与预览（`DirectAudioMute.java` + `NativePreview.java`）

- **`DirectAudioMute.java`**：针对使用 **AAudio (`PLAYER_AAUDIO == 13`)** 的游戏/视频 App，通过 `FakeContext` 获取 `AudioManager.getActivePlaybackConfigurations()`，过滤目标 App 的 `clientUid`（`uid % 100000 >= 10000`），反射调用 `getPlayerProxy().setVolume(0.0f)` 单独将副屏内运行的 App 静音；退出或 App 离开副屏时自动恢复 `setVolume(1.0f)`！
- **`NativePreview.java` + `PreviewGeometry.java` + `PreviewAudio.java`**：负责副屏小窗预览、最大化/刘海屏适配、手势拖动缩放以及将手动触摸事件通过 `GoJni.VdisplayPreviewEvent(displayId, action, x, y)` 回传 Go。
