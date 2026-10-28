---
name: conn-switch-endpoints
description: "切换本地/公网切不动、一直转连接中:叠在一起的 bug。①-⑤(2026-08-15):lan≡wan、切不过去先断连、装机只给一个端点、APK versionCode 写死、死端点 32 秒超时。⑥⑦(2026-08-18,APK 切公网切不过去):start-agent.sh pkill 没等旧进程死透就起新的→撞单例锁自退、换服务端后旧 LAN 端点残留把 agent 拽回本地"
metadata:
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-15T01:30:00.000Z
---

2026-08-15 真机排查(2206122SC 无 root / adb 直连)。症状是"点切到本地/公网都没反应,一直转连接中"。
**五个 bug 叠在一起**,每一个单独都足以造成这个现象 —— 下次改端点/切换/装机相关代码前先看这条。

## ① agent 把 lan 和 wan 当成同一件事

```go
case "lan", "wan", "ip", "wifi": return !loop   // 只要不是 127.0.0.1 就算命中
```
于是「切到 WiFi」会命中 `wss://frpc.api-y.cn`(公网),而公网通常排在端点表前面 → **点 WiFi 连到公网**。
服务端 `hub.classifyConn` 是严格按 IP 分的(回环=adb / 私网=lan / 其余=wan),两边口径不一致就会出现"点了 WiFi、徽标显示公网"。
修:判定统一到 `core.MatchVia`(`agent/core/endpoints.go`),和服务端同口径;域名→wan、`192.168/10./172.16-31`→lan。
**判定只留一份** —— main 和 commands 各一份的话这类 bug 只能修掉一半。

## ② 切不过去时,先把好连接弄断了

`switch_conn` 的机制是"断连 + 留意向,重连循环重排"。目标不存在时 `reorderPrefer` 原样返回(重排等于没做),而**连接已经断了** → 顺着原列表往下试 → 落到别的端点上。你在本地控制台点一下,设备可能连去公网、从眼前消失,界面一直转圈。
修:`core.SwitchPossible()` 在**断连之前**判断有没有对应端点,没有就拒绝并回一句人话(「切不过去:没有可用的局域网(WiFi)端点…连接保持不变」)。真机验证过:拒绝 + 连接不断。

## ③ 装机只写一个端点 → 另一个方向天生不可能

装机通常只传公网地址,于是端点表里压根没有 `ws://127.0.0.1:9091/agent`,「切到 ADB」永远不可能成功。
修:agent 启动时**永远把回环端点并到末尾**(`mergeEndpoints(endpoints, []string{defaultServer})`)。放末尾的代价是没插 USB 时快速失败一次(现在 6s),换来"插着线就能切回本地"。

## ④ APK 的 versionCode 写死 → 装了新 APK 还跑旧内核 ★最坑

`Assets.java` 只在 **APK versionCode 变化**时才把 assets 里的 agent 铺进槽(这是为了修"手动推的新内核被 APK 盖回去"),而 `build.gradle` 里 `versionCode 3` 是**手写死的**,注释还写着"改 agent 就 +1"。
实际后果:一天里重编 6 次 agent、一次没 +1 → 每次装完 APK 手机上跑的还是**几天前**的内核,日志一切正常,极难联想。
修:`versionCode = (int)(System.currentTimeMillis()/1000)` —— 每次构建必变、单调递增(不会触发"不允许降级安装";用文件大小当版本号就会踩)。
**Groovy 坑**:必须写成赋值 `versionCode = (int)(…)`,写 `versionCode (int)(…)` 会被当成方法调用,报 `Value is null`。

## ⑤ 服务端把自己的内网地址发给公网上的手机 → 每轮重连先等 32 秒

`lanAgentEndpoints()` 会把 VPS 的真实内网地址(如 `10.0.16.8`)下发给 agent,agent 还会**持久化**。那条死地址的 TCP 连接要 **32 秒**才超时,而它排在可用端点前面 → 手机在"连不上→等 32 秒→换一个"里循环,大半时间离线,表现为"公网时好时坏"。
修两处:
- 服务端 `endpointsFor(remoteAddr, eps)`:对端是公网 IP 就只发显式配置的公网入口(`AUTOGO_PUBLIC_URL`),不发私网地址;
- agent `transport.dialer`:`websocket.DefaultDialer` 的 HandshakeTimeout 是 0(不限)→ 改成握手 8s / TCP 6s。**逐个试端点的架构里,拨号超时就是离线时长的上限。**

## ⑥ 启动脚本 pkill 旧 agent 后没等它死透就起新的 ★2026-08-18 补

前五个是 2026-08-15 修的。这条是后来又撞上的:从 **APK 点「切公网」一直切不过去**。
真正被调用的启动路径是 `Assets.prepare()` 生成的 `start-agent.sh`,它只有 `pkill -x agent.bin`
【发完信号就立刻 `setsid agent.bin` 起新的】,不等旧进程退出。旧 agent 还占着单例锁
(抽象 socket `@autogov1-agent`)→ 新 agent(带公网地址)一起来撞 `EADDRINUSE`、以退出码 3 自退
→ 旧的照旧连着旧服务端。竞态,所以"时好时坏"。
讽刺点:`AgentLauncher.start()` 早有"等死透"的轮询循环,但那条路平时不走 —— 修在了没跑的地方。
修:`start-agent.sh` 里 pkill 后加 `while pgrep -x agent.bin; do sleep 0.1; done`(最多 3s)+ 满了 `pkill -9 -x`。
**教训:kill→start 之间必须【等旧进程真死透】,单例锁架构下尤其。别只 pkill 就起。**

## ⑦ 换服务端后旧服务端的 LAN 端点还留在 agent_endpoints.txt ★2026-08-18 补

和 ⑤ 同源但更隐蔽:agent 连上服务端会把服务端上报的 LAN 地址持久化到 `agent_endpoints.txt`
(B 方案,重启没插 USB 也能连 LAN)。可这份缓存【属于当时那个服务端】——
从本地切公网后,那些 `192.168.x/10.x` 就成了把 agent 往回拽的死地址:公网稍一抖动就回落连回本地。
修:`Assets.prepare()` 里比对 `Config.lastServer`,**地址真的变了才删 agent_endpoints.txt**
(让新 agent 只从新服务端重新学;只在变时删,不破坏"重启直连 LAN")。

## 顺带修的:僵尸看护每 2 秒重启一次

agent 撞上单例锁时原来 `return`(退出码 0),看护脚本 `while true; do agent.bin; sleep 2; done` 分不清"崩了"和"多余" → 每 2 秒重启一次、日志刷满、白耗电(mi5x 和 xiaomi14 上都留过这种僵尸)。
修:退出码 **3** = 本机已有 agent(`exitDuplicate`),看护脚本 `[ $rc = 3 ] && break`(aa.bat / 一键安装.bat 都改了)。

## 排查这类问题的顺序(经验)

1. `adb shell ps | grep agent.bin` —— **有几个?** 多个 = 有僵尸看护在抢单例锁
2. 日志里的 `agent 启动: … 端点=[…]` —— **要切的那种方式在列表里吗?**
3. 日志里的 `[build] 本体 N 字节, mtime` —— **跑的是不是你刚编的那个?**(对不上就是 ④)
4. `adb reverse --list` —— 空的话本地(127.0.0.1)必然连不上
5. 设备 id:`-id` 是不是陈旧的?库里那个 id 可能属于别的租户 → 到处被拒(`[拒绝] xxx 已登记在另一个账号下`)

相关:[[agent-hot-update]] [[agent-connection-robustness]] [[msys-adb-path-trap]] [[frp-tunnel-todo]]
