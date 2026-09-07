---
name: webrtc-tearing-pframe-drop
description: WebRTC硬解撕裂根因=丢单个P帧;正解=按关键帧边界丢+催关键帧自愈
metadata: 
  node_type: memory
  type: reference
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-27T11:21:29.396Z
---

**滑动时画面撕裂/花屏的根因**:`server/webapp/src/videoWorker.ts` 在解码器积压时**丢单个 H.264 P 帧**(旧代码 `decodeQueueSize>4 就 continue`)。

**Why**:H.264 的 P 帧互相引用,丢一个,后面每个 P 帧都引用到解码器没有的参考帧 → 解出撕裂/花屏,而且**一路烂到下一个关键帧**才好。更糟:insertable-streams(RTCRtpScriptTransform)**旁路了浏览器解码器**,丢帧**不会自动发 PLI 自愈**;而桥的 GOP 是 10s(VideoEncoder `KEY_I_FRAME_INTERVAL=10`),等自然关键帧=最长冻 10s。

**How to apply(通用原则)**:任何解码路径**永远不要丢单个 P 帧**,要丢就**按关键帧边界丢**——置 needKey、冻在最后一张好帧上(冻结远好过撕裂)、等下一个关键帧干净重启。服务端 WS 那条(`hub.go` resetVideo/needKey)本来就是这么做的,是对照标准。

**2026-08-27 已实现并真机验证有效**:①worker 改按关键帧边界丢(阈值 4→8 给滑动尖峰留缓冲);②快速恢复=worker 喊 `needkey` → 前端发 `webrtc_keyframe` → server `Gateway.RequestKeyFrame`(过租户闸 + 复用 requestKeyFrame 的 300ms 去抖)→ agent 立刻出 IDR → ~1 个 RTT 恢复,不等 10s。改动 6 处:videoWorker.ts/useH264.ts/DeviceDetail.tsx/gateway.go/webrtc_bridge.go/clientcmds.go(+perm)。**部署落点见 [[deploy-topology-two-servers]](本机已上、VPS 还没)**。相关:[[webrtc-h264-debug]] [[webrtc-video-migration]]
