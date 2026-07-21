---
name: frp-tunnel-todo
description: frp公网穿透方案(异地手机+远程控制台+第三方调MCP);已设计未动手,用户2026-07-21暂停待VPS
metadata:
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-21T03:32:04.660Z
---

**用 frp 给云控做公网穿透**(用户 2026-07-21 提出,场景=全都要:①手机异地/4G 连回来 ②远程真人开控制台操控 ③第三方/模型远程调 MCP)。**已设计+连通性摸清,但用户喊停"先不看 frp",等去申请 VPS 后再做。** 见 [[agent-connection-robustness]]、[[autogo-core-video-disabled]](那边视频也提过 frp)、[[video-static-idr-hold]](WebCodecs 安全上下文)、[[prefer-mature-solutions]]。

**核心结论:结合得很干净,几乎零代码**——服务端一个口 9091 全包(`/agent`+`/client`+`/mcp`+控制台),agent 又已支持多端点([[agent-connection-robustness]]),frp 只是"加一条公网端点 + 起隧道"。**frp 是成熟工具(fatedier/frp),不手写实现。**

**拓扑**:`[手机agent]─ws→[公网VPS:frps]←隧道─[PC:frpc]→[server:9091]`;`[远程浏览器]─https→[VPS:frps]`。frp 补的正是现有短板:adb reverse/LAN/UDP 发现都只在同局域网,frp 给固定公网地址,手机走 4G/异地也连、换网 IP 变都无所谓。

**接入点**:
- **server 零改**。
- **frps**(公网 VPS):`bindPort=7000` + `auth.token`。
- **frpc**(PC,挨着 server):`serverAddr=VPS_IP` `serverPort=7000` + `[[proxies]] name=autogov type=tcp localPort=9091 remotePort=9091`。
- **agent**:`-server` 端点列表**加一条** `ws://VPS_IP:9091/agent`(多端点已支持,零代码)。顺序:本地优先公网兜底(省延迟/流量),异地手机纯公网。可接进 run.bat 的 WSURLS。
- **UDP 9092 不穿**(发现是局域网的事,公网用固定 URL)。

**⚠️ 关键坑:视频要 HTTPS/WSS**。H264 WebCodecs 解码只在安全上下文可用([[video-static-idr-hold]]),远程 `http://VPS:9091/` 打开=触控/MCP/日志通但**视频黑屏**(VideoDecoder undefined)。要远程看画面得套 TLS:VPS 上 Caddy 一段 `autogov.域名 { reverse_proxy 127.0.0.1:9091 }`(自动签证书+自动转 WSS)。agent 用不用 TLS 都行(Go 程序不受安全上下文限制)。

**环境已摸清**:frp 最新 **v0.70.0**;`api.github.com` 被限流(403),但 `github.com` 通(200),可直连下载 release:`https://github.com/fatedier/frp/releases/download/v0.70.0/frp_0.70.0_windows_amd64.zip`(本地测)+ `..._linux_amd64.tar.gz`(VPS)。系统里没现成 frp 二进制。

**下一步(恢复时)**:①下 frp win/linux 二进制放 `frp/`;②写 frps.toml/frpc.toml + run-frpc.bat + README(含 VPS 部署 + Caddy HTTPS);③**本地先端到端验证**——本机跑 frps 当"公网"、frpc 隧道到 server:9091,模拟器 agent 指 `ws://192.168.1.3:<remotePort>/agent` 走隧道连回(雷电能到宿主 LAN IP 已验证),通了拿 VPS 只改 serverAddr 一个 IP;④接进 run.bat WSURLS。
