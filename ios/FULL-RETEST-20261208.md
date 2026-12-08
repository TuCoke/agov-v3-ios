# iOS 真机回归记录（2026-12-08）

后续针对原生计算器冷启动黑屏的修复与真实输入验收见 [初始化修复记录](VDISPLAY-initialization-fix-20261208.md)。下面保留本轮历史结果，其中 `cross-app` 指已有 App 的无重启接管，不因冷启动修复而改成通过。

设备：iPhone12,1 / iOS 16.5.1，通过 USB 运行自有 CLI 和本项目源码。目标应用使用系统计算器。未更新或重新安装 IPA；测试的是重新编译上传的脚本运行程序。

## 汇总

36 项：31 PASS、1 FAIL、2 SKIP、1 PREVIEW_OPEN、1 DIAGNOSTIC，ERROR 和 INCONCLUSIVE 均为 0。

通过的场景：core、app、device、files、https、storages、system、utils、resource、dotocr、opencv、ppocr-v2、ppocr-v5、yolo、apkctl、console、hud、imgui、media、webui、vdisplay、images、uiacc、motion、ime、main-images、h264、h264-vdisplay、live-h264、live-vdisplay、preview-touch。

| 关键项目 | 真实证据与范围 |
| --- | --- |
| PPOCR v2/v5 | 两种模型均实际识别测试图片中的 HELLO123 |
| YOLO | 合成 NCNN 测试模型的推理与结果解码，命中预定检测；不是实际目标识别准确率测试 |
| OpenCV | 矩阵、克隆、翻转、阈值、反色、缩放断言通过 |
| 主屏截图 | SDK 取得非均匀实际图像，保存原始截图 |
| 节点与手势 | 副屏测试页查找、层级、节点编辑、点击和滑动断言通过；另有前一轮系统计算器原生 AX 节点点击验收 |
| ImGui | 实际 Metal 帧回调和控件布局断言通过，未逐个验证全部 ImGui 对外方法 |
| 主屏 H.264 到电脑 | 接收 374 包、371556 字节，浏览器实际解码 364 帧；保存解码图片和原始码流 |
| 副屏 H.264 到电脑 | 接收 375 包、23200 字节，实际解码 360 帧 |
| 副屏视频输入 | displayId=1 的测试页计数从 zero 变为 one，主屏计算器保持为 7 |
| 浮窗物理触摸回调 | 经主屏真实输入链发送 down/move/move/up，副屏收到 [153 123 0 1] → [153 67 1 1]；未直接伪造回调 |
| media | 本轮只断言缺失音频文件返回错误，不代表音频播放、录音或全部媒体方法通过 |

## 未通过与跳过

- **FAIL cross-app**：计算器 PID 24349 保留，副屏场景请求成功，但 render context=0，无有效画面；不能称为已有 App 的无重启接管。
- **PREVIEW_OPEN frontboard-preview**：只说明预览窗口打开，不作为真实 App 画面和操作通过。
- **SKIP plugin、rhino**：公开说明为 Android 专属；iOS JavaScript 通过 apkctl 测试。
- **DIAGNOSTIC wake**：观察到 screenOn=true、unlocked=true，不是一个 SDK 包的完整功能验收。

## 覆盖边界

逐方法执行记录由 Go 运行覆盖率生成，包含内部调用，不等同于每个方法的参数、返回值和全部分支都已断言。

当前公开 Go 函数/方法声明共 6369 项，均能映射到运行源码；绝大部分为 ImGui（5612 项）和 OpenCV（425 项）。实际命中与未命中数量以证据中的 `sdk-api-results.csv` 为准，未执行项明确标为 `no execution recorded`。不能据本轮 31 个场景通过宣称整个 SDK 的所有 API 已逐项测试。

本轮执行记录：179 项有命中，6190 项没有执行记录；结构体字段、常量和别名继承方法不在此函数覆盖统计内。

节点/输入/截图等副屏功能多数使用我们自己的 UIKit 测试页验证，与跨 App 原场景接管分开。未验证无线网络、WAN、其他 iPhone/iOS 版本，也未执行卸载应用、清除用户 App 数据、重启脚本等会中断验收的操作。

## 证据

本机目录：`out/ios/full-retest-20261208/`。

- `results.md`、`results.json`：逐场景结果。
- `sdk-api-results.csv`：逐方法执行记录；`sdk-package-coverage.txt`：Go 包语句覆盖率。
- `live-h264/decoded-frame.png`、`live-vdisplay/decoded-frame.png`：真实解码图像；同目录 `received.h264` 为原始视频。
- `preview-touch-primary.png`、`preview-touch-driver-status.json`：浮窗位置和实际手势回执。
- 各项目录 `device.log`：设备日志。

测试程序的 system 分支原已存在，但 CLI 默认清单漏掉该项；本轮补入默认清单后，复用同一验收二进制补测并合并结果。没有更改 SDK 对外 API 或降低测试断言。

## 提交后接管故障复核（2026-12-08）

用本项目 CLI 编译独立 Objective-C/Go 诊断脚本，通过 USB 在同一台 iPhone 上执行。没有安装其他 IPA，也没有终止计算器进程。

- 运行时确认 `FBSceneManager` 有 `enumerateScenesWithBlock:`、`sceneWithIdentifier:` 等接口；但本宿主枚举没有返回 SpringBoard 持有的计算器原场景。这不能据此判断系统内不存在该场景。
- 第一次复测主屏启动返回 false，随后确认手机已锁屏。调用正常唤醒和无密码上滑后，`IsScreenUnlock()` 从 false 变为 true，主屏计算器启动返回 true。
- 已解锁时，原 UUID 场景路径仍连续五次没有原始帧，计算器 PID 24349 保留、contextId=0。
- 另做默认场景标识 `sceneID:com.apple.calculator-default` 对照；确认手机已解锁、主屏启动成功后，仍连续五次无帧、同一 PID、contextId=0。故不能将该标识替换作为已验证修复。实验性源码改动已撤回。
- 测试脚本执行结束后销毁自己创建的预览和副屏；没有强停目标 App。

结论：真实缺口仍为取得既有场景的所有权及其迁移/恢复，不能靠改场景字符串、显示空预览或重启目标宣称实现了无重启接管。本轮没有完成该功能修复。

本机诊断证据：`out/ios/scene-ownership-probe-20261208/device.log`、`wake-check.log`、`default-unlocked.log`。其中默认标识首次在锁屏时的测试不作为功能结论。
