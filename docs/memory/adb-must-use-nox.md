---
name: adb-must-use-nox
description: "adb 版本必须和正在跑的模拟器一致,否则互杀 server;Nox=v1.0.36,雷电=E:\\leidian\\LDPlayer9\\adb.exe v1.0.41"
metadata: 
  node_type: memory
  type: reference
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-08-13T12:56:23.821Z
---

**核心规则:所有 adb 操作都要用"正在跑的那个模拟器自带的 adb",别混版本。** 不同版本共用 5037 端口的 server 会 `server version (X) doesn't match this client (Y); killing` 互相杀掉重启 → 设备 offline / 推送失败 / 掉线。

- **雷电 / LDPlayer(2026-07-21 用的)**:`E:\leidian\LDPlayer9\adb.exe`(**v1.0.41**,34.0.4)。开雷电就带起 v41 server;此时若用 Nox 的 v36 会把它杀了循环冲突。**多开时用它遍历 `adb devices` 批量部署**(见 [[deploy-all.bat]] / [[agent-connection-robustness]])。雷电多开的第 2+ 个实例要在**那个实例**里单独开「设置→其他设置→ADB 调试→开启本地连接」,否则 `adb devices` 里不出现。
- **Nox(旧 AutoGo 插件用)**:`E:\Program Files\Nox\bin\adb.exe`(**v1.0.36**)。

本机 AutoGo 插件(GoLand)用的是 **Nox 模拟器自带的 adb**:`E:\Program Files\Nox\bin\adb.exe`(版本 **1.0.36**)。

**必须所有 adb 操作都用这个**,不要用 `C:\Program Files (x86)\Android\android-sdk\platform-tools\adb.exe`(v1.0.41)。两者版本不同,共用 5037 端口的 server 时会互相 "server version doesn't match; killing" 杀掉重启 → 导致插件"上传文件失败"、设备掉线。

**Why:** 曾因此把插件 Run 的二进制推送搞失败(进度 0ms 跳 100% 是假的),设备反复掉线。属 [[compat-first-requirement]] 里的环境兼容坑。

**2026-08-13 补充(别再无脑用 Nox):规则是「client 版本 = 正在跑的那个 server」,不是「永远用 Nox」。**
那天在跑的 server 是 **v41**(雷电两个实例 + 真机 63dfa249 同时挂着),用 Nox 的 v36 client
每调一次就 `killing` 一次 → **每条命令 12 秒**,而且 stderr 把输出搅烂到没法解析
(`节点=* daemon started successfully *`),还害得一次 monkey 启动直接 `device not found`,
测量白跑一轮。**仓库自带 `tools/adb/adb.exe` 就是 v1.0.41(37.0.0)**,和
`C:\Users\Public\android-sdk\platform-tools\adb.exe` 同版本 —— v41 环境下用这两个之一。
先 `adb version` 对一下再动手,比事后从乱输出里找原因便宜得多。

**How to apply:**
- 先看在跑的 server 是哪个版本(随便调一次 adb,看有没有 killing),再选同版本 client:
  v41 → `/e/Code/autogov1/tools/adb/adb.exe`;v36(只开 Nox 时)→ 下面那个。
- bash 里用 `NOX="/e/Program Files/Nox/bin/adb.exe"`。
- 联调前先 `taskkill //F //IM adb.exe` 再用 Nox adb `start-server`,确保只有一个 v36 server。
- USB 联调用 `"$NOX" reverse tcp:9091 tcp:9091`,agent 连 `ws://127.0.0.1:9091/agent`。
- 真机:小米 2206122SC(unicorn),serial 63dfa249。
- 相关:[[autogo-core-video-disabled]]
