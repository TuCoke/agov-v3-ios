# AGOV Cloud v4 — 统一通信协议与 `.agpkg` 规范

## 一、统一设备模型（Android / iOS 同构）

云控台屏蔽系统差异，将每台受控手机抽象为 **`Device -> Display[]`**：
- `displayId = 0`：手机物理主屏；
- `displayId > 0`：AGOV 虚拟屏实例（每台手机可同时运行多个独立虚拟屏）。

```json
{
  "id": "6301f9c4",
  "platform": "android",
  "transport": "usb",
  "endpoint": "6301f9c4",
  "model": "Xiaomi 13",
  "osVersion": "14",
  "alias": "01号机",
  "groupId": "default",
  "online": true,
  "battery": 86,
  "width": 1080,
  "height": 2400,
  "displays": [
    { "displayId": 0, "name": "物理主屏", "width": 1080, "height": 2400, "virtual": false },
    { "displayId": 1, "name": "虚拟屏 #1", "width": 720, "height": 1280, "virtual": true, "appBundle": "com.ss.android.ugc.aweme" }
  ]
}
```

---

## 二、客户端与设备传输机制（统一 `/v1/...` 成品协议，零源码）

Android（`agov-agent` 成品，经 `adb forward` 映射 `18821`）与 iOS（`AGScript.ipa` 成品，局域网/USB `8820`）对外暴露**完全统一的 `/v1/...` 控制接口**：

| 接口 | 方法 | 内部调用的 SDK 能力 |
| :--- | :--- | :--- |
| `/v1/status` | `GET` | `device` 设备信息、电量、系统版本、活跃 `displays[]`（物理屏 + 虚拟屏） |
| `/v1/screenshot?displayId=N` | `GET` | `core.ScreenImage(displayId)` 零拷贝抓帧（支持物理屏与虚拟屏） |
| `/v1/stream?displayId=N&fps=20` | `GET` | `core.WithScreenFrame(displayId)` 持续低延迟帧流（兼容所有安卓品牌与虚拟屏） |
| `/v1/input` | `POST` | `motion` 低延迟触控/滑动/按键 + `ime.InputText` 原生中文输入 |
| `/v1/vdisplay/create` | `POST` | `vdisplay.Create(...)` 在手机端创建新虚拟屏并返回 `displayId` |
| `/v1/vdisplay/{id}` | `DELETE` | 销毁指定虚拟屏 |
| `/v1/program` / `/v1/start` / `/v1/stop` / `/v1/log` | `PUT/POST/GET` | 部署并运行第三方在 OpenIDEA 编译的 `.agpkg` 成品脚本并回传日志 |

> **安全边界**：`agov-cloud` 桌面安装包仅携带编译好的 `agov-agent`（ARM64 ELF）与 `AGScript.ipa` 成品文件，不包含任何 SDK 源码；未烧录 `agov-agent` 的安卓新机自动回落到原生 ADB 基础通道作为兜底。

---

## 三、实时 WebSocket 总线协议（桌面后端 ↔ 前端 / 远程主控）

### 1. 控制信令（JSON）
- `device.list` / `device.updated`：设备上下线与状态变更；
- `screen.subscribe` / `screen.unsubscribe`：按需订阅/取消某设备指定 `displayId` 的画面流（支持 `wall` 低码率与 `control` 高画质两档）；
- `input.sync`：一控多归一化输入指令（坐标 `x, y ∈ [0.0, 1.0]`，自动适配不同分辨率与 Android/iOS 混控）：
  ```json
  {
    "deviceIds": ["6301f9c4", "ios-192.168.10.165"],
    "input": {
      "action": "tap",
      "displayId": 0,
      "x": 0.50,
      "y": 0.72,
      "jitterMs": 80
    }
  }
  ```
- `script.deploy` / `script.start` / `script.stop` / `script.log`：脚本生命周期与日志流。

### 2. 二进制媒体帧（Binary Frame）
16 字节固定包头 + 载荷：
`[Magic 2B: "AG"][Type 1B: 0x01=H264, 0x02=AAC, 0x03=JPEG][DisplayID 1B][Flags 1B: Bit0=KeyFrame][Timestamp 8B][PayloadLen 3B] + Payload`

---

## 四、标准脚本包规范（`.agpkg`）

由 OpenIDEA 一键打包生成，标准 ZIP 归档结构：

```text
demo-v1.0.0.agpkg
├── manifest.json          # 包元数据、支持平台列表与文件 SHA256 清单
├── params.schema.json     # JSON Schema，云控台自动生成配置表单与 Excel 导入模板
├── bin/
│   ├── android-arm64      # Go 交叉编译的 Android 可执行文件（已内置 SDK）
│   └── ios-arm64          # Go 编译的 iOS 可执行文件（已内置 SDK）
└── resources/             # 图片模板、字库、OCR/YOLO 模型、静态资源
```

**参数注入方式（零改 SDK）**：云控合并「全局参数 + 单机覆盖参数」后写入临时 JSON 文件，通过环境变量 `AGOV_TASK_PARAMS` 传给脚本进程。

---

## 五、客户端 ↔ 云端 `AGOV Server` 核心 API

| 接口 | 方法 | 说明 |
| :--- | :--- | :--- |
| `/api/v1/auth/login` | `POST` | 账号/卡密登录（RSA 加密载荷 + 签名 + 时间戳防重放） |
| `/api/v1/auth/heartbeat` | `POST` | 定时保活、上报在线设备数/虚拟屏数、校验套餐配额 |
| `/api/v1/stats/report` | `POST` | 上报脚本执行次数、成功率与设备活跃事件 |
| `/api/v1/relay/ticket` | `POST` | 申请 FRP 中转临时通行证（与 `frps` 动态鉴权联动） |
| `/api/v1/update/latest` | `GET` | 获取当前通道（`stable`/`beta`）的 `latest.json` 更新清单 |
| `/api/v1/rentals/mine` | `GET` | 查询当前账号租入/租出的设备列表与到期时间 |
