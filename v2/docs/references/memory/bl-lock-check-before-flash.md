---
name: bl-lock-check-before-flash
description: 每次刷机前必查 BL 解锁状态、绝不让 BL 回锁(用户强调"重要的事说三遍")
metadata:
  node_type: memory
  type: feedback
---

用户铁律(2026-09-17,强调"重要的事说三遍"):**每次 fastboot 刷机之前,都要先确认 BL 处于解锁状态;绝不做任何会让 BL 回锁的操作。**

**Why:** BL 回锁 = 软砖救不回(锁着不让刷)+ 小米重新解锁有等待期(几天),代价大。小米13 已经因回锁卡住、在等重新解锁,就是前车之鉴。

**How to apply:**
- ①刷前必查:`fastboot getvar unlocked`(返回 `unlocked: yes` = 解锁)或 `fastboot oem device-info`;没确认解锁不许刷
- ②只用 `fastboot flash boot xxx.img`(刷分区不回锁,只碰 boot 不碰 bootloader/分区表)
- ③救砖用 MiFlash 必选 `clean all`,**打死不选 `clean all and lock`**(带 lock 会回锁)
- ④永不手敲 `fastboot flashing lock` / `fastboot oem lock`
- 守住这四条:机器一直解锁、软砖≈20 分钟刷回原厂 boot;小米还有 EDL(9008)深刷兜底

细节见 agentRom/小米13多开验证方案.md 第〇节。相关:[[magisk-module-deploy]] [[cloud-phone-8gen-box]]
