# AutoGo 2.0.9 iOS 副屏实现对照

目标是在主屏保留当前 App，让已有的微信会话出现在副屏，并让点击和滑动只作用于该会话。以下记录截至 2026-12-07。原版公开接口及客户端源码说明了请求怎样抵达宿主；宿主取得外部 App 活动场景的具体实现及其在本机上的效果仍待确认。

## 从脚本到宿主

| 操作 | 原版源码能确认的行为 | v3 对应位置 |
| --- | --- | --- |
| 创建 | iOS 使用宽、高创建副屏，成功后返回正数 `displayId`。DPI 参数用于保持跨平台签名。 | [公开包](sdk/vdisplay/vdisplay.go)、[宿主客户端](sdk/internal/vdisplayhost/client_ios.go) |
| 启动 | 正数 ID 走宿主的 `launch` 请求，同时传入 `bundleId` 和 `displayId`。成功回执本身不携带原进程连续性或画面证明。 | [客户端 AppLaunch](sdk/internal/vdisplayhost/client_ios.go)、[宿主 launch 分支](runtime/app/display_host.m) |
| 取帧 | 客户端用 `capture-target` 查询场景、上下文、连接代次和几何信息。直接渲染前后分别查询目标；两次结果不一致就丢弃该帧。另有显式请求宿主快照的路径。 | [直接采集](sdk/internal/vdisplayhost/direct.go)、[图像缓存与回退](sdk/images/images.go) |
| 脚本触摸 | 按下、移动和抬起都经 `motionTouch`。正数 ID 走宿主 `touch` 请求，参数包含目标屏、手指、动作及坐标。 | [触摸请求](sdk/internal/vdisplayhost/client_ios.go)、[宿主处理](runtime/app/display_host.m) |
| 预览回调 | 回调报告来源屏、动作及坐标。收到回调只能证明预览观察到手势；要确认目标消费了手势，还要观察目标页面发生了预期变化。 | [预览坐标换算](sdk/internal/vdisplayhost/preview_ios.m)、[跨进程预览](runtime/app/group_client.m) |

原版复查入口：更新包中的 `autogo-docs/sdk/vdisplay.md`；2.0.9 参考源码中的 `vdisplay/vdisplay.go`、`core/core_ios.go`（`AppLaunch`、`motionTouch`）、`core/vdisplay_ios.go`（`vdisplayRequest`、`CaptureVirtualScreen`）和 `core/ios/STKit.h`。头文件描述宿主通信契约。它不足以说明宿主是否复用了微信原来的窗口或进程。

## 当前自有实现的边界

### Android 和 iOS 的触摸后端

2.0.9 的 Android 参考源码在 `core/core_android.go` 中选择输入后端。对支持的 ARM64 系统，主屏初始化成功才使用 Linux `uinput`；创建副屏时还会按新 ID 尝试初始化，失败则保留该屏的 Java 路径。v3 的 [Android 原生输入](../android/sdk/motion/native_android.go) 当前初始化主屏，不能把这套主屏设备直接当作副屏设备。Android 后续对齐时，应验证目标副屏的绑定、销毁时的释放和失败时的按屏回退。

同一参考版本的 `core/core_ios.go` 中，主屏调用 `BridgeTouchDownFinger` 等原生入口，副屏向宿主发送带 `displayId` 的 `touch` 请求。该 iOS 调用链没有使用 Linux `uinput`。微信副屏未能启动发生在 `launch` 阶段，更换触摸后端不会补上场景来源。

v3 宿主的 `launch` 分支检查目标是否为宿主自己的 Bundle ID，再通过视图工厂取得内容。删除 Bundle ID 检查也不会让视图工厂取得微信的页面。v3 的跨进程预览可以校验帧所属的屏，并将该帧的场景标识带回触摸请求；这是自有实现，用于阻止页面切换后旧手势点到新页面。

## 真机记录及后续判定

| 对象 | 已观察到的结果 |
| --- | --- |
| v3 1.7（build 17） | iOS 16.5.1 上，自有页面副屏创建、点击、滚动和 H.264 回传通过。微信已在设备进程列表中，SDK 创建副屏成功，但对 `com.tencent.xin` 的 `LaunchApp` 回执为 `false`。没有向微信发送手势。 |
| AutoGo 原版 | 使用 2.0.9 CLI 构建并安装，宿主界面自身显示 2.0.6。确认宿主进程启动，但未取得对照脚本的开始或启动回执。原版 CLI 的 `devices` 返回空列表。微信副屏行为尚无原版真机结论。 |

下次原版脚本可运行时，应在微信内预先停在可辨认且无敏感内容的页面，记下页面状态，再把主屏留在另一个可辨认的 App。依次记录副屏 ID、启动回执、第一张副屏原始帧、一次无副作用点击后的页面变化和一次滑动后的滚动位置。操作时同时观察主屏是否出现微信或跟随滚动；只有前后两张主屏截图不能排除中途抢焦。能读取 PID 时，前后 PID 和页面状态一起记录；无法读取 PID 时，进程是否重启应记为未知。任一步没有观测到，就保留该步的实际结果。
