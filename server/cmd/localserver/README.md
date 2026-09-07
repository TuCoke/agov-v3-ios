# localserver —— 本地版服务端(SQLite + 127 + 单租户)

## 这是什么
和线上 `server`(MySQL,公网多租户)**同一套核心**,只是换成本地自用形态:
- **存储 = 纯 Go SQLite**(`modernc.org/sqlite`,零 cgo)→ 一个 `autogov.db` 文件,无需装 MySQL。
- **网络 = 本地 127 + adb reverse**(`AUTOGO_STRICT` 不设 → 空 token 匿名进首个租户,单租户)。
- **产物 = 一个 exe + 一个 db 文件**,拷走就能跑,打进 `client-portable`。

## 为什么放在 server/cmd/localserver
- 和 `brain/headless/token/dbinit` 等命令并列,**同一 module `autogov1/server`**;
- 直接 `import autogov1/server/{hub,automation,router,store,flows}` 复用核心,**不用 replace、不用复制核心**。
- 核心(hub/automation/router/mcp/brain)本来就**零依赖 store**,天然可复用。

## 结构(定案:不新写 Go main,localserver = 现有 server 二进制 + 启动器)
store 支持 SQLite 后,现有 `autogov-server.exe` 传个 `file:` DSN 就是本地服务端 —— 无需再抽 main/写新 main(最省代码、零重复、线上 server 一行不动)。
    server/cmd/localserver/
      run-local.ps1   启动器:设 SQLite DSN(file:./data/autogov.db)+ 起服务端 + 给 USB 手机 adb reverse + 开控制台
      本地服务端.bat   双击壳(纯 ASCII/CRLF)→ 调 run-local.ps1
      README.md       本文件
    运行时生成:./data/autogov.db + ./data/(flows/素材/token.key)
打包时:把 `autogov-server.exe` 复制成 `localserver.exe` 放进 client-portable,和这两个启动器一起走。

## 依赖的改动(下一步做,都很小)
1. **store 加 SQLite 双后端**(唯一的真活,很小):
   - 引 `modernc.org/sqlite`;`store.Open` 按 DSN 前缀分派(`file:xxx.db`→SQLite,`user:pass@tcp(...)`→MySQL);
   - 方言差异**只有**:`ON DUPLICATE KEY UPDATE`×3(→SQLite `ON CONFLICT DO UPDATE`)+ `CREATE TABLE`×13 的 DDL + `AUTO_INCREMENT`×1。
   - **线上 MySQL 行为一行不变**(传 MySQL DSN 还走老路)。
2. **server/main.go 的 HTTP handler 复用方式**(待拍板):
   - 现状:handler 都在 `package main`(server/main.go),别的 main 不能 import。
   - 选项 A(推荐):把 main 的"装配 + 路由"抽成一个可复用包(如 `server/app`,`func Run(cfg)`),server 和 localserver 都调它、只是 cfg 不同(MySQL/strict vs SQLite/local)。**零重复、两个 main 都薄。**
   - 选项 B:localserver 自己写精简 handler(本地不要 login/多租户),少依赖但要重写一部分。

## 打包
产物 `localserver.exe` + 首次运行自建的 `autogov.db`,放进 `client-portable`(那个文件夹本来就装 agent 料)→ 一个文件夹 = 本地服务端 + agent,完整本地群控包。

## 现状
- [x] 建好目录 + 本说明(本次)
- [ ] store 加 SQLite 双后端(3 upsert + 13 DDL)
- [ ] 拍板 handler 复用方式(A 抽 app 包 / B 精简)→ 写 main.go
- [ ] 打进 client-portable
