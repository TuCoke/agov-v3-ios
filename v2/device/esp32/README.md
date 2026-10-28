# agent-esp32S3 —— ESP32-S3 硬件输入后端(固件)

给平台加一条**硬件出手**后端:决策(找图/YOLO/OCR/LLM 算坐标)不变,只把最后的
touch **从软件注入换成 ESP32-S3 当 HID 设备**,直接在手机上产生**真实触摸**。

> ⚠️ 用途限定:**自有设备自动化 / 兼容性兜底(某些 ROM 把软件注入堵死时)/ 测试**。
> 硬件后端是中立的输入通道,发什么坐标是上层的事。

## 两个独立工程(分开文件夹,互不依赖)
| 目录 | 传输 | 手机这端 | 特点 |
|---|---|---|---|
| [`otg/`](otg/) | **USB HID**(本板当 USB 设备,手机当 OTG 主机) | 要开 OTG + 供电 | **✅ 真机实测通过**(2026-08-31,手机真实滚动/点击);复合设备=多点触摸+键盘+媒体键;要插线 |
| [`ble/`](ble/) | **蓝牙 HID**(本板配对成蓝牙输入设备) | 蓝牙配对一次 | **❌ 三形态全证伪**(小米5X/MIUI/A8.1:触摸/绝对鼠标/相对鼠标都不出反应,该 ROM 不路由 BLE HID);S3 无经典蓝牙 → 无可用无线通道 |

两个都：**WiFi/串口收命令 → 翻成 HID 报告发给手机**。采集屏幕不归它管(手机自己的 agent,或外置)。

## ⚠️ 描述符现状:OTG 已验通
整套方案 80% 押在"手机认不认描述符"上,现已有结论:
- **OTG(USB):✅ 成立。** `otg/` 用 **Win8 合规多点触摸屏描述符**(Tip Switch + In Range + Contact Identifier + Contact Count + Contact Count Maximum Feature),Windows 直接枚举成"符合 HID 标准的触摸屏",小米 5X(A8.1)真机滑动/点击生效。
- **BLE:❌ 三形态全证伪(小米5X/MIUI/A8.1)。** ①触摸屏 digitizer:`notify=OFF`(拒绝);②绝对鼠标:`notify=on` 但无光标无反应;③标准相对鼠标:`notify=on` 但依然无反应。连相对鼠标都不出光标 = 该 ROM 的蓝牙 HID 栈不把外接 HID 输入送进系统(GATT 连上/订阅了但事件不路由),固件改不动。**且 ESP32-S3 没有经典蓝牙(BR/EDR,安卓支持最好的那种,只有初代 ESP32 才有)→ 这块板无可用无线通道。** `ble_mouse` 已实现相对鼠标(pin 怼角 + 小步 + span 校准),换原生 A10+ 新机也许能出光标,但 BLE HID 逐 ROM、不作依赖。**无线真触摸的成熟解是平台软件 agent(手机内注入 + WiFi),不是这块板。**
- 换机型验证法:`adb shell getevent -pl` 看有没有多出报 `ABS_MT_POSITION` 的 touchscreen 设备(手机 USB 被板子占用时走 WiFi adb)。

## 统一命令协议(走 WiFi HTTP / 裸文本 / 串口;坐标归一化 0.0–1.0)
> 下表是 **`otg/`(复合设备)的完整能力**。`ble/` 只实现触摸子集(tap/swipe/down/move/up),键盘/媒体键归 OTG。
```
# —— 触摸 ——
tap X Y                    # 点一下
doubletap X Y             # 双击(别名 dtap)
longpress X Y [MS]        # 长按,默认 800ms(别名 long)
swipe X1 Y1 X2 Y2 [MS]    # 滑动,默认 300ms
down X Y / move X Y / up  # 按下 / 拖动 / 抬起
pinch CX CY G0 G1 [MS]    # 双指缩放:中心(CX,CY),半间距 G0->G1(0..0.5);G0<G1 放大
# —— 实体/媒体键(键盘+Consumer+System HID)——
key <name>                # back/home/recents/menu/search/volup/voldown/mute/play/next/prev
                          # /power/wake/enter/backspace/tab/esc
text <ascii...>           # 英文打字(中文打不了,走软件输入法)
ping                      # -> pong
```
例:`tap 0.5 0.5`、`swipe 0.5 0.8 0.5 0.2 400`(上滑)、`pinch 0.5 0.5 0.05 0.35`(放大)、`key back`、`text hello`。

> ⚠️ **能做 / 不能做**:凡手指能做的全能做(单指已通、多指=双指缩放已封);实体键与英文打字靠新增的键盘/Consumer HID(Back/Home/音量在多数安卓认,recents 实验性);**中文输入**打不了(走软件);**看屏(截图/控件树/OCR)**板子管不了(靠手机自己的 agent)。

## 怎么测(不用碰 server)
1. 配好各工程 `src/main.cpp` 顶部的 WiFi（不配也行，串口一样能测）。
2. 用 PlatformIO 或 Arduino IDE 烧进去（各目录 README 有具体设置）。
3. 手机这端按目录 README 接好（OTG / 蓝牙配对）。
4. 发命令：
   - **串口**：打开串口监视器（115200），直接敲 `tap 0.5 0.5`。
   - **WiFi**：`nc <板子IP> 8080` 然后敲命令；或 `printf 'tap 0.5 0.5\n' | nc <板子IP> 8080`。

## 以后怎么接进平台(WS 待做)
命令协议就是为对接留的。当前用 **HTTP GET** 已能被任何客户端(server/浏览器/curl)驱动;**下一步接平台三选一**(见 `docs/memory/esp32-hw-touch-plan.md`):
- **A(MVP)**:板子填路由 WiFi 进 LAN,server 加"硬件触摸后端 + 设备↔板子绑定表",tap/swipe 直接 HTTP 发板子;坐标本就 0~1 对齐。板子本地做手势插值,RTT 只按手势算(不按每个 move),故滑动仍顺。
- **B-②**:板子当 **WS 客户端**连 server 的 `/agent`,注册 `kind:hw`+`bind:<手机id>`;一条 WS 通吃、不依赖本地网、可走公网。
- **C**:手机自己的 agent 把最后的点触中继给板子,保住 `agent/motion/motion.go` 的拟人化(抖动/曲线/按压时长)。

## HTTP 接口(同一端口,自动识别;`common/netcmd.h`)
`config.txt` 不填 WiFi 时板子**自开热点**(SSID=`name`,密码=`token`,不足 8 位则开放,IP `192.168.4.1`);填了就连路由。
同一个 `port` 上,第一行是 `GET ` 就按 HTTP 处理,否则按上面的裸文本命令处理,所以 `nc` 和浏览器都能用。全部返回 JSON(带 `Access-Control-Allow-Origin: *`)。
```
GET /ping
GET /tap?x=0.5&y=0.5
GET /doubletap?x=0.5&y=0.5
GET /longpress?x=0.5&y=0.5[&ms=800]
GET /swipe?n=5[&dir=down|up|left|right][&ms=400][&gap=500]     # 例:/swipe?n=5 向下滑 5 次
GET /swipe?x1=&y1=&x2=&y2=[&n=][&ms=][&gap=]                   # 显式起止点
GET /pinch?x=0.5&y=0.5&dir=in|out[&ms=400]                     # in=放大 out=缩小
GET /pinch?x=0.5&y=0.5&g0=0.05&g1=0.35[&ms=400]               # 显式半间距
GET /down?x=&y=   /move?x=&y=   /up
GET /key?name=back|home|recents|menu|search|volup|voldown|mute|play|next|prev|power|wake|enter|backspace|tab|esc
GET /text?s=hello+world                                        # 英文打字(ASCII)
GET /cmd?c=tap+0.5+0.5                                         # 裸命令透传
GET /                                                          # 帮助
```
`/swipe` 的 `n` 上限 50。HTTP 只是把请求翻成文本命令交给 `handleLine`,协议只有一份。**`/key`、`/text`、`/pinch` 只有 `otg/` 支持**(`ble/` 触摸子集)。
