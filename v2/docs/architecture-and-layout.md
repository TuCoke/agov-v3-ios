# v2 架构与目录（实际现状）

> 更新：2026-10-29　对应提交：`c4c7001`
> 本文只描述**代码里真实存在的结构**。目标设计见 `directory-structure.md`，两者差异见第 6 节。

## 1. 分层架构

```
┌─────────────────────────── 入口层 ───────────────────────────┐
│  控制台 WebSocket(/client)   MCP Server(/mcp)   HTTP API      │
│  server/internal/consolews   adapters/mcp       server/internal/app │
└───────────────────────────────┬───────────────────────────────┘
                                │  身份与权限统一在 identity/access
┌───────────────────────────────▼───────────────────────────────┐
│                       应用核心 core/                          │
│  identity   设备身份、租户、权限点                              │
│  devices    设备档案、在线状态、控制权（同设备单写者）            │
│  operation  一次操作：幂等键、目标独占、执行、回执、核对、审计     │
│  execution  持续任务：Run、状态机、排队、检查点、恢复             │
│  workflow   固定流程：定义、版本、编译、执行                     │
│  ai         AI 主循环：观察→决策→动作→反思                      │
│  scheduling 定时任务：计划、到点触发、补跑                       │
│  audit / events / artifact / integration  公共契约               │
└───────────────────────────────┬───────────────────────────────┘
                                │  core 只定义接口，不依赖具体实现
┌───────────────────────────────▼───────────────────────────────┐
│                      适配器 adapters/                         │
│  agentws(设备WS驱动)  mcp(对外工具)  mcpclient(调外部)          │
│  persistence/sqlstore(MySQL/SQLite)  models(厂商模型)          │
│  media(WebRTC)  artifactstore  credentials  eventstream        │
│  httpapi  functions  discovery  telemetry                      │
│  legacyagent / legacyvision（兼容旧实现）                       │
└───────────────────────────────┬───────────────────────────────┘
                                │  protocol 信封（注册/命令/回执/二进制帧）
┌───────────────────────────────▼───────────────────────────────┐
│                      设备侧                                   │
│  agent/          连接、分发、回执、心跳、自更新、保活            │
│  device/android/ 真正操作手机：input capture ui images ocr     │
│                  yolo app files info media system network      │
│  device/ios/     后端与驱动适配（WDA/coredevice/trollstore）    │
│  device/esp32/   硬件输入（OTG/BLE/固件）                      │
└───────────────────────────────────────────────────────────────┘
```

依赖方向只有一条：**入口 → core → 接口 ← adapters → 设备**。
`protocol` / `capability` 是公共契约，不依赖任何上层。

## 2. 一条命令的完整链路

```
控制台点击 / MCP 工具调用 / 流程步骤 / AI 决策
        │
        ▼
operation.Execute(能力名, 目标, 输入, 幂等键)
        │
        ├─ ① 授权      identity/access：谁能对这台设备做这个动作
        ├─ ② 目标独占   operation_targets：同一设备同时只允许一个操作
        ├─ ③ 控制权     devices.Controller：人工/工具/AI 谁在控制这台设备
        ├─ ④ 写入凭据   execution_device_leases：落库的 fence，防旧指令串进新执行
        └─ ⑤ 设备隔离   device_execution_holds：结果未确认时挡住后续写入，等人核对
        │
        ▼
agentws.QueryContext(命令, 超时)   ← 等设备回执，按 id 配对
        │
        ▼
agent/kernel 分发 → device/android 对应能力包 → 执行 → 回执
```

**例外：实时输入帧**（触摸按下/移动/抬起）不走这条链路。

```
触摸帧 → 判定为 ClassInput → 控制会话校验 → 直发
        不建操作记录、不等回执、移动帧可丢、按下/抬起必达
```
原因：帧是连续流，按业务动作处理会互相排队，抬起帧被挤掉就会变成长按。

## 3. 能力分类（执行通道的唯一事实来源）

| Class | 命令示例 | 走哪条路 | 排队 | 回执 | 审计 |
|---|---|---|---|---|---|
| `observation` | `screenshot` `ui_dump` `ocr` `yolo` | 直发 | 可并行 | 有 | 按需 |
| `control` | `video_start` `webrtc_ice` | 直发 | 直发 | 有 | 一条 |
| `input` | `touch`（按下/移动/抬起） | 输入通道 | 不排队 | 无 | 手势聚合 |
| `action` | `tap` `swipe` `key` `text` | Operation | 同设备排队 | 必须 | 一条操作 |

分类写在 `capability.Definition.Class` 里，由 `deviceCommandClass()` 统一判定，
入口（控制台/工具）只按类别派发，不再各自用 if 猜。

## 4. 实际目录树

```
v2/
├── go.work  go.mod  go.sum  README.md  CONTRIBUTING.md
│
├── protocol/            6 文件   513 行  ✅ 信封/命令/回执/能力声明
├── capability/          3 文件   182 行  ✅ 能力定义与注册（含 Class）
│
├── core/              111 文件 13688 行  测试33
│   ├── identity/        身份、租户、权限点
│   ├── devices/         设备档案、控制权、输入会话
│   ├── operation/       操作：幂等、独占、执行、核对
│   ├── execution/       Run 状态机、排队、检查点、恢复
│   ├── workflow/        流程定义、版本、编译、执行
│   ├── ai/              AI 主循环与动作协议（OpenAutoGLM 方言）
│   ├── scheduling/      定时任务
│   ├── audit/ events/ artifact/ integration/   公共契约
│
├── adapters/          121 文件 17186 行  测试26
│   ├── agentws/         设备 WS 驱动、回执配对、输入通道、WebRTC 转发
│   ├── mcp/             对外 MCP Server（82 工具，含 ocr/yolo/tap 等）
│   ├── mcpclient/       调用外部 MCP 工具
│   ├── persistence/sqlstore/   MySQL/SQLite 实现与迁移
│   ├── models/ media/ artifactstore/ credentials/ eventstream/
│   ├── httpapi/ functions/ discovery/ telemetry/
│   └── legacyagent/ legacyvision/   兼容旧实现
│
├── server/             57 文件 10558 行  测试8
│   ├── cmd/             server dbinit token import migrate rotate-key
│   │                    tenant-import material-import localserver brain headless
│   ├── internal/
│   │   ├── app/         装配、路由、HTTP 入口、生命周期
│   │   ├── consolews/   控制台 WS（命令路由、按 Class 分流）
│   │   ├── scheduler/   定时任务触发
│   │   ├── campaign/    批量任务
│   │   └── release/     内核制品与发布
│   └── site/            官网静态页
│
├── agent/              49 文件  5394 行  测试4
│   ├── cmd/agent/       手机端入口
│   ├── core/            连接、分发、回执、连接代次
│   ├── commands/        命令 → 能力 的桥接（98 条命令）
│   ├── kernel/ transport/ discovery/ keepalive/ selfupdate/
│   ├── pausegate/       停机闸
│   └── webrtc/          投屏发布端
│
├── device/             50 文件  8949 行  测试2
│   ├── android/         input capture ui images ocr yolo app info
│   │                    files media system network bridge resources
│   ├── ios/             driver wda coredevice trollstore activator
│   └── esp32/           otg ble common flasher
│
├── apps/               90 文件  8027 行
│   ├── console/         React 控制台 + Tauri 壳（源码）
│   ├── local-kernel/    单机版启动入口
│   ├── android-cloud/   云控 APK 壳
│   ├── android-local/   单机版 APK
│   └── sdk/             Go SDK / stub / cli / ide / examples
│
├── business/           10 文件  1124 行  测试1  业务动作与业务核对
│
├── deploy/             无 Go 代码（脚本与配置）
│   ├── build/           build.ps1（server/agent/local-kernel/console）
│   ├── android/         install.ps1 watchdog.sh
│   ├── server/          Dockerfile compose.yaml start.ps1
│   ├── network/         nginx.conf
│   └── manifests/       artifacts.json
│
├── tests/              1 文件（recovery/fence_test.go）+ README
├── tools/              3 文件   391 行（迁移工具等）
├── docs/               文档
├── third_party/        第三方源码与许可
├── dist/               构建产物（不入库）
└── work/               构建中间产物
```

**Go 代码合计 66,052 行**（`go` 源码行；不含 `dist/`、`work/` 等构建产物）。

## 5. Go 模块划分

`go.work` 只有 `use .`：主产品是**一个模块** `autogov1/v2`
（含 `server` `core` `adapters` `agent` `device` `business`）。

另有 6 个**独立发布**的模块，不在工作区里，各自维护 `go.mod`：

```
apps/sdk/go          Go SDK 真实实现
apps/sdk/stub        自动生成的开发空壳
apps/sdk/cli         初始化/构建/部署 CLI
apps/sdk/examples    用户项目示例
business/apps        独立业务程序
device/ios/activator iOS 激活工具
```

## 6. 与目标设计的差异

目标树里的目录**都已经建出来了**，差别在完成度：

| 目录 | 目标 | 现状 |
|---|---|---|
| `protocol` / `capability` | 完整契约 | ✅ 已实现（体量小，因为只放契约） |
| `core` | 全部运行核心 | ✅ 11 个包齐全，13.7k 行、33 个测试 |
| `adapters` | 全部技术实现 | ✅ 17 个包，17.2k 行、26 个测试 |
| `server` | 云端专有 | ✅ cmd 11 个入口 + internal 5 个包 |
| `agent` | 设备程序 | ✅ 49 文件；`cmd/` + `internal/` 已拆 |
| `device` | 可复用设备能力 | ✅ android 14 子包；ios/esp32 已迁入 |
| `apps` | 各产品入口 | 🟡 源码在，控制台构建产物未入库 |
| `business` | 具体业务 | 🟡 仅 1.1k 行，业务规则还在 `core/workflow` 里 |
| `deploy` | 交付 | 🟡 只有脚本，无 Go |
| `tests` | 跨模块验证 | ❌ 仅 1 个 fence 测试；协议/租户/恢复用例仍散在各包 |
| `tools` | 诊断与迁移 | 🟡 3 个迁移工具 |

## 7. 部署形态

```
单台 Linux（49.235.187.13）
├── autogov-server  :9091   systemd 常驻，模块化单体（不分微服务）
│   ├── /agent      设备 WS
│   ├── /client     控制台 WS
│   ├── /mcp        MCP StreamableHTTP
│   └── /           官网 + /console/ 控制台
├── MySQL 8.4（docker，同机 3306）
└── TURN/STUN :3478 + WebRTC UDP :10000

手机侧
└── agent（Go+cgo 静态二进制）+ AutoAgent APK 壳 / Magisk 模块
```

**云端是模块化单体，不是微服务**：`core` 的 11 个包同进程装配，靠接口解耦；
只有"设备"这一层是按机器分布的。
