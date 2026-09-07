---
name: esp32-hw-touch-plan
description: "agent-esp32S3 硬件触摸后端如何接进平台——三条下发路线对比,推荐 C=手机 agent 当中继;待拍板未实现"
metadata: 
  node_type: memory
  type: project
  originSessionId: 816e213a-6fb8-4d43-89df-5491236f552c
  modified: 2026-08-29T06:09:03.660Z
---

**现状(2026-08-29)**:`agent-esp32S3/` 固件三档(otg_touch/ble_touch/ble_mouse)是**收文本行的 TCP 服务端**(`tap/swipe/down/move/up/ping`,坐标 0~1,端口 8080)+ 串口;flasher 把 config.txt 烧进镜像(ssid/pass/id/token/url/port,其中 token/url 预留未用)。server 51 处下发全过 `hub.SendCmd`,坐标也 0~1,协议天然对齐。**只出了方案,未写代码,待用户拍板。**

**下发路线三选一**:A server→板子 TCP(README 原设想,**VPS 隔 NAT 够不着,走不通**)/ B 板子→server WS 拨出(固件要 WS+TLS+JSON,且端上自决点击绕过硬件)/ **C 手机 agent→板子 LAN TCP(推荐)**。

**推荐 C 的理由**:①硬件兜底场景下手机 agent 必然在跑(取屏靠它),中继零成本;②拟人化(抖动/曲线/按压时长)全在 `agent/motion/motion.go` 的 TouchDown/Move/Up 之上,C 只换最底三个原语为"发板子",A/B 要在板子重写或从云端逐包发 move 被 RTT 毁掉。

**C 的要点**:agent 只用 `down/move/up/ping`(板上 tap/swipe 留人手测);motion 加 tier 0=hw、不通回退软件+warn 日志;发现=板子 UDP 广播(仿 9092 反向,拟 9093);绑定 deviceId→boardId 存 server(照 videoCfg 按 id 存,别挂 Device),PoC 用 `-hw` 参数零改 server;固件 3 小改=pong 带 id / **断线或 down 后 3s 无后续自动 up(否则手指永远按着)** / UDP 广播。

**边界**:P1 单指触摸(tap/swipe/touch/long_press/findtap/ui_click 全覆盖);key 要 P2 加 Consumer Control(AC Back 0x0224/Home 0x0223);pinch 要 P3 双指描述符;text 永远软件(HID 键盘打不了中文)。

**必验风险**:P0 描述符认不认 touchscreen(README 已写)+ **安卓把 USB 触摸当外接设备可能绑到外接显示器视口**(看 dumpsys input 的 Viewport/displayId);横屏 HID 绝对坐标按自然方向、需在 agent 侧换轴;OTG 供电要带电分线器。

**2026-08-29 追加(用户指出 server 本就用 WS 操作命令)**:B 可以做成**板子当 agent 直连现有 `/agent`**(arduinoWebSockets+ArduinoJson,wss 须编入 ISRG Root X1 别 setInsecure)。关键=身份:①当独立设备 server 零改但没画面、任务命令都发给手机、没法用;②**`register` 带 `kind:"hw"`+`bind:<手机id>`,server 侧 handleAgent 不走 EnsureDevice(不占名额)、不 AddDevice(会顶掉手机),登记 hwLink 侧表;`SendCmd` 对 tap/swipe/touch/long_press 分流到板子,51 调用点自动受益**(~60 行)。剩余差别=拟人下沉板子简化版 + 端上自决点击(ui_click/find_text/findtap)有 hwLink 时改回坐标不点。**倾向 B-②**(一条 WS 通吃、不依赖手机 LAN),待用户最终拍板;P0 验描述符不变。

**Why:** 用户偏好先探讨拍板([[align-before-building]]),这里把三路对比结论固化,免得下次重推。
**How to apply:** 用户拍板后按 P0(真机验描述符)→P1(固件 3 改+agent motion/hw)→P2(server hw_cfg+徽标+Back/Home)→P3(双指)推进;实现前先读 `agent/motion/motion.go` 分层与 `agent-esp32S3/otg/src/main.cpp` 的 handleLine。相关:[[injection-no-root-needed]] [[motion-inject-c-32bit]] [[agent-connection-robustness]]
