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
- `server/cmd/localserver/`:`run-local.ps1`(设 SQLite DSN=file:./data/autogov.db + AUTOGO_STRICT 不设[空token匿名进首个租户] + 起服务端 + 给 USB 手机 adb reverse + 开控制台)、`本地服务端.bat`(ASCII/CRLF 双击壳)、README。**注:2026-09-07 后本地包不再带这两个启动器**(服务端已嵌进控制台 exe,见下),它们只留给"跑手机里/裸命令行"等特殊场景。

## 单 exe 内嵌服务端(2026-09-07,用户要"一个 exe,后端也编译进去")
- **控制台 exe 自带后端**:Go 服务端二进制在【编译期】被 `include_bytes!` 嵌进 Tauri 控制台 exe,启动时自解压到 `data\localserver.exe` 再拉起(无窗口,`CREATE_NO_WINDOW`),关窗口时 `stop()` 收掉子进程。用户只见/只双击一个 exe。
- **文件**:`server/webapp/src-tauri/src/flash/localsrv.rs`(新;`start(app)`/`stop()`,后台线程自解压+spawn+adb reverse;`needs_write` 按大小判是否重写;`STOPPING` 原子防启动头1秒内关窗留孤儿)。lib.rs 的 setup 调 `localsrv::start`、`RunEvent::Exit` 调 `localsrv::stop`。
- **门控 = Cargo feature `local-server`**:build.rs 见 `CARGO_FEATURE_LOCAL_SERVER` 就把 `LOCALSERVER_BIN` 指的服务端拷进 `OUT_DIR`(供 include_bytes 取);`server_bytes()` 两个 cfg 变体(开→Some/关→None)。**在线版不开这 feature → 不嵌、不增体积、start() 直接返回、行为一字不变**(也从不碰 server 的 Go 源码)。cargo check 两条路(默认 / --features local-server)均 exit=0 验过。
- **投屏本地默认 WS**:store.ts 的 videoMode 默认值改为「设置里存过的优先→否则读烧进来的 `VITE_DEFAULT_VIDEOMODE`→否则 auto」。本地包烧 `ws`(127 走 WS 的 GOP 缓存最省最稳,不必过 WebRTC 的 SFU/ICE);在线包不烧 → 仍 auto(安全上下文里=WebRTC)。**Tauri 壳 `tauri.localhost` 算安全上下文,auto 会落成 WebRTC 不是 WS**,所以本地要 WS 必须显式烧。
- **web/ 不用带**:main.go:810 web 是 `http.Dir("./web")` 磁盘服务、非 go:embed;但本地走 Tauri 控制台(自带内嵌前端),只用 :9091 的 API/WS,web/ 缺失服务端只是 `/` 404、照常起 → 本地包连 web/ 都不放。
- **本地包内容**:就一个 `AutoAgent云控台.exe`(前端+Go服务端+SQLite 全在里面)+ `payload\`(装机素材,可删,不装手机就只留 exe)+ `打包本地.bat`(重打入口)+ 使用说明。不再有 localserver.exe / web / run-local.ps1 / 本地服务端.bat。
- **运行时冒烟(2026-09-07)**:双击 exe → 自解压 data\localserver.exe → :9091 起(SQLite)→ 控制台自己 WS 上线(remote=127.0.0.1)→ 模拟器设备上线。全通。

## 本地版免登录(TokenGate 匿名放行)
- **bug**:TokenGate【故意把匿名挡在门外】([TokenGate.tsx](server/webapp/src/components/TokenGate.tsx) 文件头:在线/网页版匿名进来是空租户像坏了),但本地版匿名恰是正常身份(AUTOGO_STRICT 没设、空 token 落首个租户)→ 本地版被这道门挡下,还弹出带 `frpc.api-y.cn` 占位符的登录/服务端框。用户:"理论上登录都不需要"。
- **修**:烧 `VITE_LOCAL=1`(store.ts `export const IS_LOCAL`)。TokenGate 据此:①`m.anonymous && !IS_LOCAL` 才挡(本地匿名直接 setMe 放行,minifier 把挡门整段死代码消除)②`!me && IS_LOCAL` 只显示"正在启动本地服务端…"、**永不显示登录/注册/Token/服务端框**③服务端自启要一两秒→失败每秒重试 effect 自动接上。在线版 `VITE_LOCAL` 不设 → false → 登录门一切照旧。
- 前端 build 验:bundle 含"正在启动本地服务端"、无 `VITE_LOCAL` 字面(静态替换)、`m.anonymous` 那段挡门 if 被判常量假消除。

## 打包:client-portable/build-portable.ps1 加 `-Local`
- 产物出到**单独目录** `client-portable-local\`(绝不和在线包 `client-portable\` 同目录,免覆盖/混淆)。
- `-Local` 做的事:①编译前先确保 `server\autogov-server.exe` 就位(缺了用 `$GoExe` 现编 CGO_ENABLED=0);②前端烧 `VITE_DEFAULT_SERVER=127.0.0.1:9091` + `VITE_DEFAULT_VIDEOMODE=ws`;③控制台 identifier 改 `com.autogov.console.local`(独立 localStorage,不继承在线版存的 frpc,编完还原 tauri.conf.json);④`cargo build --release --features local-server` + `LOCALSERVER_BIN` 指向服务端 → 服务端嵌进 exe;⑤装配段**不再**拷 localserver.exe/web/启动器,只放 `打包本地.bat`。
- 用法:`build-portable.ps1 -Local`,或双击 `client-portable\打本地包.bat`(= `-Local -NoAgentBuild -NoApkBuild`)/ 本地包内的 `打包本地.bat`。
- **在线版隔离**:所有 -Local 分支(feature/videomode/identifier/嵌入)在线走不到;server 的 Go 代码本轮一行没动。

## 端到端验证(2026-09-07)
CGO_ENABLED=0 编 autogov-server.exe/token.exe → `file:` DSN 起服务端(`存储: sqlite`)→ token.exe 发卡/列出读写通(autogov.db 落盘 160KB)→ 起到 :9091 → **雷电 AVD 的 agent 连上、`设备上线`** → 全程零 MySQL 纯 Go。

## 待办
- 跑一次完整 `build-portable.ps1 -Local` 出本地包 + 冒烟(重编 Tauri 前端+agent,几分钟)。
