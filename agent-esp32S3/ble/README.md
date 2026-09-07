# ble —— ESP32-S3 蓝牙 HID

本板配对成一个**蓝牙输入设备**,**无线**把触摸/点击打进手机,**不用插线**。

> ⚠️ 现实提醒:安卓对**蓝牙"绝对触摸屏(digitizer)"支持很弱**,很多机型不认成触摸屏。
> 默认先试触摸屏;不认就把 `src/main.cpp` 顶部 `USE_ABS_MOUSE` 改成 `1`,退成**蓝牙绝对鼠标**
> (屏上一个光标、能点精确坐标)。想要"真触摸"更稳,还是走 [`../otg/`](../otg/) 那条 USB。

## 编译烧录
### PlatformIO(推荐)
```
cd ble
pio run -t upload
pio device monitor      # 115200
```
### Arduino IDE
- 开发板:ESP32S3 Dev Module
- Partition Scheme:**Huge APP(3MB)**(BLE 固件大)
- USB CDC On Boot:Enabled(串口走 USB 方便)
- 打开 `src/main.cpp` 烧录。

## 用法
1. 烧好后**只需一根线供电**(串口/日志也走这根)。
2. 手机:**设置 → 蓝牙 → 搜索 → 配对 "AutoAgent Touch"**。
3. 配对后发命令:
   - 串口监视器:`tap 0.5 0.5`
   - 或 WiFi:配好顶部 `WIFI_SSID/PASS` 后 `nc <板子IP> 8080` 再敲命令。
4. `ping` 会告诉你 BLE 有没有连上。

## 验证要看什么
- **触摸屏档(默认)**:发 `tap 0.5 0.5`,屏幕正中出现**真实触摸**才算成。多半不成 → 换鼠标档。
- **绝对鼠标档(`USE_ABS_MOUSE=1`)**:屏上出现**光标**并跳到点位、点下去有反应,就算成。
- 用 adb 核实被认成什么:
  ```
  adb shell dumpsys input | grep -i -A3 -E "touch|mouse|pointer|digitiz"
  ```

## 已知坑
- **配对是个显眼的已连接蓝牙设备**(手机蓝牙列表里能看到)——要论隐蔽,蓝牙比 USB 更容易被查。
- **WiFi + BLE 同时开**是软件共存,更吃资源、偶有延迟;只验蓝牙时可不配 WiFi、只用串口。
- 蓝牙高频连续报告(快速滑动)不如 USB 稳,可能丢报告。

## 描述符切换
`src/main.cpp` 顶部:
```c
#define USE_ABS_MOUSE 0   // 0=触摸屏 digitizer(真触摸) / 1=绝对鼠标(光标)
```
广播 appearance 默认 `0x03C2`(HID Mouse);个别手机不当指针设备时,可改 `0x03C0`(generic HID)再试。
