---
name: webrtc-turn-config
description: WebRTC是SFU(观看走server出口);TURN凭证只在server env不在客户端;三处漏配已修+coturn实测健康+安全组端口;附我的STUN解析bug教训
metadata: 
  node_type: memory
  type: project
  originSessionId: 9cb49820-2ae0-4157-9967-3c2de90edb1f
  modified: 2026-09-03T10:10:51.341Z
---

**WebRTC 拓扑 + TURN 配置全链路（2026-09-03 排障定稿）。** 关联 [[webrtc-video-migration]] [[webrtc-p2p-vs-sfu]] [[deploy-topology-two-servers]]。

**架构=SFU**：手机推一份给 server，server 逐个转发给每个观看端。所以**观看媒体全程走 server 出口，每观众 1 份**。`UDP direct`(overlay 绿) 只表示"这条腿没绕 TURN"，**不代表绕开 server**——server 永远在媒体路径里。TURN 只是直连失败的兜底，不省 server 转发流量。

**TURN 凭证不在客户端代码**（用户找不到 `49.235.187.13` 是对的）：浏览器 `/api/rtcconfig`、agent `video_start` 都运行时从 `hub.ICEServersFromEnv()`(读 `AUTOGO_TURN_URL/USER/PASS`) 拿；凭证只在 **server env** 这一处。

**根因=三处漏配 TURN，已全修**：
1. **SFU 自己从不用 TURN**：`server/main.go` 建 gateway 只传 PublicIP、没传 ICEServers，且 `webrtc.Config.ICEServers` 原是 `[]string` 不带凭证。→ 修：改 `[]proto.ICEServer`(带 Username/Credential)+`main.go` 灌 `hub.ICEServersFromEnv()`+`pcConfig()` 下发凭证。**没这一步，agent 有 TURN 也配不成候选对(server 侧无 relay 候选)→ 发布腿必 24s ICE failed。**
2. **部署从不设 `AUTOGO_TURN_*`**：`install-server.sh` 只设 `AUTOGO_WEBRTC_IP/UDP`(systemd 单元)。→ 修：加 TURN 块(读 env 写进 systemd)+打印 `[turn] ✅/⚠️`；`server/main.go` 启动日志 `✅TURN中继=N个 / ⚠️未配`。
3. **凭证怎么带上线**：新建 gitignored `deploy-server/webrtc.env`(装 `AUTOGO_TURN_URL/USER/PASS`+`WEBRTC_UDP`)；`build-package.ps1` 打进 Linux 包；`install-server.sh` 自动 `source $SRC/webrtc.env`(打包后手动 scp 部署，跟 git 无关)。

**coturn 实测健康(我发 STUN/TURN 包验过)**：`49.235.187.13:3478` STUN 应答+TURN Allocate+凭证 `autogov / <见 deploy-server/webrtc.env,gitignored>`(密码被重跑 coturn-docker.sh 时随机换过一次；真值只在 server env,别写进任何入库文件)全通；中继端口落在 `50000-50200`(coturn min/max-port，coturn-docker.sh 写死)。

**腾讯云安全组要开(来源=全部 IPv4)**：UDP 3478、TCP 3478、**UDP 50000-50200(中继，原来只开了 IPv6=对 IPv4 无效)**、UDP 10000-10100(WebRTC 直连 SFU:10000)。云安全组和本机 ufw 都要放行。

**⚠️ 教训(重要)**：我写的 PowerShell STUN 端口解析有 bug——`-shl8`/`-bxor0x2112` 没加空格→端口**高字节算废(强成 magic cookie 0x21)**，把真实 `0xC376=50038` 误报成 `0x2176=8566`，一口咬定"coturn 在 8448 没锁到 50000-50200"，害用户白重启 coturn 还换了密码。**核对二进制协议(STUN/RTP 等)务必打原始字节手算验证，别信自写的一次性解析器；正确算法=X-Port 整个 16bit `-bxor 0x2112`(用 `*256` 别用无空格 `-shl8`)。**

**前端 stats overlay**(`useWebRTC` getStats 每秒 + `DeviceDetail` 渲染 `.rtcstats` + styles)：显示 时间/连接类型/fps/码率/RTT/抖动/丢包/分辨率；**`relay`(琥珀)/`direct`(绿) 一眼看走没走 TURN**——当 TURN 探测器用。硬解(worker)路径下 inbound-rtp 帧率读 0(解码器被 insertable-streams 旁路)，已改用 worker 真实 fps(`wsVid.stat.fps`)替代。判 relay 逻辑=选中候选对任一端 candidateType==='relay'。
