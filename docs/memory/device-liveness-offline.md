---
name: device-liveness-offline
description: 离线设备仍显示在线的根因与修法:PC侧桥接进程替死机报心跳;需agent自检+服务端心跳超时
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-19T03:44:45.915Z
---

**症状(2026-07-19):** 手机拔了、adb 里也没了,服务端却一直显示该设备"在线"(battery=0)。

**根因:** adbagent(PC 侧 adb 桥)跑在电脑上,连服务端的 WS 是到 **localhost 的,永远不断**。手机拔线后 adbagent 进程照旧存活,`heartbeatLoop` 每 5s **照样发心跳**(battery() 取不到就填 0)→ 服务端一直当它在线。纯靠"WS 断开才移除设备"检测不到这种情况(桥接进程和 WS 都没死,死的是它背后的手机)。

**关键教训:** PC 侧桥接架构里,"agent 活着"≠"设备活着"。心跳必须反映**真实设备在位**,不能桥接进程自己一直发。

**How to apply(两层,都已落地):**
- **adbagent 端(根治):** `heartbeatLoop` 每 tick 先 `adb get-state`,≠`device` 就断开 WS 并 `return`(停发心跳);主循环每次重连前 `waitForDevice()` 阻塞,手机回来才重新注册。→ 手机拔线 5s 内服务端判离线。
- **server 端(兜底):** `Device.LastSeen` + `StartReaper(15s,5s)` 巡检,超 15s 没心跳就关连接 + `RemoveDevice`。防 agent 崩溃/kill-9/断网(无 FIN)导致的真僵尸连接。注意:**光有服务端超时不够**——僵尸 adbagent 一直发心跳,LastSeen 一直刷新,reaper 不触发,所以 agent 端自检是必须的。
- root-agent(跑在手机上)手机一死 WS 立刻断,天然触发移除,主要问题在 adbagent。
- 相关:[[injection-no-root-needed]] [[video-static-idr-hold]]
