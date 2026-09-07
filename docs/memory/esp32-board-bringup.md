---
name: esp32-board-bringup
description: ESP32-S3 板子点亮实录:两个静默复位根因、BLE触摸证伪、OTG多点描述符已被Windows认成真触摸屏;当前配置 m5xBle:8099
metadata: 
  node_type: memory
  type: project
  originSessionId: 739e04b7-727b-460b-b9a0-5ef38e713df4
  modified: 2026-08-31T13:53:23.417Z
---

**板子事实**:ESP32-S3 N16R8(16MB flash GD25Q128 + 8MB **八线 octal** PSRAM,rev v0.2),MAC a4:cb:8f:d3:6c:0c(BT 地址 +2)。**只有一个 USB 口=原生口**(VID 303A/PID 1001):BLE 档时它是 CDC 串口(COM3,烧录+日志);**OTG 档时它变成 TinyUSB HID(接手机或电脑),没有第二个 UART,所以 OTG 档没串口日志,命令/状态只能走 WiFi 热点**。烧 OTG 固件照样用这个口(esptool DTR/RTS 复位进 ROM 下载模式)。

**坑 1(patch 破镜像校验,已修)**:`flasher/patch-config.ps1` 改 firmware.bin 后要重算 ESP 镜像校验(段 XOR 字节 + 追加 SHA256),否则 bootloader 验不过 → `rst:0x3 RTC_SW_SYS_RST` 每 0.5s 静默复位(日志级别 NONE 一字不吐)。脚本已加解析段表重算+自检。

**坑 2(PSRAM 四线/八线,已修)**:默认 `qio_qspi` 四线且无 IGNORE_NOTFOUND;两个 platformio.ini 改 `board_build.arduino.memory_type = qio_opi` + `flash_size = 16MB`。

**BLE 全部证伪——2026-08-31 决定性结论**:在小米5X/MIUI/A8.1 上把 BLE 三种形态全试遍:①触摸屏 digitizer → notify=OFF(拒绝);②绝对鼠标 → notify=on 但**无光标无反应**;③标准相对鼠标(真蓝牙鼠标同款,几乎所有安卓都认)→ notify=on 但**依然什么都没有**。连相对鼠标都不出光标 = **这台 ROM 的蓝牙 HID 栈根本不把外接 HID 输入送进系统**(GATT 连上/订阅了但事件不路由),固件改不动。**且 ESP32-S3 没有经典蓝牙(BR/EDR,安卓支持最好的那种),只有初代 ESP32 才有** → **这块板在这台手机上没有任何可用无线通道**。相对鼠标固件仍在(ble_mouse:pin怼角+STEP小步+span校准+rel/pin/span命令),换新机(原生 A10+)也许能出光标,但 BLE HID 逐 ROM、不成熟,不作依赖。`ping` 带订阅状态可复验。**wireless 真触摸的成熟解 = 平台软件 agent(手机内注入+WiFi),不是这块板;板子只做"软件被封时的 USB 兜底"。**

**OTG 真触摸——2026-08-31 关键突破**:原描述符是裸单指 digitizer(缺多点字段),内核不认。已换成 **Win8 合规多点触摸屏描述符**(otg/src/main.cpp):Tip Switch + In Range + **Contact Identifier(0x51)** + X/Y(0..32767)+ **Contact Count(0x54)** + Feature 报告 **Contact Count Maximum(0x55)**,并实现 `_onGetFeature` 回最大触点数。Input 报告 ID1=7字节 [flags][id][xLE][yLE][count]。**烧进板子后 Windows 直接枚举成"符合 HID 标准的触摸屏"**(HID\VID_303A&PID_1001),证明描述符合规、被真 OS 当真触摸屏。命令走热点 HTTP `/ping` 回 pong 也通。**2026-08-31 手机端到端实锤成功**:OTG 线把原生口插手机(手机供电)、电脑连板子热点 curl /swipe?n=5,手机屏幕真实滚动确认。USB 真触摸方案成立(BLE 那条证伪、这条通)。

**平台接入(P0 已完成,待拍板 P1)**:命令通道现为 PC→板子热点 HTTP;接平台三选一(见 [[esp32-hw-touch-plan]]):MVP=server→板子 LAN HTTP(板子填 WiFi 进路由 STA + server 加 hw 后端+绑定表,板子本地做手势插值故 RTT 只按手势算不按 move)/ B-②=板子当 WS 客户端连 server /agent(kind:hw+bind手机id,一条 WS 通吃不依赖 LAN)/ C=手机 agent 中继(保住 motion.go 拟人层)。用户曾倾向 B-②。

**OTG 固件已封装全部能力(2026-08-31)**:复合 HID(单接口多 Report ID)=多点触摸屏(2触点,ID1)+键盘(ID3,英文打字)+Consumer(ID4,back/home/recents/vol/mute/play)+System(ID5,power/sleep)。命令:tap/doubletap/longpress/swipe/pinch(双指缩放)/down/move/up/key/text/ping,全部有 HTTP GET(/key?name=back、/text?s=、/pinch?dir=in)。**真机复测结论(2026-08-31 小米5X/A8.1/MIUI)**:触摸类(点击/双击/长按/滑动/双指缩放)复合固件下**全灵**(实测屏幕动);**但 Consumer Control 媒体/导航键(音量/back/home)这台 MIUI 不认**——板子回 ok 但手机无反应(触摸与 Consumer 是两套 HID 逻辑,触摸认≠媒体键认)。→ 这台机的 back/home/recents 得改用**触摸实现**(导航栏坐标点击或手势),归平台按机型映射;text 中文永远软件。**key/text 逐 ROM,别默认能用;触摸才是可靠底座。**

**单口板热更新技巧**:板子原生口在手机上时,把 **CH343 UART 口插电脑**(COM4),`esptool -p COM4` 可直接刷固件,不用从手机拔下来(实操验证)。

**当前固件/配置**:三档都编好在 flasher/firmware/;板子现烧的是 **otg_touch**,配置 `id=esp32-01 name=m5xBle port=8099`(config.txt 未进 git)。HTTP API 在 common/netcmd.h:`/swipe?n=5[&dir=down|up|left|right][&ms][&gap]`、/tap /down /move /up /cmd /ping;没填 WiFi 时自开热点(SSID=name,开放,IP 192.168.4.1),填了连路由。同端口自动识别 HTTP 与裸文本。

**Why:** 两个复位根因表现相同(全校验通过却静默复位)极易误判硬件坏;BLE/OTG 谁能成是整套方案成败点。
**How to apply:** 描述符已被 OS 认证,剩下纯是"这台安卓 ROM 认不认";上机验用 getevent -pl / dumpsys input。相关:[[esp32-hw-touch-plan]] [[injection-no-root-needed]]
