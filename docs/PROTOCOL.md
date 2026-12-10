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

## 二、客户端与设备传输机制

### 1. Android（USB / Wi-Fi ADB）
- 通过内置 `adb.exe` 发现设备并建立端口转发；
- 脚本与资源通过 `adb push` 增量推送到 `/data/local/tmp/agov-<pkg>/`（按 SHA256 跳过已存在的 `.so`、字库、OCR/YOLO 模型）；
- 通过 `adb shell` 启动可执行程序并实时读取标准输出/错误日志流。

### 2. iOS（`AGScript:8820`）
- 手机端通过 TrollStore 安装一次 `AGScript.ipa`；
- 局域网直连 `http://<ip>:8820` 或通过内置 `go-ios` 将 USB 设备的 `8820` 转发到本地端口；
- 复用现有接口：
  - `GET /v1/status`：查询运行状态与退出码；
  - `PUT /v1/program`：上传打包后的脚本与资源 ZIP（`Program.app/...`）；
  - `POST /v1/start` / `POST /v1/stop`：启动与停止脚本；
  - `GET /v1/log`：增量拉取脚本运行日志。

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
