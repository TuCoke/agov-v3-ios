# Agent CGO v2

新版重构代码的独立工作区。仓库根目录原有代码保留；本目录不通过软链接、旧模块 replace 或复制运行数据来依赖旧版。

当前主模块是 `autogov1/v2`，使用单一 `go.mod` 维护同一产品的依赖。目录负责划分职责，不等于每个目录都需要独立模块或独立部署。SDK、业务程序及 iOS 激活工具保留各自发布模块。

## 入口

| 内容 | 位置 |
|---|---|
| 实际目录与职责 | [docs/directory-structure.md](docs/directory-structure.md) |
| 当前实施状态及缺项 | [docs/implementation-status.md](docs/implementation-status.md) |
| 架构边界 | [docs/architecture/overview.md](docs/architecture/overview.md) |
| 开发约束 | [CONTRIBUTING.md](CONTRIBUTING.md) |
| 云端启动 | `server/cmd/server` |
| Android Agent 启动 | `agent/cmd/agent` |
| 单机内核启动 | `apps/local-kernel/cmd/kernel` |
| 控制台 | `apps/console` |
| 数据库迁移计划 | `server/cmd/migrate` |
| 旧文件素材迁入计划 | `server/cmd/material-import` |
| 内核升级说明 | [docs/operations/kernel-update.md](docs/operations/kernel-update.md) |
| 共享素材契约 | [docs/contracts/material-storage.md](docs/contracts/material-storage.md) |
| 新旧源码对应表 | [docs/source-map.json](docs/source-map.json) |

## 开发与构建

在本目录执行。不能在旧版根目录下使用旧 `go.work` 构建新版包。

```powershell
Set-Location D:\work\ttt\agent-cgo\v2
go build -mod=readonly ./server/cmd/...
```

统一构建入口：

```powershell
./deploy/build/build.ps1 -Target server
./deploy/build/build.ps1 -Target console
./deploy/build/build.ps1 -Target agent -Abi arm64-v8a
./deploy/build/build.ps1 -Target local-kernel -Abi arm64-v8a
```

Android 构建需要 `ANDROID_NDK_HOME`、`ANDROID_SDK_ROOT`、`OPENCV_ANDROID_HOME`，以及对应 ABI 的 `libyolo.so`、`libppocr.so`。构建器会重新编译本目录的 Java 桥，缺少依赖时明确报错，不会从旧目录取一个 dex 或二进制充数。

新版配置采用 `AUTOGO_V2_` 前缀，包括 `AUTOGO_V2_MYSQL_DSN`、`AUTOGO_V2_DATA_DIR`、`AUTOGO_V2_TOKEN_KEY` 和 `AUTOGO_V2_INTEGRATIONS_FILE`。SDK 的 `AGOV_*` 与单机产品的 `GOMATON_*` 配置保持各自用途。

`AUTOGO_V2_VERIFIERS_FILE` 可配置固定版本的业务核对规则：任务页通过已注册只读工具查询并判定结果，保存独立结论、共享加密证据和审计。配置、接口与尚未实现的边界见 [业务核对契约](docs/contracts/business-verification.md)。

规则可选 `polling` 策略，支持任务结束后原子预约后台核对、持续查询、服务重启恢复、历史和取消；次数、有效期及租户预算均有上限。人工修改结论后后台停止，详见 [后台核对契约](docs/contracts/verification-background.md)。

固定流程的人工确认/回调等待已接入加密检查点和跨实例接续，等待期间释放执行槽并保留设备预约。此功能不重放在途动作，也不覆盖 AI 闭包和任意断点恢复，详见 [流程恢复契约](docs/contracts/workflow-recovery.md)。

准备独立数据库后，可手动启动：

```powershell
$env:AUTOGO_V2_MYSQL_DSN = "file:./data/server.db"
./deploy/server/start.ps1
```

默认启动脚本使用 `127.0.0.1:9092`，控制台开发代理也使用此端口。默认关闭匿名访问。不要让新版与旧版共享生产数据库或数据目录。

## 当前交付边界

已经建立真实源码目录并迁入已有实现，同时补充了设备命令日志/查询/执行前取消、操作结果持久化、凭据引用与更新、证据存储、事件续传、cron 日历调度和人工/回调等待逻辑。

本批继续编写了跨实例设备租约、排队任务恢复、Agent 写入栅栏、工具调用预算、主密钥轮换、设备归属变更隔离和历史诊断日志。上述新代码未编译或运行验证；只能恢复明确允许恢复且尚未开始的任务，不能自动重播已经开始的业务动作。共享素材及图片数据库、编辑版本控制和内核重连核对也已编写。完整业务验证/补偿、流程断点接续、图片生命周期与发布治理等仍见实施清单。Android/iOS 原生制品及真机也尚未验收。

本批新增了部分测试源码，但遵照用户要求没有运行编译、构建或测试。历史批次的通过结果不能代表当前代码已通过。旧版不会被自动删除，数据库及设备也不会被自动迁移。
