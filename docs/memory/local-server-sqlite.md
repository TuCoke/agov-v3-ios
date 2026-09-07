---
name: local-server-sqlite
description: 本地版服务端(纯 Go SQLite 双后端 + localserver 启动器 + client-portable -Local 打包)
metadata:
  type: project
---

为"本地自用、不上公网"做的本地版服务端(见 [[rom-inject-tiffany-progress]] 的本地 127 模型)。2026-09-07 已实现并端到端验证。

## store 加 SQLite 双后端(server/store)
- 核心零依赖 store(hub/automation/router/mcp/brain 都不 import store),store 是唯一碰 SQL 的包 → 加后端只改这一个包。
- 驱动 **`modernc.org/sqlite`**(纯 Go 零 cgo,`CGO_ENABLED=0` 能编;绝不用 mattn/go-sqlite3)。go.mod 已加 v1.58.0。
- `store.Open` 按 DSN 分派:`file:`/`sqlite:` 前缀或不含 `@tcp(` → SQLite;否则 MySQL(**线上行为一行没变**)。`DB.driver` 记后端名,`Driver()` 返回它。
- **坑(已修)**:openSQLite 必须把 `file:` 和 `sqlite:` 两个前缀**都剥掉**给 modernc 裸路径——Windows 盘符 `file:C:\...` 是非法 URI,会报 `unable to open database file (14)`。并 MkdirAll 父目录。
- `migrate()`:sqlite 走 `migrateSQLite()`——不重放 MySQL 历史迁移(本地库都全新),直接建"最终 schema"(`sqliteSchema`,13 表最终态:去 ENGINE/CHARSET、内联 KEY 拆成 CREATE INDEX、VARBINARY→BLOB、MEDIUMTEXT→TEXT、AUTO_INCREMENT→INTEGER PK AUTOINCREMENT,全 IF NOT EXISTS 幂等)。MySQL 的 `migrations` 一行没改。
- 运行时方言分支就 3 处:flow.go(ON DUPLICATE KEY→`ON CONFLICT(tenant,name) DO UPDATE SET x=excluded.x`)、rbac.go(→`ON CONFLICT(id)`)、device.go(INSERT IGNORE→`INSERT OR IGNORE`)。
- **改 store 后要重编所有用 store 的二进制**:autogov-server.exe、token.exe、dbinit 等(旧的还只认 MySQL,会报"连接串格式不对")。

## localserver = 现有 server 二进制 + 启动器(不新写 Go main)
- store 支持 SQLite 后,`autogov-server.exe` 传个 `file:` DSN 就是本地服务端。
- `server/cmd/localserver/`:`run-local.ps1`(设 SQLite DSN=file:./data/autogov.db + AUTOGO_STRICT 不设[空token匿名进首个租户] + 起服务端 + 给 USB 手机 adb reverse + 开控制台)、`本地服务端.bat`(ASCII/CRLF 双击壳)、README。

## 打包:client-portable/build-portable.ps1 加 `-Local`
- `-Local`:没显式给 -Server 就把 $Server 默认成 127.0.0.1:9091(前端/Tauri 都烧成连本机);装配段把 `server\autogov-server.exe`→`localserver.exe` + `server\web` + 两个启动器打进包。产物:一个文件夹 = 云控台 + localserver.exe + web + agent payload,解压即用、无外部服务。
- 用法:`build-portable.ps1 -Local`(要先在 server\ 编好 autogov-server.exe)。

## 端到端验证(2026-09-07)
CGO_ENABLED=0 编 autogov-server.exe/token.exe → `file:` DSN 起服务端(`存储: sqlite`)→ token.exe 发卡/列出读写通(autogov.db 落盘 160KB)→ 起到 :9091 → **雷电 AVD 的 agent 连上、`设备上线`** → 全程零 MySQL 纯 Go。

## 待办
- 跑一次完整 `build-portable.ps1 -Local` 出本地包 + 冒烟(重编 Tauri 前端+agent,几分钟)。
