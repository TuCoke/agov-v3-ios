---
name: adb-must-use-nox
description: "adb 版本必须和正在跑的模拟器一致,否则互杀 server;Nox=v1.0.36,雷电=E:\\leidian\\LDPlayer9\\adb.exe v1.0.41"
metadata: 
  node_type: memory
  type: reference
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-21T04:54:00.400Z
---

**核心规则:所有 adb 操作都要用"正在跑的那个模拟器自带的 adb",别混版本。** 不同版本共用 5037 端口的 server 会 `server version (X) doesn't match this client (Y); killing` 互相杀掉重启 → 设备 offline / 推送失败 / 掉线。

- **雷电 / LDPlayer(2026-07-21 用的)**:`E:\leidian\LDPlayer9\adb.exe`(**v1.0.41**,34.0.4)。开雷电就带起 v41 server;此时若用 Nox 的 v36 会把它杀了循环冲突。**多开时用它遍历 `adb devices` 批量部署**(见 [[deploy-all.bat]] / [[agent-connection-robustness]])。雷电多开的第 2+ 个实例要在**那个实例**里单独开「设置→其他设置→ADB 调试→开启本地连接」,否则 `adb devices` 里不出现。
- **Nox(旧 AutoGo 插件用)**:`E:\Program Files\Nox\bin\adb.exe`(**v1.0.36**)。

本机 AutoGo 插件(GoLand)用的是 **Nox 模拟器自带的 adb**:`E:\Program Files\Nox\bin\adb.exe`(版本 **1.0.36**)。

**必须所有 adb 操作都用这个**,不要用 `C:\Program Files (x86)\Android\android-sdk\platform-tools\adb.exe`(v1.0.41)。两者版本不同,共用 5037 端口的 server 时会互相 "server version doesn't match; killing" 杀掉重启 → 导致插件"上传文件失败"、设备掉线。

**Why:** 曾因此把插件 Run 的二进制推送搞失败(进度 0ms 跳 100% 是假的),设备反复掉线。属 [[compat-first-requirement]] 里的环境兼容坑。

**How to apply:**
- bash 里用 `NOX="/e/Program Files/Nox/bin/adb.exe"`。
- 联调前先 `taskkill //F //IM adb.exe` 再用 Nox adb `start-server`,确保只有一个 v36 server。
- USB 联调用 `"$NOX" reverse tcp:9091 tcp:9091`,agent 连 `ws://127.0.0.1:9091/agent`。
- 真机:小米 2206122SC(unicorn),serial 63dfa249。
- 相关:[[autogo-core-video-disabled]]
