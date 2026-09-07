---
name: webrtc-video-migration
description: 投屏从H.264-over-WS迁到WebRTC的定案方案(方案B服务端网关+pion/webrtc+无回退)+精确改动清单;命令仍走WS;探讨拍板完成未实现
metadata:
  type: project
---

把视频投屏从「H.264 over WebSocket + WebCodecs」换成 **WebRTC**;**命令/控制仍全留 WebSocket**。探讨拍板完成,**尚未实现**(P0 代码骨架待写)。

**框架**:**pion/webrtc v4**(`github.com/pion/webrtc/v4`)——纯 Go、零 cgo,兼容服务端 `CGO_ENABLED=0` 交叉编 Linux 的打包链路(引 cgo 整条打包要重做,这是硬约束)。配 `pkg/media`(WriteSample)、`pion/rtcp`(收 PLI)。

**架构 = 方案 B「服务端 WebRTC 网关」**(不是 agent 当 peer):
- **agent 零改动** —— 照旧 MediaCodec/screenrecord 出 Annex-B H.264(带内联 SPS/PPS,正好是 pion H.264 打包器吃的格式),照旧 WS 二进制上传 `[0x00 BinVideo]payload`。最吃机型兼容的那块([[video-capture-todo]] 的桥/screenrecord)完全不碰 = 选 B 的全部价值。
- **只换「服务端→浏览器」这一跳**:server 收到 H.264 后当 RTP track 用 pion 重新发布给浏览器;信令复用现有 client WS。
- **A 方案(agent P2P 直连观众省带宽)留作以后**;B 的服务端→浏览器带宽和现在一样,收益是**低延迟+扔掉WebCodecs坑+删手搓机制**,不是省流量。

**用户决定:投流失败不回退 WS**(2026-08-26)。→ 能整删:控制台 `useH264.ts` 整删、`store.ts` 的 `0x00` 视频分支+`videoSink` 删;服务端 GOP 缓存(video.go RelayVideo L253-277)、Subscribe 补发(L95-125)、`pushVideo` 视频路、server→client 的 `packBinary(BinVideo)` 删。失败=显式报错(不隐式兜底)。**`proto.BinVideo` 保留**:agent→server 上行入口不动(main.go:985 `RelayVideo`),只删 server→client 那半边。

**改动清单(方案B,精确到接缝)**:
- 服务端:go.mod 加 pion;**新建 `server/hub/webrtc.go`**(每(client,device)一个 PeerConnection+`TrackLocalStaticSample{H264}`;`WriteSample`;RTCP **PLI→复用 video.go:85 的 `video_key`** 发 agent,替代手搓补帧);`hub/video.go` 的 Subscribe/RelayVideo/Unsubscribe 改接线;`router/clientcmds.go:21` 加 `webrtc_start/answer/ice` 路由;`proto.go` ClientMsg/ServerMsg 加 `SDP`/`ICE` 字段;`perm/actions.go:146` 加权限(=DeviceView);`main.go:1059` 靠 router 自动分发不用动。
- 控制台:**新建 `useWebRTC.ts`**(`RTCPeerConnection`+`ontrack`→`<video>`+失败报错);`store.ts:560` onmessage 加 `webrtc_*` 分发、`:636` subscribe/unsubscribe 保留(仍控 agent 起停编码);`DeviceDetail.tsx:6/100/299` 把 `<canvas>`+useH264 换成 `<video autoPlay muted playsInline>`,触控折算 `canvas.width`→`video.videoWidth`,yoloOverlay 叠框照旧。
- 保留不动:agent 全部视频栈、所有命令 JSON over WS、`video_start/stop/cfg/key` 下发。

**实现选择**:服务端主动出 offer(track 现成,少一次往返)。

**诚实前提**:`RTCPeerConnection` 和 WebCodecs 一样**只在安全上下文可用(localhost/HTTPS)**——用 `http://局域网IP`(非 localhost)打开=无视频(现在变成明确报错而非黑屏)。**远程/局域网看画面必须 HTTPS**,这条没变(见 [[video-static-idr-hold]] 的 WebCodecs 安全上下文坑)。STUN/TURN:本机/局域网 host candidate 够用;公网穿透要自建 coturn。

规模:服务端约 2 新文件+6 改、控制台约 2 新/换+5 改、agent 0 改;P0(本机/局域网跑通)一天量级。

## 2026-08-27 重大更正:改 A2(agent 也做 WebRTC)+ 已编码实现

**用户砍掉方案 B**:B(agent 仍 WS 上传 + server 转 WebRTC)是**负优化**——保留 WS 上行还叠一套 WebRTC,拓扑没变、带宽没省,且**把最该 UDP 化的手机弱网上行留在了 TCP**。改 **A2:agent↔server(SFU)↔观看端,全 WebRTC;WS 保留可切**。server 是公网 IP 中心点,agent 和观看端都只是连它的客户端 → **不用 TURN**;上行下行都 UDP。真 P2P(方案 A1,省 server 带宽)只在同局域网成立、远程 CGNAT 会回落 TURN,故不做,留将来。

**已实现(三端全部编过:server CGO=0 ✓ / agent webrtc+core ✓ / 前端 tsc ✓),代码在仓库:**
- **server**:`proto`(AgentMsg/Cmd/ClientMsg/ServerMsg 加 SDP/ICE/Mode)+ **新包 `server/webrtc`**(gateway.go+session.go:发布腿收 agent、订阅腿发观看、`TrackLocalStaticRTP` 扇出、PLI 去抖→复用 video_key、单端口 mux `SetICEUDPMux`、公网 IP `SetNAT1To1IPs`、ICE restart)+ `hub/webrtc_bridge.go`(Hub 实现 `webrtc.Bridge` + `Client.ViewerID`)+ hub.go(rtc 字段/RemoveClient 清理)+ main.go(agent 读循环 webrtc_offer/ice + env `AUTOGO_WEBRTC_IP`/`AUTOGO_WEBRTC_UDP` 建网关)+ router(webrtc_start/stop/answer/ice)+ perm(4 条=DeviceView)。
- **agent**:**新包 `agent/webrtc`**(publisher.go:pion + `WriteSample` + offer/answer/ice)+ core.Cmd/Ctx 加 SDP/ICE/Mode + Publisher 接口 + commands/capture_cmds.go(video_start `Mode=="webrtc"` 分支→pub.WriteSample、失败回落 WS、video_stop 关 pub、webrtc_answer/ice 处理器)。**采集/编码链没动**。
- **前端**:**新 `useWebRTC.ts`**(RTCPeerConnection+ontrack→`<video>`+信令走 onServerMsg/send+ICE restart+失败报错)+ store(`videoMode` auto/webrtc/ws 持久化 + `effectiveVideoMode` 按安全上下文落地 + openDetail 按模式发 subscribe/webrtc_start)+ DeviceDetail(双模:canvas↔video、`mediaEl()` 统一触控)。

**信令**:全走现有两条 WS(agent WS `/agent` + client WS `/client`),两条独立腿(server 居中不隧穿 SDP)。**谁拥有 track 谁 offer**:发布腿 agent offer、订阅腿 server offer。媒体走 WebRTC/UDP,不碰 WS。

**多租户**:①订阅建 PC 前 `bridge.VisibleTo` 闸(**红线:防跨租户视频流泄露**)✅ ③单端口 mux ✅ **②每租户并发上限=TODO**。

**待办(非代码/需环境)**:①真机联调顺序 localhost→**Tauri 安卓 WebView(最大未知,先验)**→VPS 公网(开 UDP 端口)②agent 重打包(commands 含 cgo 视觉包,须 NDK 环境编)③多租户②并发上限 ④拥塞→video_cfg(P1,interceptor 已开、bitrate 自适应待接)⑤"投屏方式"UI 下拉(videoMode 状态已在)。**诚实前提仍成立**:WebRTC 需安全上下文,内网 http 自动走 WS。
