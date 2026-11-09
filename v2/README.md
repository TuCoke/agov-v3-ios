# Agent CGO v2

v2 是重构后的独立工作区：协议契约、应用核心、适配器、服务端、设备程序、控制台都在这里。
仓库根目录的旧版代码保留不动，本目录**不通过软链接、旧模块 replace 或复制运行数据**依赖旧版。

## 架构

```
┌─────────────────────────── 入口层 ───────────────────────────┐
│  控制台 WS(/client)      MCP Server(/mcp)      HTTP API        │
│  internal/consolews      adapters/mcp          internal/app    │
└───────────────────────────────┬───────────────────────────────┘
                                │  身份与权限统一在 identity/access
┌───────────────────────────────▼───────────────────────────────┐
│                       应用核心 core/                          │
│  identity  devices  operation  execution  workflow  ai        │
│  scheduling  audit  events  artifact  integration              │
└───────────────────────────────┬───────────────────────────────┘
                                │  core 只定义接口，不依赖具体实现
┌───────────────────────────────▼───────────────────────────────┐
│                      适配器 adapters/                         │
│  agentws  mcp  mcpclient  persistence  models  media          │
│  artifactstore  credentials  eventstream  httpapi  telemetry  │
│  legacyagent  legacyvision（兼容旧实现）                       │
└───────────────────────────────┬───────────────────────────────┘
                                │  protocol 信封（注册/命令/回执/二进制帧）
┌───────────────────────────────▼───────────────────────────────┐
│                          设备侧                               │
│  agent/           连接、分发、回执、心跳、保活、自更新           │
│  device/android/  input capture ui images ocr yolo app info … │
│  device/ios/      WDA / coredevice / trollstore               │
│  device/esp32/    OTG / BLE / 固件                            │
└───────────────────────────────────────────────────────────────┘
```

依赖方向只有一条：**入口 → core → 接口 ← adapters → 设备**。
`protocol` / `capability` 是公共契约，不依赖任何上层。

### 一条命令怎么走

```
控制台点击 / MCP 工具 / 流程步骤 / AI 决策
  → operation.Execute
      ├ ① 授权      谁能对这台设备做这个动作
      ├ ② 目标独占   同一设备同时只允许一个操作
      ├ ③ 控制权     人工 / 工具 / AI 谁在控制（同设备单写者）
      ├ ④ 写入凭据   落库的 fence，防旧指令串进新执行
      └ ⑤ 设备隔离   结果未确认时挡住后续写入，等人核对
  → agentws.QueryContext（等回执）
  → agent/kernel 分发 → device/android 能力包 → 执行 → 回执
```

**实时输入帧是例外**：触摸按下/移动/抬起判定为 `ClassInput`，走控制会话直发，
不建操作记录、不等回执、移动帧可丢、按下/抬起必达。
（帧按业务动作排队，抬起帧被挤掉，设备端就表现成长按。）

能力分四类，写在 `capability.Definition.Class`：

| Class | 命令 | 通道 | 排队 | 回执 |
|---|---|---|---|---|
| `observation` | screenshot / ui_dump / ocr / yolo | 直发 | 可并行 | 有 |
| `control` | video_start / webrtc_* | 直发 | 直发 | 有 |
| `input` | touch（按下/移动/抬起） | 输入通道 | 不排队 | 无 |
| `action` | tap / swipe / key / text | Operation | 同设备排队 | 必须 |

## 目录

```
v2/
├── go.work  go.mod  go.sum  README.md  CONTRIBUTING.md
│
├── protocol/            6 文件    513 行   信封/命令/回执/能力声明
├── capability/          3 文件    182 行   能力定义与注册（含 Class）
│
├── core/              111 文件 13,688 行   测试 33
│   ├── identity/        身份、租户、权限点
│   ├── devices/         设备档案、控制权、输入会话
│   ├── operation/       操作：幂等、目标独占、执行、核对
│   ├── execution/       Run 状态机、排队、检查点、恢复
│   ├── workflow/        流程定义、版本、编译、执行
│   ├── ai/              AI 主循环与动作协议
│   ├── scheduling/      定时任务
│   └── audit/ events/ artifact/ integration/
│
├── adapters/          121 文件 17,186 行   测试 26
│   ├── agentws/         设备 WS 驱动、回执配对、输入通道、媒体转发
│   ├── mcp/             对外 MCP Server（86 工具）
│   ├── mcpclient/       调用外部 MCP
│   ├── persistence/sqlstore/   MySQL / SQLite 实现与迁移
│   └── models/ media/ artifactstore/ credentials/ eventstream/
│       httpapi/ functions/ discovery/ telemetry/ legacyagent/ legacyvision/
│
├── server/             57 文件 10,558 行   测试 8
│   ├── cmd/             server dbinit token import migrate rotate-key
│   │                    tenant-import material-import localserver brain headless
│   ├── internal/        app(装配/HTTP) consolews(控制台WS) scheduler campaign release
│   └── site/            官网静态页
│
├── agent/              49 文件  5,394 行   测试 4
│   ├── cmd/agent/       手机端入口
│   ├── core/            连接、分发、回执、连接代次
│   ├── commands/        命令 → 能力 桥接（98 条命令）
│   └── kernel/ transport/ discovery/ keepalive/ selfupdate/ pausegate/ webrtc/
│
├── device/             50 文件  8,949 行   测试 2
│   ├── android/         input capture ui images ocr yolo app info
│   │                    files media system network bridge resources
│   ├── ios/             driver wda coredevice trollstore activator
│   └── esp32/           otg ble common flasher
│
├── apps/               90 文件  8,027 行   console / local-kernel / android-cloud
│                                          / android-local / sdk
├── business/           10 文件  1,124 行   测试 1
├── deploy/             无 Go：build/ android/ server/ network/ manifests/
├── tests/              跨模块用例（目前只有 recovery/fence_test.go）
├── tools/              3 文件    391 行   迁移工具
├── docs/               设计与契约文档
├── third_party/        第三方源码与许可
└── dist/ work/         构建产物（不入库）
```

**Go 合计约 66,000 行。**

`go.work` 只 `use .`：主产品是**一个模块** `autogov1/v2`；
`apps/sdk/{go,stub,cli,examples}`、`business/apps`、`device/ios/activator`
各自保留独立 `go.mod` 以便单独发布，不进工作区。

## 构建与运行

在本目录执行。不要在旧版根目录用旧 `go.work` 构建本目录的包。

```powershell
Set-Location <repo>\v2
go build -mod=readonly ./server/cmd/...
```

统一构建入口：

```powershell
./deploy/build/build.ps1 -Target server
./deploy/build/build.ps1 -Target console
./deploy/build/build.ps1 -Target agent -Abi arm64-v8a
./deploy/build/build.ps1 -Target local-kernel -Abi arm64-v8a
```

Android 构建需要 `ANDROID_NDK_HOME`、`ANDROID_SDK_ROOT`、`OPENCV_ANDROID_HOME`，
以及对应 ABI 的 `libyolo.so`、`libppocr.so`。构建器会**重新编译本目录的 Java 桥**并生成 dex，
不会从旧目录取现成产物充数。

本地起服务端（SQLite）：

```powershell
$env:AUTOGO_V2_DATA_DIR = "./data"
$env:AUTOGO_V2_MYSQL_DSN = "file:./data/server.db"
$env:AUTOGO_V2_ALLOW_ANONYMOUS = "1"
./deploy/server/start.ps1          # 默认 127.0.0.1:9092，控制台开发代理同端口
```

首次启动会在日志里打印**初始租户 token** 与 **admin 密码**（只显示一次）。

配置一律 `AUTOGO_V2_` 前缀：`AUTOGO_V2_MYSQL_DSN`、`AUTOGO_V2_DATA_DIR`、
`AUTOGO_V2_TOKEN_KEY`、`AUTOGO_V2_INTEGRATIONS_FILE`、`AUTOGO_V2_VERIFIERS_FILE`、
`AUTOGO_V2_STRICT`。SDK 的 `AGOV_*` 与单机产品的 `GOMATON_*` 各管各的。

> 用 MySQL 时，库的排序规则要和既有表一致（`utf8mb4_general_ci`），
> 否则新建表与老表 JOIN 会报 `Illegal mix of collations`。
> 不要让 v2 与旧版共享生产数据库或数据目录。

## 测试

```powershell
go test ./core/... ./adapters/... ./server/...
```

## 文档

| 内容 | 位置 |
|---|---|
| 架构图与**实际**目录树 | [docs/architecture-and-layout.md](docs/architecture-and-layout.md) |
| 目标目录与迁移映射 | [docs/directory-structure.md](docs/directory-structure.md) |
| 实施状态与缺项 | [docs/implementation-status.md](docs/implementation-status.md) |
| 架构边界 | [docs/architecture/overview.md](docs/architecture/overview.md) |
| iOS SDK 建设方案（参考 AutoGo，待实施） | [docs/proposals/ios-sdk-autogo.md](docs/proposals/ios-sdk-autogo.md) |
| 工具/Operation 执行语义 | [docs/tool-execution.md](docs/tool-execution.md) |
| 控制权、fence、隔离 | [docs/device-execution-safety.md](docs/device-execution-safety.md) |
| Run 日志与恢复 | [docs/run-journal.md](docs/run-journal.md) |
| 流程版本与等待恢复 | [docs/workflow-revisions.md](docs/contracts/workflow-recovery.md) |
| 定时任务 | [docs/persistent-schedules.md](docs/persistent-schedules.md) |
| 业务核对 | [docs/contracts/business-verification.md](docs/contracts/business-verification.md) |
| 多租户迁移 | [docs/tenant-migration.md](docs/tenant-migration.md) |
| 端到端测试与缺陷记录 | [docs/e2e-test-report.md](docs/e2e-test-report.md) |
| 开发约束 | [CONTRIBUTING.md](CONTRIBUTING.md) |
| 新旧源码对应表 | [docs/source-map.json](docs/source-map.json) |

## 交付边界

**已验证**（模拟器 x86_64 / Android 9）：

- 编译：主模块 + 6 个独立模块 `go build` / `go vet` 通过
- 服务端：SQLite 与 MySQL 均能起，自动迁移（v1 库 27 表 → v2 46 表）
- 设备链路：注册、投屏（WebRTC）、点击/拖动/按键、OCR（33+ 段文字）、YOLO（46ms/帧）、IME 切换
- 控制台：设备列表、画面上操作、日志面板
- 测试：75 个单元测试（命令分类、全表覆盖、指针记账、租约/隔离等）

**未验证 / 待办**：

- v2 agent 在**真机**上的完整验收（iOS 原生制品同样未验收）
- `tests/` 跨模块用例（协议兼容、租户越权、断线恢复）仍缺
- 控制台的"设备隔离"面板（目前解除隔离要走 API）
- `execution_dispatch_guard` 是全局单行，设备量大时是跨租户排队点

旧版不会被自动删除，数据库与设备也不会被自动迁移。
