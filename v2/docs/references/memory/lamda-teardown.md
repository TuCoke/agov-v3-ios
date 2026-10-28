---
name: lamda-teardown
description: 拆 firerpa/lamda(MIT,同赛道最全开源对标):设备端非APK=445MB Magisk模块+Python引擎(.pyc闭源);自带adbd/frida/frpc/celery;已具WebRTC投屏+MCP+agent;内置ADB原理
metadata:
  type: reference
---

**firerpa / lamda**(github.com/firerpa/lamda,作者 rev1si0n,**MIT**,6+年):安卓**全栈设备控制平台**,自称"Appium+mitmproxy+frida-server+adb+uiautomator2 的功能超集"。**目前 GitHub 上和我们最像、最完整的开源对标物**。本会话拆了它 v10.6 release(scratchpad/lamda-mod)。

**拆解实锤**:
- **设备端不是 APK**——是 **445MB Magisk 模块**(`lamda-magisk-module.zip`)+ 各架构虚拟 Debian(`lamda-mod-debian-*.tar.gz`)+ **Python 客户端**(`lamda-client-py`)。
- **引擎 = Python**:`service.sh → launch.sh → exec python3 -m lamda`,自带 Python 3.12;`lamda` 包是 **.pyc(编译过)** → **客户端开源、引擎实质闭源**(同 [[ailin-apk-teardown]]/[[autogo-reference]] 套路,这里是 Python-.pyc 而非 Go/cgo)→ **它的 WebRTC 投屏实现读不到干净源码**。
- **自带整套 Linux 用户态**(`server/bin/`):`adbd`+`adb`(内置 ADB 实锤)、全套 `frida`+`frida-server`、`frpc`(公网)、`celery`(Python 任务队列)、coreutils/dnsmasq/crond/htop…(200MB/arch 由此而来)。
- **TLS 实锤**:装 `lamda.pem` 证书、`--certificate`、端口 **65000**、`ca_store_remount=true`;预置 `adb_keys` → `/data/usr/.adb_keys`。

**拓扑(和我们不同)**:设备内跑 server + PC 端 **Python 客户端**编排,mDNS `{device_id}.local` 直连,多设备集群。**它=设备即服务器+Python脚本,偏开发者自托管;我们=云hub+瘦agent+Web控制台+多租户 SaaS**。

**功能超集**:WebRTC/H.264/MJPEG 投屏(软硬编 1-60fps、多用户并发、双向剪贴板、音频、端到端 TLS)· UI 自动化(selector child/sibling 链、WebView、**虚拟屏隔离后台**、UI Watcher 条件触发)· OCR(paddle/easy)+**SIFT 找图** · **一键 MITM 抓包**(自动装根 CA+代理) · 网络代理栈(SOCKS5/SS/OpenVPN/frp/**tunnel2 出口走手机网**/mDNS) · **内置 Frida + 反检测隐藏补丁** · **MCP 端点 `/mcp/` + 内置 `agent` 自然语言控制**(OpenAI 兼容+视觉+语义任务) · 160+ Python API · 虚拟 Debian(apt) · SELinux 域/permissive · 静默授权 · 二进制 patch。

**内置 ADB 原理**:root 下**自启自带的 adbd 监听 TCP** + **预置 adb_keys 预授权** → `adb connect ip:port` **免开发者选项、免授权弹窗、高权限(可 root shell)**;无 root 则靠 **Shizuku/无线调试** bootstrap 成 shell uid(仍需开一次无线调试)。**对我们**:root 直连已覆盖自用控制,adbd 只是"对外标准 ADB 端点"这个**生态接口(非必需)**——除非想让 scrcpy/adb/第三方直连我们的设备。

**对我们直接有用的三点**:① **WebRTC 投屏**(我们刚定案要做,见 [[webrtc-video-migration]],它已有,可对照它的"多用户并发+端到端 TLS"设计)② **MCP + agent** = 我们 brain 的对标 ③ **内置 Frida + 反检测** = 我们改机/藏 agent 讨论的现成一等公民。它的 **160+ Python API 清单** = "一个好的设备控制 SDK 该暴露什么"的现成地图,可对照。同赛道另见 [[gelab-zero-reference]]。
