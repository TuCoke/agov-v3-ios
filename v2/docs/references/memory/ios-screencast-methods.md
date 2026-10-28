---
name: ios-screencast-methods
description: iOS免越狱投屏方案全景(拆EasyClick实证):实时流=ReplayKit广播扩展(1-60fps),单帧=WDA截图,兜底=快捷指令/CoreMediaIO;对比Ailin越权直读framebuffer
metadata:
  type: reference
---

iOS 免越狱**投屏/截图没有单一方案**,是"按场景/版本拼"。拆 EasyClick(ieasyclick.com,"ec")文档实证——它的 `image` 函数列表直接暴露了底层。想做我们自己的 iOS 投屏就照这个选。

**四种画面来源(EasyClick 实证)**:
| 方法 | 底层 | 帧率 | 前提 |
|---|---|---|---|
| **实时投屏(主力)** | **ReplayKit 广播上传扩展**(Broadcast Upload Extension) | **1~60fps 可配** | 系统录屏权限+广播扩展 |
| **代理模式单帧截图** `captureFullScreen()` | **WDA/XCUITest 截图**(`XCUIScreen.screenshot`) | 拉取式、单帧、慢 | 代理IPA(WDA)运行中(`isServiceOk/startEnv`) |
| **快捷指令截图** | iOS Shortcuts 截屏 + **HTTP 回传** | 很慢 | 绑快捷指令,**不装 App**(BLE/OTG 的 `captureFullScreenNoAuto` 走这类) |
| **USB 中控投屏** | 大概率 **CoreMediaIO/QuickTime over USB** | 低延迟 | USB 连电脑,设备不装 App |

**关键认知**:
- **实时视频流唯一免越狱正道 = ReplayKit 广播扩展** —— 苹果给游戏直播留的口子,开一次广播,扩展持续收到**整屏(含别的 App)的 `CMSampleBuffer`**,系统级、跨 App、合规。代价:要"开始广播"这一下(可用 `RPSystemBroadcastPickerView` 自动点)、是整屏。
- **单帧找图/OCR 走 WDA 截图**(和实时流是两条路)。代理IPA=WDA(XCUITest runner),跑起来手机显示 **"Automation Running"**;**代理IPA 不能个人免费证书签,必须企业/开发者证书**(XCUITest 要真证书)。

**三种"投屏"横向对比**:
- **EasyClick(合规)= ReplayKit 录屏广播**(官方口子)。
- **Ailin/我们同源(灰色)= `CARenderServer→IOSurface` 直读 framebuffer**(私有API越权,能截受保护内容,见 [[ailin-ios-teardown]])。
- **我们安卓现状 = 虚拟屏+MediaCodec 硬编**(和 ReplayKit 同思路,都是走系统录屏通道编码成流,见 [[video-capture-todo]])。

**对我们做 iOS 投屏的启示**:免越狱要接进现有视频通道 → **ReplayKit 广播扩展→H.264→推现有 WS**,和安卓链路对得上,最稳最合规;只有走 Ailin 纯云 IOKit 路才用 `CARenderServer→IOSurface`(不用开广播、不用电脑,但越权)。控制侧(点击/免越狱原理)见 [[ios-agent-guide]],现状搁置=缺真机见 [[ios-agent-plan]]。
