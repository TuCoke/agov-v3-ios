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

准备独立数据库后，可手动启动：

```powershell
$env:AUTOGO_V2_MYSQL_DSN = "file:./data/server.db"
./deploy/server/start.ps1
```

默认启动脚本使用 `127.0.0.1:9092`，控制台开发代理也使用此端口。默认关闭匿名访问。不要让新版与旧版共享生产数据库或数据目录。

## 当前交付边界

已经建立真实源码目录并迁入已有实现，同时补充了设备命令日志/查询/执行前取消、操作结果持久化、凭据引用与更新、证据存储、事件续传、cron 日历调度和人工/回调等待逻辑。

这不表示文档全部功能已经完成。跨实例设备租约、可靠派发恢复、统一租户配额、完整业务验收/补偿、素材多进程存储等仍见实施清单。Android/iOS 原生制品及真机也尚未验收。

本轮没有新增或运行测试；编译、类型检查和打包结果记录在实施文档中。旧版不会被自动删除，数据库及设备也不会被自动迁移。
