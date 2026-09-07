# otg —— ESP32-S3 USB HID 复合设备(触摸屏 + 键盘 + 媒体键)

本板当 **USB 设备**,一个 HID 接口里塞 4 组能力(各用独立 Report ID):
- **多点触摸屏**(digitizer,2 触点,Win8 合规)—— 点击/滑动/拖动/长按/双指缩放
- **键盘** —— 英文打字(中文打不了,走软件)
- **Consumer Control** —— 返回/主页/最近/音量/静音/播放
- **System Control** —— 电源/休眠/唤醒

**手机当 USB 主机(OTG)**,把触摸屏那组当真触摸屏,我们发的报告就成了 (x,y) 处的真实触摸。

> ✅ **真机实测通过(2026-08-31)**:Win8 多点描述符被 Windows 枚举成"符合 HID 标准的触摸屏",
> 小米 5X(A8.1)真机滑动/点击生效。这是"真触摸"最靠谱的一条(内核 USB 触摸屏支持好)。

## 接线(关键,最容易错)
S3 板通常有**两个 Type-C**:
- **原生 USB 口**(直连 S3 的 GPIO19/20)→ **插手机**(做 HID)。
- **UART/COM 口**(经 CH343/CP2102)→ **插电脑**(烧录 + 串口命令/日志)。

两根线**可以同时插**:UART 口连电脑发命令看日志,原生口连手机出手。
> 分不清哪个是原生口:插电脑,认成 "USB JTAG/serial" 或 ESP32-S3 的是原生口;认成 COM(CH343)的是 UART 口。

手机侧:**开 USB OTG**(设置里搜 OTG;有的机型插上会弹"是否允许 USB 设备")。
**供电**:手机当主机会给板子供电、且自己充不了电——长期跑用**带供电的 OTG 分线/HUB**,一边给板子供电一边给手机充电。

## 编译烧录
### PlatformIO(推荐)
```
cd otg
pio run -t upload           # 烧录(接 UART/COM 口)
pio device monitor          # 串口监视器 115200
```
### Arduino IDE
- 开发板:ESP32S3 Dev Module
- **USB Mode: "USB-OTG (TinyUSB)"**
- **USB CDC On Boot: "Disabled"**
- 打开 `src/main.cpp` 内容为 sketch,烧录。

## 配置
用 `flasher/`(填 `config.txt` 双击烧录),或改 `src/main.cpp`。留空 WiFi 板子自开热点(SSID=name,IP 192.168.4.1)。

## 测试
1. 原生口插手机(开 OTG),UART 口插电脑(可选,能同时刷固件 + 看日志)。
2. 电脑连板子热点(或同一路由),`curl http://192.168.4.1:8099/swipe?n=5`,看手机滚动。
3. 想核实被认成触摸屏(换机型时):`adb shell getevent -pl` 看有没有报 `ABS_MT_POSITION` 的 touchscreen 设备
   (手机 USB 被板子占用时走 WiFi adb:先 `adb tcpip 5555` 再 `adb connect <手机IP>:5555`)。
   - 认 + 点位对 → ✅ 真手指触摸(小米 5X A8.1 已验通)。
   - 不认 → 改描述符或换机型;蓝牙那档已证伪。

> 单口板小技巧:原生口在手机上时,把 **UART(CH343)口插电脑**,可直接 `esptool -p COM<x>` 刷新固件,
> **不用把板子从手机上拔下来**(2026-08-31 实操验证)。

## 命令(串口 / `nc <IP> <port>` 裸文本 / HTTP GET;坐标 0.0~1.0)
```
# 触摸
tap 0.5 0.5
doubletap 0.5 0.5
longpress 0.5 0.5 800
swipe 0.5 0.8 0.5 0.2 400
down 0.3 0.3 / move 0.7 0.7 / up
pinch 0.5 0.5 0.05 0.35 400      # 双指缩放:中心+半间距 G0->G1,G0<G1 放大
# 实体/媒体键
key back|home|recents|menu|search|volup|voldown|mute|play|next|prev|power|wake|enter|backspace|tab|esc
text hello world                 # 英文打字(中文打不了)
ping
```
HTTP 版见根 `README.md` 或板子 `GET /`(如 `http://192.168.4.1:8099/swipe?n=5`、`/key?name=back`)。
完整 HTTP 路由 + 自开热点逻辑在 `../common/netcmd.h`。
