# 抖音副屏黑屏：2026-12-08 实测

设备：iPhone12,1 / iOS 16.5.1，USB，通过自有 Go CLI 及自有源码构建程序测试，未使用 AutoGo 二进制运行脚本。

## 结果

- 原脚本已真实运行，预览显示黑色。主屏截图正常；副屏取帧返回 HTTP 503。
- 旧抖音 PID 5616；FrontBoard 返回正常展示区域 414×896 点，预览已经挂入窗口，但 contextId=0，clientSettings.layers 为空。问题发生在 App 场景来源，不能再归因于容器尺寸。
- `app.ForceStop` 后仍返回同一个 PID，所以该系统 API 调用不能当作进程已退出的证据。
- 独立冷启动测试中，根据 RBS 的抖音 bundle 身份解析 PID，仅针对该 PID 发送一次结束信号，并确认退出。没有把这个逻辑写入用户项目默认示例或 SDK 的 LaunchApp。
- 随后创建新副屏，抖音新 PID=22824，contextId=907206326，clientSettings.layers 已非空。副屏原始帧和手机主屏上的原生预览都出现实际抖音视频内容。
- 预览保持运行，未主动关闭。用户原项目继续保持自动手势关闭。
- 间隔取副屏原始截图，内容哈希不同，确认画面仍在更新；不是只保留一张启动图。

## 代码修补

修正私有诊断的布尔值：原生输出使用明确 JSON boolean，Go 兼容旧宿主的 0/1。相关 internal/vdisplayhost 单元测试通过。

保留此前的异步布局和有限重试，但这些不能被标记为解决了本次场景接管缺口。

## 尚未完成

当前证据仅证明冷启动路径可以显示抖音。免重启接管已经打开的抖音页面仍未通过；不能用一次定向结束目标进程的结果冒充免重启接管成功。ForceStop 的系统调用回执与真实进程退出也仍需对齐。

## IDEA 启动流程修补

`app.stop` 在 root 脚本进程中改为根据 bundle 身份查询当前 PID、定向终止并等待退出；拒绝无效 PID 和当前脚本 PID，最多等待三秒，等待不占用 UIKit 主线程。非 root 系统接口只返回 submitted，不再假称已确认退出。公开 ForceStop 签名不变。

用户项目 main.go 增加明确的 `restartTargetBeforePreview=true`，在创建副屏前调用 ForceStop。它会中断抖音当前页面，这是已验证冷启动模式，关闭该开关不会终止目标进程，但不能保证已有进程接管成功。原生改动已同步到当前便携版 platform/ios/sdk/core/app_ios.m；不需要把原生实现复制到项目公开 sdk 目录。

当前 main.go 已成功编译；第一次复测遇到设备息屏，按示例约定正常退出。随后使用带既有唤醒步骤的独立诊断项目复测公开 ForceStop，不再调用实验用的定向终止函数。该过程不等同于 GUI 按钮已验收。

公开 SDK 复测结果：ForceStop 后目标抖音变为新 PID 22962，contextId=2502154248；预览后的副屏截图保存成功，预览保持运行。截图 `public-sdk-preview.png`。这验证了正式 ForceStop → Create → LaunchApp → ShowPreviewWindow 的冷启动路径，仍不声称免重启接管已完成。

本地证据在忽略的 `out/ios/black-screen-live-20261208`：`current-main.png` 为黑屏，`cold-display-0.png` 为主屏原生预览，`cold-display-1.png` 为副屏原始帧，`cold-result.log` 为聚焦日志。独立测试源码在该目录的 `cold-script`，用户原项目不包含定向终止测试。
