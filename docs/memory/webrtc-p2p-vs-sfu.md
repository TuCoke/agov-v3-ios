---
name: webrtc-p2p-vs-sfu
description: 用户想让观看不走server流量(真P2P手机↔观看端直连);能做但两死穴(手机上行N倍+4G CGNAT穿不透还是掉TURN);划算与否取决于一台手机同时几人看;待定
metadata: 
  node_type: memory
  type: project
  originSessionId: 9cb49820-2ae0-4157-9967-3c2de90edb1f
  modified: 2026-09-03T10:11:15.414Z
---

**P2P vs SFU 投屏拓扑抉择(2026-09-03 探讨，决策待定)。** 关联 [[webrtc-turn-config]] [[webrtc-video-migration]]。

**背景**：现状是 **SFU**(server 转发媒体，观看=server 出口按观众数翻倍)。用户想省 server 流量，问能否做**真 P2P**(手机 agent ↔ 观看端浏览器**直连**，媒体不经 server，server 只中转信令)。

**结论=能做，但两个死穴决定它不一定真省**：
1. **手机上行按观众数翻倍**：P2P 下手机要给每个观看端**各发一份**(同一 H.264 sample 写进 N 条 track，**编码 1 次但发 N 次**)。手机 4G 上行才 1~5 Mbps，1.5Mbps/路时 **2~3 人就打满**。SFU 存在的全部意义就是让手机只传 1 份。
2. **手机 4G CGNAT(对称 NAT)常穿不透**：手机↔观看端对穿经常打不通 → ICE 回落 **TURN 中继**，而 TURN(coturn)在**我们 server 上** → **媒体还是走 server 流量，等于没省**。

**所以 P2P 只在"手机↔观看端能真直连"时才省流量；手机在 4G 时经常不成立。**

**划算条件**：一台手机**同时只有 1 个(或极少)观看端**。群控若是"1 操作员看 1 台手机"(哪怕同时看很多台，每台也就他 1 个观众)→ **P2P 非常合适，server 出口能砍到≈0**。多人同看一台 → 手机上行扛不住，**必须 SFU**。**成熟做法=混合**(1 观众 P2P / 2+ 自动切 SFU)。

**决策卡在一个问题(用户还不确定)**：**一台手机同时通常几个人看？** 基本 1 个→上 P2P/混合；经常多人→保持 SFU。

**真做要动的(中等工作量)**：agent publisher 从"连 server"改成"给每个 viewer 建一条 PC"(同 sample 写 N track，编 1 次)；server 的 webrtc 信令从 SFU 改成**纯中转**(offer/answer/ice 在 agent↔viewer 间转发，不再建 SFU 转发 track)；viewer `useWebRTC` 改成连 agent；TURN 复用(直连不通仍兜底，但那时又走 server 了)。
