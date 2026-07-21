---
name: adb-must-use-nox
description: "本机必须统一用 Nox 的 adb(v1.0.36),否则和 AutoGo 插件的 adb server 版本冲突"
metadata: 
  node_type: memory
  type: reference
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-18T11:56:37.132Z
---

本机 AutoGo 插件(GoLand)用的是 **Nox 模拟器自带的 adb**:`E:\Program Files\Nox\bin\adb.exe`(版本 **1.0.36**)。

**必须所有 adb 操作都用这个**,不要用 `C:\Program Files (x86)\Android\android-sdk\platform-tools\adb.exe`(v1.0.41)。两者版本不同,共用 5037 端口的 server 时会互相 "server version doesn't match; killing" 杀掉重启 → 导致插件"上传文件失败"、设备掉线。

**Why:** 曾因此把插件 Run 的二进制推送搞失败(进度 0ms 跳 100% 是假的),设备反复掉线。属 [[compat-first-requirement]] 里的环境兼容坑。

**How to apply:**
- bash 里用 `NOX="/e/Program Files/Nox/bin/adb.exe"`。
- 联调前先 `taskkill //F //IM adb.exe` 再用 Nox adb `start-server`,确保只有一个 v36 server。
- USB 联调用 `"$NOX" reverse tcp:9091 tcp:9091`,agent 连 `ws://127.0.0.1:9091/agent`。
- 真机:小米 2206122SC(unicorn),serial 63dfa249。
- 相关:[[autogo-core-video-disabled]]
