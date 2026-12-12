# 2026-12-12 会话记录：90 秒断线 / APK 升级旧底座 / STUN 方案

> 本文只做记录，**不含任何新代码改动**。记录本轮已实现的修复、验证证据，以及"自建 STUN 服务"的候选方案（未实施）。
> 所有 token / 密码 / 密钥不在本文出现（已脱敏）。

---

## 1. 本轮背景

现象：

1. 云控操作一会就自动断开（周期性断线，大约每 90 秒一次）。
2. 安装新 APK 后，手机仍在跑旧底座（新代码不生效）。
3. 想用自建 STUN 提升 XTCP 打洞成功率（服务器上已有 coturn）。

---

## 2. 问题一：frps 每 90 秒把所有客户端踢掉

### 2.1 现象与证据

frps 服务器（`journalctl -u agov-frps`）日志中，每个客户端登录后约 90 秒被踢一次，无限循环：

```
15:40:54 heartbeat timeout
15:42:25 heartbeat timeout   (+91s)
15:43:55 heartbeat timeout   (+90s)
15:45:25 heartbeat timeout   (+90s)
15:46:56 heartbeat timeout   (+91s)
15:48:26 heartbeat timeout   (+90s)
15:49:57 heartbeat timeout   (+91s)
15:51:27 heartbeat timeout   (+90s)
...
```

被踢后 frpc 自动重连（同一 run id，25ms 内 login success），但所有 proxy 会重新注册，XTCP 隧道作废 → 桌面端需要重新打洞；打洞失败时断线 20~30 秒。

### 2.2 根因（frp 源码级）

frps 配置（`/etc/frp/agov-frps.toml`）：

```toml
transport.tcpMux = true
transport.tcpMuxKeepaliveInterval = 30
transport.heartbeatTimeout = 90        # ← 问题行：显式覆盖了默认值
```

frp v0.61.1 的行为：

```go
// pkg/config/v1/client.go：TCPMux=true 时，客户端默认不发送应用层心跳
if lo.FromPtr(c.TCPMux) {
    c.HeartbeatInterval = util.EmptyOr(c.HeartbeatInterval, -1)
    c.HeartbeatTimeout  = util.EmptyOr(c.HeartbeatTimeout, -1)
}

// pkg/config/v1/server.go：TCPMux=true 时，服务端默认关闭心跳超时检查
if lo.FromPtr(c.TCPMux) {
    c.HeartbeatTimeout = util.EmptyOr(c.HeartbeatTimeout, -1)
}

// server/control.go：lastPing 只在收到 Ping 消息时更新
func (ctl *Control) heartbeatWorker() {
    if ctl.serverCfg.Transport.HeartbeatTimeout <= 0 { return }
    go wait.Until(func() {
        if time.Since(ctl.lastPing.Load().(time.Time)) > HeartbeatTimeout*time.Second {
            xl.Warnf("heartbeat timeout")
            ctl.conn.Close()
            return
        }
    }, time.Second, ctl.doneCh)
}
```

结论：**服务端开启了应用层心跳检查，而客户端（tcpMux 模式）按设计不发心跳** → 连接"一直连着"也会每 90 秒被判超时，与网络质量无关。

### 2.3 修复（客户端按服务端 toml 要求发送心跳）

| 端 | 文件 | 改动 |
|---|---|---|
| 桌面端 | `desktop/internal/transport/frp/manager.go` | `cfg.Transport.HeartbeatInterval = 30`、`HeartbeatTimeout = 90`（在 `Complete()` 之前设置） |
| 手机端 | `agent-android/cloud_relay.go` | `common.Transport.HeartbeatInterval = 30`、`HeartbeatTimeout = 90` |

> 没有删除服务端 `heartbeatTimeout = 90`：保留它作为"死连接检测"是正确的，修复方式是让客户端真的发心跳。

### 2.4 验证（对照实验）

| 客户端 | 是否带新心跳 | 结果 |
|---|---|---|
| 桌面端 windows 客户端（新版本） | ✅ | 15:58:20 之后 **0 次 heartbeat timeout**，只登录一次 |
| 手机 android 客户端（旧 APK） | ❌ | 继续每 91 秒被踢（15:58:23 → 15:59:54 → 16:01:24 …） |

手机安装 v4.9 之后复查：**16:17 起 android 的心跳超时为 0 次**，修复闭环。

---

## 3. 问题二：安装新 APK 后旧底座仍在跑

### 3.1 现象与证据

- `dumpsys package dev.agov.host` 显示 `versionName=4.8 / versionCode=9`（新 APK 已装）
- 但 `ps` 显示底座进程仍是升级前启动的旧进程（ETIME 1:24:11）
- `/v1/status` 没有新字段 `screenOn` / `uptimeSec` → 跑的仍是旧代码

原因：AGOV 云控底座是用 `su` 拉起的 **root app_process 独立进程**，安装 APK 只替换 APK 内的 lib，不会替换已在运行的进程。

### 3.2 修复：底座启动时自清旧实例

`agent-android/main.go` 新增 `killStaleInstances()`，在 `main()` 最开始调用：

```
扫描 /proc，匹配 cmdline 含以下任一：
  - dev.agov.server.Main
  - libagov_script.so
  - /data/local/tmp/agov-
排除自身 PID 与父进程链 → kill -9
然后再绑定 18821 端口启动
```

效果：
- APK 升级后，App 拉起新底座 → 新底座杀掉旧底座 → 新代码立即生效
- 独立 agent（一键烧录）升级同样自清旧进程
- 不再需要人工重启手机 / 手动 kill

### 3.3 相关版本

- v4.9（versionCode 10）：加入自清旧底座
- v5.0（versionCode 11）：在上面的基础上加入 STUN 自动选优

### 3.4 附带：状态遥测字段

`agent-android/main.go` 的 `/v1/status` 增加：

```json
{
  "screenOn": true,        // 屏幕是否点亮（判断断线是否由息屏引起）
  "uptimeSec": 166          // agent 运行时长（判断进程是否被重启）
}
```

### 3.5 附带：保活

`agent-android/main.go` 启动时调用 SDK `device.KeepScreenOn()`，并每分钟复核一次：

```
settings put system screen_off_timeout 2147483647
svc power stayon true
```

需要 Root/shell 权限，失败静默。

---

## 4. STUN 现状与自建方案（未实施）

### 4.1 现状：服务器有 coturn，但 frp 不能用

服务器上 coturn 运行正常（`turnserver -c /etc/coturn/turnserver.conf`），公网 `49.235.187.13:3478` 实测 12ms 可达。

但 frp 的 XTCP 打洞要求 STUN 响应里带 `OTHER-ADDRESS`，并且至少发现 2 个地址：

```go
// pkg/nathole/nathole.go
if len(addrs) < 2 { return nil, fmt.Errorf("discover error: not enough addresses") }
```

实测 coturn 的 STUN 响应只有 `XOR-MAPPED-ADDRESS` + `SOFTWARE`，**没有 OTHER-ADDRESS** →
把客户端 STUN 指向 coturn 后 frp 报 `discover error: not enough addresses`，打洞全部失败（已实测并回退）。

### 4.2 公共 STUN 实测结果（2026-12-12，本地网络）

| STUN 服务器 | 延迟 | OTHER-ADDRESS | 能否给 frp 用 |
|---|---|---|---|
| stun.douyucdn.cn:18000（斗鱼） | 16ms | ❌ | 不能 |
| stun.hitv.com:3478（芒果） | 21ms | ❌ | 不能 |
| stun.chat.bilibili.com:3478（B站） | 26ms | ❌ | 不能 |
| stun.miwifi.com:3478（小米） | 不稳定/超时 | ❌ | 不能 |
| stun.qq.com:3478（腾讯） | 无响应 | ❌ | 不能 |
| stun.l.google.com:19302 | 63ms | ❌ | 不能 |
| stun.voip.aebc.com:3478 | 222ms | ✅ | 可以 |
| stun.internetcalls.com:3478 | 237ms | ✅ | 可以 |
| stun.easyvoip.com:3478（frp 默认） | 258ms | ✅ | 可以 |
| stun.voipzoom.com:3478 | 259ms | ✅ | 可以 |
| stun.t-online.de:3478 | 270ms | ✅ | 可以 |
| stun.voipbuster.com:3478 | 294ms | ✅ | 可以 |
| stun.voipwise.com:3478 | 294ms | ✅ | 可以 |

**国内公共 STUN 全部不满足协议要求**（缺 OTHER-ADDRESS），只能用境外老牌 STUN。

### 4.3 已实现：客户端 STUN 自动选优（v5.0）

新增文件：

- `desktop/internal/transport/frp/stunpick.go`
- `agent-android/stunpick.go`

逻辑：

```
候选列表（全部支持 OTHER-ADDRESS）：
  stun.voip.aebc.com:3478
  stun.internetcalls.com:3478
  stun.easyvoip.com:3478
  stun.voipzoom.com:3478
  stun.t-online.de:3478
  stun.voipbuster.com:3478
  stun.voipwise.com:3478

启动时并发探测（UDP Binding Request，1200ms 超时）
  → 只接受响应包含 OTHER-ADDRESS(0x802C)/CHANGED-ADDRESS(0x0005) 的
  → 选 RTT 最低的写入 frp 配置
  → 结果缓存 10 分钟
  → 全部失败时回退 stun.easyvoip.com:3478
```

桌面端实际日志：

```
16:27:19 [stun] 选中最优 STUN：stun.easyvoip.com:3478 (rtt=201ms)
```

没有改动 frps 任何配置。

### 4.4 自建 STUN 服务方案（未实施，仅记录）

目标：在自己的服务器（`49.235.187.13`）上跑一个支持 `OTHER-ADDRESS` 的 STUN，把打洞延迟从 ~200ms 降到 ~5ms，并摆脱境外依赖。

**为什么需要两个端口**：OTHER-ADDRESS 必须与主地址不同；单 IP 服务器用"同 IP + 两个 UDP 端口"实现。

**端口规划**：

| 端口 | 协议 | 用途 | 状态 |
|---|---|---|---|
| **3480** | **UDP** | STUN 主端口 | 新增 |
| **3481** | **UDP** | STUN 备用端口（OTHER-ADDRESS） | 新增 |
| 7001 | TCP+UDP | frps（现有，不动） | 已开 |
| 7501 | TCP | frps Admin（仅 127.0.0.1） | 不需外网 |
| 3478 | UDP | 现有 coturn（不动，端口错开） | 已开 |

**需要放行**：
1. 腾讯云安全组：入站 `UDP 3480-3481`
2. 服务器防火墙：当前 `ufw inactive`、`firewalld inactive`；1Panel 有防火墙模块，需确认是否接管并放行
3. STUN 容器必须使用 **host 网络**（bridge 端口映射会导致 advertised 地址错误）

**方案 A：stuntman（jselbie/stunserver）**

```yaml
# docker-compose.yml（示意）
services:
  agov-stun:
    image: agov-stun-stuntman:latest   # 需自建镜像（多阶段编译）
    network_mode: host
    restart: unless-stopped
    command:
      - "--primaryinterface=0.0.0.0"
      - "--primaryport=3480"
      - "--altport=3481"
      - "--primaryaddress=49.235.187.13"
      - "--altaddress=49.235.187.13"
      - "--mode=full"
```

**方案 B（推荐）：自研小型 Go STUN 服务**

```dockerfile
# Dockerfile（示意）
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /agov-stun .

FROM scratch
COPY --from=build /agov-stun /agov-stun
ENTRYPOINT ["/agov-stun"]
```

```yaml
# docker-compose.yml（示意）
services:
  agov-stun:
    image: agov-stun:latest
    container_name: agov-stun
    network_mode: host
    restart: unless-stopped
    environment:
      STUN_PRIMARY_PORT: "3480"
      STUN_ALT_PORT: "3481"
      STUN_PUBLIC_IP: "49.235.187.13"
```

服务端逻辑：

```
监听 UDP 3480 与 3481
收到 Binding Request 时返回 Binding Success：
  XOR-MAPPED-ADDRESS  客户端公网映射
  RESPONSE-ORIGIN     本端 IP:端口
  OTHER-ADDRESS       另一个端口（主端口收到则返回 3481，反之返回 3480）
```

**部署后客户端改动（未来）**：

| 位置 | 改动 |
|---|---|
| `desktop/internal/transport/frp/stunpick.go` | 候选列表首位加入 `49.235.187.13:3480` |
| `agent-android/stunpick.go` | 同上 |

frps 不需要任何改动。

**验证步骤**：

1. 本机向 `49.235.187.13:3480` 发 STUN Binding Request → 响应含 `OTHER-ADDRESS=49.235.187.13:3481`
2. 再向 `49.235.187.13:3481` 发一次 → 正常响应
3. 桌面端日志出现 `[stun] 选中最优 STUN：49.235.187.13:3480 (rtt=~5ms)`
4. frp 日志出现 `nathole prepare success` + `establishing nat hole connection successful`
5. 停掉容器 → 自动选优回退公共 STUN

**风险**：

- 云安全组未放行 UDP 3480/3481 → 外网不可达
- 必须 host 网络
- 仅 IPv4（frp `discoverConn` 使用 `udp4`）
- 不要与 coturn 3478 冲突

---

## 5. 本轮其他代码改动（已生效）

| 文件 | 改动 | 目的 |
|---|---|---|
| `desktop/internal/app/server.go` | frp 库日志重定向到 `agov-cloud-frp.log` | 之前 frp 日志只写 stdout，无控制台后丢失，无法判断打洞失败原因 |
| `desktop/internal/app/server.go` | 新增 `/api/debug/stats`、`/api/debug/slow`、`/api/debug/client-stall`、`/debug/pprof/*` | 卡顿/阻塞排查 |
| `desktop/internal/app/debug_perf.go` | 慢请求与并发峰值记录 | 定位卡顿 |
| `desktop/internal/transport/frp/pool.go` | 隧道 open/reuse/reap/evict 日志（reuse 30s 限频） | 观察隧道生命周期 |
| `desktop/internal/transport/manager.go` | `[input-state]` 状态变化日志 | 断线时间线对齐 |
| `desktop/internal/transport/delta.go` | `[transport] endpoint` 端点变化日志 | 观察 FRP 端口切换 |
| `desktop/internal/media/stream.go` | `[stream] open/close/ws exit reason`、源流错误日志 | 区分"浏览器先断/后端源流先断" |
| `desktop/internal/media/wall_mux.go` | 屏幕墙 WS 退出原因日志 | 同上 |
| `desktop/frontend/src/utils/perfWatch.ts` | 窗口 hidden/visible 上报；主线程卡顿仅在可见时判定 | 去掉 60s 误报，对齐窗口切换时间线 |
| `desktop/frontend/src/api.ts` | 统一请求超时（20s，上传 120s） | 防止界面"卡死" |
| `desktop/internal/app/input_ws.go` | 只有必达帧失败才标记 reconnecting | 拖拽时不再闪"通道切换中" |
| `desktop/internal/transport/adb/input_ws.go` | 写超时 3s、cancel/PLI 限频 2s、WS 心跳、读循环断连检测 | 滑动时画面/手势不再抖动断线 |

---

## 6. 版本记录

| 版本 | versionCode | 内容 |
|---|---|---|
| v4.3 | 4 | 初始安装版本 |
| v4.4 | 5 | agent 增加 `/v1/input/cancel`、seq/ack |
| v4.5 | 6 | 预设 allowRelay=true 生效 |
| v4.6 | 7 | 屏幕常亮保活（`device.KeepScreenOn`） |
| v4.7 | 8 | `/v1/status` 增加 screenOn/uptimeSec + 日志增强 |
| v4.8 | 9 | 客户端应用层心跳（90s 踢人修复） |
| v4.9 | 10 | 启动自清旧底座进程（`killStaleInstances`） |
| v5.0 | 11 | STUN 自动选优（客户端） |

桌面端 exe 与 APK 的版本文件：

- `out/AGOVCloud-Agent.version` → `v5.0`
- 下载接口 `/api/apk/info` → v5.0

---

## 7. 当前状态（记录时）

```
桌面端：out\agov-cloud.exe 运行中（GUI 无控制台，单实例）
        STUN 自动选优生效：stun.easyvoip.com:3478 (rtt≈201ms)
        设备：inputReady=True  state=ready
frps：  heartbeat timeout 0 次（v4.9 之后）
手机：  v4.9 已装并运行（screenOn/uptimeSec 正常）
        待安装 v5.0（STUN 自动选优）
```

---

## 8. 待办 / 未完成

1. 手机安装 **v5.0**（STUN 自动选优），验证自助更新（新底座自动杀旧底座）
2. 自建 STUN 服务（本文 4.4 方案，未实施）
3. `xtcp_stcp` 自动回落未启用（手机 STCP 代理已在线，启用后打洞失败可 1.5s 回落）
4. iOS 设备在 frps 上没有注册 xtcp host 代理（一直 `xtcp server doesn't exist`），需要排查 iOS 接入
5. 监控脚本仍在运行：
   - `out/live-monitor.ps1` → `out/live-monitor.log`（桌面端关键事件）
   - `out/frps-watch.ps1` → `out/frps-watch.log`（每分钟检查 frps 心跳超时）

---

## 9. 附录：常用排查命令

```powershell
# 桌面端日志
Get-Content "$env:APPDATA\AGOVCloud\agov-cloud.log" -Tail 50
Get-Content "$env:APPDATA\AGOVCloud\agov-cloud-frp.log" -Tail 50

# 桌面端调试接口
curl http://127.0.0.1:18820/api/debug/stats
curl http://127.0.0.1:18820/api/debug/slow
curl "http://127.0.0.1:18820/debug/pprof/goroutine?debug=2"

# frps 心跳超时（服务器）
journalctl -u agov-frps --since '-10 min' | grep 'heartbeat timeout'

# frps 当前代理
curl -u admin:*** http://127.0.0.1:7501/api/proxy/xtcp
curl -u admin:*** http://127.0.0.1:7501/api/proxy/stcp

# 手机 agent 状态（桌面端拿到 lanIp 后）
curl http://127.0.0.1:<frp端口>/v1/status
```

关键文件：

- 桌面端 frp 配置构建：`desktop/internal/transport/frp/manager.go`
- 桌面端 STUN 选优：`desktop/internal/transport/frp/stunpick.go`
- 手机端 STUN 选优：`agent-android/stunpick.go`
- 手机端底座启动清理：`agent-android/main.go`（`killStaleInstances`）
- 手机端 frp 启动：`agent-android/cloud_relay.go`（`startEmbeddedFRP`）
- 服务器 frps 配置：`/etc/frp/agov-frps.toml`

---

## 10. 相关文档

- 服务器 frps 完整配置、端口、运维命令（配置文件已同步到 `deploy/frps/`）：[FRPS-SERVER.md](./FRPS-SERVER.md)
