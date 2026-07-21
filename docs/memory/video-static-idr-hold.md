---
name: video-static-idr-hold
description: 投屏黑屏根因:静止画面下 agent 扣留最后一个 NAL 导致 IDR 永不发出;修法=空闲刷新+服务端关键帧缓存
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-19T03:35:19.347Z
---

**症状(2026-07-19,MI 5X root-agent + adb reverse):** 网页详情页一直「连接视频…」黑屏,缩略图/按键都正常。verify 只收到 1 段 SPS、无 IDR;一旦屏幕动一下(如发 HOME 键)画面立刻出来。

**根因:** agent 的 `pumpH264` 用 `lastBoundary` **永远扣留最后一个 NAL**(等下一个起始码来确认边界才发)。静止画面下 screenrecord 出完首个 IDR 就不再产帧 → 那个 IDR 被永久扣在 buf 里发不出 → 浏览器只拿到 SPS/PPS,WebCodecs 起不了解码(网页逻辑:P 帧 t=1 在没 IDR 时直接 continue)→ 永久黑屏。屏幕一动 → screenrecord 产新帧 → 扣留的 IDR 才被顶出。

**Why 之前以为投屏 OK:** 用 mock 客户端测时,verify 采集结束会发 HOME 键制造运动,恰好把 IDR 顶出来,假象是"正常"。真实静止桌面就暴露了。

**How to apply(两处修复,均已落地):**
- **agent 端(root-agent/adbagent 的 pumpH264):** 读取放独立 goroutine,主循环 `select` 数据/空闲定时器;**100ms 没新数据就把 buf 里扣留的 NAL 直接刷出去**(此时 screenrecord 已停吐,NAL 必已写完整)。刷出的都是起始码对齐的整 NAL,不会花屏。
- **server 端(hub.go):** 按设备缓存最近的 SPS 包和 IDR 包(`scanNAL` 探测 NAL 7/5);**中途加入的订阅者一进来立刻补发 SPS+IDR**,不用等下一个关键帧;video_stop 时清空缓存(避免发陈旧/换分辨率的关键帧)。
- 多设备/多用户隔离本来就有:帧带 deviceId,网页只渲染 `id===openId`;订阅引用计数(首个开流、末个关流),每浏览器各自解码器。
- 相关:[[autogo-core-video-disabled]] [[injection-no-root-needed]]
