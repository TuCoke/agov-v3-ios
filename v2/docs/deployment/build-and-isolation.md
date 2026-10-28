# 构建与隔离

以 `v2/` 为构建上下文，不从根目录的旧 `go.work` 构建新包。`deploy/build/build.ps1` 保存并恢复自身修改的环境变量，输出写入本目录 `dist/`。

控制台由 `apps/console` 构建到 `server/web`；Tauri 的前端目录也指向这里。旧版静态产物未复制，新旧前端不会混用。

Docker 构建：在 `v2/` 执行 `docker build -f deploy/server/Dockerfile .`。Compose 要求显式提供 `AUTOGO_V2_DSN`，容器内映射到 `AUTOGO_V2_MYSQL_DSN`。本轮没有执行 Docker 构建、启动容器或数据库迁移。

Android 运行文件使用 `/data/local/tmp/autogov2`。安装脚本默认仅安装，不启动；没有连接手机执行该脚本。新旧内核仍共享设备硬件资源，不能同时控制同一手机。

SDK、ROM、Magisk、iOS 和各 ABI 需要分别构建与验证。CI 仅提供手动的可移植 Go 包及控制台构建，不包含测试，也不替代这些平台的原生验收。
