---
name: autogo-core-video-disabled
description: "AutoGo 1.16.2 作者关闭了 core 的 H.264 视频流,已改用 adb/scrcpy 路线"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-18T11:11:29.207Z
---

AutoGo **1.16.2** 版本作者**关闭了 `core` 包的 H.264 编码/视频流**能力,基于 AutoGo core 的投屏在新版不可用。

**Why:** 用户升级后发现"新版本不支持视频流了,作者给关掉了",导致原先 `android-agent`(AutoGo core → WS)的投屏方案失效。

**How to apply:**
- 设备端引擎不再依赖 AutoGo core。改用**免无障碍**的方案:先用 adb `screenrecord`(H.264)+`input` 注入([[compat-first-requirement]] 里的 `adbagent`,PC 侧 adb 桥,高延迟~1-2s 仅验证用),最终目标换 **scrcpy-server**(低延迟、跨机型兼容)。
- 用户已明确:**不要 WebRTC、不要无障碍**;传输用 **WebSocket + frp**;要能自动化执行动作。
- 保留复用:autogov1/server(WS 中转)、网页(WebCodecs 解 H.264)、frp 配置、归一化坐标协议。
- 1.16.2 里 `ime.InputText` 签名变为 `(text)`;`core` 若保留桩,回调/编码带 `displayId` 参数。
