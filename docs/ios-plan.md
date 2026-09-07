# iOS 被控端方案(WDA / go-ios 主线,pymobiledevice3 观察项)

> 面向"不越狱、跨平台、复用现有安卓后端"的完整方案。每个选型都锚定我们真读过的核心代码(见文末索引)。
> 结论:**主线 = go-ios(驱动,Go 库) + WebDriverAgent(设备端控制) + MJPEG 起步投屏**;pymobiledevice3 的 CoreDevice 全家桶作为 **iOS 17+ 的观察项**;TrollStore/IOKit 作为 **将来的第二实现**。

---

## 0. 结论先行(取舍表)

| 维度 | 主线选择 | 备选 / 观察项 | 取舍理由 |
|---|---|---|---|
| 驱动层(主机侧) | **go-ios**(纯 Go,MIT) | pymobiledevice3(Python) | go-ios 能直接 import 进我们 Go 后端,不引 Python/子进程胶水;pymobiledevice3 仅在 iOS17 隧道/CoreDevice 更强时当 sidecar 借用 |
| 控制层(设备侧) | **WDA**(XCUITest,BSD) | CoreDevice HID(iOS17+) | WDA 全版本、稳、生态成熟;CoreDevice HID 能免 WDA 但逆向态、不稳、仅 17+ |
| 喂模型的画面 | **单帧截图** WDA `/screenshot` | CoreDevice 截图 | 干净、与投屏撕裂无关;自动化只吃截图不吃视频流 |
| 人看的实时投屏 | **MJPEG 起步** | ReplayKit H.264 / CoreDevice H.265 | MJPEG 全版本不撕、前端简单;高质量留 ReplayKit;CoreDevice H.265 撕裂不当主力 |
| 集成形态 | 服务端新增 `iosdevice` 包,伪装成安卓同款 device | — | MCP / flow / brain / 控制台零改 |

**一句话**:iOS 不做常驻 agent(平台做不到),控制全放 Go 服务端;新增一个 `iosdevice` 包 = go-ios 驱动 + WDA HTTP 控制 + MJPEG 投屏,对上层伪装成和安卓一模一样的设备。

---

## 1. 核心原理:iOS 是"两段式",与安卓根本不同

安卓:**一个常驻 agent 全包**(截图/点击/控件树都在设备内那个二进制)。
iOS:做不到,天生**主机 + 设备内执行进程**两段:

```
Go 服务器(Win/Linux,运行时免 Mac)
  ├─【驱动层 go-ios】usbmux/lockdown/DTX/隧道
  │     装 WDA · 拉起 WDA(把它当 XCTest) · 端口转发 · 原生截图 · 起停 App · iOS17 隧道
  │
  ▼ 转发 :8100 / :9100
iPhone 上的 WDA(一个 XCUITest runner app)
  ├─ HTTP :8100  tap/swipe/W3C actions/keys/source/screenshot/app 管理/剪贴板
  └─ MJPEG :9100 实时画面
```

- 复杂的东西(usbmux/隧道/把 WDA 当测试拉起)全在 go-ios 库里,我们 import 即可。
- "adapter"这层只是普通 HTTP 客户端(go-ios 的 `cmd_ui.go` 全实现 ~200 行)。

---

## 2. 点击原理(三种注入口子,同一个思路)

**核心思路都一样:合成一个硬件级触摸事件("手指按下→抬起"),不是通知 App"你被点了"。区别只在"从哪个门塞进系统"。**

| 路线 | 怎么造点击 | 从哪个门注入 | 拿权限靠 | 代价 |
|---|---|---|---|---|
| **安卓(我们现在)** | 写 `input_event` | `/dev/input`(内核) | root / shell | — |
| **WDA(主线)** | `XCPointerEventPath`:`initForTouchAtPoint`→`pressDown`→`liftUp` | `testmanagerd` 守护进程 | XCUITest 签名 | 有"Automation Running"横幅 |
| **CoreDevice HID(iOS17观察)** | `build_touchscreen_report(CONTACT/RELEASE, x, y)` 58 字节 HID 报文 | `dtuhidd` 守护 → backboardd | 开发者镜像 | 需一路视频流当鉴权门;逆向态不稳 |
| **TrollStore(将来)** | `IOHIDEventCreateDigitizerFingerEvent` | 自己直写 HID 层 | TrollStore 私有权限 | 要越狱式旧机;但无横幅、系统级 |

- WDA 的点击链:`FBElementCommands.m`(收 HTTP)→ `FBW3CActionsSynthesizer.m`(造手指路径,215→353 行)→ `FBXCTestDaemonsProxy.m:106-131`(交给 testmanagerd)。真正注入 HID 的最后一步是苹果闭源(`XCTest.framework`),WDA 只有头文件 `XCPointerEventPath.h`。
- CoreDevice 的点击链:`hid_service.py` 的 `send_touchscreen()` —— tap = CONTACT+RELEASE,drag = 连续 CONTACT + 末尾 RELEASE。**注意鉴权门**:没有活跃 media stream,backboardd 静默丢弃每个触摸(`hid_service.py` 里 `touch_session()` 专门开一条丢弃 RTP 的视频流撑着这个门)。

---

## 3. 组件选型(附核心代码)

### 3.1 驱动层:go-ios(主线)
- **能力**:发现/热插拔、装 IPA、起停 App、原生截图、原生 MJPEG、端口转发、iOS17 隧道、跑 XCTest。全纯 Go、无 cgo、可 import(README "Everything is a module",自带 `restapi/` 范例)。
- **拉起 WDA + 转发**(照抄):`cmd_device_ui_run.go` —— `testmanagerd.RunTestWithConfig(...)` 起 WDA + `forward.Forward(device, 8100, 8100)` 转发 + 轮询 `/status` 就绪。
- **iOS17 隧道**:`ios/tunnel/`(QUIC + gVisor 用户态 TUN,`--userspace` 免管理员)。

### 3.2 控制层:WDA(主线)—— 一个薄 HTTP 客户端
照 `cmd_ui.go`,`uiClient{wdaURL, sessionID, http.Client}` 就够。协议(WebDriver):
- **开 session**(唯一要绕的一步):`POST /session {"capabilities":{},"desiredCapabilities":{}}` → 返回 `sessionId`,之后命令全挂 `/session/{id}/`。
- 动作端点表:

| 动作 | 方法 + URL | body |
|---|---|---|
| tap(x,y) | `POST /session/{id}/wda/tap/{x}/{y}` | 无 |
| swipe | `POST /session/{id}/wda/dragfromtoforduration` | `{fromX,fromY,toX,toY,duration}` |
| 长按 | `POST /session/{id}/wda/touchAndHold` | `{x,y,duration}` |
| 输入 | `POST /session/{id}/keys` | `{text, value:[text]}` |
| 截图 | `GET /session/{id}/screenshot` | → `{"value":"<base64 PNG>"}` |
| 控件树 | `GET /session/{id}/source` | → XML |
| 起 App | `POST /session/{id}/wda/apps/launch` | `{bundleId}` |
| home | `POST /session/{id}/wda/homescreen` | 无 |

- **加速**:开 session 后 `POST appium/settings` 关 quiescence(tap 2.7s→0.7s)。
- **免 Xcode 拉 WDA 的原理**(参照实现):tidevice `_device.py:821 _gen_xctest_configuration` + `847 _launch_wda_app`;go-ios 用 `testmanagerd` 等价实现。

### 3.3 投屏:分两个用途处理
**A. 喂模型 = 单帧截图**(WDA `/screenshot` 或 go-ios 原生截图)。干净、无撕裂,自动化只吃截图不吃视频流。

**B. 人看的实时流,三条路**:

| 方案 | iOS | 清晰/带宽 | 撕裂 | 工作量 | 核心代码 |
|---|---|---|---|---|---|
| **WDA MJPEG**(起步) | 全 | 糊/带宽大 | **永不撕**(独立 JPEG) | 最小 | WDA 内建 `MJPEG_SERVER_PORT=9100`,前端 `<img>` |
| **ReplayKit H.264**(高质量,以后) | 全 | 清晰/低带宽 | 不撕 | 大(要广播扩展 app) | 见记忆 ios-screencast-methods |
| **CoreDevice H.265**(不推荐主力) | 仅 17+ | 清晰/低带宽 | ⚠️ **运动撕裂,客户端修不了** | 中(Python sidecar) | `display_service.py:start_video_stream` |

**关键真相(实测结论)**:CoreDevice DisplayService 的 HEVC 流"轻微不合规",**只有苹果进程内解码器不撕,VideoToolbox/ffmpeg/WebCodecs 全撕,pymobiledevice3 作者查穿了也修不了**(`MOTION_TEAR_FINDINGS.md`:"A decode-only fix is not achievable")。→ 不当主力实时投屏。

### 3.4 观察项:pymobiledevice3 CoreDevice 全家桶(iOS 17+ 可甩掉 WDA)
- iOS17+ 上,CoreDevice 可**原生**:HID 点击/键盘(`hid_service.py`)、截图(`screen_capture_service.py`)、H.265 投屏(`display_service.py`)、剪贴板/起 App。**整套不用 WDA、无测试横幅**。
- 但:①逆向嗅探态,注释满是"信封没搞完/卡死重启";②HID 需视频流当鉴权门;③H.265 撕裂;④Python;⑤仅 17+。
- **定位**:惊艳但当前太生,**不押,持续观察**。将来它成熟 = iOS17 上更干净的第二条腿。
- 借用姿势(若真要):`pymobiledevice3 remote tunneld` 当本机 HTTP sidecar,只借它最值钱的点(隧道 / 未来的 CoreDevice 能力),其余照样 Go。

---

## 4. 逐能力对照我们安卓(证明上层零改)

| 安卓能力 | iOS 主线实现 | 谁做 | 上层改动 |
|---|---|---|---|
| tap/swipe/长按 | WDA `/wda/tap`·`/dragfromtoforduration`·`/touchAndHold` | WDA | 无 |
| 输入文字 | WDA `/keys`(HID 键盘合成,天然中文,**不用换输入法**) | WDA | 少量特例 |
| 单帧截图 | go-ios 原生 或 WDA `/screenshot` | go-ios/WDA | 无 |
| 投屏流 | WDA MJPEG(起步) | WDA | 见 §3.3 |
| 控件树 | WDA `/source` → 归一化成 uiacc 节点形状(照 ghost `normalize_wda_xml`) | WDA | 只加归一化 |
| 选择器 | WDA 6 种 locator(id/class chain/predicate/xpath/name/link) | WDA | 无(更强) |
| 滚动 | WDA `/wda/scroll`(支持"滚到元素可见") | WDA | 无 |
| 起/停 App | go-ios 原生 或 WDA `/wda/apps/*`(按 bundleId) | go-ios/WDA | 少量特例 |
| home / 音量 / 锁屏 | WDA `/wda/homescreen`·`/pressButton`·`/lock` | WDA | 无 |
| **全局返回键** | **iOS 无此概念** → 点 App 内返回 / 边缘右滑手势 | — | flow 换语义 |
| 剪贴板 | go-ios 原生 pasteboard | go-ios | 白拿 |

**结论**:动作语义几乎一一对得上。新增一个 `iosdevice` 后端,对 hub 暴露和安卓 device 相同接口 → **MCP 工具 / flow 回放 / brain / 控制台全复用**。

---

## 5. 接入我们后端

```
server/iosdevice 包
  driver interface: Tap/Swipe/Text/Screenshot/DumpTree/LaunchApp/Home/Stream
     ├── 实现①:WDA driver(主线,照 cmd_ui.go)
     └── 实现②:TrollStore/IOKit driver(将来,cgo)      ← 接口留位,上层无感
  每台设备会话对象: {device, wdaPort, mjpegPort, sessionID, httpClient}
  生命周期: 插入 → 装/拉 WDA → forward → 开 session → 就绪;掉线 → 重连即重建(照 sonic)
  归一化: WDA /source XML → uiacc 节点形状
  对 hub: 注册成一个 device,和安卓平级
        └── MCP / flow / brain / 控制台  ← 全不动
```

**为什么把接口定成 driver interface**:WDA 是实现①,TrollStore/IOKit 是将来实现②,CoreDevice 若成熟是实现③——上层永远只认这个接口,换腿无感。这也是"内核用 HTTP 指挥、后期换 TrollStore"这个诉求的落地方式。

---

## 6. 取舍与决策点(需要拍板)

1. **目标机型 iOS 版本** —— 决定驱动主力:
   - ≤16:go-ios 干净的 usbmux 路,全程 Go,最省事。
   - 17/18+:需 go-ios 的 RemoteXPC+QUIC 隧道(较新);若真机不稳,pymobiledevice3 的 tunneld 当 sidecar 只补隧道。
2. **分发模型** —— 决定签名策略:
   - 自有设备农场:付费开发者 $99/年 + 一台 Mac 编签 WDA 一次(或 go-ios 纯 Go 重签验证零 Mac)。方案成立。
   - 让用户自装:苹果堵死(要登记 UDID 或走会被封的企业证书)。这条 iOS≠安卓,平台限制。
3. **投屏质量** —— 起步 MJPEG(省事);要低带宽高清再上 ReplayKit(工作量大);CoreDevice H.265 因撕裂不当主力。
4. **驱动层语言** —— 全 Go(go-ios)为默认;只有 iOS17 隧道/CoreDevice 真需要时,才引 pymobiledevice3 当 sidecar(接受 Python 依赖)。
5. **横幅是否可接受** —— WDA 有"Automation Running"横幅关不掉。不可接受则只能等 CoreDevice 成熟或走 TrollStore(旧机)。

---

## 7. 分阶段落地

- **P0 PoC(有 Intel Mac + 一台普通 iPhone,不越狱)**
  1. Mac 编签 WDA 一次(或试 go-ios 纯 Go 重签)。
  2. 命令行验通(一行 Go 不写):`ios ui run wda` → `ios ui tap` → `ios ui screenshot` → `ios ui source` → 浏览器开 MJPEG 看画面。
- **P1 单设备端到端**:写 `server/iosdevice`(driver interface + WDA client + MJPEG 转发),接 hub,投屏 + 远程点击跑通。
- **P2 接齐上层**:归一化控件树 + flow 回放 + brain,和安卓拉平。
- **P3 规模化**:多设备 udId 隔离、动态端口、掉线重建(照 sonic 设计)。
- **P4(可选)**:iOS17 观察 CoreDevice 成熟度;需要时补 ReplayKit 高质量投屏 / TrollStore 第二实现。

---

## 8. 核心代码索引(scratchpad 已克隆)

| 项目 | 关键文件 | 看什么 |
|---|---|---|
| go-ios | `cmd_ui.go` | WDA HTTP 客户端全实现(adapter,~200 行) |
| go-ios | `cmd_device_ui_run.go` | 拉起 WDA + 端口转发 + 就绪判定 |
| go-ios | `ios/tunnel/`、`ios/testmanagerd/`、`ios/forward/` | 隧道 / 跑 XCTest / 转发 |
| WDA | `WebDriverAgentLib/Utilities/FBW3CActionsSynthesizer.m:215-353` | 造手指路径(按下→移动→抬起) |
| WDA | `WebDriverAgentLib/Utilities/FBXCTestDaemonsProxy.m:106-131` | 交给 testmanagerd 注入 |
| WDA | `WebDriverAgentLib/Commands/FBElementCommands.m` | `/wda/tap` 等 HTTP 入口 |
| pymobiledevice3 | `remote/core_device/hid_service.py` | CoreDevice 原生 HID 点击/键盘 + 鉴权门 |
| pymobiledevice3 | `remote/core_device/display_service.py` | CoreDevice H.265 投屏 start_video_stream |
| pymobiledevice3 | `remote/core_device/MOTION_TEAR_FINDINGS.md` | H.265 运动撕裂调查(修不了的结论) |
| pymobiledevice3 | `remote/core_device/screen_capture_service.py` | CoreDevice 原生单帧截图 |
| pymobiledevice3 | `remote/tunnel_service.py` | iOS17 隧道核心(CoreDeviceTunnelService) |
| tidevice | `tidevice/_device.py:821/847` | 免 Xcode 拉 WDA(生成 XCTestConfiguration) |
| facebook-wda | `wda/__init__.py`(tap 844/swipe 892/screenshot 467) | Python 版 WDA 客户端参照 |
| sonic-agent | `bridge/ios/SibTool.java`、`websockets/IOSScreenWSServer.java` | 群控三件套组织 + MJPEG 抽帧 |
| ghost | `gitd/bots/common/ios.py`(normalize_wda_xml 1168) | 统一设备抽象 + 控件树归一化 |
