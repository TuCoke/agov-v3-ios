---
name: frp-tunnel-todo
description: frp公网穿透+服务端部署拓扑A/B/C待拍板;当前A(VPS跑Go server)已通;APK连远程持久化卡在MIUI service-intent不生效
metadata:
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-22T16:26:22.111Z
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

---

## 服务端部署拓扑:A/B/C 三选一(2026-07-23,待探讨拍板)

用户实测公网时提出的核心架构问题。三种拓扑:
- **A. Go server 直接部署在 VPS**:VPS 跑 Go server(+nginx),手机/控制台连 VPS。更新=编 linux/amd64 二进制 + scp + `systemctl restart autogo-server`。**当前实际就是 A**(我把 `deploy-server/autogov-server` 部署上了 VPS;list_devices 返回服务端 IP `10.0.16.8`=VPS 内网,证明 Go server 在 VPS 上跑)。远程 `wss://frpc.api-y.cn`(nginx→127.0.0.1:9091)已验证能连、能列设备(token=xx123)。
- **B. frp 内网穿透,后端在本机 PC**:VPS 只跑 frps 中转,Go server 跑本机 PC。**这正是 `frp/README-VPS-frps.md` 文档设计的拓扑**:`手机─ws→[VPS frps:7000]══隧道══[本机 frpc→Go server:9091]`。更新=本机重启,不碰 VPS 二进制,维护更省。代价=视频等全流量经 VPS 中转。**AutoGo 大概率是 B**(frp 命名 + 历史用 frp),但无服务端源码实锤。
- **C. 后端跑在一台手机里 + 手机内做穿透**(用户 2026-07-23 新猜想):某台"主机手机"跑 Go server(server 是纯 Go,可交叉编 android/arm64)+ 手机上跑 frpc 穿到 VPS frps;其余 agent 手机 + 控制台经公网连回。**技术可行、真·免电脑**;但 AutoGo 是否这么做**无证据**(只扒过 AutoGo 设备/激活层,没扒服务端)。

**当前卡点(与 A/B/C 无关)**:设备连上远程能显示,但**掉了**——因为 **APK AgentService 看护按 Config(server=127.0.0.1 本地)反复重拉 agent**,把连远程那个覆盖。要连远程持久,必须让 APK 的 `Config.server`=远程。**坑**:`am start-foreground-service --es server wss://...` 在 MIUI 8.1(MI 5X)上 **extras 不生效**(onStartCommand 跑了、通知也发了,但 server/deviceId 都没写进 shared_prefs;token/deviceId 是更早配的)。**修法(进行中,未完成)**:给 `MainActivity` 也加 intent extras 配置(Activity 分发 extras 可靠 + 会 un-stop 应用):`am start -n com.autoagent/.MainActivity --es server ... --es token ... --ez start true`。或让用户 App 内手填服务端地址(UI 路径 Config.save 一定生效)。

## Mac 远程访问(2026-08-31,只出方案未动手,用户明确"要方案不要改动")

用户提出"frp 部署在 Mac 上实现远程访问"。**方案已对齐待拍板,不写文件**:frpc 跑 Mac、复用 VPS frps(7000 口),只穿 SSH(VPS:6022→Mac:22),VNC 看桌面走 SSH 隧道不直暴公网;Mac 侧 LaunchDaemon 常驻。落地时要做:VPS allowPorts+ufw+云安全组加 6022、Mac 开远程登录。**frps 是否真的已部署在 VPS 上未确认**(拓扑 A 现状是 nginx→9091 直达,不经 frp)。

**本轮未提交的改动**(23ac91b 之后):agent 单例锁(`main.go` 抢抽象 socket `@autogov1-agent`,防多开重复设备,已真机验证 #1 绑定成功)、`run.bat` 修 app.py 抢 9091(PORT=8010)、`MainActivity` 无线配对通知权限时序修。deploy-server/autogov-server 已重编(新代码,含 X-Forwarded-For 修 conn=wan)但**没 push 到 VPS**(现网仍旧二进制,显示 conn=adb)。
