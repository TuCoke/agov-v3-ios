---
name: compat-first-requirement
description: "云控项目硬性约束——必须跨手机型号/ROM与跨环境兼容,不能只在本机能跑"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-18T11:11:15.450Z
---

云控/投屏项目(E:\Code\autogov1)的**硬性要求**:方案必须**跨不同手机型号/厂商 ROM(小米 HyperOS 等)、不同 Android 版本、不同分辨率**,以及**跨不同运行环境(不同 PC、adb 路径/版本、网络)**都能正常工作。

**Why:** 用户明确说过"在我们这里可以正常但在别的地方就不正常那就很难了"——只做到本机可跑没有价值,产品要在客户各种设备/环境落地。

**How to apply:**
- 每台设备启动时做能力自检(screenrecord/h264 支持、size 支持、input 注入是否被 ROM 拦),不支持就降级而非崩溃。
- 视频引擎优先用 **scrcpy-server**(已在海量机型验证过设备兼容:编码器怪癖、旋转、尺寸协商、注入权限如小米 INJECT_EVENTS),而不是自研 screenrecord DIY。
- 坐标一律归一化 0..1(已做),跨分辨率的关键。
- adb 路径自动探测 + 处理 adb server 版本冲突(曾遇到 v36 vs v41)。
- 多设备:枚举 adb devices 每台一个桥,支持热插拔。
- 相关:[[autogo-core-video-disabled]]
