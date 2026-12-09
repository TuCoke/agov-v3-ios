# 04-2. 多厂商 ROM、折叠屏、模拟器与云手机兼容策略清单

本章汇总 AutoGo 2.0.9 源码与反编译 Java 中**所有针对具体品牌、机型、模拟器及云手机环境的特殊处理**。这些都是在海量真机踩坑后沉淀下来的硬经验，复刻时必须逐条保留并做成可配置/可测试的策略表。

---

## 1. 厂商 ROM 与特定机型兼容表

| 目标设备 / ROM | 证据位置 | 问题根因 | AutoGo 2.0.9 处理策略 |
|---|---|---|---|
| **三星 OneUI**（全局） | `FakeContext.java` L117 | 三星把系统剪贴板拆成了专属服务 `semclipboard`，`app_process` 下 `mContext` 缺失导致读写崩溃或权限拒绝 | `FakeContext.getSystemService` 拦截 `"clipboard"`、**`"semclipboard"`**、`"activity"`，反射把服务内部 `mContext` 替换为 `FakeContext` |
| **三星折叠屏 Galaxy Z Fold2 / Fold3** (`SM-F916` / `SM-F926`) | `ScreenShot.java` L41, L65-73 | 折叠/展开切换或息屏后 `ImageReader` 回调偶发静默停帧（不报错但永远不吐新帧） | `ENABLE_AUTO_REBUILD = Build.MODEL.contains("SM-F926") \|\| Build.MODEL.contains("SM-F916")`；主循环监测若超过 **5000ms** 无新帧到达，自动 `recreateVirtualDisplay` |
| **荣耀 Honor (Android 14+)** | `Device.java` L212 | 荣耀 Android 14 (MagicOS) 保留了非标准 `SurfaceControl.getBuildInDisplay`（注意拼写 `BuildIn`）而非标准 `DisplayControl` | `if (SDK_INT >= 34 && Build.BRAND.equalsIgnoreCase("honor") && SurfaceControl.hasGetBuildInDisplayMethod())` 走荣耀专属取屏令牌分支 |
| **文石 ONYX 墨水屏** | `Workarounds.java` L59 | 在 ONYX 设备上填充 `ActivityThread.mBoundApplication` 会触发系统框架异常 | `if (!Build.BRAND.equalsIgnoreCase("ONYX")) fillAppInfo();` |
| **OPPO / 一加 / 真我 (ColorOS / Android 16+)** | `Workarounds.java` L110-128 | Android 16 起 OPLUS 扩展把部分 UI 共享库预加载放进了 `ZygoteInitExtImpl`，直接跑 `app_process` 建原生窗口会 `UnsatisfiedLinkError` | API >= 36 且 uid 0/2000 时，反射调用 `com.android.internal.os.ZygoteInitExtImpl.hookPreloadSharedLibraries()` |
| **vivo / OriginOS & 小米 / MIUI** | v3 `Utils.java` L128-135 + `FakeContext.java` | 1. vivo 的 `VPerformance`/`VivoDisplayFrozenChecker`、`native_perf_lock` 以及 MIUI/OPLUS 私有框架类在 `app_process` 下可能抛 `UnsatisfiedLinkError`；<br>2. MIUI 下 `am`/`shell` 改音量或注入常被拦截 | 1. 通过 `FakeContext` 伪装 `com.android.shell` 走系统框架 API（`AudioManager`/`InputManager`）；<br>2. 捕获并隔离厂商私有 Perf/UI Hook 的链接异常不让主进程崩溃 |
| **全机型主屏黑帧/全透明自愈** | `screen_frame_store.h` L87-90 | 部分 ROM 锁屏/旋转后 `SurfaceControl` 持续吐出全 0 透明像素帧 | Native 层 `ag_pull_frame` 检测主屏 `(10,10)` 像素 Alpha==0，连续 3 次返回 `AG_RESTART`，触发 Java 重建 `ScreenShot` |

---

## 2. x86 / x86_64 模拟器专项兼容（MuMu / 雷电 / 夜神等）

1. **截屏排除自身悬浮窗（`WindowCapturePolicy.java`）**：
   - **API 28~33 + `x86`/`x86_64`**：动态代理 `WindowManager`，在 `addView`/`updateViewLayout` 时自动给脚本的 `type 2000~2999` 悬浮窗加上 `PRIVATE_FLAG_IS_ROUNDED_CORNERS_OVERLAY`（截屏自动跳过圆角覆盖层，完美避免找图/OCR 识别到自己的 HUD/ImGui/预览窗！）。
   - **API 25 (Android 7.1) + `x86`/`x86_64`**：将自身悬浮窗强设为 `type = 2018` 并由 `LegacyOwnedSurfaces` 维护，截屏走层带裁剪。
2. **老旧 x86 模拟器截屏兜底（`ScreenShot.java` L48, L77-96）**：
   - 仅当 `SDK_INT < 28 && !arm64-v8a` 时，不建虚拟显示，改为 30ms 轮询 `captureLegacyBitmap` + 旋转修正 + `GoJni.ProcessBitmap(0, bmp)`。
3. **MuMu 模拟器虚拟屏触摸防崩（2.0.9 Changelog 第 3 条 + `touch.h`）**：
   - 虚拟屏注入优先检测 `uinput` 与 `TouchDisplayBridge`（`InputManagerGlobal.addUniqueIdAssociationByPort`）是否真正绑定成功（检查 `deviceDisplay(name) == displayId`）；若模拟器内核无 `/dev/uinput` 或未绑定到目标虚拟屏，安全回退 Java `InputManager.injectInputEvent` + `setDisplayId`，且在 `uinput` 坐标换算时校验 `logicalFrame`/`physicalFrame` 避免越界或除零崩溃。

---

## 3. 云手机专属兼容（`Release/cloud17_policy.h` — Android 17 `xu_daemon` 域）

AutoGo 2.0.9 在 C 启动器 `main.c` 中内嵌了一套极其严谨的云手机 SELinux 最小权限补丁（`autogo_cloud17_prepare()`），用于解决特定云手机在 Android 17 下 `SurfaceFlinger` 无法与 `xu_daemon` 域进程进行图形/BLAST FD 通信的问题：

- **精准命中条件**（四重校验，普通手机直接 0 开销跳过）：
  1. `ro.build.version.sdk == "37"`
  2. `getuid() == 0 && geteuid() == 0`
  3. `/proc/self/attr/current == "u:r:xu_daemon:s0"`
  4. 查询 `/sys/fs/selinux/access` 确认 `u:r:surfaceflinger:s0 -> u:r:xu_daemon:s0` 缺少以下 3 项权限之一：`fd:use`、`unix_stream_socket:read`、`unix_stream_socket:write`。
- **安全事务执行流程**：
  1. 校验 `/data/local/.autogo-cloud17-policy` 目录与锁文件属主为 `uid=0` 且无组/其他读写位（`!(mode & 0077)`、`O_NOFOLLOW` 防符号链接攻击），`flock` 加排他锁并双重检查 `cloud17_ready()`；
  2. 读取 `/sys/fs/selinux/policy` 备份至 `before.policy`；
  3. 释放临时策略编辑器（`magiskpolicy`），**仅增量添加最小 2 条规则**：
     - `allow surfaceflinger xu_daemon fd use`
     - `allow surfaceflinger xu_daemon unix_stream_socket { read write }`
  4. 加载前再次比对当前内核策略与 `before.policy` 字节一致（`memcmp`，防并发覆盖其他策略更新），写入 `/sys/fs/selinux/load`；
  5. 立刻 `unlink` 临时工具，验证 `cloud17_ready() == 1`；全程**不切 UID、不切 SELinux 域、不关闭 Enforcing**。

> **复刻建议**：这套“精准命中 + 只读检测 + 幂等事务 + 不关 Enforcing”的工程思维非常适合直接沿用到我们自己的云机适配框架中。
