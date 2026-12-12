# AGOV Cloud v4 FRP 服务器配置文档

> 本文记录 frps 服务器（`49.235.187.13`）的完整配置、端口、运维命令与注意事项。
> 配置文件已同步到本地：`deploy/frps/`（`agov-frps.toml`、`agov-frps.service`、`frps-legacy.toml`）。
>
> 相关文档：
> - 会话记录（心跳修复/APK 旧底座/STUN 方案）：[SESSION-2026-12-12-heartbeat-apk-stun.md](./SESSION-2026-12-12-heartbeat-apk-stun.md)
> - 输入可靠性设计：[INPUT-RELIABILITY.md](./INPUT-RELIABILITY.md)
>
> **安全提示**：仓库为公开仓库，本文与 `deploy/frps/agov-frps.toml` 中的 token / Admin 密码均已脱敏为占位符。真实值只存在于服务器 `/etc/frp/agov-frps.toml`，需要时从服务器直接读取（不要提交到仓库）。

---

## 1. 服务器概览

| 项 | 值 |
|---|---|
| 公网 IP | `49.235.187.13`（腾讯云 VM-16-8-ubuntu） |
| 系统 | Ubuntu（内核 5.x），时区 `Asia/Shanghai (CST, +0800)` |
| SSH | `root@49.235.187.13`（密钥登录） |
| frps 版本 | **0.67.0**（客户端使用 frp 0.61.1，协议兼容） |
| v4 专用实例 | `agov-frps.service` → `/usr/local/bin/frps -c /etc/frp/agov-frps.toml`（端口 7001） |
| 遗留实例 | `frps.service` → `/etc/frp/frps.toml`（端口 7000，非 v4 使用，保留未动） |
| STUN/TURN | coturn（`turnserver`，UDP 3478，2026-10 起运行） |
| 其他 | 1Panel、Docker 27.0.3、openresty（443）、autogov-server |

frps 服务启动时间：`2026-12-11 16:43:15 CST`（`Restart=always`，目前稳定运行）。

---

## 2. 文件清单

### 2.1 服务器端

| 路径 | 说明 |
|---|---|
| `/etc/frp/agov-frps.toml` | **v4 专用 frps 配置（主配置）** |
| `/etc/systemd/system/agov-frps.service` | v4 专用 systemd 单元 |
| `/etc/frp/frps.toml` | 遗留 7000 实例配置（仅供参考） |
| `/etc/coturn/turnserver.conf` | coturn 配置（STUN/TURN 3478） |
| `/usr/local/bin/frps` | frps 可执行文件（0.67.0） |

### 2.2 本地仓库（已同步）

| 本地路径 | 对应服务器 |
|---|---|
| `deploy/frps/agov-frps.toml` | `/etc/frp/agov-frps.toml`（脱敏示例，token/密码为占位符） |
| `deploy/frps/agov-frps.service` | `/etc/systemd/system/agov-frps.service` |
| `deploy/frps/frps-legacy.toml` | `/etc/frp/frps.toml`（遗留，token 已脱敏） |

---

## 3. 主配置详解（`agov-frps.toml`）

```toml
bindAddr = "0.0.0.0"
bindPort = 7001
quicBindPort = 7001

auth.method = "token"
auth.token = "***"

transport.maxPoolCount = 100
transport.tcpMux = true
transport.tcpMuxKeepaliveInterval = 30
transport.heartbeatTimeout = 90

webServer.addr = "127.0.0.1"
webServer.port = 7501
webServer.user = "admin"
webServer.password = "***"

log.to = "console"
log.level = "info"
log.maxDays = 7
```

| 配置项 | 值 | 说明 |
|---|---|---|
| `bindAddr` / `bindPort` | `0.0.0.0:7001` | frps 主监听端口（客户端 `frpsAddr=49.235.187.13:7001`） |
| `quicBindPort` | `7001` | QUIC 传输端口（与 TCP 同端口，UDP）；客户端默认走 TCP，不影响 |
| `auth.method` | `token` | 认证方式 |
| `auth.token` | `***` | 客户端必须一致（桌面端预设 / APK 注入 / agent 配置文件） |
| `transport.maxPoolCount` | `100` | 每个 proxy 预建 work 连接池上限 |
| `transport.tcpMux` | `true` | 多路复用（frp 默认） |
| `transport.tcpMuxKeepaliveInterval` | `30` | tcpmux 自身保活间隔（秒） |
| **`transport.heartbeatTimeout`** | **`90`** | **应用层心跳超时（重点，见 §4）** |
| `webServer.addr` | `127.0.0.1` | Admin API 仅本机可访问（非公网） |
| `webServer.port` | `7501` | Admin API 端口（不是 7500！桌面端自动发现用的是 7500，未命中不影响主流程） |
| `webServer.user/password` | `admin` / `***` | Admin API BasicAuth |
| `log.to` | `console` | 日志输出到 stdout → systemd journal |
| `log.level` | `info` | 级别 |
| `log.maxDays` | `7` | 日志保留天数（journald 侧另有保留策略） |

### 3.1 systemd 单元（`agov-frps.service`）

```ini
[Unit]
Description=AGOV Cloud v4 FRP Server (XTCP P2P + STCP Relay)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/frps -c /etc/frp/agov-frps.toml
Restart=always
RestartSec=3
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
```

- `Restart=always` + `RestartSec=3`：frps 异常退出 3 秒后自动拉起
- `LimitNOFILE=1048576`：高并发下避免 fd 耗尽

---

## 4. ⚠️ heartbeatTimeout=90 与客户端心跳（重要）

### 4.1 当前策略

frps **保留** `transport.heartbeatTimeout = 90` 作为"死连接检测"；同时 **客户端必须显式发送应用层心跳**（30 秒间隔 / 90 秒超时）。

原因：frp 在 `tcpMux=true` 时默认"客户端不发心跳、服务端不检查"，但这行显式配置把服务端检查打开了。若客户端仍按默认（不发心跳），会被服务端**每 90 秒踢掉一次**（2026-12-12 实际事故，表现为"操作一会就断"）。

### 4.2 客户端对应配置（必须与服务器匹配）

| 端 | 文件 | 配置 |
|---|---|---|
| 桌面端 | `desktop/internal/transport/frp/manager.go`（`buildCommonConfig`） | `cfg.Transport.HeartbeatInterval = 30`<br>`cfg.Transport.HeartbeatTimeout = 90`（需在 `cfg.Complete()` 之前） |
| 手机端 | `agent-android/cloud_relay.go`（`startEmbeddedFRP`） | `common.Transport.HeartbeatInterval = 30`<br>`common.Transport.HeartbeatTimeout = 90`（需在 `common.Complete()` 之前） |

### 4.3 验证方法

```bash
# 服务器上应不再出现（或仅有旧版本客户端）
journalctl -u agov-frps --since '-10 min' | grep 'heartbeat timeout'
```

正常表现：新版本客户端登录后，**不再周期性出现** `[server/control.go:314] [run-id] heartbeat timeout`。

### 4.4 备选方案（不推荐）

若删除 `transport.heartbeatTimeout = 90`，服务端恢复 frp 默认（tcpMux 下不检查心跳），断线消失，但**失去死连接检测能力**（僵尸连接、代理状态不释放）。正确做法是保留本行 + 客户端发心跳。

---

## 5. 端口与防火墙

### 5.1 服务端端口

| 端口 | 协议 | 用途 | 监听地址 | 公网是否需要 |
|---|---|---|---|---|
| 7001 | TCP | frps 主端口（客户端登录/proxy 控制） | `0.0.0.0` | ✅ 需要 |
| 7001 | UDP | QUIC 传输（与 TCP 同端口） | `0.0.0.0` | ✅ 建议放行 |
| 7501 | TCP | frps Admin API | `127.0.0.1` | ❌ 仅本机 |
| 7000 | TCP | 遗留 frps 实例 | `0.0.0.0` | 视旧业务而定 |
| 3478 | UDP | coturn STUN/TURN | 多网卡 | ✅ 已开放（STUN 用） |
| 5349 | TCP | coturn TLS | — | 视需要 |
| 50000-50200 | UDP | coturn TURN 中继端口段 | — | 视需要 |
| 3480 / 3481 | UDP | **规划中的自建 STUN（未部署）** | — | 若部署需放行 |

> 桌面端 UI 端口 `18820` 只在本机（`127.0.0.1:18820`），与本服务器无关。

### 5.2 防火墙现状（2026-12-12 检查）

- `ufw`：inactive
- `firewalld`：inactive
- `iptables INPUT`：仅 3 条基础规则
- 1Panel 已安装（`/opt/1panel`），若启用了面板防火墙需在 1Panel「主机 → 防火墙」放行
- **腾讯云安全组**是主要放行位置：需确保入站 `7001/tcp`、`7001/udp`（以及 STUN 需要的 UDP 端口）

---

## 6. 客户端匹配约定（命名/认证）

| 项 | 约定 |
|---|---|
| 服务端地址 | `49.235.187.13:7001` |
| 认证 token | 与 `auth.token` 一致（APK 预设 / 桌面端预设注入） |
| `user` | `direct` |
| XTCP host proxy 名 | `direct.<deviceID>-xtcp` |
| STCP host proxy 名 | `direct.<deviceID>-stcp`（`allowRelay=true` 时注册） |
| XTCP visitor 名 | `direct.<deviceID>-xtcp-v`（桌面端 VisitorPool 创建） |
| secretKey | 由 `relaySecret` + deviceID 派生（两端一致） |
| 客户端版本 | frp 库 0.61.1（与服务端 0.67.0 协议兼容） |

---

## 7. Admin API 使用

仅本机可访问：

```bash
# 当前 XTCP 代理（客户端 host）
curl -s -u admin:*** http://127.0.0.1:7501/api/proxy/xtcp

# 当前 STCP 代理
curl -s -u admin:*** http://127.0.0.1:7501/api/proxy/stcp

# 服务器整体信息
curl -s -u admin:*** http://127.0.0.1:7501/api/serverinfo
```

返回字段关注：`status`（online/offline）、`clientID`（客户端 run id）、`lastStartTime`、`lastCloseTime`。

> 注意：桌面端 `discoverOnlineFRPSDevices` 探测的是 **7500** 端口，而本服务器 Admin 是 **7501**，因此"自动发现新手机"分支实际不生效；不影响已配置设备的 FRP 连接。如需启用自动发现，可把探测端口改为 7501（桌面端代码改动）。

---

## 8. 日志

`log.to = "console"` → 日志进入 systemd journal：

```bash
# 最近日志
journalctl -u agov-frps -n 100 --no-pager

# 指定时间范围
journalctl -u agov-frps --since '2026-12-12 15:45:00' --until '2026-12-12 15:52:30' --no-pager

# 关注事件
journalctl -u agov-frps --since '-10 min' | grep -E 'heartbeat timeout|client login info|new proxy|nat hole'
```

常见日志含义：

| 日志 | 含义 |
|---|---|
| `client login info: ... os [windows/android]` | 客户端登录（重连会连续出现） |
| `heartbeat timeout` | 90 秒未收到应用层心跳 → 关闭控制连接（见 §4） |
| `client exit success` | 客户端正常退出 |
| `new proxy [direct.xxx-xtcp] type [xtcp] success` | 手机端 host 代理注册成功 |
| `[proxy.go] ... proxy closing` | 代理随控制连接关闭 |
| `report make hole success: true` | 打洞成功（nathole 报告） |

---

## 9. 运维操作

### 9.1 修改配置（标准流程）

```bash
# 1) 备份
cp /etc/frp/agov-frps.toml /etc/frp/agov-frps.toml.bak-$(date +%Y%m%d-%H%M)

# 2) 修改（vim/nano）
vim /etc/frp/agov-frps.toml

# 3) 语法校验（frps 支持 verify）
/usr/local/bin/frps verify -c /etc/frp/agov-frps.toml

# 4) 重启
systemctl restart agov-frps
systemctl status agov-frps --no-pager

# 5) 验证
ss -lntup | grep 7001
journalctl -u agov-frps --since '-2 min' | tail -30
```

### 9.2 回滚

```bash
cp /etc/frp/agov-frps.toml.bak-YYYYMMDD-HHMM /etc/frp/agov-frps.toml
systemctl restart agov-frps
```

### 9.3 灾备恢复（在新机器重建）

```bash
# 本地 → 服务器
scp deploy/frps/agov-frps.toml            root@49.235.187.13:/etc/frp/agov-frps.toml
scp deploy/frps/agov-frps.service         root@49.235.187.13:/etc/systemd/system/agov-frps.service

# 服务器上
systemctl daemon-reload
systemctl enable --now agov-frps
systemctl status agov-frps --no-pager
```

前提：`/usr/local/bin/frps` 已安装（0.67.0），且安全组已放行 7001。

### 9.4 本地与服务器一致性校验

```powershell
# 服务器
ssh root@49.235.187.13 "md5sum /etc/frp/agov-frps.toml"
# 本地
Get-FileHash deploy\frps\agov-frps.toml -Algorithm MD5
```

两个 MD5 相同即表示本地与服务器配置一致。

---

## 10. 与 STUN / 打洞的关系

- frps **不内置 STUN**；frp 客户端打洞前需要 STUN 探测公网映射（`natHoleStunServer`）。
- 服务器上的 coturn（3478）**不能直接给 frp 用**：coturn 的 STUN 响应缺少 `OTHER-ADDRESS`，frp 会报 `discover error: not enough addresses`（详见会话记录文档 §4）。
- 目前客户端使用 **STUN 自动选优**（`stunpick.go`，候选为支持 OTHER-ADDRESS 的公共 STUN，取 RTT 最低）。
- 规划中的自建 STUN：UDP `3480/3481`（host 网络、Docker），部署后把 `49.235.187.13:3480` 加入客户端候选首位。**尚未实施**。

---

## 11. 安全注意事项

1. `auth.token` 与 Admin 密码属于敏感信息：
   - APK 预设注入与桌面端配置均包含该 token，泄露等于可注册任意 proxy
   - `deploy/frps/agov-frps.toml` 含真实 token，仓库需保持私有
2. Admin API 已限制 `127.0.0.1`，**不要改到 `0.0.0.0`**
3. 腾讯云安全组应最小放行（7001 tcp/udp；STUN 端口按需）
4. 更换 token 时需同步：服务器 toml → 桌面端预设（`/api/apk/preset` / `loadAPKPreset`）→ 重新注入 APK → 手机端 `agov-agent-cloud.json`
5. 遗留实例 `frps.service`（7000）仍在使用旧 token，如无业务可考虑停用

---

## 12. 变更记录

| 日期 | 变更 | 操作人 |
|---|---|---|
| 2026-12-11 | 创建 v4 专用 frps 实例（`agov-frps.service`，端口 7001，XTCP+STCP） | — |
| 2026-12-12 | 排查确认 `heartbeatTimeout=90` 导致每 90 秒踢客户端；**保持服务器配置不变**，改为客户端发送应用层心跳（桌面端 + 手机端 v4.8+） | 本轮会话 |
| 2026-12-12 | 配置原样同步到本地 `deploy/frps/` 并编写本文档 | 本轮会话 |
| 待实施 | 自建 STUN（UDP 3480/3481，Docker host 网络） | 未开始 |
| 待实施 | 客户端启用 `xtcp_stcp` 自动回落 | 未开始 |
