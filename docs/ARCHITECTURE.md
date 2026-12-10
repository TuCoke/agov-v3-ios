# AGOV Cloud v4 — 系统架构与工程设计

## 一、总体四层架构

```mermaid
flowchart TB
    subgraph Cloud["云端服务器 (AGOV Server + frps)"]
        AdminUI["Web 管理后台<br/>数据统计大盘 | 用户与子账号 | 卡密授权 | 设备出租 | 版本发布"]
        ServerAPI["agov-server (Go)<br/>RSA鉴权 / 时间校准 / 统计聚合 / 配额校验 / 热更新清单 / FRP鉴权"]
        DB["PostgreSQL / SQLite"]
        FRPS["frps 公网中转服务 (STCP / XTCP)"]
    end

    subgraph Desktop["电脑客户端 (AGOV Cloud，Go 1.25 + Wails v3 + Fixed WebView2)"]
        ClientUI["前端控制台 (投屏墙 | 大屏单控 | 一控多 | 操作录制 | 脚本中心 | 文件管理 | 环境体检)"]
        ClientCore["核心服务 (SQLite / ADB / iOS:8820 / 内嵌 frpc / 脚本调度 / 文件收发 / WS总线)"]
        Updater["独立热更新器 (agov-updater.exe，增量替换主程序 + 崩溃自动回滚)"]
    end

    subgraph Devices["受控手机 (AGOV v4 SDK 零改动)"]
        And["Android 真机 (USB / Wi-Fi)<br/>dev.agov (物理屏 0 + 虚拟屏 1..N)"]
        iOS["iOS 真机 (LAN:8820 / USB)<br/>AGScript (物理屏 0 + 虚拟屏 1..N)"]
    end

    AdminUI <--> ServerAPI
    ServerAPI <--> DB
    ServerAPI <-->|动态鉴权/踢下线| FRPS
    ClientCore <-->|登录/心跳/统计/更新检查| ServerAPI
    ClientCore <-->|跨网穿透| FRPS
    ClientCore <--> And
    ClientCore <--> iOS
    ClientUI <--> ClientCore
    ClientCore -.->|拉起安全升级| Updater
```

---

## 二、技术栈选型（1:1 对标艾琳云控 V3.0）

| 模块 | 技术选型 | 设计考量 |
| :--- | :--- | :--- |
| **桌面主程序** | Go 1.25 + Wails v3（`CGO_ENABLED=0`） | 编译秒级、单文件约 25–30 MB、原生多窗口（主控台 + 独立大屏窗） |
| **桌面端前端** | React / Vue 3 + TypeScript + Vite + WebCodecs | `//go:embed` 嵌入二进制；WebCodecs 硬解 H.264 支撑百机投屏墙 |
| **本地持久化** | `modernc.org/sqlite`（纯 Go SQLite） | 零 CGO 依赖，内置版本化 Schema 迁移（升级前自动备份） |
| **公网中继** | 内嵌 `github.com/fatedier/frp`（`frpc`）+ 云端 `frps` | 无需外部 `frpc.exe`；优先 XTCP P2P 打洞省流量，不通自动回落 STCP |
| **Android 接入** | 内置 `adb.exe` + **预编译 `agov-agent`（ARM64 成品，不含源码）** | 「一键烧录」推送成品并端口转发，画面/触控/中文输入/虚拟屏 100% 走 SDK 兼容层；未烧录时 ADB 兜底 |
| **iOS 接入** | 局域网 `AGScript:8820` + 内置 `go-ios` USB | 手机只需巨魔安装一次 `AGScript.ipa`（成品，不含源码），与安卓共用同一套 `/v1/...` 接口 |
| **成品安装包** | NSIS（含 Fixed WebView2 + `adb` + `ios`） | 兼容无 WebView2 的旧 Windows，一键安装卸载 |

---

## 三、桌面端模块拆分（`desktop/internal/`）

1. **`app/`**：应用生命周期、配置读写、Windows 深色外观与托盘驻留、单实例互斥锁（Named Mutex）、子进程托管清理、一键环境体检、故障诊断包（脱敏 ZIP）导出。
2. **`transport/adb/`**：静默管理 ADB 进程（无黑框）、USB 热插拔监听、端口转发、Wi-Fi ADB 切换、快捷运维命令（息屏挂机、清后台、改分辨率、折叠屏切换、SK5 代理开关等）。
3. **`transport/ios/`**：局域网 `8820` 接入、`go-ios` USB 转发、复用 `/v1/status` `/v1/program` `/v1/start` `/v1/stop` `/v1/log`。
4. **`transport/frp/`**：内嵌 `frpc` 服务管理与中继策略（本地直连 > XTCP 打洞 > STCP 加密中继），联动账号配额。
5. **`media/`**：视频能力协商（投屏墙低码率档 vs 单控高画质档）、批量截图与缩略图缓存、独立大屏窗口几何位置记忆、跨系统一控多归一化坐标广播。
6. **`script/`**：`.agpkg` 解析与 SHA256 校验、内置脚本库、小白操作录制与回放、批量下发启停、开机自启脚本、Excel/CSV 单机参数导入、环形日志缓冲。
7. **`files/`**：电脑/手机双栏目录浏览、批量上传/下载队列（并发限速与重试）、按设备一一对应分配不同素材文件、批量装卸 App。
8. **`storage/`**：纯 Go SQLite 持久化（分组、设备别名/标签、窗口记忆、脚本仓库、单机参数、任务记录、中继配置）。
9. **`auth/`**：RSA 加密通信、多源网络时间校准（防改系统时间）、MFA 两步验证、账号设备配额策略、向 `agov-server` 上报心跳与统计。
10. **`updater/`**：拉取 `latest.json`、Ed25519 数字签名 + SHA256 双重校验、静默下载主程序、拉起 `agov-updater.exe`。
11. **`ws/`**：统一 WebSocket 总线（含视频帧背压丢帧、日志 100ms 节流合并，防止百机高并发内存飙升）。

---

## 四、云端服务模块拆分（`server/internal/`）

1. **`api/`**：面向客户端的接口（登录/续期、心跳与统计上报、更新清单查询、FRP 临时中转票据签发）。
2. **`admin/`**：面向浏览器管理后台的接口（数据大盘、用户与子账号、卡密管理、设备出租/订单、中转节点监控、版本发布）。
3. **`frpauth/`**：对接 `frps` HTTP Plugin 动态鉴权，未付费或到期账号禁止占用中转带宽。
4. **`stats/`**：实时在线统计（用户数、Android/iOS 设备数、虚拟屏数）与历史趋势聚合（新增/活跃、脚本执行次数与成功率、订单收入）。
5. **`license/`**：卡密批量生成/作废、套餐配额控制、设备出租周期管理与到期自动收回调度器。
6. **`release/`**：版本包管理、灰度放量（5% → 20% → 100%）、强制更新开关、自动签名生成 `latest.json`。
7. **`db/`**：PostgreSQL / SQLite 数据访问与版本化迁移。

---

## 五、热更新与防变砖机制

1. **分离式增量更新**：客户端安装包约 280 MB（主要为 Fixed WebView2），日常热更新**仅下载约 20 MB 的新主程序**（复用已有 WebView2 与工具），几秒完成。
2. **安全替换流程**：
   - 主程序校验新版 **Ed25519 签名 + SHA256** 后，拉起独立进程 `agov-updater.exe` 并优雅退出释放文件锁；
   - `agov-updater.exe` 将旧主程序备份为 `.bak` → 原子写入新版 → 启动新版并等待健康握手；
   - 若新版 10 秒内异常崩溃，更新器**自动回滚 `.bak` 并恢复旧版启动**。
3. **代码签名与白名单（商用发版阶段）**：对主程序、更新器、安装包执行 Authenticode 代码签名，并提交 Microsoft Defender / 360 / 火绒白名单。
