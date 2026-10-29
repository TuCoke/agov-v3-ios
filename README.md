# AutoGo 云控平台（安卓自动化）

跨网远程控制安卓设备，并在设备上执行自动化动作：点击 / 输入 / 截图 / OCR / 找图 / 固定流程 / AI 决策。

**三端**：设备端 Agent（手机）↔ 服务端（云）↔ 控制台（浏览器 / 桌面客户端）。
云端是**模块化单体**，不是微服务；只有"设备"这一层按机器分布。

---

## 仓库结构：v1 与 v2 并存

| 目录 | 说明 | 状态 |
|---|---|---|
| **`v2/`** | 重构后的完整实现：协议契约 + 应用核心 + 适配器 + 服务端 + 设备程序 + 控制台 | **开发主线** |
| `server/` `agent/` `agent-sdk/` `android-agent/` `locaAgent/` `local-kernel/` | v1 实现（线上当前跑的就是这套） | 遗留维护 |
| `deploy-server/` `deploy-phone/` `deploy-rom/` `magisk-module/` `client-portable/` | v1 的部署与打包脚本 | 遗留 |
| `design/` `handbook/` | v1 设计文档与历史记录 | 参考 |
| `docs/v2/` | v2 的设计与**现状**文档 | 随代码更新 |

> v2 的目标是把上面这些收拢成一套：`protocol`/`capability` 契约、`core` 运行核心、
> `adapters` 技术实现、`device` 可复用设备能力、`apps` 各入口、`deploy` 交付。

---

## 从哪读起

| 你想了解 | 去看 |
|---|---|
| **v2 架构图 + 实际目录树** | [v2/README.md](v2/README.md) |
| v2 架构、目录、与目标的差异（更详细） | [v2/docs/architecture-and-layout.md](v2/docs/architecture-and-layout.md) |
| v2 目标目录设计（应然） | [docs/v2/directory-structure.md](docs/v2/directory-structure.md) |
| v2 实施状态与缺项 | [docs/v2/implementation-status.md](docs/v2/implementation-status.md) |
| v2 端到端测试与缺陷记录 | [v2/docs/e2e-test-report.md](v2/docs/e2e-test-report.md) |
| v1 设计文档 | [design/](design/) |

## v2 一图流

```
入口层   控制台WS(/client)   MCP Server(/mcp)   HTTP API
              ↓  身份与权限统一在 identity/access
core/    identity devices operation execution workflow ai scheduling …
              ↓  core 只定义接口，不依赖实现
adapters/ agentws mcp persistence models media artifactstore credentials …
              ↓  protocol 信封（注册/命令/回执/二进制帧）
设备侧   agent/（连接·分发·回执）+ device/android（input capture ui ocr yolo …）+ ios/esp32
```

依赖方向只有一条：**入口 → core → 接口 ← adapters → 设备**。

### 一条命令怎么走

```
控制台点击 / MCP 工具 / 流程步骤 / AI 决策
  → operation.Execute
      ├ ① 授权      谁能对这台设备做这个动作
      ├ ② 目标独占   同一设备同时只允许一个操作
      ├ ③ 控制权     人工 / 工具 / AI 谁在控制（同设备单写者）
      ├ ④ 写入凭据   落库的 fence，防旧指令串进新执行
      └ ⑤ 设备隔离   结果未确认时挡住后续写入，等人核对
  → agentws.QueryContext（等回执）→ agent/kernel → device/android → 回执
```

实时输入帧（触摸按下/移动/抬起）走控制会话直发，不建操作记录、不等回执，
移动帧可丢、按下/抬起必达 —— 否则抬起帧被挤掉，设备端就表现成长按。

---

## 快速开始（v2）

```powershell
cd v2
go build -mod=readonly ./server/cmd/...

$env:AUTOGO_V2_DATA_DIR = "./data"
$env:AUTOGO_V2_MYSQL_DSN = "file:./data/server.db"
$env:AUTOGO_V2_ALLOW_ANONYMOUS = "1"      # 仅本地；公网必须设 AUTOGO_V2_STRICT=1
./deploy/server/start.ps1                  # 默认 127.0.0.1:9092
```

首次启动会在日志里打印**初始租户 token** 与 **admin 密码**（只显示一次）。
设备端构建、模型部署、配置项见 [v2/README.md](v2/README.md)。

## 线上形态

```
单台 Linux
├── autogov-server :9091  systemd 常驻（当前是 v1 二进制）
│   ├── /agent   设备 WS      ├── /client  控制台 WS
│   ├── /mcp     MCP 端点     └── /        官网 + /console/ 控制台
├── MySQL 8.4（同机 docker，3306）
└── TURN/STUN :3478 + WebRTC UDP :10000

手机侧：agent（Go+cgo 静态二进制）+ AutoAgent APK 壳 / Magisk 模块
```

## 当前状态

| 项 | 状态 |
|---|---|
| v2 编译 | ✅ 主模块 + 6 个独立模块，`go build` / `go vet` 通过 |
| v2 测试 | 🟡 75 个单元测试；`tests/` 跨模块用例仍少 |
| v2 真机验证 | 🟡 模拟器已验证投屏/点击/按键/OCR/YOLO/IME；**真机未验收** |
| v2 上线 | 🟡 已用生产库副本在 `:9093` 完成启动与迁移验证（27→46 表） |
| 线上 v1 | ✅ 稳定运行（`:9091`） |

## 许可证

见 [third_party/licenses](third_party/) 与各子目录内的许可说明。
